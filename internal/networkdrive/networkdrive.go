// Package networkdrive maps SMB shares to local Windows drive letters.
package networkdrive

import (
	"fmt"
	"os/exec"
	"strings"
)

// Driver abstracts the local Windows commands so tests can inject a fake.
type Driver interface {
	ListDrives() ([]string, error)
	MapDrive(drive, unc, username, password string, savePassword bool) error
}

// Manager validates the mapping inputs and delegates to the local driver.
type Manager struct {
	driver Driver
}

func NewManager() *Manager {
	return &Manager{driver: windowsDriver{}}
}

func NewManagerWithDriver(driver Driver) *Manager {
	return &Manager{driver: driver}
}

// ListDrives returns free local drive letters.
func (m *Manager) ListDrives() ([]string, error) {
	if m == nil || m.driver == nil {
		return nil, fmt.Errorf("Laufwerkstaster werden nicht unterstützt")
	}
	drives, err := m.driver.ListDrives()
	if err != nil {
		return nil, err
	}
	if drives == nil {
		drives = []string{}
	}
	return drives, nil
}

// MapDrive connects a share to a drive. The password is passed to the local
// Windows net command and never logged. savePassword enables /persistent:yes
// so the mapping is restored at sign-in; /savecred is deliberately not used
// with inline credentials because Windows rejects that combination (3510).
func (m *Manager) MapDrive(drive, unc, username, password string, savePassword bool) error {
	if m == nil || m.driver == nil {
		return fmt.Errorf("Netzwerklaufwerk wird nicht unterstützt")
	}
	drive = strings.ToUpper(strings.TrimSpace(drive))
	if len(drive) == 1 && drive[0] >= 'A' && drive[0] <= 'Z' {
		drive += ":"
	}
	if err := validateDrive(drive); err != nil {
		return err
	}
	if err := validateUNC(unc); err != nil {
		return err
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("Benutzer ist erforderlich")
	}
	if password == "" {
		return fmt.Errorf("Passwort ist erforderlich")
	}
	return m.driver.MapDrive(drive, unc, username, password, savePassword)
}

func validateDrive(drive string) error {
	if len(drive) != 2 || drive[1] != ':' || drive[0] < 'A' || drive[0] > 'Z' {
		return fmt.Errorf("Ungültiges Laufwerk: %s (z. B. Z:)", drive)
	}
	return nil
}

func validateUNC(unc string) error {
	if !strings.HasPrefix(unc, `\\`) {
		return fmt.Errorf("Ungültiger Freigabepfad")
	}
	if strings.ContainsAny(unc, "\"\r\n") {
		return fmt.Errorf("Ungültiger Freigabepfad")
	}
	parts := strings.SplitN(strings.TrimPrefix(unc, `\\`), `\`, 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return fmt.Errorf("Ungültiger Freigabepfad")
	}
	return nil
}

type Call struct {
	Drive        string
	UNC          string
	Username     string
	Password     string
	SavePassword bool
}

type windowsDriver struct{}

func (windowsDriver) ListDrives() ([]string, error) {
	command := "Get-PSDrive -PSProvider FileSystem | Select-Object -ExpandProperty Name"
	powershell := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", command)
	hideCommandWindow(powershell)
	output, err := powershell.Output()
	if err != nil {
		return nil, fmt.Errorf("Laufwerke konnten nicht gelesen werden: %s", strings.TrimSpace(string(output)))
	}
	used := make([]string, 0)
	for _, line := range strings.Split(string(output), "\n") {
		used = append(used, strings.TrimSpace(line))
	}
	return availableDrives(used), nil
}

func (windowsDriver) MapDrive(drive, unc, username, password string, savePassword bool) error {
	drive = strings.ToUpper(strings.TrimSpace(drive))
	if len(drive) == 1 && drive[0] >= 'A' && drive[0] <= 'Z' {
		drive += ":"
	}
	persistent := "no"
	if savePassword {
		persistent = "yes"
	}
	// Inline credentials and /savecred are mutually exclusive in Windows
	// (NET HELPMSG 3510). Keep the credentials inline and use /persistent to
	// restore the mapping at sign-in.
	args := []string{"use", drive, unc, password, "/persistent:" + persistent, "/user:" + username}
	command := exec.Command("net", args...)
	hideCommandWindow(command)
	output, err := command.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("Netzlaufwerk konnte nicht verbunden werden: %s", redact(message, password))
	}
	return nil
}

func redact(value, secret string) string {
	if secret == "" {
		return value
	}
	return strings.ReplaceAll(value, secret, "***")
}

// availableDrives returns every drive letter from A: to Z: that is not in
// used. Get-PSDrive lists existing drives; the old Free-space filter wrongly
// reported fixed drives with free disk space as available.
func availableDrives(used []string) []string {
	taken := make(map[string]bool, len(used))
	for _, entry := range used {
		entry = strings.ToUpper(strings.TrimSpace(entry))
		if len(entry) == 2 && entry[1] == ':' {
			entry = entry[:1]
		}
		if len(entry) == 1 && entry[0] >= 'A' && entry[0] <= 'Z' {
			taken[entry] = true
		}
	}
	free := make([]string, 0, 26)
	for letter := 'A'; letter <= 'Z'; letter++ {
		label := string(letter)
		if !taken[label] {
			free = append(free, label+":")
		}
	}
	return free
}
