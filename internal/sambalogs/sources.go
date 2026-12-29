package sambalogs

import (
	"context"
	"fmt"
	"net"
	"path"
	"regexp"
	"sort"
	"strings"
)

const (
	// SourceAuto tries the configured Samba log file first, then journald, then log.smbd/log.smb.
	SourceAuto = "auto"
	// SourceJournald reads Samba service logs from systemd-journald.
	SourceJournald = "journald"
	// SourceSmbd reads the primary Samba daemon log file (log.smbd / log.smb).
	SourceSmbd = "smbd"
	// SourceClient reads per-client Samba logs (%m) or a selected client log file.
	SourceClient = "client"
)

// Options controls which Samba log source and client log file are queried.
type Options struct {
	Lines      int
	LogFile    string
	Source     string
	ClientFile string
}

var clientLogNamePattern = regexp.MustCompile(`^[A-Za-z0-9._:@-]{1,128}$`)
var rotatedSuffixPattern = regexp.MustCompile(`\.[0-9]+$`)

// ValidateSource normalizes and validates a requested Samba log source.
func ValidateSource(source string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(source))
	if normalized == "" {
		return SourceAuto, nil
	}
	switch normalized {
	case SourceAuto, SourceJournald, SourceSmbd, SourceClient:
		return normalized, nil
	default:
		return "", fmt.Errorf("ungültige Log-Quelle: %s", source)
	}
}

// ValidateClientLogName validates a single client log filename without path separators.
func ValidateClientLogName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("Client-Logdatei darf nicht leer sein")
	}
	if trimmed == "." || trimmed == ".." || strings.Contains(trimmed, "..") {
		return fmt.Errorf("ungültiger Client-Logname: %s", name)
	}
	if strings.ContainsAny(trimmed, "/\\\x00\r\n") || !clientLogNamePattern.MatchString(trimmed) {
		return fmt.Errorf("ungültiger Client-Logname: %s", name)
	}
	return nil
}

func clientLogPattern(logFile string) (dir string, pattern string, configured bool) {
	normalized := strings.ReplaceAll(strings.TrimSpace(logFile), "\\", "/")
	if normalized != "" && strings.Contains(normalized, "%m") {
		dir = path.Dir(normalized)
		if dir == "" || dir == "." {
			dir = "/var/log/samba"
		}
		pattern = strings.ReplaceAll(path.Base(normalized), "%m", "*")
		if pattern == "" {
			pattern = "log.*"
		}
		return dir, pattern, true
	}
	return "/var/log/samba", "log.*", false
}

// DiscoverClientFiles lists available per-client Samba log filenames on the host,
// returning non-empty client logs first followed by empty (0-byte) ones.
func DiscoverClientFiles(ctx context.Context, runner Runner, logFile string) ([]string, []string) {
	if runner == nil {
		return []string{}, []string{}
	}
	dir, pattern, _ := clientLogPattern(logFile)
	cmd := fmt.Sprintf(
		"find %s -maxdepth 1 -type f -name %s -exec sh -c 'for p; do [ -s \"$p\" ] && printf \"1:%%s\\n\" \"$p\" || printf \"0:%%s\\n\" \"$p\"; done' _ {} + 2>/dev/null",
		shellQuoteLog(dir), shellQuoteLog(pattern),
	)
	output, err := runner.Execute(ctx, cmd, "")
	if err != nil || strings.TrimSpace(output) == "" {
		return []string{}, []string{}
	}

	seen := make(map[string]bool)
	nonEmpty := make([]string, 0)
	empty := make([]string, 0)
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		isEmpty := false
		if strings.HasPrefix(line, "0:") {
			isEmpty = true
			line = strings.TrimPrefix(line, "0:")
		} else if strings.HasPrefix(line, "1:") {
			line = strings.TrimPrefix(line, "1:")
		}
		base := path.Base(strings.ReplaceAll(line, "\\", "/"))
		if isServiceOrRotatedLog(base) || seen[base] {
			continue
		}
		if ValidateClientLogName(base) != nil {
			continue
		}
		seen[base] = true
		if isEmpty {
			empty = append(empty, base)
		} else {
			nonEmpty = append(nonEmpty, base)
		}
	}
	sort.Strings(nonEmpty)
	sort.Strings(empty)
	all := make([]string, 0, len(nonEmpty)+len(empty))
	all = append(all, nonEmpty...)
	all = append(all, empty...)
	return all, empty
}

func isServiceOrRotatedLog(base string) bool {
	lower := strings.ToLower(base)
	switch lower {
	case "", ".", "..", "log.", "log.samba", "log.smbd", "log.nmbd", "log.smb", "log.nmb", "log.winbindd":
		return true
	}
	if strings.HasPrefix(lower, "log.wb-") ||
		strings.HasPrefix(lower, "log.rpcd_") ||
		strings.HasPrefix(lower, "log.samba-") ||
		strings.HasPrefix(lower, "log.winbindd") {
		return true
	}
	if strings.HasSuffix(lower, ".gz") || strings.HasSuffix(lower, ".xz") || strings.HasSuffix(lower, ".bz2") || strings.HasSuffix(lower, ".old") {
		return true
	}
	if net.ParseIP(strings.TrimPrefix(lower, "log.")) != nil {
		return false
	}
	return rotatedSuffixPattern.MatchString(lower)
}

func journaldCommand(lines int) string {
	return fmt.Sprintf("journalctl -u smbd -u nmbd -u smb -u nmb --no-pager -n %d --output=short-iso 2>&1", lines)
}

func clientFindCommand(dir, pattern string, lines int) string {
	return fmt.Sprintf(
		"find %s -maxdepth 1 -type f -size +0c -name %s ! -name 'log.' ! -name 'log.samba' ! -name 'log.smbd' ! -name 'log.nmbd' ! -name 'log.smb' ! -name 'log.nmb' ! -name 'log.winbindd*' ! -name 'log.rpcd_*' ! -name 'log.samba-*' ! -name '*.gz' ! -name '*.xz' ! -name '*.bz2' ! -name '*.old' -exec tail -n %d {} + 2>&1 | tail -n %d",
		shellQuoteLog(dir), shellQuoteLog(pattern), lines, lines,
	)
}
