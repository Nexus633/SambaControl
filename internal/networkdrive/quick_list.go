package networkdrive

import (
	"fmt"
	"sort"
	"strings"
)

// MappingsFromConnectedResources filters Win32 connected resources down to
// mapped drive letters pointing to UNC paths, normalized and sorted by drive.
func MappingsFromConnectedResources(resources []ConnectedResource) []Mapping {
	seen := make(map[string]bool)
	mappings := make([]Mapping, 0, len(resources))
	for _, res := range resources {
		drive := strings.ToUpper(strings.TrimSpace(res.LocalName))
		if len(drive) == 1 && drive[0] >= 'A' && drive[0] <= 'Z' {
			drive += ":"
		}
		if validateDrive(drive) != nil {
			continue
		}
		remote := strings.TrimSpace(res.RemoteName)
		if !strings.HasPrefix(remote, `\\`) {
			continue
		}
		if seen[drive] {
			continue
		}
		seen[drive] = true
		mappings = append(mappings, Mapping{
			Drive:      drive,
			RemotePath: remote,
			Status:     "OK",
		})
	}
	sort.Slice(mappings, func(i, j int) bool {
		return mappings[i].Drive < mappings[j].Drive
	})
	return mappings
}

// ValidateDriveForExplorer normalizes a drive letter and returns its root path
// (e.g. "Z:\") for safely opening in Windows Explorer.
func ValidateDriveForExplorer(drive string) (string, error) {
	cleaned := strings.ToUpper(strings.TrimSpace(drive))
	if len(cleaned) == 1 && cleaned[0] >= 'A' && cleaned[0] <= 'Z' {
		cleaned += ":"
	}
	if err := validateDrive(cleaned); err != nil {
		return "", fmt.Errorf("invalid drive letter: %w", err)
	}
	return cleaned + `\`, nil
}
