package tests

import (
	"path/filepath"
	"reflect"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/networkdrive"
	"SambaClient/internal/serverprofile"
)

func TestManagerMapDriveAllowsGuestWithoutCredentials(t *testing.T) {
	driver := &fakeNetworkDriveDriver{}
	manager := networkdrive.NewManagerWithDriver(driver)

	if err := manager.MapDrive("z:", `\\nas\public`, "  ", "", true); err != nil {
		t.Fatalf("MapDrive(guest) error = %v", err)
	}
	want := []networkdrive.Call{{
		Drive:        "Z:",
		UNC:          `\\nas\public`,
		Username:     "",
		Password:     "",
		SavePassword: true,
	}}
	if !reflect.DeepEqual(driver.calls, want) {
		t.Errorf("calls = %#v, want %#v", driver.calls, want)
	}

	// Half-empty credentials must still be rejected.
	if err := manager.MapDrive("Z:", `\\nas\public`, "", "secret", false); err == nil {
		t.Fatal("MapDrive(empty user, non-empty password) = nil, want error")
	}
	if err := manager.MapDrive("Z:", `\\nas\public`, "alice", "", false); err == nil {
		t.Fatal("MapDrive(non-empty user, empty password) = nil, want error")
	}
}

func TestBuildNetUseConnectArgs(t *testing.T) {
	guestArgs := networkdrive.BuildNetUseConnectArgs("Z:", `\\nas\public`, "", "", false)
	wantGuest := []string{"use", "Z:", `\\nas\public`, "/persistent:no"}
	if !reflect.DeepEqual(guestArgs, wantGuest) {
		t.Errorf("guest args = %q, want %q", guestArgs, wantGuest)
	}

	authArgs := networkdrive.BuildNetUseConnectArgs("Z:", `\\nas\archive`, "alice", "secret", true)
	wantAuth := []string{"use", "Z:", `\\nas\archive`, "secret", "/persistent:yes", "/user:alice"}
	if !reflect.DeepEqual(authArgs, wantAuth) {
		t.Errorf("auth args = %q, want %q", authArgs, wantAuth)
	}
}

func TestAppAddNetworkDriveGuestMapping(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	driver := &fakeNetworkDriver{}
	appcore.SetNetwork(app, networkdrive.NewManagerWithDriver(driver))

	created, err := app.CreateServerProfile(serverprofile.Profile{
		Name: "NAS", Host: "nas.example", Port: 22, Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}
	if err := app.AddNetworkDrive(created.ID, "public", "h:", "", "", true); err != nil {
		t.Fatalf("AddNetworkDrive(guest) error = %v", err)
	}
	want := []networkdrive.Call{{
		Drive:        "H:",
		UNC:          `\\nas.example\public`,
		Username:     "",
		Password:     "",
		SavePassword: true,
	}}
	if !reflect.DeepEqual(driver.calls, want) {
		t.Fatalf("calls = %#v, want %#v", driver.calls, want)
	}

	entries, err := app.GetAppLogs(10)
	if err != nil {
		t.Fatalf("GetAppLogs() error = %v", err)
	}
	if len(entries) == 0 || entries[0].Message != "log.networkDriveConnected" {
		t.Fatalf("expected log.networkDriveConnected entry, got %#v", entries)
	}
	_ = filepath.Clean("")
}
