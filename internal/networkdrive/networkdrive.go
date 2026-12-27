// Package networkdrive maps SMB shares to local Windows drive letters.
package networkdrive

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Driver abstracts the local Windows commands so tests can inject a fake.
type Driver interface {
	ListDrives() ([]string, error)
	ListMappings() ([]Mapping, error)
	MapDrive(drive, unc, username, password string, savePassword bool) error
	RemoveDrive(drive string, force bool) error
}

// Manager validates the mapping inputs and delegates to the local driver.
type Manager struct {
	driver Driver
}

func NewWindowsDriver() Driver {
	return windowsDriver{}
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

type MappingListError struct {
	Message string
	Detail  string
}

func (e *MappingListError) Error() string {
	return e.Message
}

type CommandError struct {
	Message string
	Detail  string
	InUse   bool
}

func (e *CommandError) Error() string {
	return e.Message
}

var netErrorPattern = regexp.MustCompile(`(?i)(?:system(?:fehler|error)\s+)?(\d{2,5})\b`)

func DescribeNetConnectError(drive, message string) string {
	var code uint32
	if match := netErrorPattern.FindStringSubmatch(message); len(match) > 1 {
		if parsed, err := strconv.ParseUint(match[1], 10, 32); err == nil {
			code = uint32(parsed)
		}
	}
	return DescribeNetConnectCode(drive, code)
}

func DescribeNetConnectCode(drive string, code uint32) string {
	switch code {
	case 1272:
		return fmt.Sprintf("Netzlaufwerk %s konnte nicht verbunden werden. Der Zugriff wurde durch Sicherheitsrichtlinien blockiert (Fehler 1272). Prüfe Benutzername, Passwort, Freigabeberechtigungen und die SMB-Einstellungen des Servers.", drive)
	case 1326:
		return fmt.Sprintf("Netzlaufwerk %s konnte nicht verbunden werden. Benutzername oder Passwort sind falsch (Fehler 1326).", drive)
	case 1219:
		return fmt.Sprintf("Netzlaufwerk %s konnte nicht verbunden werden. Es ist bereits eine andere Verbindung mit denselben Ressourcen aktiv (Fehler 1219).", drive)
	case 53:
		return fmt.Sprintf("Netzlaufwerk %s konnte nicht verbunden werden. Der Server oder der Freigabepfad ist nicht erreichbar (Fehler 53).", drive)
	case 67:
		return fmt.Sprintf("Netzlaufwerk %s konnte nicht verbunden werden. Die Freigabe existiert nicht (Fehler 67).", drive)
	case 32:
		return fmt.Sprintf("Netzlaufwerk %s konnte nicht verbunden werden. Die Einheit wird gerade verwendet (Fehler 32).", drive)
	case 85:
		return fmt.Sprintf("Netzlaufwerk %s ist bereits belegt (Fehler 85).", drive)
	default:
		return fmt.Sprintf("Netzlaufwerk %s konnte nicht verbunden werden. Prüfe Benutzername, Passwort und Freigabepfad.", drive)
	}
}

func ConnectFlags(savePassword bool) uint32 {
	if savePassword {
		return 0x00000001 // CONNECT_UPDATE_PROFILE
	}
	return 0
}

type Mapping struct {
	Drive      string `json:"drive"`
	RemotePath string `json:"remotePath"`
	Status     string `json:"status"`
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
		return nil, fmt.Errorf("Laufwerke konnten nicht gelesen werden: %s", decodeCommandOutput(output))
	}
	used := make([]string, 0)
	for _, line := range strings.Split(string(output), "\n") {
		used = append(used, strings.TrimSpace(line))
	}
	return AvailableDrives(used), nil
}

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

func ParseMappings(output string) ([]Mapping, error) {
	trimmed := strings.TrimSpace(output)
	if trimmed == "" || trimmed == "null" {
		return []Mapping{}, nil
	}
	if strings.HasPrefix(trimmed, "{") {
		trimmed = "[" + trimmed + "]"
	}
	var raw []struct {
		LocalPath  string          `json:"LocalPath"`
		RemotePath string          `json:"RemotePath"`
		Status     json.RawMessage `json:"Status"`
	}
	if err := json.Unmarshal([]byte(trimmed), &raw); err != nil {
		return nil, &MappingListError{Message: "Laufwerksmapping konnte nicht gelesen werden", Detail: strings.TrimSpace(output)}
	}
	mappings := make([]Mapping, 0, len(raw))
	for _, item := range raw {
		drive := strings.ToUpper(strings.TrimSpace(item.LocalPath))
		if len(drive) == 1 && drive[0] >= 'A' && drive[0] <= 'Z' {
			drive += ":"
		}
		if drive == "" {
			continue
		}
		mappings = append(mappings, Mapping{Drive: drive, RemotePath: item.RemotePath, Status: normalizeStatus(item.Status)})
	}
	return mappings, nil
}

func normalizeStatus(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value any
	if err := json.Unmarshal(raw, &value); err == nil {
		switch typed := value.(type) {
		case string:
			return typed
		case float64:
			return fmt.Sprint(typed)
		}
	}
	return strings.Trim(string(raw), "\"")
}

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

func BuildNetUseDetachArgs(drive string, force bool) []string {
	args := []string{"use", drive, "/delete"}
	if force {
		// /y answers Windows' confirmation prompt automatically.
		args = append(args, "/y")
	}
	return args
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

func IsDetachInUse(err error, decodedOutput string) bool {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 32 {
		return true
	}
	lower := strings.ToLower(decodedOutput)
	indicators := []string{
		"(j/n)",
		"(y/n)",
		"dateien geöffnet",
		"suche in den verzeichnissen",
		"soll die verbindung getrennt werden",
		"open files",
		"incomplete directory searches",
		"unfinished searches",
		"continue disconnecting",
		"systemfehler 32",
		"system error 32",
		"device or resource busy",
	}
	for _, indicator := range indicators {
		if strings.Contains(lower, indicator) {
			return true
		}
	}
	return false
}

func (windowsDriver) MapDrive(drive, unc, username, password string, savePassword bool) error {
	drive = strings.ToUpper(strings.TrimSpace(drive))
	if len(drive) == 1 && drive[0] >= 'A' && drive[0] <= 'Z' {
		drive += ":"
	}
	return connectNetworkDrive(drive, unc, username, password, savePassword)
}

func Redact(value, secret string) string {
	if secret == "" {
		return value
	}
	return strings.ReplaceAll(value, secret, "***")
}

// AvailableDrives returns every free drive letter from C: to Z:. A: and B:
// are reserved by Windows and never offered.
func AvailableDrives(used []string) []string {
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
	free := make([]string, 0, 24)
	for letter := 'C'; letter <= 'Z'; letter++ {
		label := string(letter)
		if !taken[label] {
			free = append(free, label+":")
		}
	}
	return free
}
