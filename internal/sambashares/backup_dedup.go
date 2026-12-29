package sambashares

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"
)

// FindDuplicateSnapshotFiles parses sha256sum/shasum output for /etc/samba/backups
// and returns the backup filenames belonging to currentSnapshotID when another
// snapshot already holds the exact same set of target files with identical SHA-256 hashes.
func FindDuplicateSnapshotFiles(checksumOutput, currentSnapshotID string) []string {
	currentID := strings.TrimSpace(currentSnapshotID)
	if currentID == "" {
		return nil
	}

	snapshotHashes := make(map[string]map[string]string)
	snapshotFiles := make(map[string][]string)

	for _, rawLine := range strings.Split(checksumOutput, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(strings.TrimSpace(fields[0]))
		if !isSHA256Hex(hash) {
			continue
		}
		rawPath := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		fileName := path.Base(rawPath)
		entry, ok := ParseBackupFileName(fileName, "/etc/samba/smb.conf", 0)
		if !ok || entry.SnapshotID == "" {
			continue
		}
		if snapshotHashes[entry.SnapshotID] == nil {
			snapshotHashes[entry.SnapshotID] = make(map[string]string)
		}
		snapshotHashes[entry.SnapshotID][entry.TargetName] = hash
		snapshotFiles[entry.SnapshotID] = append(snapshotFiles[entry.SnapshotID], entry.FileName)
	}

	currentSig := snapshotSignature(snapshotHashes[currentID])
	if currentSig == "" {
		return nil
	}

	for id, hashes := range snapshotHashes {
		if id == currentID {
			continue
		}
		if snapshotSignature(hashes) == currentSig {
			files := append([]string(nil), snapshotFiles[currentID]...)
			sort.Strings(files)
			return files
		}
	}
	return nil
}

func isSHA256Hex(value string) bool {
	if len(value) != 64 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func snapshotSignature(targets map[string]string) string {
	if len(targets) == 0 {
		return ""
	}
	keys := make([]string, 0, len(targets))
	for target := range targets {
		keys = append(keys, target)
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, target := range keys {
		builder.WriteString(target)
		builder.WriteByte('=')
		builder.WriteString(targets[target])
		builder.WriteByte('\n')
	}
	return builder.String()
}

func deduplicateSnapshotBackups(ctx context.Context, runner EditorRunner, snapshotID string, createdPaths []string) {
	if strings.TrimSpace(snapshotID) == "" || len(createdPaths) == 0 {
		return
	}
	cmd := fmt.Sprintf(
		"if command -v sha256sum >/dev/null 2>&1; then find %s -maxdepth 1 -type f -name '*.bak' -exec sha256sum {} +; "+
			"elif command -v shasum >/dev/null 2>&1; then find %s -maxdepth 1 -type f -name '*.bak' -exec shasum -a 256 {} +; fi",
		shellQuote(SambaBackupDir), shellQuote(SambaBackupDir),
	)
	out, err := runner.Execute(ctx, cmd, "")
	if err != nil || strings.TrimSpace(out) == "" {
		return
	}
	dups := FindDuplicateSnapshotFiles(out, snapshotID)
	if len(dups) == 0 {
		return
	}
	quotedPaths := make([]string, 0, len(dups))
	for _, name := range dups {
		if err := ValidateBackupFileName(name); err != nil {
			continue
		}
		quotedPaths = append(quotedPaths, shellQuote(path.Join(SambaBackupDir, name)))
	}
	if len(quotedPaths) == 0 {
		return
	}
	_, _ = runner.Execute(ctx, "rm -f "+strings.Join(quotedPaths, " "), "")
}
