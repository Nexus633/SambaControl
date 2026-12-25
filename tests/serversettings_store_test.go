package tests

import (
	"path/filepath"
	"testing"

	"SambaClient/internal/serversettings"
)

func TestServerSettingsStorePersistsPresetsAndDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := serversettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	defaults, err := store.Get("srv-1")
	if err != nil {
		t.Fatalf("Get() default error = %v", err)
	}
	if defaults.LogLines != 200 || len(defaults.Presets) != 0 {
		t.Fatalf("default settings = %#v, want 200 lines and no presets", defaults)
	}

	saved, err := store.Save(serversettings.Settings{
		ProfileID: "srv-1",
		LogLines:  500,
		Presets: []serversettings.Preset{
			{ID: "p1", Name: "Standard", Description: "Sensible Defaults"},
		},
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
	if got.LogLines != 500 || len(got.Presets) != 1 || got.Presets[0].Name != "Standard" {
		t.Fatalf("reloaded settings = %#v, want 500 lines and one preset", got)
	}
}

func TestServerSettingsRejectsInvalidLineCount(t *testing.T) {
	store, err := serversettings.NewStore(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	if _, err := store.Save(serversettings.Settings{ProfileID: "srv-1", LogLines: 10, Presets: []serversettings.Preset{}}); err == nil {
		t.Fatal("Save() with invalid log lines = nil error, want validation error")
	}
}