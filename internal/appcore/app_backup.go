package appcore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"SambaClient/internal/applog"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const maxBackupImportBytes = 10 << 20

// BackupPayload describes the JSON backup format for profiles, settings, and logs.
type BackupPayload struct {
	App            string                    `json:"app"`
	Version        string                    `json:"version"`
	ExportedAt     string                    `json:"exportedAt"`
	Profiles       []serverprofile.Profile   `json:"profiles"`
	ServerSettings []serversettings.Settings `json:"serverSettings"`
	AppSettings    *appsettings.Settings     `json:"appSettings,omitempty"`
	AppLogs        []applog.Entry            `json:"appLogs,omitempty"`
}

// ExportBackup opens a native Windows save dialog and writes the JSON backup
// to the chosen path. Cancelling the dialog returns an empty path without error.
func (a *App) ExportBackup(version, dialogTitle, filterLabel string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("desktop file dialog is not ready")
	}
	if strings.TrimSpace(dialogTitle) == "" {
		dialogTitle = "Export backup"
	}
	if strings.TrimSpace(filterLabel) == "" {
		filterLabel = "JSON backup (*.json)"
	}

	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:            dialogTitle,
		DefaultDirectory: defaultBackupDirectory(),
		DefaultFilename:  "samba-control-backup.json",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: filterLabel, Pattern: "*.json"},
		},
	})
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.backupExportFailed", err.Error())
		}
		return "", err
	}
	if strings.TrimSpace(path) == "" {
		return "", nil
	}
	if err := ExportBackupToPath(a, path, version); err != nil {
		if a.logs != nil {
			a.logs.Error("log.backupExportFailed", err.Error())
		}
		return "", err
	}
	return path, nil
}

// ImportBackup opens a native Windows file picker and imports profiles and
// settings from the selected JSON backup. Cancelling returns an empty path.
func (a *App) ImportBackup(dialogTitle, filterLabel string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("desktop file dialog is not ready")
	}
	if strings.TrimSpace(dialogTitle) == "" {
		dialogTitle = "Import backup"
	}
	if strings.TrimSpace(filterLabel) == "" {
		filterLabel = "JSON backup (*.json)"
	}

	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:            dialogTitle,
		DefaultDirectory: defaultBackupDirectory(),
		Filters: []wailsruntime.FileFilter{
			{DisplayName: filterLabel, Pattern: "*.json"},
		},
	})
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.backupImportFailed", err.Error())
		}
		return "", err
	}
	if strings.TrimSpace(path) == "" {
		return "", nil
	}
	if err := ImportBackupFromPath(a, path); err != nil {
		if a.logs != nil {
			a.logs.Error("log.backupImportFailed", err.Error())
		}
		return "", err
	}
	return path, nil
}

// ExportBackupToPath collects non-secret app data and writes it atomically to path.
func ExportBackupToPath(a *App, path, version string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("backup file path is required")
	}
	profiles, err := a.ListServerProfiles()
	if err != nil {
		return err
	}

	serverSettings := make([]serversettings.Settings, 0, len(profiles))
	if a.settings != nil {
		for _, p := range profiles {
			s, err := a.GetServerSettings(p.ID)
			if err != nil {
				return err
			}
			serverSettings = append(serverSettings, s)
		}
	}

	var appSettingsPtr *appsettings.Settings
	if a.appSettings != nil {
		appSettings, err := a.GetAppSettings()
		if err != nil {
			return err
		}
		appSettingsPtr = &appSettings
	}

	var appLogs []applog.Entry
	if a.logs != nil {
		entries, err := a.GetAppLogs(200)
		if err != nil {
			return err
		}
		appLogs = entries
	}

	payload := BackupPayload{
		App:            "Samba Control",
		Version:        strings.TrimSpace(version),
		ExportedAt:     time.Now().UTC().Format(time.RFC3339),
		Profiles:       profiles,
		ServerSettings: serverSettings,
		AppSettings:    appSettingsPtr,
		AppLogs:        appLogs,
	}
	content, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	content = append(content, '\n')
	if err := writeBackupFileAtomically(path, content); err != nil {
		return err
	}
	if a.logs != nil {
		a.logs.Info("log.backupExported", filepath.Base(path))
	}
	return nil
}

// ImportBackupFromPath validates and restores profiles and settings from path.
func ImportBackupFromPath(a *App, path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("backup file path is required")
	}
	if a.profiles == nil {
		return fmt.Errorf("profile store is unavailable")
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("backup path must be a file")
	}
	if info.Size() > maxBackupImportBytes {
		return fmt.Errorf("backup file exceeds maximum allowed size")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var payload BackupPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fmt.Errorf("parse backup file: %w", err)
	}
	if payload.Profiles == nil {
		return fmt.Errorf("backup file is missing profiles")
	}
	for _, profile := range payload.Profiles {
		if err := profile.Validate(); err != nil {
			return err
		}
	}

	for _, profile := range payload.Profiles {
		if _, err := a.profiles.Upsert(profile); err != nil {
			return err
		}
	}
	if a.settings != nil {
		for _, settings := range payload.ServerSettings {
			if _, err := a.settings.Save(settings); err != nil {
				return err
			}
		}
	}
	if payload.AppSettings != nil && a.appSettings != nil {
		if _, err := a.appSettings.Save(*payload.AppSettings); err != nil {
			return err
		}
	}
	if a.logs != nil {
		a.logs.Info("log.backupImported", filepath.Base(path))
	}
	return nil
}

func defaultBackupDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return ""
	}
	docs := filepath.Join(home, "Documents")
	if info, statErr := os.Stat(docs); statErr == nil && info.IsDir() {
		return docs
	}
	return home
}

func writeBackupFileAtomically(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".backup-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}
