package appcore

import (
	"fmt"
	"os"
	"strings"

	"SambaClient/internal/applog"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/sambashares"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
)

// ListServerProfiles returns profiles stored in the JSON profile file.
func (a *App) ListServerProfiles() ([]serverprofile.Profile, error) {
	if a.profiles == nil {
		return []serverprofile.Profile{}, fmt.Errorf("profile store is unavailable")
	}
	return a.profiles.List()
}

// CreateServerProfile stores a new non-secret profile and returns it with its ID.
func (a *App) CreateServerProfile(profile serverprofile.Profile) (serverprofile.Profile, error) {
	saved, err := a.profiles.Upsert(profile)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.profileSaveFailed", err.Error())
		}
		return serverprofile.Profile{}, err
	}
	if a.logs != nil {
		a.logs.Info("log.profileSaved", saved.ID)
	}
	return saved, nil
}

// DeleteServerProfile removes a profile from the JSON store along with its
// per-server settings and stored credentials.
func (a *App) DeleteServerProfile(profileID string) error {
	if a.profiles == nil {
		return fmt.Errorf("profile store is unavailable")
	}
	if err := a.profiles.Delete(profileID); err != nil {
		if a.logs != nil {
			a.logs.Error("log.profileDeleteFailed", profileID+": "+err.Error())
		}
		return err
	}
	a.clearSessionSudo(profileID)
	if a.settings != nil {
		if err := a.settings.Delete(profileID); err != nil && a.logs != nil {
			a.logs.Error("log.serverSettingsDeleteFailed", profileID+": "+err.Error())
		}
	}
	if a.credentials != nil {
		if err := a.credentials.Delete(profileID); err != nil && a.logs != nil {
			a.logs.Error("log.credentialDeleteFailed", profileID+": "+err.Error())
		}
	}
	if a.quickMount != nil {
		_ = a.quickMount.DeleteProfile(profileID)
	}
	if a.logs != nil {
		a.logs.Info("log.profileDeleted", profileID)
	}
	return nil
}

// GetServerSettings returns per-server preferences, creating defaults if needed.
func (a *App) GetServerSettings(profileID string) (serversettings.Settings, error) {
	if a.settings == nil {
		return serversettings.Default(profileID), fmt.Errorf("server settings store is unavailable")
	}
	return a.settings.Get(profileID)
}

// SaveServerSettings persists per-server preferences and prunes backups when
// the retention period changes.
func (a *App) SaveServerSettings(profileID string, settings serversettings.Settings) (serversettings.Settings, error) {
	settings.ProfileID = profileID
	old, err := a.settings.Get(profileID)
	if err != nil {
		return serversettings.Settings{}, err
	}
	saved, err := a.settings.Save(settings)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.serverSettingsSaveFailed", profileID+": "+err.Error())
		}
		return serversettings.Settings{}, err
	}
	if old.BackupRetentionDays != saved.BackupRetentionDays {
		if runner, sessionErr := a.remoteRunner(profileID); sessionErr == nil {
			ctx, cancel := a.commandContext()
			cleanupErr := sambashares.CleanupBackups(ctx, runner, saved.BackupRetentionDays)
			cancel()
			if cleanupErr != nil && a.logs != nil {
				a.logs.Error("log.backupsCleanupFailed", profileID+": "+cleanupErr.Error())
			}
		}
	}
	if a.logs != nil {
		a.logs.Info("log.serverSettingsSaved", profileID)
	}
	return saved, nil
}

// GetAppSettings returns persisted global application preferences.
func (a *App) GetAppSettings() (appsettings.Settings, error) {
	if a.appSettings == nil {
		return appsettings.Default(), fmt.Errorf("app settings store is unavailable")
	}
	settings, err := a.appSettings.Get()
	if err != nil {
		return settings, err
	}
	if a.autostart != nil {
		if enabled, checkErr := a.autostart.IsEnabled(); checkErr == nil {
			settings.StartWithWindows = enabled
		}
	}
	return settings, nil
}

// SaveAppSettings persists global application preferences.
func (a *App) SaveAppSettings(settings appsettings.Settings) (appsettings.Settings, error) {
	if a.appSettings == nil {
		return appsettings.Default(), fmt.Errorf("app settings store is unavailable")
	}
	prev, _ := a.appSettings.Get()
	currentEnabled := prev.StartWithWindows
	if a.autostart != nil {
		if enabled, checkErr := a.autostart.IsEnabled(); checkErr == nil {
			currentEnabled = enabled
		}
	}
	if a.autostart != nil && (settings.StartWithWindows || currentEnabled != settings.StartWithWindows) {
		exePath := ""
		if settings.StartWithWindows {
			resolved, exeErr := os.Executable()
			if exeErr != nil {
				if a.logs != nil {
					a.logs.Error("log.autostartUpdateFailed", exeErr.Error())
				}
				return appsettings.Default(), fmt.Errorf("autostart-update-failed")
			}
			exePath = resolved
		}
		if err := a.autostart.SetEnabled(settings.StartWithWindows, exePath); err != nil {
			if a.logs != nil {
				a.logs.Error("log.autostartUpdateFailed", err.Error())
			}
			return appsettings.Default(), fmt.Errorf("autostart-update-failed")
		}
	}
	saved, err := a.appSettings.Save(settings)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.appSettingsSaveFailed", err.Error())
		}
		return appsettings.Default(), err
	}
	if a.logs != nil {
		a.logs.Info("log.appSettingsSaved", "")
	}
	a.applyWindowTheme(saved.Theme)
	return saved, nil
}

// RecordAppEvent writes a frontend action to the persistent JSONL app log.
func (a *App) RecordAppEvent(level, message, detail string) error {
	return a.RecordAppEventWithParams(level, message, detail, nil)
}

// RecordAppEventWithParams writes a frontend action with interpolation params
// to the persistent JSONL app log.
func (a *App) RecordAppEventWithParams(level, message, detail string, params map[string]string) error {
	if a.logs == nil {
		return fmt.Errorf("app log is unavailable")
	}
	switch level {
	case "error":
		a.logs.ErrorWithParams(message, params, detail)
	default:
		a.logs.InfoWithParams(message, params, detail)
	}
	return nil
}

// GetAppLogs returns the newest persistent app log entries.
func (a *App) GetAppLogs(limit int) ([]applog.Entry, error) {
	if a.logs == nil {
		return []applog.Entry{}, fmt.Errorf("app log is unavailable")
	}
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	return a.logs.Read(limit)
}

// ClearAppLogs removes all persistent app log files.
func (a *App) ClearAppLogs() error {
	if a.logs == nil {
		return fmt.Errorf("app log is unavailable")
	}
	return a.logs.Clear()
}

// SaveServerPassword stores a password in the OS-protected credential store.
// The profile file and server settings never contain the plaintext.
func (a *App) SaveServerPassword(profileID, password string) error {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return fmt.Errorf("server profile ID is invalid")
	}
	if password == "" {
		return fmt.Errorf("password is required")
	}
	if a.credentials == nil {
		return fmt.Errorf("credential store is unavailable")
	}
	return a.credentials.Set(profileID, password)
}

// GetServerPassword returns a stored password. A missing entry is not an error;
// the caller uses the empty string to show that quick connect is unavailable.
func (a *App) GetServerPassword(profileID string) (string, error) {
	profileID = strings.TrimSpace(profileID)
	if a.credentials == nil {
		return "", fmt.Errorf("credential store is unavailable")
	}
	return a.credentials.Get(profileID)
}

// DeleteServerPassword removes the stored password for a profile.
func (a *App) DeleteServerPassword(profileID string) error {
	profileID = strings.TrimSpace(profileID)
	if a.credentials == nil {
		return fmt.Errorf("credential store is unavailable")
	}
	return a.credentials.Delete(profileID)
}
