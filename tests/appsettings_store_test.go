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
	if got.Language != "" || got.ShowSpecialShares {
		t.Fatalf("default = %+v, want empty language and false ShowSpecialShares", got)
	}

	saved, err := store.Save(appsettings.Settings{Language: "en", ShowSpecialShares: true})
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.Language != "en" || !saved.ShowSpecialShares {
		t.Fatalf("saved = %+v, want en and true", saved)
	}

	reloaded, err := appsettings.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	got, err = reloaded.Get()
	if err != nil {
		t.Fatalf("reloaded Get() error = %v", err)
	}
	if got.Language != "en" || !got.ShowSpecialShares {
		t.Fatalf("reloaded = %+v, want en and true", got)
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
