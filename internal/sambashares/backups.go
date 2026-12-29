package sambashares

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BackupEntry describes one Samba configuration snapshot in /etc/samba/backups.
type BackupEntry struct {
	FileName   string `json:"fileName"`
	SnapshotID string `json:"snapshotId"`
	TargetName string `json:"targetName"`
	TargetPath string `json:"targetPath"`
	Kind       string `json:"kind"`
	Timestamp  string `json:"timestamp"`
	SizeBytes  int64  `json:"sizeBytes"`
}

// BackupPreview compares a stored backup snapshot with the active live file.
type BackupPreview struct {
	Entry          BackupEntry `json:"entry"`
	BackupContent  string      `json:"backupContent"`
	CurrentContent string      `json:"currentContent"`
	CurrentExists  bool        `json:"currentExists"`
}

var (
	backupFilePattern       = regexp.MustCompile(`^[A-Za-z0-9._-]{1,180}\.bak$`)
	backupNanoStampPattern  = regexp.MustCompile(`\.(\d{8}T\d{6}\.\d{9})\.bak$`)
	backupShortStampPattern = regexp.MustCompile(`\.(\d{8}T\d{6})\.bak$`)
)

// ValidateBackupFileName ensures fileName is a safe single-segment .bak filename.
func ValidateBackupFileName(fileName string) error {
	trimmed := strings.TrimSpace(fileName)
	if trimmed == "" || trimmed != fileName {
		return fmt.Errorf("ungültiger Backup-Dateiname")
	}
	if strings.Contains(trimmed, "..") || strings.ContainsAny(trimmed, "/\\\x00\r\n") {
		return fmt.Errorf("ungültiger Backup-Dateiname")
	}
	if !backupFilePattern.MatchString(trimmed) {
		return fmt.Errorf("ungültiger Backup-Dateiname")
	}
	return nil
}

// ParseBackupFileName extracts the target file, kind, and timestamp from a
// backup filename under /etc/samba/backups.
func ParseBackupFileName(fileName, mainPath string, mtimeUnix int64) (BackupEntry, bool) {
	if err := ValidateBackupFileName(fileName); err != nil {
		return BackupEntry{}, false
	}
	var targetName string
	var snapshotID string
	var ts time.Time
	if match := backupNanoStampPattern.FindStringSubmatchIndex(fileName); match != nil {
		targetName = fileName[:match[0]]
		snapshotID = fileName[match[2]:match[3]]
		if parsed, err := time.Parse("20060102T150405.000000000", snapshotID); err == nil {
			ts = parsed.UTC()
		}
	} else if match := backupShortStampPattern.FindStringSubmatchIndex(fileName); match != nil {
		targetName = fileName[:match[0]]
		snapshotID = fileName[match[2]:match[3]]
		if parsed, err := time.Parse("20060102T150405", snapshotID); err == nil {
			ts = parsed.UTC()
		}
	} else {
		targetName = strings.TrimSuffix(fileName, ".bak")
		snapshotID = fileName
	}
	if ts.IsZero() && mtimeUnix > 0 {
		ts = time.Unix(mtimeUnix, 0).UTC()
	}

	kind, targetPath, ok := resolveBackupTarget(targetName, mainPath)
	if !ok {
		return BackupEntry{}, false
	}
	tsFormatted := ""
	if !ts.IsZero() {
		tsFormatted = ts.Format(time.RFC3339)
	}
	return BackupEntry{
		FileName:   fileName,
		SnapshotID: snapshotID,
		TargetName: targetName,
		TargetPath: targetPath,
		Kind:       kind,
		Timestamp:  tsFormatted,
	}, true
}

func resolveBackupTarget(targetName, mainPath string) (kind string, targetPath string, ok bool) {
	cleanMain := strings.TrimSpace(mainPath)
	if cleanMain == "" {
		cleanMain = "/etc/samba/smb.conf"
	}
	mainBase := path.Base(cleanMain)
	switch {
	case targetName == mainBase || targetName == "smb.conf":
		return "main", cleanMain, true
	case targetName == GlobalConfigName:
		return "global", GlobalConfigPath, true
	case targetName == ManagedIncludesFile:
		return "manifest", ManagedIncludesPath, true
	case strings.HasSuffix(targetName, ".conf"):
		shareName := strings.TrimSuffix(targetName, ".conf")
		if shareName == "" || strings.EqualFold(shareName, "global") || !shareNamePattern.MatchString(shareName) {
			return "", "", false
		}
		return "share", shareDropInPath(shareName), true
	default:
		return "", "", false
	}
}

// ListBackups returns all recognized Samba configuration snapshots in
// /etc/samba/backups sorted newest-first.
func ListBackups(ctx context.Context, runner EditorRunner) ([]BackupEntry, error) {
	if err := requireRoot(ctx, runner); err != nil {
		return nil, err
	}
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(SambaBackupDir), ""); err != nil {
		return []BackupEntry{}, nil
	}
	mainPath, err := ConfigPath(ctx, runner)
	if err != nil || strings.TrimSpace(mainPath) == "" {
		mainPath = "/etc/samba/smb.conf"
	}
	cmd := "for f in " + shellQuote(SambaBackupDir) + "/*.bak; do " +
		"[ -f \"$f\" ] || continue; " +
		"sz=$(wc -c < \"$f\" 2>/dev/null || echo 0); " +
		"mt=$(date -r \"$f\" +%s 2>/dev/null || stat -c %Y \"$f\" 2>/dev/null || echo 0); " +
		"printf '%s\\t%s\\t%s\\n' \"$f\" \"$sz\" \"$mt\"; " +
		"done"
	output, err := runner.Execute(ctx, cmd, "")
	if err != nil {
		return nil, fmt.Errorf("Samba-Backups konnten nicht gelesen werden: %w", err)
	}

	entries := make([]BackupEntry, 0)
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		fileName := path.Base(strings.TrimSpace(parts[0]))
		sizeBytes, _ := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		mtimeUnix, _ := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
		entry, ok := ParseBackupFileName(fileName, mainPath, mtimeUnix)
		if !ok {
			continue
		}
		entry.SizeBytes = sizeBytes
		entries = append(entries, entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Timestamp != entries[j].Timestamp {
			return entries[i].Timestamp > entries[j].Timestamp
		}
		return entries[i].FileName > entries[j].FileName
	})
	return entries, nil
}

// PreviewBackup reads one backup snapshot and its active target file for comparison.
func PreviewBackup(ctx context.Context, runner EditorRunner, fileName string) (BackupPreview, error) {
	if err := requireRoot(ctx, runner); err != nil {
		return BackupPreview{}, err
	}
	if err := ValidateBackupFileName(fileName); err != nil {
		return BackupPreview{}, err
	}
	mainPath, err := ConfigPath(ctx, runner)
	if err != nil || strings.TrimSpace(mainPath) == "" {
		mainPath = "/etc/samba/smb.conf"
	}
	entry, ok := ParseBackupFileName(fileName, mainPath, 0)
	if !ok {
		return BackupPreview{}, fmt.Errorf("Backup-Ziel für %q konnte nicht bestimmt werden", fileName)
	}
	backupPath := path.Join(SambaBackupDir, fileName)
	backupContent, err := readConfig(ctx, runner, backupPath)
	if err != nil {
		return BackupPreview{}, fmt.Errorf("Backup %q konnte nicht gelesen werden: %w", fileName, err)
	}
	currentContent, err := readConfig(ctx, runner, entry.TargetPath)
	currentExists := err == nil
	if !currentExists {
		currentContent = ""
	}
	return BackupPreview{
		Entry:          entry,
		BackupContent:  backupContent,
		CurrentContent: currentContent,
		CurrentExists:  currentExists,
	}, nil
}

// RestoreBackupWithRetention restores a single backup snapshot transactionally.
func RestoreBackupWithRetention(ctx context.Context, runner EditorRunner, fileName string, retentionDays int) (BackupEntry, error) {
	entries, err := RestoreBackupFilesWithRetention(ctx, runner, []string{fileName}, retentionDays)
	if err != nil {
		return BackupEntry{}, err
	}
	return entries[0], nil
}

// RestoreBackupFilesWithRetention restores one or more backup files belonging
// to a snapshot atomically in a single transaction (pre-rollback backup,
// testparm -s validation, Samba reload, and automatic rollback on failure).
func RestoreBackupFilesWithRetention(ctx context.Context, runner EditorRunner, fileNames []string, retentionDays int) ([]BackupEntry, error) {
	if len(fileNames) == 0 {
		return nil, fmt.Errorf("keine Backup-Dateien zum Wiederherstellen angegeben")
	}
	seen := make(map[string]bool, len(fileNames))
	uniqueNames := make([]string, 0, len(fileNames))
	for _, name := range fileNames {
		if err := ValidateBackupFileName(name); err != nil {
			return nil, err
		}
		if !seen[name] {
			seen[name] = true
			uniqueNames = append(uniqueNames, name)
		}
	}

	setup, err := prepareShareSetup(ctx, runner)
	if err != nil {
		return nil, err
	}

	entries := make([]BackupEntry, 0, len(uniqueNames))
	changes := make([]fileChange, 0, len(uniqueNames)+3)
	var hasManifest, hasMain, hasGlobal bool
	shareNames := make([]string, 0)
	for _, fileName := range uniqueNames {
		entry, ok := ParseBackupFileName(fileName, setup.mainPath, 0)
		if !ok {
			return nil, fmt.Errorf("Backup-Ziel für %q konnte nicht bestimmt werden", fileName)
		}
		backupPath := path.Join(SambaBackupDir, fileName)
		backupContent, err := readConfig(ctx, runner, backupPath)
		if err != nil {
			return nil, fmt.Errorf("Backup %q konnte nicht gelesen werden: %w", fileName, err)
		}
		entries = append(entries, entry)
		changes = append(changes, fileChange{path: entry.TargetPath, content: backupContent})
		switch entry.Kind {
		case "manifest":
			hasManifest = true
		case "main":
			hasMain = true
		case "global":
			hasGlobal = true
		case "share":
			shareNames = append(shareNames, strings.TrimSuffix(entry.TargetName, ".conf"))
			setup.dropIns[entry.TargetPath] = backupContent
		}
	}

	if len(shareNames) > 0 && !hasManifest {
		manifest := managedIncludesFor(setup, "", "", "")
		if !setup.managedExists || manifest != setup.managedContent {
			changes = append(changes, fileChange{path: ManagedIncludesPath, content: manifest})
		}
	}
	if !hasMain && setup.needsMain {
		changes = append(changes, fileChange{path: setup.mainPath, content: setup.mainContent})
	}
	if !hasGlobal && !setup.globalExists {
		changes = append(changes, fileChange{path: GlobalConfigPath, content: setup.globalContent})
	}

	closeShare := ""
	if len(shareNames) == 1 {
		closeShare = shareNames[0]
	}
	if err := applyFiles(ctx, runner, changes, setup.mainPath, nil, closeShare, retentionDays); err != nil {
		return nil, err
	}
	return entries, nil
}

// DeleteBackups removes one or more backup files strictly inside /etc/samba/backups.
func DeleteBackups(ctx context.Context, runner EditorRunner, fileNames []string) error {
	if len(fileNames) == 0 {
		return fmt.Errorf("keine Backup-Dateien zum Löschen angegeben")
	}
	quotedPaths := make([]string, 0, len(fileNames))
	for _, name := range fileNames {
		if err := ValidateBackupFileName(name); err != nil {
			return err
		}
		quotedPaths = append(quotedPaths, shellQuote(path.Join(SambaBackupDir, name)))
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if _, err := runner.Execute(ctx, "rm -f "+strings.Join(quotedPaths, " "), ""); err != nil {
		return fmt.Errorf("Backup konnte nicht gelöscht werden: %w", err)
	}
	return nil
}
