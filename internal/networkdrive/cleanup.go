package networkdrive

import (
	"fmt"
	"strings"
)

// ConnectedResource represents an active Windows network resource entry.
type ConnectedResource struct {
	LocalName  string
	RemoteName string
}

// ExtractHostFromUNC extracts the server hostname or IP from a UNC path.
func ExtractHostFromUNC(unc string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(unc), "/", `\`)
	if !strings.HasPrefix(normalized, `\\`) {
		return ""
	}
	trimmed := strings.TrimPrefix(normalized, `\\`)
	parts := strings.SplitN(trimmed, `\`, 2)
	return strings.TrimSpace(parts[0])
}

// ValidateServerHost validates and normalizes a server host name or IP.
func ValidateServerHost(host string) (string, error) {
	cleaned := strings.TrimSpace(host)
	if cleaned == "" || strings.ContainsAny(cleaned, " \t\r\n\\/\"") {
		return "", fmt.Errorf("Ungültiger Serverhost")
	}
	return cleaned, nil
}

// HostForMappedDrive returns the UNC server host for the given mapped drive.
func HostForMappedDrive(mappings []Mapping, drive string) string {
	targetDrive := strings.ToUpper(strings.TrimSpace(drive))
	if len(targetDrive) == 1 && targetDrive[0] >= 'A' && targetDrive[0] <= 'Z' {
		targetDrive += ":"
	}
	for _, mapping := range mappings {
		if strings.EqualFold(strings.TrimSpace(mapping.Drive), targetDrive) {
			return ExtractHostFromUNC(mapping.RemotePath)
		}
	}
	return ""
}

// HasMappedDriveForHost reports whether any mapped drive points to host.
func HasMappedDriveForHost(mappings []Mapping, host string) bool {
	targetHost := strings.TrimSpace(host)
	if targetHost == "" {
		return false
	}
	for _, mapping := range mappings {
		if strings.EqualFold(ExtractHostFromUNC(mapping.RemotePath), targetHost) {
			return true
		}
	}
	return false
}

// CancelConnectionFlags returns CONNECT_UPDATE_PROFILE (0x1) for mapped drive
// letters so persistent mappings are also removed from the user profile, and 0
// for UNC share or IPC$ session targets.
func CancelConnectionFlags(target string) uint32 {
	trimmed := strings.TrimSpace(target)
	if len(trimmed) == 2 && trimmed[1] == ':' && ((trimmed[0] >= 'A' && trimmed[0] <= 'Z') || (trimmed[0] >= 'a' && trimmed[0] <= 'z')) {
		return 0x00000001
	}
	return 0
}

// FilterServerSessionTargets selects connected targets belonging exclusively
// to host, disconnecting shares/drives first and ensuring \\<host>\IPC$ last.
func FilterServerSessionTargets(resources []ConnectedResource, host string, includeMapped bool) []string {
	cleanHost, err := ValidateServerHost(host)
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	targets := make([]string, 0, len(resources)+1)
	ipcTarget := `\\` + cleanHost + `\IPC$`

	for _, res := range resources {
		remote := strings.TrimSpace(res.RemoteName)
		if !strings.EqualFold(ExtractHostFromUNC(remote), cleanHost) {
			continue
		}
		local := strings.TrimSpace(res.LocalName)
		var candidate string
		if local != "" {
			if !includeMapped {
				continue
			}
			candidate = local
		} else {
			if remote == "" || strings.EqualFold(remote, ipcTarget) {
				continue
			}
			candidate = remote
		}
		key := strings.ToLower(candidate)
		if !seen[key] {
			seen[key] = true
			targets = append(targets, candidate)
		}
	}

	ipcKey := strings.ToLower(ipcTarget)
	if !seen[ipcKey] {
		targets = append(targets, ipcTarget)
	}
	return targets
}
