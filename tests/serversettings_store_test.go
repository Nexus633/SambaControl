package tests

import (
	"path/filepath"
	"testing"

	"SambaClient/internal/serversettings"
)

func TestServerSettingsStorePersistsSettingsAndDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	defaults, err := store.Get("srv-1")
	if err != nil {
		t.Fatalf("Get() default error = %v", err)
	}
	if defaults.LogLines != 200 {
		t.Fatalf("default settings = %#v, want 200 lines", defaults)
	}
	if defaults.BackupRetentionDays != 30 {
		t.Fatalf("default backup retention = %d, want 30 days", defaults.BackupRetentionDays)
	}

	saved, err := store.Save(serversettings.Settings{
		ProfileID:           "srv-1",
		LogLines:            500,
		BackupRetentionDays: 60,
	})
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.UpdatedAt.IsZero() {
		t.Fatal("Save() did not set UpdatedAt")
	}

	reloaded, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	got, err := reloaded.Get("srv-1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.LogLines != 500 {
		t.Fatalf("reloaded settings = %#v, want 500 lines", got)
	}
	if got.BackupRetentionDays != 60 {
		t.Fatalf("reloaded retention = %d, want 60 days", got.BackupRetentionDays)
	}
}

func TestServerSettingsRetentionDefaultAndValidation(t *testing.T) {
	store, err := serversettings.NewStore(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	if _, err := store.Save(serversettings.Settings{ProfileID: "srv-1", LogLines: 200, BackupRetentionDays: 0}); err != nil {
		t.Fatalf("Save() with omitted retention = %v, want default 30", err)
	}
	got, err := store.Get("srv-1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.BackupRetentionDays != 30 {
		t.Fatalf("retention = %d, want 30 days", got.BackupRetentionDays)
	}
	if _, err := store.Save(serversettings.Settings{ProfileID: "srv-1", LogLines: 200, BackupRetentionDays: 4000}); err == nil {
		t.Fatal("Save() with invalid retention = nil error, want validation error")
	}
}

func TestServerSettingsRejectsInvalidLineCount(t *testing.T) {
	store, err := serversettings.NewStore(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	if _, err := store.Save(serversettings.Settings{ProfileID: "srv-1", LogLines: 10}); err == nil {
		t.Fatal("Save() with invalid log lines = nil error, want validation error")
	}
}
