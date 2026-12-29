package sambashares

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// DiskUsage contains filesystem capacity metrics for a share's directory.
type DiskUsage struct {
	TotalBytes     uint64  `json:"totalBytes"`
	UsedBytes      uint64  `json:"usedBytes"`
	AvailableBytes uint64  `json:"availableBytes"`
	UsedPercent    float64 `json:"usedPercent"`
	MountPoint     string  `json:"mountPoint,omitempty"`
}

// Share contains a safe summary of one Samba share, not the full smb.conf section.
type Share struct {
	Name               string     `json:"name"`
	Path               string     `json:"path"`
	Comment            string     `json:"comment"`
	ReadOnly           bool       `json:"readOnly"`
	ValidUsers         string     `json:"validUsers"`
	Special            bool       `json:"special"`
	Available          bool       `json:"available"`
	Hidden             bool       `json:"hidden"`
	RecycleBin         bool       `json:"recycleBin"`
	RecycleDir         string     `json:"recycleDir,omitempty"`
	RecycleExcludeTemp bool       `json:"recycleExcludeTemp"`
	HideRecycleDir     bool       `json:"hideRecycleDir"`
	MacOS              bool       `json:"macOS"`
	TimeMachine        bool       `json:"timeMachine"`
	ShowDotFiles       bool       `json:"showDotFiles"`
	BlockJunkFiles     bool       `json:"blockJunkFiles"`
	GuestOK            bool       `json:"guestOK"`
	DiskUsage          *DiskUsage `json:"diskUsage,omitempty"`
}

// Runner executes one diagnostic command on the connected server.
type Runner interface {
	Output(context.Context, string) (string, error)
}

// List reads effective Samba share settings without changing the server.
// Only parsed share summaries are returned to the frontend.
func List(ctx context.Context, runner Runner) ([]Share, error) {
	if err := ctx.Err(); err != nil {
		return []Share{}, err
	}
	if runner == nil {
		return []Share{}, fmt.Errorf("share-list runner is unavailable")
	}
	output, err := runner.Output(ctx, "testparm -s")
	if err != nil {
		return []Share{}, fmt.Errorf("read Samba share list: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return []Share{}, err
	}
	return ParseTestparmOutput(output), nil
}

// ParseTestparmOutput extracts non-global sections and a small allowlist of share fields.
func ParseTestparmOutput(output string) []Share {
	shares := make([]Share, 0)
	var current *Share
	rawHideFiles := ""
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if current != nil {
				finalizeParsedShare(current, rawHideFiles)
				shares = append(shares, *current)
			}
			rawHideFiles = ""
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" || strings.EqualFold(name, "global") {
				current = nil
				continue
			}
			current = &Share{Name: name, ReadOnly: true, Available: true, Special: isSpecialShare(name)}
			continue
		}
		if current == nil {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = unquote(strings.TrimSpace(value))
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "path":
			current.Path = value
		case "comment":
			current.Comment = value
		case "valid users":
			current.ValidUsers = value
		case "read only":
			if readOnly, valid := parseBoolean(value); valid {
				current.ReadOnly = readOnly
			}
		case "available":
			if available, valid := parseBoolean(value); valid {
				current.Available = available
			}
		case "writable", "writeable":
			if writable, valid := parseBoolean(value); valid {
				current.ReadOnly = !writable
			}
		case "browseable", "browsable":
			if browseable, valid := parseBoolean(value); valid {
				current.Hidden = !browseable
			}
		case "hide dot files":
			if hideDot, valid := parseBoolean(value); valid {
				current.ShowDotFiles = !hideDot
			}
		case "guest ok", "public":
			if guest, valid := parseBoolean(value); valid {
				current.GuestOK = guest
			}
		case "veto files":
			current.BlockJunkFiles = hasManagedJunkVeto(value)
		case "hide files":
			rawHideFiles = value
		case "vfs objects", "vfs object":
			for _, mod := range strings.Fields(value) {
				switch strings.ToLower(mod) {
				case "recycle":
					current.RecycleBin = true
				case "fruit":
					current.MacOS = true
				}
			}
		case "fruit:time machine":
			if tm, valid := parseBoolean(value); valid {
				current.TimeMachine = tm
			}
		case "recycle:repository":
			current.RecycleDir = value
		case "recycle:exclude":
			current.RecycleExcludeTemp = strings.TrimSpace(value) != ""
		}
	}
	if current != nil {
		finalizeParsedShare(current, rawHideFiles)
		shares = append(shares, *current)
	}
	return shares
}

func finalizeParsedShare(share *Share, rawHideFiles string) {
	if share.RecycleBin {
		if strings.TrimSpace(share.RecycleDir) == "" {
			share.RecycleDir = DefaultRecycleDir
		}
		share.HideRecycleDir = hasSlashToken(rawHideFiles, share.RecycleDir)
	} else {
		share.RecycleDir = ""
		share.RecycleExcludeTemp = false
		share.HideRecycleDir = false
	}
}

func isSpecialShare(name string) bool {
	switch strings.ToLower(name) {
	case "homes", "printers", "print$", "ipc$":
		return true
	default:
		return false
	}
}

func parseBoolean(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "true", "on", "1":
		return true, true
	case "no", "false", "off", "0":
		return false, true
	default:
		return false, false
	}
}

func unquote(value string) string {
	if len(value) < 2 {
		return value
	}
	if value[0] == '"' && value[len(value)-1] == '"' {
		if decoded, err := strconv.Unquote(value); err == nil {
			return decoded
		}
	}
	if value[0] == '\'' && value[len(value)-1] == '\'' {
		return value[1 : len(value)-1]
	}
	return value
}
