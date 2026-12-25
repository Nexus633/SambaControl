package main

import (
	"testing"

	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
)

func TestAppProfileSettingsAndLogPersistence(t *testing.T) {
	app := NewAppWithDataDir(t.TempDir())

	created, err := app.CreateServerProfile(serverprofile.Profile{
		Name:     "NAS",
		Host:     "nas.example.internal",
		Port:     22,
		Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}
	if created.ID == "" {
		t.Fatal("CreateServerProfile() returned an empty ID")
	}

	profiles, err := app.ListServerProfiles()
	if err != nil {
		t.Fatalf("ListServerProfiles() error = %v", err)
	}
	if len(profiles) != 1 || profiles[0].ID != created.ID || profiles[0].Name != "NAS" {
		t.Fatalf("profiles = %#v, want saved NAS profile", profiles)
	}

	saved, err := app.SaveServerSettings(created.ID, serversettings.Settings{
		ProfileID: created.ID,
		LogLines:  120,
		Presets:   []serversettings.Preset{},
	})
	if err != nil {
		t.Fatalf("SaveServerSettings() error = %v", err)
	}
	if saved.LogLines != 120 || len(saved.Presets) != 0 {
		t.Fatalf("saved settings = %#v, want 120 lines and no presets", saved)
	}
	reloaded, err := app.GetServerSettings(created.ID)
	if err != nil {
		t.Fatalf("GetServerSettings() error = %v", err)
	}
	if reloaded.LogLines != 120 {
		t.Fatalf("reloaded LogLines = %d, want 120", reloaded.LogLines)
	}

	if err := app.RecordAppEvent("info", "profile saved", created.ID); err != nil {
		t.Fatalf("RecordAppEvent() error = %v", err)
	}
	entries, err := app.GetAppLogs(10)
	if err != nil {
		t.Fatalf("GetAppLogs() error = %v", err)
	}
	found := false
	for _, entry := range entries {
		if entry.Message == "profile saved" {
			found = true
		}
	}
	if len(entries) == 0 || !found {
		t.Fatalf("app logs = %#v, want a profile saved entry", entries)
	}
	if err := app.ClearAppLogs(); err != nil {
		t.Fatalf("ClearAppLogs() error = %v", err)
	}
	entries, err = app.GetAppLogs(10)
	if err != nil {
		t.Fatalf("GetAppLogs() after clear error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("app logs after clear = %#v, want empty", entries)
	}
}
