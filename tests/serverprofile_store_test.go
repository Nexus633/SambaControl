package tests

import (
	"os"
	"path/filepath"
	"testing"

	"SambaClient/internal/serverprofile"
)

func TestProfileStoreUpsertListDeleteAndReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.json")
	store, err := serverprofile.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	profile := serverprofile.Profile{
		ID:       "srv-1",
		Name:     "NAS",
		Host:     "nas.example.internal",
		Port:     22,
		Username: "admin",
	}
	saved, err := store.Upsert(profile)
	if err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	if saved.ID != "srv-1" {
		t.Fatalf("saved ID = %q, want srv-1", saved.ID)
	}

	loaded, err := serverprofile.NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore() error = %v", err)
	}
	profiles, err := loaded.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(profiles) != 1 || profiles[0].Name != "NAS" {
		t.Fatalf("profiles = %#v, want one NAS profile", profiles)
	}

	if err := loaded.Delete("srv-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	profiles, _ = loaded.List()
	if len(profiles) != 0 {
		t.Fatalf("profiles after delete = %#v, want empty", profiles)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("profile file missing after reload: %v", err)
	}
}

func TestProfileStoreRejectsInvalidProfileAndGeneratesID(t *testing.T) {
	store, err := serverprofile.NewStore(filepath.Join(t.TempDir(), "profiles.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	if _, err := store.Upsert(serverprofile.Profile{Name: "NAS", Host: "bad host", Port: 22, Username: "admin"}); err == nil {
		t.Fatal("Upsert() with invalid host = nil error, want validation error")
	}

	created, err := store.Upsert(serverprofile.Profile{Name: "NAS", Host: "nas.example.internal", Port: 22, Username: "admin"})
	if err != nil {
		t.Fatalf("Upsert() without ID error = %v", err)
	}
	if created.ID == "" {
		t.Fatal("Upsert() generated an empty ID")
	}
}