package tests

import (
	"path/filepath"
	"testing"
	"time"

	"SambaClient/internal/appsettings"
	"SambaClient/internal/mcpipc"
	"SambaClient/internal/quickmount"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
)

func TestMCPIPCLiveRefreshRoundTrip(t *testing.T) {
	dir := t.TempDir()

	// Best-effort notify without active listener must not fail and returns delivered=false.
	notifier := mcpipc.NewNotifier(dir)
	delivered, err := mcpipc.NotifyWithDelivery(notifier, mcpipc.Event{
		Scope:     "mounts",
		Action:    "mounted",
		Drive:     "Z:",
		Share:     "MCPGuest",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil || delivered {
		t.Fatalf("NotifyWithDelivery without listener: got delivered=%v, err=%v", delivered, err)
	}

	received := make(chan mcpipc.Event, 2)
	listener, err := mcpipc.StartListener(dir, func(ev mcpipc.Event) {
		received <- ev
	})
	if err != nil {
		t.Fatalf("StartListener failed: %v", err)
	}
	defer listener.Close()

	// Give the listener goroutine a brief moment to bind the pipe/socket.
	time.Sleep(40 * time.Millisecond)

	want := mcpipc.Event{
		Scope:               "mcpSession",
		ProfileID:           "srv-1",
		Action:              "connected",
		ConnectedProfileIDs: []string{"srv-1"},
		Timestamp:           "2026-12-31T12:00:00Z",
	}
	delivered, err = mcpipc.NotifyWithDelivery(notifier, want)
	if err != nil || !delivered {
		t.Fatalf("NotifyWithDelivery with listener: got delivered=%v, err=%v", delivered, err)
	}

	select {
	case got := <-received:
		if got.Scope != want.Scope || got.ProfileID != want.ProfileID || got.Action != want.Action || len(got.ConnectedProfileIDs) != 1 || got.ConnectedProfileIDs[0] != "srv-1" {
			t.Fatalf("unexpected event: got %+v, want %+v", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for MCP IPC event")
	}
}

func TestStoresReloadExternalChanges(t *testing.T) {
	dir := t.TempDir()

	// 1. serverprofile.Store
	profPath := filepath.Join(dir, "profiles.json")
	p1, err := serverprofile.NewStore(profPath)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := serverprofile.NewStore(profPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p2.Upsert(serverprofile.Profile{ID: "ext-1", Name: "External", Host: "10.0.0.10", Port: 22, Username: "admin"}); err != nil {
		t.Fatal(err)
	}
	if err := p1.Reload(); err != nil {
		t.Fatalf("serverprofile Reload failed: %v", err)
	}
	if items, _ := p1.List(); len(items) != 1 || items[0].ID != "ext-1" {
		t.Fatalf("expected external profile after Reload, got %+v", items)
	}

	// 2. serversettings.Store
	ssPath := filepath.Join(dir, "settings.json")
	ss1, err := serversettings.NewStore(ssPath)
	if err != nil {
		t.Fatal(err)
	}
	ss2, err := serversettings.NewStore(ssPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ss2.Save(serversettings.Settings{ProfileID: "ext-1", LogLines: 500, BackupRetentionDays: 14}); err != nil {
		t.Fatal(err)
	}
	if err := ss1.Reload(); err != nil {
		t.Fatalf("serversettings Reload failed: %v", err)
	}
	if got, _ := ss1.Get("ext-1"); got.LogLines != 500 || got.BackupRetentionDays != 14 {
		t.Fatalf("expected reloaded server settings, got %+v", got)
	}

	// 3. appsettings.Store
	asPath := filepath.Join(dir, "app-settings.json")
	as1, err := appsettings.NewStore(asPath)
	if err != nil {
		t.Fatal(err)
	}
	as2, err := appsettings.NewStore(asPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := as2.Save(appsettings.Settings{Language: "en", Theme: appsettings.ThemeDark, ShowSpecialShares: true}); err != nil {
		t.Fatal(err)
	}
	if err := as1.Reload(); err != nil {
		t.Fatalf("appsettings Reload failed: %v", err)
	}
	if got, _ := as1.Get(); got.Theme != appsettings.ThemeDark || !got.ShowSpecialShares {
		t.Fatalf("expected reloaded app settings, got %+v", got)
	}

	// 4. quickmount.Store
	qmPath := filepath.Join(dir, "quick-mount.json")
	qm1, err := quickmount.NewStore(qmPath)
	if err != nil {
		t.Fatal(err)
	}
	qm2, err := quickmount.NewStore(qmPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := qm2.RecordMount(quickmount.RecentMount{ProfileID: "ext-1", Host: "10.0.0.10", ShareName: "data", DriveLetter: "Z:"}); err != nil {
		t.Fatal(err)
	}
	if err := qm1.Reload(); err != nil {
		t.Fatalf("quickmount Reload failed: %v", err)
	}
	if snap := qm1.Snapshot(); len(snap.RecentMounts) != 1 || snap.RecentMounts[0].ShareName != "data" {
		t.Fatalf("expected reloaded quick-mount entry, got %+v", snap.RecentMounts)
	}
}
