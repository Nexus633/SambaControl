package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
)

func TestAppExportAndImportBackupRoundTrip(t *testing.T) {
	sourceApp := appcore.NewAppWithDataDir(t.TempDir())
	created, err := sourceApp.CreateServerProfile(serverprofile.Profile{
		Name: "Backup NAS", Host: "nas.example.internal", Port: 2222, Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}
	if _, err := sourceApp.SaveServerSettings(created.ID, serversettings.Settings{
		ProfileID:           created.ID,
		LogLines:            500,
		BackupRetentionDays: 45,
	}); err != nil {
		t.Fatalf("SaveServerSettings() error = %v", err)
	}
	if err := sourceApp.SaveServerPassword(created.ID, "secret-never-exported"); err != nil {
		t.Fatalf("SaveServerPassword() error = %v", err)
	}
	if _, err := sourceApp.SaveAppSettings(appsettings.Settings{
		Language:          "en",
		ShowSpecialShares: true,
	}); err != nil {
		t.Fatalf("SaveAppSettings() error = %v", err)
	}

	backupPath := filepath.Join(t.TempDir(), "samba-control-backup.json")
	if err := appcore.ExportBackupToPath(sourceApp, backupPath, "1.0.0"); err != nil {
		t.Fatalf("ExportBackupToPath() error = %v", err)
	}

	raw, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("ReadFile(backup) error = %v", err)
	}
	if strings.Contains(string(raw), "secret-never-exported") {
		t.Fatal("exported backup contains stored password")
	}

	var payload appcore.BackupPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("Unmarshal(backup) error = %v", err)
	}
	if payload.App != "Samba Control" || payload.Version != "1.0.0" {
		t.Fatalf("backup metadata = (%q, %q), want (Samba Control, 1.0.0)", payload.App, payload.Version)
	}
	if len(payload.Profiles) != 1 || payload.Profiles[0].ID != created.ID {
		t.Fatalf("backup profiles = %#v, want 1 profile", payload.Profiles)
	}
	if len(payload.ServerSettings) != 1 || payload.ServerSettings[0].LogLines != 500 {
		t.Fatalf("backup serverSettings = %#v, want LogLines=500", payload.ServerSettings)
	}
	if payload.AppSettings == nil || payload.AppSettings.Language != "en" || !payload.AppSettings.ShowSpecialShares {
		t.Fatalf("backup appSettings = %#v, want en + showSpecialShares", payload.AppSettings)
	}

	targetApp := appcore.NewAppWithDataDir(t.TempDir())
	if err := appcore.ImportBackupFromPath(targetApp, backupPath); err != nil {
		t.Fatalf("ImportBackupFromPath() error = %v", err)
	}

	profiles, err := targetApp.ListServerProfiles()
	if err != nil || len(profiles) != 1 || profiles[0].Name != "Backup NAS" {
		t.Fatalf("restored profiles = (%#v, %v), want Backup NAS", profiles, err)
	}
	restoredSettings, err := targetApp.GetServerSettings(created.ID)
	if err != nil || restoredSettings.LogLines != 500 || restoredSettings.BackupRetentionDays != 45 {
		t.Fatalf("restored server settings = (%#v, %v), want 500/45", restoredSettings, err)
	}
	restoredAppSettings, err := targetApp.GetAppSettings()
	if err != nil || restoredAppSettings.Language != "en" || !restoredAppSettings.ShowSpecialShares {
		t.Fatalf("restored app settings = (%#v, %v), want en + showSpecialShares", restoredAppSettings, err)
	}

	targetLogs, err := targetApp.GetAppLogs(10)
	if err != nil || len(targetLogs) == 0 || targetLogs[0].Message != "log.backupImported" {
		t.Fatalf("target logs = (%#v, %v), want log.backupImported", targetLogs, err)
	}
}

func TestAppImportBackupRejectsInvalidPayloads(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	dir := t.TempDir()

	missingProfilesPath := filepath.Join(dir, "missing-profiles.json")
	if err := os.WriteFile(missingProfilesPath, []byte(`{"app":"Samba Control"}`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := appcore.ImportBackupFromPath(app, missingProfilesPath); err == nil {
		t.Fatal("ImportBackupFromPath(missing profiles) = nil error, want error")
	}

	invalidJSONPath := filepath.Join(dir, "invalid.json")
	if err := os.WriteFile(invalidJSONPath, []byte(`{not-json`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := appcore.ImportBackupFromPath(app, invalidJSONPath); err == nil {
		t.Fatal("ImportBackupFromPath(invalid json) = nil error, want error")
	}

	invalidProfilePath := filepath.Join(dir, "invalid-profile.json")
	if err := os.WriteFile(invalidProfilePath, []byte(`{"profiles":[{"name":"","host":"","port":0,"username":""}]}`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := appcore.ImportBackupFromPath(app, invalidProfilePath); err == nil {
		t.Fatal("ImportBackupFromPath(invalid profile) = nil error, want error")
	}

	if err := appcore.ImportBackupFromPath(app, filepath.Join(dir, "does-not-exist.json")); err == nil {
		t.Fatal("ImportBackupFromPath(missing file) = nil error, want error")
	}
}

func TestAppBackupDialogsRequireDesktopContext(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	if _, err := app.ExportBackup("1.0.0", "Export", "JSON"); err == nil {
		t.Fatal("ExportBackup() without ctx = nil error, want error")
	}
	if _, err := app.ImportBackup("Import", "JSON"); err == nil {
		t.Fatal("ImportBackup() without ctx = nil error, want error")
	}
}
