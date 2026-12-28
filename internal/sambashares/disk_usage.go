package sambashares

import (
	"context"
	"fmt"
	"path"
	"strconv"
	"strings"
)

func isEligibleDiskUsagePath(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !strings.HasPrefix(trimmed, "/") {
		return "", false
	}
	if strings.ContainsAny(trimmed, "%\r\n\x00") {
		return "", false
	}
	cleaned := path.Clean(trimmed)
	if !strings.HasPrefix(cleaned, "/") {
		return "", false
	}
	return cleaned, true
}

// BuildDiskUsageCommand builds a single-roundtrip POSIX shell command that
// queries `df -kP` for each unique, validated share directory.
func BuildDiskUsageCommand(paths []string) string {
	seen := make(map[string]bool, len(paths))
	quoted := make([]string, 0, len(paths))
	for _, raw := range paths {
		cleaned, ok := isEligibleDiskUsagePath(raw)
		if !ok || seen[cleaned] {
			continue
		}
		seen[cleaned] = true
		quoted = append(quoted, shellQuote(cleaned))
	}
	if len(quoted) == 0 {
		return ""
	}
	return fmt.Sprintf(
		`for p in %s; do line=$(LC_ALL=C df -kP -- "$p" 2>/dev/null | sed -n '2p'); [ -n "$line" ] && printf '%%s\t%%s\n' "$p" "$line"; done`,
		strings.Join(quoted, " "),
	)
}

// ParseDiskUsageOutput parses tab-separated `<path>\t<df -kP row>` output into
// a map keyed by share path.
func ParseDiskUsageOutput(output string) map[string]DiskUsage {
	result := make(map[string]DiskUsage)
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		sharePath, dfLine, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		cleanedPath, valid := isEligibleDiskUsagePath(sharePath)
		if !valid {
			continue
		}
		if usage, parsed := parseDfRow(dfLine); parsed {
			result[cleanedPath] = usage
		}
	}
	return result
}

func parseDfRow(dfLine string) (DiskUsage, bool) {
	fields := strings.Fields(dfLine)
	if len(fields) < 6 {
		return DiskUsage{}, false
	}
	pctIdx := -1
	var totalKiB, usedKiB, availKiB uint64
	for i := 4; i < len(fields)-1; i++ {
		token := fields[i]
		if !strings.HasSuffix(token, "%") && token != "-" {
			continue
		}
		t, errT := strconv.ParseUint(fields[i-3], 10, 64)
		u, errU := strconv.ParseUint(fields[i-2], 10, 64)
		a, errA := strconv.ParseUint(fields[i-1], 10, 64)
		if errT == nil && errU == nil && errA == nil {
			pctIdx = i
			totalKiB, usedKiB, availKiB = t, u, a
			break
		}
	}
	if pctIdx < 0 {
		return DiskUsage{}, false
	}

	totalBytes := totalKiB * 1024
	usedBytes := usedKiB * 1024
	availBytes := availKiB * 1024

	var usedPercent float64
	pctRaw := strings.TrimSuffix(fields[pctIdx], "%")
	if pctVal, err := strconv.ParseFloat(pctRaw, 64); err == nil {
		usedPercent = pctVal
	} else if totalBytes > 0 {
		usedPercent = (float64(usedBytes) / float64(totalBytes)) * 100
	}
	if usedPercent < 0 {
		usedPercent = 0
	}
	if usedPercent > 100 {
		usedPercent = 100
	}

	mountPoint := extractMountPoint(dfLine, fields[pctIdx])
	return DiskUsage{
		TotalBytes:     totalBytes,
		UsedBytes:      usedBytes,
		AvailableBytes: availBytes,
		UsedPercent:    usedPercent,
		MountPoint:     mountPoint,
	}, true
}

func extractMountPoint(dfLine, pctToken string) string {
	idx := strings.Index(dfLine, " "+pctToken+" ")
	if idx < 0 {
		idx = strings.Index(dfLine, "\t"+pctToken)
	}
	if idx >= 0 {
		rest := dfLine[idx+1+len(pctToken):]
		return strings.TrimSpace(rest)
	}
	fields := strings.Fields(dfLine)
	if len(fields) > 0 {
		return fields[len(fields)-1]
	}
	return ""
}

// AttachDiskUsage best-effort queries filesystem usage for all non-special
// shares and attaches DiskUsage metrics where available. Errors are ignored
// so share listing never fails because of an unmounted or missing folder.
func AttachDiskUsage(ctx context.Context, runner Runner, shares []Share) {
	if runner == nil || len(shares) == 0 || ctx.Err() != nil {
		return
	}
	paths := make([]string, 0, len(shares))
	for _, share := range shares {
		if share.Special {
			continue
		}
		if cleaned, ok := isEligibleDiskUsagePath(share.Path); ok {
			paths = append(paths, cleaned)
		}
	}
	cmd := BuildDiskUsageCommand(paths)
	if cmd == "" {
		return
	}
	output, err := runner.Output(ctx, cmd)
	if err != nil && strings.TrimSpace(output) == "" {
		return
	}
	byPath := ParseDiskUsageOutput(output)
	if len(byPath) == 0 {
		return
	}
	for i := range shares {
		if shares[i].Special {
			continue
		}
		cleaned, ok := isEligibleDiskUsagePath(shares[i].Path)
		if !ok {
			continue
		}
		if usage, found := byPath[cleaned]; found {
			copyUsage := usage
			shares[i].DiskUsage = &copyUsage
		}
	}
}
