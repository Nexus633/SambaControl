package networkdrive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type fakeDriver struct {
	drives   []string
	mappings []Mapping
	removed  []string
	forced   []bool
	calls    []Call
	err      error
}

func (d *fakeDriver) ListDrives() ([]string, error) {
	return d.drives, nil
}

func (d *fakeDriver) ListMappings() ([]Mapping, error) {
	return d.mappings, nil
}

func (d *fakeDriver) MapDrive(drive, unc, username, password string, savePassword bool) error {
	d.calls = append(d.calls, Call{Drive: drive, UNC: unc, Username: username, Password: password, SavePassword: savePassword})
	return d.err
}

func (d *fakeDriver) RemoveDrive(drive string, force bool) error {
	d.removed = append(d.removed, drive)
	d.forced = append(d.forced, force)
	return d.err
}

func TestManagerListDrivesReturnsEmptySlice(t *testing.T) {
	drives, err := NewManagerWithDriver(&fakeDriver{}).ListDrives()
	if err != nil {
		t.Fatalf("ListDrives() error = %v", err)
	}
	if drives == nil {
		t.Fatal("drives = nil, want an empty slice")
	}
	if len(drives) != 0 {
		t.Errorf("len(drives) = %d, want 0", len(drives))
	}
}

func TestAvailableDrivesExcludesUsedLetters(t *testing.T) {
	got := availableDrives([]string{"c:", "D", "e", "F:", "G"})
	if len(got) != 19 {
		t.Fatalf("len(availableDrives) = %d, want 19", len(got))
	}
	if got[0] != "H:" || got[len(got)-1] != "Z:" {
		t.Errorf("unexpected drive list: %v", got)
	}
	for _, used := range []string{"C:", "D:", "E:", "F:", "G:"} {
		for _, drive := range got {
			if drive == used {
				t.Errorf("availableDrives contains used drive %s", used)
			}
		}
	}
}

func TestAvailableDrivesSkipsReservedAB(t *testing.T) {
	got := availableDrives(nil)
	if len(got) != 24 {
		t.Fatalf("len(availableDrives) = %d, want 24", len(got))
	}
	if got[0] != "C:" || got[len(got)-1] != "Z:" {
		t.Errorf("unexpected drive list: %v", got)
	}
	for _, reserved := range []string{"A:", "B:"} {
		for _, drive := range got {
			if drive == reserved {
				t.Errorf("availableDrives contains reserved drive %s", reserved)
			}
		}
	}
}

func TestManagerListMappingsReturnsEmptySlice(t *testing.T) {
	mappings, err := NewManagerWithDriver(&fakeDriver{}).ListMappings()
	if err != nil {
		t.Fatalf("ListMappings() error = %v", err)
	}
	if mappings == nil {
		t.Fatal("mappings = nil, want an empty slice")
	}
	if len(mappings) != 0 {
		t.Errorf("len(mappings) = %d, want 0", len(mappings))
	}
}

func TestManagerRemoveDriveForwardsDrive(t *testing.T) {
	driver := &fakeDriver{}
	if err := NewManagerWithDriver(driver).RemoveDrive("z:", false); err != nil {
		t.Fatalf("RemoveDrive() error = %v", err)
	}
	if !reflect.DeepEqual(driver.removed, []string{"Z:"}) {
		t.Errorf("removed = %v, want [Z:]", driver.removed)
	}
	if !reflect.DeepEqual(driver.forced, []bool{false}) {
		t.Errorf("forced = %v, want [false]", driver.forced)
	}
}

func TestManagerRemoveDriveForwardsForce(t *testing.T) {
	driver := &fakeDriver{}
	if err := NewManagerWithDriver(driver).RemoveDrive("z:", true); err != nil {
		t.Fatalf("RemoveDrive() error = %v", err)
	}
	if !reflect.DeepEqual(driver.forced, []bool{true}) {
		t.Errorf("forced = %v, want [true]", driver.forced)
	}
}

func TestManagerMapDriveForwardsArguments(t *testing.T) {
	driver := &fakeDriver{}
	manager := NewManagerWithDriver(driver)
	if err := manager.MapDrive("z:", "\\\\nas\\share", "samba user", "secret", true); err != nil {
		t.Fatalf("MapDrive() error = %v", err)
	}
	want := []Call{{Drive: "Z:", UNC: "\\\\nas\\share", Username: "samba user", Password: "secret", SavePassword: true}}
	if !reflect.DeepEqual(driver.calls, want) {
		t.Errorf("calls = %#v, want %#v", driver.calls, want)
	}
}

func TestManagerMapDriveValidatesInput(t *testing.T) {
	driver := &fakeDriver{}
	manager := NewManagerWithDriver(driver)
	invalid := []struct {
		drive, unc, user, password string
	}{
		{"1:", "\\\\nas\\share", "user", "secret"},
		{"Z:", "nas\\share", "user", "secret"},
		{"Z:", "\\\\nas\\", "user", "secret"},
		{"Z:", "\\\\nas\\share", "", "secret"},
		{"Z:", "\\\\nas\\share", "user", ""},
	}
	for _, test := range invalid {
		if err := manager.MapDrive(test.drive, test.unc, test.user, test.password, false); err == nil {
			t.Errorf("MapDrive(%q, %q, %q, %q) error = nil, want an error", test.drive, test.unc, test.user, test.password)
		}
	}
	if len(driver.calls) != 0 {
		t.Errorf("driver called %d times for invalid input, want 0", len(driver.calls))
	}
}

func TestParseMappingsAcceptsSingleObjectWithNumericStatus(t *testing.T) {
	output := `{"LocalPath":"Z:","RemotePath":"//server/share","Status":0}`

	got, err := parseMappings(output)
	if err != nil {
		t.Fatalf("parseMappings() error = %v", err)
	}
	if len(got) != 1 || got[0].Drive != "Z:" || got[0].RemotePath != "//server/share" || got[0].Status != "0" {
		t.Errorf("mappings = %#v, want Z: //server/share with status 0", got)
	}
}

func TestParseMappingsErrorKeepsDetail(t *testing.T) {
	_, err := parseMappings(`not json`)

	detailed, ok := err.(*MappingListError)
	if !ok {
		t.Fatalf("error type = %T, want *MappingListError", err)
	}
	if detailed.Detail != "not json" {
		t.Errorf("Detail = %q, want the raw output", detailed.Detail)
	}
}

func TestWindowsDriverRemoveDriveAnswersForcePrompt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("net is the Windows binary in this environment")
	}
	dir := t.TempDir()
	stdin := filepath.Join(dir, "stdin")
	script := filepath.Join(dir, "net")
	content := "#!/bin/sh\ncat > \"$NET_STDIN\"\nexit 0\n"
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("write fake net: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("NET_STDIN", stdin)

	if err := (windowsDriver{}).RemoveDrive("Z:", false); err != nil {
		t.Fatalf("RemoveDrive(false) error = %v", err)
	}
	data, err := os.ReadFile(stdin)
	if err != nil {
		t.Fatalf("read stdin: %v", err)
	}
	if string(data) != "N\n" {
		t.Errorf("normal stdin = %q, want N\\n", data)
	}

	if err := (windowsDriver{}).RemoveDrive("Z:", true); err != nil {
		t.Fatalf("RemoveDrive(true) error = %v", err)
	}
	data, err = os.ReadFile(stdin)
	if err != nil {
		t.Fatalf("read stdin: %v", err)
	}
	if string(data) != "Y\nJ\n" {
		t.Errorf("force stdin = %q, want Y\\nJ\\n", data)
	}
}

func TestWindowsDriverRemoveDriveMarksDeviceInUse(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("net is the Windows binary in this environment")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "net")
	content := "#!/bin/sh\necho 'Device or resource busy' >&2\nexit 32\n"
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("write fake net: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	err := (windowsDriver{}).RemoveDrive("Z:", false)
	var commandError *CommandError
	if !errors.As(err, &commandError) {
		t.Fatalf("RemoveDrive() error = %T, want *CommandError", err)
	}
	if !commandError.InUse {
		t.Error("InUse = false, want true for exit code 32")
	}
	if !strings.Contains(commandError.Detail, "Device or resource busy") {
		t.Errorf("Detail = %q, want the raw output", commandError.Detail)
	}
}

func TestWindowsDriverBuildsNetUseCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("net is the Windows binary in this environment")
	}
	dir := t.TempDir()
	capture := filepath.Join(dir, "args")
	script := filepath.Join(dir, "net")
	content := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$NET_CAPTURE\"\n"
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("write fake net: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("NET_CAPTURE", capture)

	if err := (windowsDriver{}).MapDrive("z:", "\\\\nas\\share", "user", "secret", true); err != nil {
		t.Fatalf("MapDrive() error = %v", err)
	}
	data, err := os.ReadFile(capture)
	if err != nil {
		t.Fatalf("read capture: %v", err)
	}
	args := strings.Split(strings.TrimSpace(string(data)), "\n")
	want := []string{"use", "Z:", "\\\\nas\\share", "secret", "/persistent:yes", "/user:user"}
	if !reflect.DeepEqual(args, want) {
		t.Errorf("net args = %q, want %q", args, want)
	}
}

func TestWindowsDriverPersistentNoWithoutSaveCred(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("net is the Windows binary in this environment")
	}
	dir := t.TempDir()
	capture := filepath.Join(dir, "args")
	script := filepath.Join(dir, "net")
	content := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$NET_CAPTURE\"\n"
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("write fake net: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("NET_CAPTURE", capture)

	if err := (windowsDriver{}).MapDrive("Z:", "\\\\nas\\share", "user", "secret", false); err != nil {
		t.Fatalf("MapDrive() error = %v", err)
	}
	data, err := os.ReadFile(capture)
	if err != nil {
		t.Fatalf("read capture: %v", err)
	}
	args := strings.Split(strings.TrimSpace(string(data)), "\n")
	want := []string{"use", "Z:", "\\\\nas\\share", "secret", "/persistent:no", "/user:user"}
	if !reflect.DeepEqual(args, want) {
		t.Errorf("net args = %q, want %q", args, want)
	}
	for _, arg := range args {
		if arg == "/savecred" {
			t.Error("net args contain /savecred with inline credentials")
		}
	}
}

func TestDescribeNetConnectErrorMapsKnownCodes(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"1272", "Sicherheitsrichtlinien"},
		{"1326", "Benutzername oder Passwort"},
		{"1219", "bereits eine andere Verbindung"},
		{"53", "nicht erreichbar"},
		{"67", "existiert nicht"},
		{"32", "gerade verwendet"},
	}
	for _, test := range tests {
		message := fmt.Sprintf("Systemfehler %s aufgetreten. Unsichtbare Quelltexteingabe.", test.code)
		result := describeNetConnectError("Z:", message)
		if !strings.Contains(result, test.want) {
			t.Errorf("code %s: error = %q, want %q", test.code, result, test.want)
		}
	}
}

func TestDecodeCommandOutputDecodesWindows1252(t *testing.T) {
	got := decodeCommandOutput([]byte("Gr\xf6\xdfe"))
	if got != "Größe" {
		t.Errorf("decodeCommandOutput() = %q, want Größe", got)
	}
}

func TestWindowsDriverRedactsPasswordFromErrors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("net is the Windows binary in this environment")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "net")
	content := "#!/bin/sh\necho 'secret failed'\nexit 1\n"
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("write fake net: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	err := (windowsDriver{}).MapDrive("Z:", "\\\\nas\\share", "user", "secret", false)
	if err == nil {
		t.Fatal("MapDrive() error = nil, want an error")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Errorf("error contains password: %v", err)
	}
}
