package tests

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/networkdrive"
	"SambaClient/internal/serverprofile"
)

type fakeNetworkDriver struct {
	drives       []string
	mappings     []networkdrive.Mapping
	removed      []string
	forceRemoved []string
	calls        []networkdrive.Call
	err          error
	listErr      error
}

func (d *fakeNetworkDriver) ListDrives() ([]string, error) {
	return d.drives, nil
}

func (d *fakeNetworkDriver) ListMappings() ([]networkdrive.Mapping, error) {
	return d.mappings, d.listErr
}

func (d *fakeNetworkDriver) MapDrive(drive, unc, username, password string, savePassword bool) error {
	d.calls = append(d.calls, networkdrive.Call{
		Drive:        drive,
		UNC:          unc,
		Username:     username,
		Password:     password,
		SavePassword: savePassword,
	})
	return d.err
}

func (d *fakeNetworkDriver) RemoveDrive(drive string, force bool) error {
	d.removed = append(d.removed, drive)
	if force {
		d.forceRemoved = append(d.forceRemoved, drive)
	}
	return d.err
}

func TestAddNetworkDriveBuildsUNCAndForwardsSave(t *testing.T) {
	store, err := serverprofile.NewStore(filepath.Join(t.TempDir(), "profiles.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	if _, err := store.Upsert(serverprofile.Profile{ID: "p1", Name: "NAS", Host: "nas.example", Port: 22, Username: "admin"}); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	driver := &fakeNetworkDriver{drives: []string{"C:", "Z:"}}
	app := appcore.NewAppWithNetwork(store, networkdrive.NewManagerWithDriver(driver))

	if err := app.AddNetworkDrive("p1", "archive", "z:", "samba user", "secret", true); err != nil {
		t.Fatalf("AddNetworkDrive() error = %v", err)
	}
	want := []networkdrive.Call{{
		Drive:        "Z:",
		UNC:          `\\nas.example\archive`,
		Username:     "samba user",
		Password:     "secret",
		SavePassword: true,
	}}
	if !reflect.DeepEqual(driver.calls, want) {
		t.Errorf("calls = %#v, want %#v", driver.calls, want)
	}

	letters, err := app.ListNetworkDriveLetters()
	if err != nil {
		t.Fatalf("ListNetworkDriveLetters() error = %v", err)
	}
	if !reflect.DeepEqual(letters, []string{"C:", "Z:"}) {
		t.Errorf("letters = %v, want [C: Z:]", letters)
	}
}

func TestAddNetworkDriveRejectsInvalidShareName(t *testing.T) {
	store, err := serverprofile.NewStore(filepath.Join(t.TempDir(), "profiles.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	if _, err := store.Upsert(serverprofile.Profile{ID: "p1", Name: "NAS", Host: "nas.example", Port: 22, Username: "admin"}); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	driver := &fakeNetworkDriver{}
	app := appcore.NewAppWithNetwork(store, networkdrive.NewManagerWithDriver(driver))

	if err := app.AddNetworkDrive("p1", "../public", "Z:", "user", "secret", false); err == nil {
		t.Fatal("AddNetworkDrive() error = nil, want an invalid share name error")
	}
	if len(driver.calls) != 0 {
		t.Errorf("driver called %d times, want 0", len(driver.calls))
	}
}

func TestRemoveNetworkDriveReturnsInUseCode(t *testing.T) {
	driver := &fakeNetworkDriver{
		err: &networkdrive.CommandError{
			Message: "internal in-use failure",
			Detail:  "raw net use output",
			InUse:   true,
		},
	}
	app := appcore.NewAppWithNetwork(nil, networkdrive.NewManagerWithDriver(driver))

	err := app.RemoveNetworkDrive("z:")
	if err == nil {
		t.Fatal("RemoveNetworkDrive() error = nil, want an in-use code")
	}
	if !strings.Contains(err.Error(), "network-drive-detach-in-use") {
		t.Errorf("error = %q, want an in-use code", err)
	}
	if strings.Contains(err.Error(), "raw net use output") {
		t.Errorf("error = %q, want the raw command output to stay out of the user message", err)
	}
}

func TestRemoveNetworkDriveReturnsFailureCode(t *testing.T) {
	driver := &fakeNetworkDriver{err: errors.New("raw net use output")}
	app := appcore.NewAppWithNetwork(nil, networkdrive.NewManagerWithDriver(driver))

	err := app.RemoveNetworkDrive("z:")
	if err == nil {
		t.Fatal("RemoveNetworkDrive() error = nil, want a failure code")
	}
	if !strings.Contains(err.Error(), "network-drive-detach-failed") {
		t.Errorf("error = %q, want a failure code", err)
	}
	if strings.Contains(err.Error(), "raw net use output") {
		t.Errorf("error = %q, want the raw command output to stay out of the user message", err)
	}
}

func TestListNetworkDriveMappingsReturnsCleanError(t *testing.T) {
	driver := &fakeNetworkDriver{
		listErr: &networkdrive.MappingListError{Message: "internal failure", Detail: `{"LocalPath":"Z:"}`},
	}
	app := appcore.NewAppWithNetwork(nil, networkdrive.NewManagerWithDriver(driver))

	_, err := app.ListNetworkDriveMappings()
	if err == nil {
		t.Fatal("ListNetworkDriveMappings() error = nil, want an error")
	}
	if err.Error() != "Laufwerksmapping konnte nicht gelesen werden" {
		t.Errorf("error = %q, want a clean message", err.Error())
	}
	if strings.Contains(err.Error(), "LocalPath") {
		t.Errorf("error = %q, want the raw JSON to stay out of the user message", err.Error())
	}
}

func TestForceRemoveNetworkDriveAsksDriverForForce(t *testing.T) {
	driver := &fakeNetworkDriver{}
	app := appcore.NewAppWithNetwork(nil, networkdrive.NewManagerWithDriver(driver))

	if err := app.ForceRemoveNetworkDrive("z:"); err != nil {
		t.Fatalf("ForceRemoveNetworkDrive() error = %v", err)
	}
	if !reflect.DeepEqual(driver.forceRemoved, []string{"Z:"}) {
		t.Errorf("forceRemoved = %v, want [Z:]", driver.forceRemoved)
	}
}

func TestForceRemoveNetworkDriveReturnsFailureCode(t *testing.T) {
	driver := &fakeNetworkDriver{err: errors.New("raw force failure")}
	app := appcore.NewAppWithNetwork(nil, networkdrive.NewManagerWithDriver(driver))

	err := app.ForceRemoveNetworkDrive("z:")
	if err == nil {
		t.Fatal("ForceRemoveNetworkDrive() error = nil, want a failure code")
	}
	if !strings.Contains(err.Error(), "network-drive-force-remove-failed") {
		t.Errorf("error = %q, want a force failure code", err)
	}
	if strings.Contains(err.Error(), "raw force failure") {
		t.Errorf("error = %q, want the raw command output to stay out of the user message", err)
	}
}

func TestListNetworkDriveMappingsAndRemove(t *testing.T) {
	driver := &fakeNetworkDriver{mappings: []networkdrive.Mapping{
		{Drive: "Z:", RemotePath: `\\nas.example\archive`, Status: "OK"},
	}}
	app := appcore.NewAppWithNetwork(nil, networkdrive.NewManagerWithDriver(driver))

	mappings, err := app.ListNetworkDriveMappings()
	if err != nil {
		t.Fatalf("ListNetworkDriveMappings() error = %v", err)
	}
	if len(mappings) != 1 || mappings[0].Drive != "Z:" || mappings[0].RemotePath != `\\nas.example\archive` {
		t.Errorf("mappings = %#v, want Z: archive", mappings)
	}

	if err := app.RemoveNetworkDrive("z:"); err != nil {
		t.Fatalf("RemoveNetworkDrive() error = %v", err)
	}
	if !reflect.DeepEqual(driver.removed, []string{"Z:"}) {
		t.Errorf("removed = %v, want [Z:]", driver.removed)
	}
}
