package tests

import (
	"os"
	"path/filepath"
	"strings"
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

func TestServerSettingsDeleteAndPrune(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	if err := store.Delete(""); err == nil {
		t.Fatal("Delete(\"\") error = nil, want validation error")
	}
	if err := store.Delete("missing"); err != nil {
		t.Fatalf("Delete(missing) error = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Delete(missing) created %s unexpectedly", path)
	}

	if _, err := store.Save(serversettings.Settings{ProfileID: "srv-1", LogLines: 300}); err != nil {
		t.Fatalf("Save(srv-1) error = %v", err)
	}
	if _, err := store.Save(serversettings.Settings{ProfileID: "srv-2", LogLines: 400}); err != nil {
		t.Fatalf("Save(srv-2) error = %v", err)
	}

	if err := store.Prune(map[string]struct{}{"srv-1": {}}); err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	reloaded, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	if got, err := reloaded.Get("srv-1"); err != nil || got.LogLines != 300 {
		t.Fatalf("Get(srv-1) after Prune = (%#v, %v), want 300 lines", got, err)
	}
	if got, err := reloaded.Get("srv-2"); err != nil || got.LogLines != 200 {
		t.Fatalf("Get(srv-2) after Prune = (%#v, %v), want default 200 lines", got, err)
	}

	if err := reloaded.Delete("srv-1"); err != nil {
		t.Fatalf("Delete(srv-1) error = %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if strings.TrimSpace(string(raw)) != "{}" {
		t.Fatalf("settings.json after deleting last entry = %q, want \"{}\"", string(raw))
	}
}

func TestServerSettingsGroupDescriptionsAndSavePreservation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	if err := store.SetGroupDescription("srv-1", "media", "Medienfreigabe"); err != nil {
		t.Fatalf("SetGroupDescription() error = %v", err)
	}
	if _, err := store.Save(serversettings.Settings{ProfileID: "srv-1", LogLines: 350}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := store.Get("srv-1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.LogLines != 350 || got.GroupDescriptions["media"] != "Medienfreigabe" {
		t.Fatalf("Get() after Save = %#v, want LogLines=350 and preserved description", got)
	}

	if err := store.DeleteGroupDescription("srv-1", "media"); err != nil {
		t.Fatalf("DeleteGroupDescription() error = %v", err)
	}
	got, err = store.Get("srv-1")
	if err != nil {
		t.Fatalf("Get() after DeleteGroupDescription = %v", err)
	}
	if _, exists := got.GroupDescriptions["media"]; exists {
		t.Fatalf("group description still present after DeleteGroupDescription: %#v", got.GroupDescriptions)
	}
}

func TestServerSettingsShareDefaultsAndValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	if _, err := store.Save(serversettings.Settings{
		ProfileID: "srv-1",
		LogLines:  200,
		ShareDefaults: serversettings.ShareDefaults{
			Hidden:             true,
			RecycleBin:         true,
			RecycleDir:         "#recycle",
			RecycleExcludeTemp: true,
			HideRecycleDir:     true,
			MacOS:              true,
			TimeMachine:        true,
			ShowDotFiles:       true,
			BlockJunkFiles:     true,
		},
	}); err != nil {
		t.Fatalf("Save(shareDefaults) error = %v", err)
	}

	reloaded, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	got, err := reloaded.Get("srv-1")
	if err != nil {
		t.Fatalf("Get(srv-1) error = %v", err)
	}
	if !got.ShareDefaults.Hidden || !got.ShareDefaults.RecycleBin || got.ShareDefaults.RecycleDir != "#recycle" ||
		!got.ShareDefaults.RecycleExcludeTemp || !got.ShareDefaults.HideRecycleDir ||
		!got.ShareDefaults.MacOS || !got.ShareDefaults.TimeMachine ||
		!got.ShareDefaults.ShowDotFiles || !got.ShareDefaults.BlockJunkFiles {
		t.Fatalf("ShareDefaults = %+v", got.ShareDefaults)
	}

	// Disabling RecycleBin clears dependent RecycleExcludeTemp and HideRecycleDir.
	savedNoRecycle, err := store.Save(serversettings.Settings{
		ProfileID: "srv-1",
		LogLines:  200,
		ShareDefaults: serversettings.ShareDefaults{
			RecycleBin:         false,
			RecycleExcludeTemp: true,
			HideRecycleDir:     true,
		},
	});
	if err != nil {
		t.Fatalf("Save(no recycle) error = %v", err)
	}
	if savedNoRecycle.ShareDefaults.RecycleExcludeTemp || savedNoRecycle.ShareDefaults.HideRecycleDir {
		t.Fatalf("expected recycle sub-options cleared, got %+v", savedNoRecycle.ShareDefaults)
	}

	if _, err := store.Save(serversettings.Settings{
		ProfileID: "srv-1",
		LogLines:  200,
		ShareDefaults: serversettings.ShareDefaults{
			RecycleBin: true,
			RecycleDir: "../escape",
		},
	}); err == nil {
		t.Fatal("expected Save with invalid RecycleDir to fail")
	}
}
