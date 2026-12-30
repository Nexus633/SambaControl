// Package networkdrive maps SMB shares to local Windows drive letters.
package networkdrive

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Driver abstracts the local Windows commands so tests can inject a fake.
type Driver interface {
	ListDrives() ([]string, error)
	ListMappings() ([]Mapping, error)
	MapDrive(drive, unc, username, password string, savePassword bool) error
	RemoveDrive(drive string, force bool) error
	ListConnectedResources() ([]ConnectedResource, error)
	CancelConnection(target string, force bool) (bool, error)
}

// Manager validates the mapping inputs and delegates to the local driver.
type Manager struct {
	driver Driver
}

// NewWindowsDriver returns the default Driver backed by Windows APIs and tools.
func NewWindowsDriver() Driver {
	return windowsDriver{}
}

// NewManager creates a Manager using the default Windows driver.
func NewManager() *Manager {
	return &Manager{driver: windowsDriver{}}
}

// NewManagerWithDriver creates a Manager with a custom Driver implementation.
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

// ListMappings returns the currently connected network drives.
func (m *Manager) ListMappings() ([]Mapping, error) {
	if m == nil || m.driver == nil {
		return nil, fmt.Errorf("Netzwerklaufwerke werden nicht unterstützt")
	}
	mappings, err := m.driver.ListMappings()
	if err != nil {
		return nil, err
	}
	if mappings == nil {
		mappings = []Mapping{}
	}
	return mappings, nil
}

// ListActiveMappingsFast enumerates mapped drives directly via Win32
// WNetOpenEnumW for fast tray menu rendering, falling back to ListMappings on error.
func (m *Manager) ListActiveMappingsFast() ([]Mapping, error) {
	if m == nil || m.driver == nil {
		return nil, fmt.Errorf("Netzwerklaufwerke werden nicht unterstützt")
	}
	resources, err := m.driver.ListConnectedResources()
	if err == nil {
		return MappingsFromConnectedResources(resources), nil
	}
	return m.ListMappings()
}

// OpenDriveInExplorer opens a mapped drive root (e.g. Z:\) in Windows Explorer.
func (m *Manager) OpenDriveInExplorer(drive string) error {
	if m == nil || m.driver == nil {
		return fmt.Errorf("Netzwerklaufwerke werden nicht unterstützt")
	}
	rootPath, err := ValidateDriveForExplorer(drive)
	if err != nil {
		return err
	}
	return openDriveInExplorer(rootPath)
}

// RemoveDrive disconnects a mapped drive. When force is true, the command is
// allowed to answer Windows' "force the disconnection" prompt; otherwise it
// answers "no" so the app never forces a disconnect without confirmation.
func (m *Manager) RemoveDrive(drive string, force bool) error {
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
	return m.driver.RemoveDrive(drive, force)
}

// CleanupServerSessions disconnects active Windows SMB / IPC$ sessions for
// the given server host only, leaving connections to other servers untouched.
func (m *Manager) CleanupServerSessions(host string, includeMapped, force bool) (int, error) {
	if m == nil || m.driver == nil {
		return 0, fmt.Errorf("Netzwerklaufwerke werden nicht unterstützt")
	}
	cleanHost, err := ValidateServerHost(host)
	if err != nil {
		return 0, err
	}
	resources, err := m.driver.ListConnectedResources()
	if err != nil {
		return 0, err
	}
	targets := FilterServerSessionTargets(resources, cleanHost, includeMapped)
	cleaned := 0
	var details []string
	for _, target := range targets {
		cancelled, cancelErr := m.driver.CancelConnection(target, force)
		if cancelled {
			cleaned++
		}
		if cancelErr != nil {
			var cmdErr *CommandError
			if errors.As(cancelErr, &cmdErr) && cmdErr.Detail != "" {
				details = append(details, cmdErr.Detail)
			} else {
				details = append(details, cancelErr.Error())
			}
		}
	}
	if len(details) > 0 {
		return cleaned, &CommandError{
			Message: fmt.Sprintf("Alte SMB-Sitzungen für %s konnten nicht vollständig bereinigt werden", cleanHost),
			Detail:  strings.Join(details, "; "),
		}
	}
	return cleaned, nil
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
	if username == "" && password != "" {
		return fmt.Errorf("Benutzer ist erforderlich")
	}
	if username != "" && password == "" {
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

type windowsDriver struct{}

// ListDrives queries available drive letters via PowerShell Get-PSDrive.
func (windowsDriver) ListDrives() ([]string, error) {
	command := "Get-PSDrive -PSProvider FileSystem | Select-Object -ExpandProperty Name"
	powershell := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", command)
	hideCommandWindow(powershell)
	output, err := powershell.Output()
	if err != nil {
		return nil, fmt.Errorf("Laufwerke konnten nicht gelesen werden: %s", decodeCommandOutput(output))
	}
	used := make([]string, 0)
	for _, line := range strings.Split(string(output), "\n") {
		used = append(used, strings.TrimSpace(line))
	}
	return AvailableDrives(used), nil
}

// ListMappings queries active SMB mappings via PowerShell Get-SmbMapping.
func (windowsDriver) ListMappings() ([]Mapping, error) {
	command := "Get-SmbMapping | Select-Object LocalPath, RemotePath, Status | ConvertTo-Json -Compress"
	powershell := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", command)
	hideCommandWindow(powershell)
	output, err := powershell.Output()
	if err != nil {
		return nil, &MappingListError{Message: "Laufwerksmapping konnte nicht gelesen werden", Detail: decodeCommandOutput(output)}
	}
	return ParseMappings(string(output))
}

// RemoveDrive disconnects a mapped drive via net use /delete.
func (windowsDriver) RemoveDrive(drive string, force bool) error {
	drive = strings.ToUpper(strings.TrimSpace(drive))
	if len(drive) == 1 && drive[0] >= 'A' && drive[0] <= 'Z' {
		drive += ":"
	}
	if err := validateDrive(drive); err != nil {
		return err
	}
	output, err := runNetUseDetach(drive, force)
	if err != nil {
		message := decodeCommandOutput(output)
		if message == "" {
			message = err.Error()
		}
		prefix := "Netzlaufwerk %s konnte nicht getrennt werden"
		if force {
			prefix = "Netzlaufwerk %s konnte nicht erzwungen getrennt werden"
		}
		clean := fmt.Sprintf(prefix, drive)
		inUse := !force && IsDetachInUse(err, message)
		return &CommandError{
			Message: fmt.Sprintf("%s. Prüfe, ob Dateien geöffnet sind oder eine Suche auf %s läuft.", clean, drive),
			Detail:  message,
			InUse:   inUse,
		}
	}
	return nil
}

func runNetUseDetach(drive string, force bool) ([]byte, error) {
	command := exec.Command("net", BuildNetUseDetachArgs(drive, force)...)
	if !force {
		// Decline Windows' force prompt so a normal detach never blocks or
		// forces disconnection without explicit user confirmation.
		command.Stdin = strings.NewReader("N\r\n")
	}
	hideCommandWindow(command)
	return command.CombinedOutput()
}

// MapDrive connects a drive letter using the Win32 WNetAddConnection2W API.
func (windowsDriver) MapDrive(drive, unc, username, password string, savePassword bool) error {
	drive = strings.ToUpper(strings.TrimSpace(drive))
	if len(drive) == 1 && drive[0] >= 'A' && drive[0] <= 'Z' {
		drive += ":"
	}
	if err := CheckSMBPortReachable(unc, DefaultSMBDialTimeout, nil); err != nil {
		return err
	}
	return connectNetworkDrive(drive, unc, username, password, savePassword)
}

// ListConnectedResources enumerates active Windows network connections.
func (windowsDriver) ListConnectedResources() ([]ConnectedResource, error) {
	return listConnectedResources()
}

// CancelConnection disconnects a Windows network connection or IPC$ session.
func (windowsDriver) CancelConnection(target string, force bool) (bool, error) {
	return cancelNetworkConnection(target, force)
}
