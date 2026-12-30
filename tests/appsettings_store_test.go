package tests

import (
	"path/filepath"
	"testing"

	"SambaClient/internal/appsettings"
)

func TestAppSettingsStoreDefaultsAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app-settings.json")
	store, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	got, err := store.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Language != "" || got.ShowSpecialShares || got.AutoCheckUpdates ||
		got.StartWithWindows || got.MinimizeToTrayOnClose {
		t.Fatalf("default = %+v, want empty language and false boolean defaults", got)
	}

	saved, err := store.Save(appsettings.Settings{
		Language:              "en",
		ShowSpecialShares:     true,
		AutoCheckUpdates:      true,
		StartWithWindows:      true,
		MinimizeToTrayOnClose: true,
	})
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.Language != "en" || !saved.ShowSpecialShares || !saved.AutoCheckUpdates ||
		!saved.StartWithWindows || !saved.MinimizeToTrayOnClose {
		t.Fatalf("saved = %+v, want en and true flags", saved)
	}

	reloaded, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	got, err = reloaded.Get()
	if err != nil {
		t.Fatalf("reloaded Get() error = %v", err)
	}
	if got.Language != "en" || !got.ShowSpecialShares || !got.AutoCheckUpdates ||
		!got.StartWithWindows || !got.MinimizeToTrayOnClose {
		t.Fatalf("reloaded = %+v, want en and true flags", got)
	}
}

func TestAppSettingsStoreRejectsUnsupportedLanguageAndAllowsReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app-settings.json")
	store, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	if _, err := store.Save(appsettings.Settings{Language: "xx"}); err == nil {
		t.Fatal("Save(xx) error = nil, want unsupported language error")
	}

	if _, err := store.Save(appsettings.Settings{Language: "de"}); err != nil {
		t.Fatalf("Save(de) error = %v", err)
	}
	reset, err := store.Save(appsettings.Settings{Language: ""})
	if err != nil {
		t.Fatalf("Save('') error = %v", err)
	}
	if reset.Language != "" {
		t.Fatalf("reset.Language = %q, want empty string", reset.Language)
	}
}

func TestAppSettingsStoreStorageUnitPreferencesAndValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app-settings.json")
	store, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	def, err := store.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if def.StorageUnitSystem != appsettings.StorageUnitSystemBinary || def.StorageUnitScale != appsettings.StorageUnitScaleAuto {
		t.Fatalf("default storage settings = (%q, %q), want (binary, auto)", def.StorageUnitSystem, def.StorageUnitScale)
	}

	saved, err := store.Save(appsettings.Settings{
		Language:          "de",
		StorageUnitSystem: "DECIMAL",
		StorageUnitScale:  "G",
	})
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.StorageUnitSystem != appsettings.StorageUnitSystemDecimal || saved.StorageUnitScale != "g" {
		t.Fatalf("saved storage settings = (%q, %q), want (decimal, g)", saved.StorageUnitSystem, saved.StorageUnitScale)
	}

	reloaded, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	got, err := reloaded.Get()
	if err != nil {
		t.Fatalf("reloaded Get() error = %v", err)
	}
	if got.StorageUnitSystem != appsettings.StorageUnitSystemDecimal || got.StorageUnitScale != "g" {
		t.Fatalf("reloaded storage settings = (%q, %q), want (decimal, g)", got.StorageUnitSystem, got.StorageUnitScale)
	}

	if _, err := store.Save(appsettings.Settings{StorageUnitSystem: "imperial"}); err == nil {
		t.Fatal("Save(imperial) error = nil, want validation error")
	}
	if _, err := store.Save(appsettings.Settings{StorageUnitSystem: "windows", StorageUnitScale: "x"}); err == nil {
		t.Fatal("Save(scale=x) error = nil, want validation error")
	}
}

func TestAppSettingsStoreThemePreferencesAndValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app-settings.json")
	store, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	def, err := store.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if def.Theme != appsettings.ThemeSystem {
		t.Fatalf("default Theme = %q, want %q", def.Theme, appsettings.ThemeSystem)
	}

	saved, err := store.Save(appsettings.Settings{Theme: "DARK"})
	if err != nil {
		t.Fatalf("Save(DARK) error = %v", err)
	}
	if saved.Theme != appsettings.ThemeDark {
		t.Fatalf("saved Theme = %q, want %q", saved.Theme, appsettings.ThemeDark)
	}

	reloaded, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	got, err := reloaded.Get()
	if err != nil {
		t.Fatalf("reloaded Get() error = %v", err)
	}
	if got.Theme != appsettings.ThemeDark {
		t.Fatalf("reloaded Theme = %q, want %q", got.Theme, appsettings.ThemeDark)
	}

	if _, err := store.Save(appsettings.Settings{Theme: "sepia"}); err == nil {
		t.Fatal("Save(sepia) error = nil, want validation error")
	}
}
