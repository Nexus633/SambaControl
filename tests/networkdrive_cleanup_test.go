package tests

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/networkdrive"
	"SambaClient/internal/serverprofile"
)

type cleanupTestDriver struct {
	drives      []string
	mappings    []networkdrive.Mapping
	resources   []networkdrive.ConnectedResource
	cancelled   []string
	cancelForce []bool
	mapErr      error
	resourceErr error
	cancelErrs  map[string]error
	onRemove    func(drive string, force bool)
}

func (d *cleanupTestDriver) ListDrives() ([]string, error)     { return d.drives, nil }
func (d *cleanupTestDriver) ListMappings() ([]networkdrive.Mapping, error) { return d.mappings, nil }
func (d *cleanupTestDriver) MapDrive(_, _, _, _ string, _ bool) error      { return d.mapErr }
func (d *cleanupTestDriver) RemoveDrive(drive string, force bool) error {
	if d.onRemove != nil {
		d.onRemove(drive, force)
	}
	return nil
}
func (d *cleanupTestDriver) ListConnectedResources() ([]networkdrive.ConnectedResource, error) {
	return d.resources, d.resourceErr
}
func (d *cleanupTestDriver) CancelConnection(target string, force bool) (bool, error) {
	d.cancelled = append(d.cancelled, target)
	d.cancelForce = append(d.cancelForce, force)
	if err := d.cancelErrs[target]; err != nil {
		return false, err
	}
	return true, nil
}

func TestExtractHostFromUNC(t *testing.T) {
	cases := []struct {
		unc  string
		want string
	}{
		{`\\nas.local\share`, "nas.local"},
		{`\\192.168.1.20\IPC$`, "192.168.1.20"},
		{`//fileserver/media/sub`, "fileserver"},
		{`\\onlyhost`, "onlyhost"},
		{`C:\Users\Andre`, ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := networkdrive.ExtractHostFromUNC(tc.unc); got != tc.want {
			t.Errorf("ExtractHostFromUNC(%q) = %q, want %q", tc.unc, got, tc.want)
		}
	}
}

func TestFilterServerSessionTargetsIsolatesTargetHost(t *testing.T) {
	resources := []networkdrive.ConnectedResource{
		{LocalName: "Z:", RemoteName: `\\nas.example\archive`},
		{LocalName: "", RemoteName: `\\NAS.EXAMPLE\media`},
		{LocalName: "", RemoteName: `\\nas.example\IPC$`},
		{LocalName: "Y:", RemoteName: `\\other.example\share`},
		{LocalName: "", RemoteName: `\\other.example\IPC$`},
	}

	withoutMapped := networkdrive.FilterServerSessionTargets(resources, "nas.example", false)
	wantWithout := []string{`\\NAS.EXAMPLE\media`, `\\nas.example\IPC$`}
	if !reflect.DeepEqual(withoutMapped, wantWithout) {
		t.Errorf("withoutMapped = %#v, want %#v", withoutMapped, wantWithout)
	}

	withMapped := networkdrive.FilterServerSessionTargets(resources, "nas.example", true)
	wantWith := []string{"Z:", `\\NAS.EXAMPLE\media`, `\\nas.example\IPC$`}
	if !reflect.DeepEqual(withMapped, wantWith) {
		t.Errorf("withMapped = %#v, want %#v", withMapped, wantWith)
	}
}

func TestHasMappedDriveForHostAndHostForMappedDrive(t *testing.T) {
	mappings := []networkdrive.Mapping{
		{Drive: "Z:", RemotePath: `\\NAS.example\archive`, Status: "OK"},
		{Drive: "Y:", RemotePath: `\\other\data`, Status: "OK"},
	}
	if got := networkdrive.HostForMappedDrive(mappings, "z:"); got != "NAS.example" {
		t.Errorf("HostForMappedDrive(z:) = %q, want NAS.example", got)
	}
	if !networkdrive.HasMappedDriveForHost(mappings, "nas.example") {
		t.Error("HasMappedDriveForHost(nas.example) = false, want true")
	}
	if networkdrive.HasMappedDriveForHost(mappings, "missing.example") {
		t.Error("HasMappedDriveForHost(missing.example) = true, want false")
	}
}

func TestManagerCleanupServerSessions(t *testing.T) {
	driver := &cleanupTestDriver{
		resources: []networkdrive.ConnectedResource{
			{LocalName: "Z:", RemoteName: `\\nas\share`},
			{LocalName: "", RemoteName: `\\other\IPC$`},
		},
		cancelErrs: map[string]error{
			"Z:": errors.New("busy"),
		},
	}
	manager := networkdrive.NewManagerWithDriver(driver)

	if _, err := manager.CleanupServerSessions("bad host", true, true); err == nil {
		t.Fatal("CleanupServerSessions(bad host) error = nil, want validation error")
	}

	cleaned, err := manager.CleanupServerSessions("nas", true, true)
	if err == nil {
		t.Fatal("CleanupServerSessions() error = nil, want aggregated error when one cancel fails")
	}
	if cleaned != 1 {
		t.Errorf("cleaned = %d, want 1 (IPC$ still attempted and cleaned)", cleaned)
	}
	wantCancelled := []string{"Z:", `\\nas\IPC$`}
	if !reflect.DeepEqual(driver.cancelled, wantCancelled) {
		t.Errorf("cancelled = %#v, want %#v", driver.cancelled, wantCancelled)
	}
}

func TestAppAddNetworkDriveReturns1219Code(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	driver := &cleanupTestDriver{
		mapErr: &networkdrive.CommandError{
			Message: networkdrive.DescribeNetConnectCode("Z:", 1219),
			Detail:  "WNetAddConnection2W failed (code 1219)",
			Code:    1219,
		},
	}
	appcore.SetNetwork(app, networkdrive.NewManagerWithDriver(driver))

	profile, err := app.CreateServerProfile(serverprofile.Profile{
		Name: "NAS", Host: "nas.example", Port: 22, Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}

	err = app.AddNetworkDrive(profile.ID, "share", "z:", "user", "secret-pw", false)
	if err == nil || err.Error() != "network-drive-error-1219: Z:" {
		t.Fatalf("AddNetworkDrive() error = %v, want network-drive-error-1219: Z:", err)
	}
}

func TestAppRemoveNetworkDriveAutoCleansIPCOnlyOnLastDrive(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	driver := &cleanupTestDriver{
		mappings: []networkdrive.Mapping{
			{Drive: "Y:", RemotePath: `\\nas.example\media`, Status: "OK"},
			{Drive: "Z:", RemotePath: `\\nas.example\archive`, Status: "OK"},
			{Drive: "X:", RemotePath: `\\other.example\docs`, Status: "OK"},
		},
		resources: []networkdrive.ConnectedResource{
			{LocalName: "", RemoteName: `\\nas.example\IPC$`},
			{LocalName: "", RemoteName: `\\other.example\IPC$`},
		},
	}
	driver.onRemove = func(drive string, _ bool) {
		filtered := driver.mappings[:0]
		for _, m := range driver.mappings {
			if m.Drive != drive {
				filtered = append(filtered, m)
			}
		}
		driver.mappings = filtered
	}
	appcore.SetNetwork(app, networkdrive.NewManagerWithDriver(driver))

	// Removing Z: leaves Y: mapped to nas.example -> no IPC$ cleanup yet.
	if err := app.RemoveNetworkDrive("z:"); err != nil {
		t.Fatalf("RemoveNetworkDrive(z:) error = %v", err)
	}
	if len(driver.cancelled) != 0 {
		t.Fatalf("cancelled after first detach = %#v, want empty", driver.cancelled)
	}

	// Removing Y: leaves 0 drives on nas.example -> auto-clean nas.example IPC$ (not other.example).
	if err := app.RemoveNetworkDrive("y:"); err != nil {
		t.Fatalf("RemoveNetworkDrive(y:) error = %v", err)
	}
	if !reflect.DeepEqual(driver.cancelled, []string{`\\nas.example\IPC$`}) {
		t.Fatalf("cancelled after last detach = %#v, want [\\\\nas.example\\IPC$]", driver.cancelled)
	}
	if !reflect.DeepEqual(driver.cancelForce, []bool{false}) {
		t.Fatalf("cancelForce = %#v, want [false]", driver.cancelForce)
	}

	entries, err := app.GetAppLogs(10)
	if err != nil {
		t.Fatalf("GetAppLogs() error = %v", err)
	}
	foundCleaned := false
	for _, entry := range entries {
		if entry.Message == "log.networkDriveSessionsCleaned" && entry.Params["host"] == "nas.example" {
			foundCleaned = true
		}
	}
	if !foundCleaned {
		t.Fatalf("expected log.networkDriveSessionsCleaned in logs: %#v", entries)
	}
}

func TestAppCleanupServerNetworkSessions(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	driver := &cleanupTestDriver{
		resources: []networkdrive.ConnectedResource{
			{LocalName: "Z:", RemoteName: `\\nas.example\archive`},
			{LocalName: "", RemoteName: `\\other.example\IPC$`},
		},
	}
	appcore.SetNetwork(app, networkdrive.NewManagerWithDriver(driver))

	profile, err := app.CreateServerProfile(serverprofile.Profile{
		Name: "NAS", Host: "nas.example", Port: 22, Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}

	cleaned, err := app.CleanupServerNetworkSessions(profile.ID)
	if err != nil {
		t.Fatalf("CleanupServerNetworkSessions() error = %v", err)
	}
	if cleaned != 2 {
		t.Errorf("cleaned = %d, want 2", cleaned)
	}
	if !reflect.DeepEqual(driver.cancelled, []string{"Z:", `\\nas.example\IPC$`}) {
		t.Errorf("cancelled = %#v, want only nas.example targets", driver.cancelled)
	}
	if !reflect.DeepEqual(driver.cancelForce, []bool{true, true}) {
		t.Errorf("cancelForce = %#v, want [true true]", driver.cancelForce)
	}

	driver.cancelErrs = map[string]error{"Z:": errors.New("locked")}
	if _, err := app.CleanupServerNetworkSessions(profile.ID); err == nil || !strings.Contains(err.Error(), "network-drive-cleanup-failed") {
		t.Fatalf("CleanupServerNetworkSessions() error = %v, want network-drive-cleanup-failed", err)
	}
}

func TestCancelConnectionFlags(t *testing.T) {
	cases := []struct {
		target string
		want   uint32
	}{
		{"H:", 0x00000001},
		{"z:", 0x00000001},
		{" Z: ", 0x00000001},
		{`\\nas\IPC$`, 0},
		{`\\nas\share`, 0},
		{"", 0},
		{"1:", 0},
	}
	for _, tc := range cases {
		if got := networkdrive.CancelConnectionFlags(tc.target); got != tc.want {
			t.Errorf("CancelConnectionFlags(%q) = %#x, want %#x", tc.target, got, tc.want)
		}
	}
}
