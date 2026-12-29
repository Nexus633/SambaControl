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

// MappingListError is returned when Windows SMB mappings cannot be queried or parsed.
type MappingListError struct {
	Message string
	Detail  string
}

// Error returns the user-facing summary of the mapping query failure.
func (e *MappingListError) Error() string {
	return e.Message
}

// ErrorCodeMultipleConnections is the Windows ERROR_SESSION_CREDENTIAL_CONFLICT (1219).
const ErrorCodeMultipleConnections uint32 = 1219

// CommandError describes a failed Windows network drive command along with
// sanitized output and whether Windows reported open files or active searches.
type CommandError struct {
	Message string
	Detail  string
	InUse   bool
	Code    uint32
}

// Error returns the user-facing error summary.
func (e *CommandError) Error() string {
	return e.Message
}

// IsError1219 reports whether err represents Windows Error 1219.
func IsError1219(err error) bool {
	var commandError *CommandError
	return errors.As(err, &commandError) && commandError.Code == ErrorCodeMultipleConnections
}

var netErrorPattern = regexp.MustCompile(`(?i)(?:system(?:fehler|error)\s+)?(\d{2,5})\b`)

// ParseNetErrorCode extracts a numeric Windows error code from net.exe output.
func ParseNetErrorCode(message string) uint32 {
	if match := netErrorPattern.FindStringSubmatch(message); len(match) > 1 {
		if parsed, err := strconv.ParseUint(match[1], 10, 32); err == nil {
			return uint32(parsed)
		}
	}
	return 0
}

// DescribeNetConnectError extracts a Windows error code from net.exe output
// and maps it to a readable message.
func DescribeNetConnectError(drive, message string) string {
	return DescribeNetConnectCode(drive, ParseNetErrorCode(message))
}

// DescribeNetConnectCode maps a Win32/SMB error code from WNetAddConnection2W
// to an actionable message for the given drive letter.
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

// ConnectFlags returns the WNetAddConnection2W flags for persistent mappings.
func ConnectFlags(savePassword bool) uint32 {
	if savePassword {
		return 0x00000001 // CONNECT_UPDATE_PROFILE
	}
	return 0
}

// Mapping represents one currently mapped Windows network drive.
type Mapping struct {
	Drive      string `json:"drive"`
	RemotePath string `json:"remotePath"`
	Status     string `json:"status"`
}

// Call records the parameters of a MapDrive invocation for test doubles.
type Call struct {
	Drive        string
	UNC          string
	Username     string
	Password     string
	SavePassword bool
}

// ParseMappings decodes JSON output produced by PowerShell's Get-SmbMapping.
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

// BuildNetUseConnectArgs builds the argument slice for "net use <drive> <unc>".
// Guest connections omit both password and /user: so Windows connects anonymously.
func BuildNetUseConnectArgs(drive, unc, username, password string, savePassword bool) []string {
	persistent := "no"
	if savePassword {
		persistent = "yes"
	}
	username = strings.TrimSpace(username)
	if username == "" && password == "" {
		return []string{"use", drive, unc, "/persistent:" + persistent}
	}
	return []string{"use", drive, unc, password, "/persistent:" + persistent, "/user:" + username}
}

// BuildNetUseDetachArgs builds the argument slice for "net use <drive> /delete".
func BuildNetUseDetachArgs(drive string, force bool) []string {
	args := []string{"use", drive, "/delete"}
	if force {
		// /y answers Windows' confirmation prompt automatically.
		args = append(args, "/y")
	}
	return args
}

// IsDetachInUse reports whether a failed "net use /delete" failed because files
// or directory searches are still open on the mapped drive.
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

// Redact replaces non-empty secret substrings in value with "***".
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
