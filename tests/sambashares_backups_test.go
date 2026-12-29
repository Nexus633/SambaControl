package tests

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"SambaClient/internal/sambashares"
)

func TestParseAndValidateBackupFileNames(t *testing.T) {
	globalEntry, ok := sambashares.ParseBackupFileName("00-global.conf.20261229T180000.123456789.bak", "/etc/samba/smb.conf", 0)
	if !ok || globalEntry.Kind != "global" || globalEntry.SnapshotID != "20261229T180000.123456789" || globalEntry.TargetName != "00-global.conf" || globalEntry.TargetPath != "/etc/samba/smb.d/00-global.conf" || globalEntry.Timestamp != "2026-12-29T18:00:00Z" {
		t.Fatalf("globalEntry = %+v, ok=%v", globalEntry, ok)
	}

	shareEntry, ok := sambashares.ParseBackupFileName("media.conf.20261229T170000.bak", "/etc/samba/smb.conf", 0)
	if !ok || shareEntry.Kind != "share" || shareEntry.TargetName != "media.conf" || shareEntry.TargetPath != "/etc/samba/smb.d/media.conf" {
		t.Fatalf("shareEntry = %+v, ok=%v", shareEntry, ok)
	}

	mainEntry, ok := sambashares.ParseBackupFileName("smb.conf.bak", "/etc/samba/smb.conf", 1798560000)
	if !ok || mainEntry.Kind != "main" || mainEntry.TargetPath != "/etc/samba/smb.conf" || mainEntry.Timestamp == "" {
		t.Fatalf("mainEntry = %+v, ok=%v", mainEntry, ok)
	}

	manifestEntry, ok := sambashares.ParseBackupFileName("managed-includes.conf.20261229T160000.000000001.bak", "/etc/samba/smb.conf", 0)
	if !ok || manifestEntry.Kind != "manifest" || manifestEntry.TargetPath != "/etc/samba/smb.d/managed-includes.conf" {
		t.Fatalf("manifestEntry = %+v, ok=%v", manifestEntry, ok)
	}

	for _, bad := range []string{"", "../smb.conf.bak", "sub/file.bak", "file.txt", "bad;cmd.bak", "unknown.txt.bak"} {
		if _, ok := sambashares.ParseBackupFileName(bad, "/etc/samba/smb.conf", 0); ok {
			t.Fatalf("expected ParseBackupFileName(%q) to reject", bad)
		}
	}
}

type backupListRunner struct {
	*fakeEditRunner
	listOutput string
	dirMissing bool
}

func (r *backupListRunner) Execute(ctx context.Context, command, stdin string) (string, error) {
	if command == "test -d '/etc/samba/backups'" && r.dirMissing {
		return "", errors.New("missing")
	}
	if strings.HasPrefix(command, "for f in '/etc/samba/backups'/*.bak;") {
		return r.listOutput, nil
	}
	return r.fakeEditRunner.Execute(ctx, command, stdin)
}

func TestListAndPreviewSambaBackups(t *testing.T) {
	ctx := context.Background()
	runner := &backupListRunner{
		fakeEditRunner: newFakeEditRunner("[global]\n\tworkgroup = LAB\n"),
		listOutput: strings.Join([]string{
			"/etc/samba/backups/media.conf.20261229T170000.000000001.bak\t120\t1798563600",
			"/etc/samba/backups/00-global.conf.20261229T180000.000000002.bak\t256\t1798567200",
			"/etc/samba/backups/ignored.txt.bak\t10\t1798567200",
		}, "\n"),
	}
	runner.files["/etc/samba/backups/00-global.conf.20261229T180000.000000002.bak"] = "[global]\n\tworkgroup = OLD\n"
	runner.files["/etc/samba/smb.d/00-global.conf"] = "[global]\n\tworkgroup = NEW\n"
	runner.files["/etc/samba/backups/media.conf.20261229T170000.000000001.bak"] = "[media]\n\tpath = /srv/media\n"

	entries, err := sambashares.ListBackups(ctx, runner)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2 (%+v)", len(entries), entries)
	}
	if entries[0].FileName != "00-global.conf.20261229T180000.000000002.bak" || entries[0].SizeBytes != 256 {
		t.Fatalf("newest entry = %+v", entries[0])
	}

	previewGlobal, err := sambashares.PreviewBackup(ctx, runner, entries[0].FileName)
	if err != nil {
		t.Fatalf("PreviewBackup(global) error = %v", err)
	}
	if !previewGlobal.CurrentExists || !strings.Contains(previewGlobal.CurrentContent, "workgroup = NEW") || !strings.Contains(previewGlobal.BackupContent, "workgroup = OLD") {
		t.Fatalf("previewGlobal = %+v", previewGlobal)
	}

	previewDeletedShare, err := sambashares.PreviewBackup(ctx, runner, entries[1].FileName)
	if err != nil {
		t.Fatalf("PreviewBackup(deleted share) error = %v", err)
	}
	if previewDeletedShare.CurrentExists || previewDeletedShare.CurrentContent != "" {
		t.Fatalf("expected CurrentExists=false for deleted share, got %+v", previewDeletedShare)
	}
}

func TestRestoreBackupGlobalShareAndRollbackOnError(t *testing.T) {
	ctx := context.Background()
	runner := newFakeEditRunner("[global]\n\tworkgroup = WORKGROUP\ninclude = /etc/samba/smb.d/managed-includes.conf\ninclude = /etc/samba/smb.d/00-global.conf\n")
	runner.files["/etc/samba/smb.d/00-global.conf"] = "[global]\n\tworkgroup = NEW\n"
	runner.files["/etc/samba/smb.d/managed-includes.conf"] = "# Managed by Samba Control: share drop-ins\n"
	runner.files["/etc/samba/backups/00-global.conf.20261229T180000.000000002.bak"] = "[global]\n\tworkgroup = RESTORED\n"
	runner.files["/etc/samba/backups/media.conf.20261229T170000.000000001.bak"] = "[media]\n\tpath = /srv/media\n\tread only = no\n"
	runner.files["/etc/samba/backups/broken.conf.20261229T190000.000000003.bak"] = "[broken\n"

	// 1. Restore global config.
	if _, err := sambashares.RestoreBackupWithRetention(ctx, runner, "00-global.conf.20261229T180000.000000002.bak", 30); err != nil {
		t.Fatalf("RestoreBackup(global) error = %v", err)
	}
	if !strings.Contains(runner.files["/etc/samba/smb.d/00-global.conf"], "workgroup = RESTORED") {
		t.Fatalf("00-global.conf not restored: %s", runner.files["/etc/samba/smb.d/00-global.conf"])
	}

	// 2. Restore deleted share drop-in and verify managed-includes.conf includes it again.
	if _, err := sambashares.RestoreBackupWithRetention(ctx, runner, "media.conf.20261229T170000.000000001.bak", 30); err != nil {
		t.Fatalf("RestoreBackup(share) error = %v", err)
	}
	if !strings.Contains(runner.files["/etc/samba/smb.d/media.conf"], "path = /srv/media") {
		t.Fatalf("media.conf not restored: %s", runner.files["/etc/samba/smb.d/media.conf"])
	}
	if !strings.Contains(runner.files["/etc/samba/smb.d/managed-includes.conf"], "include = /etc/samba/smb.d/media.conf") {
		t.Fatalf("managed-includes.conf did not re-include media.conf: %s", runner.files["/etc/samba/smb.d/managed-includes.conf"])
	}

	// 3. Invalid backup triggers testparm rollback and removes broken drop-in.
	runner.testparmErr = errors.New("syntax error")
	if _, err := sambashares.RestoreBackupWithRetention(ctx, runner, "broken.conf.20261229T190000.000000003.bak", 30); err == nil {
		t.Fatal("expected RestoreBackup(broken) to fail")
	}
	if _, exists := runner.files["/etc/samba/smb.d/broken.conf"]; exists {
		t.Fatal("broken.conf should have been rolled back")
	}
	runner.testparmErr = nil

	// 4. Multi-file snapshot restore (00-global.conf + managed-includes.conf) restores both atomically.
	runner.files["/etc/samba/backups/00-global.conf.20261229T200000.000000004.bak"] = "[global]\n\tworkgroup = SNAPSHOT\n"
	runner.files["/etc/samba/backups/managed-includes.conf.20261229T200000.000000004.bak"] = "# Snapshot manifest\ninclude = /etc/samba/smb.d/media.conf\n"
	restored, err := sambashares.RestoreBackupFilesWithRetention(ctx, runner, []string{
		"00-global.conf.20261229T200000.000000004.bak",
		"managed-includes.conf.20261229T200000.000000004.bak",
	}, 30)
	if err != nil || len(restored) != 2 {
		t.Fatalf("RestoreBackupFilesWithRetention() = (%+v, %v)", restored, err)
	}
	if !strings.Contains(runner.files["/etc/samba/smb.d/00-global.conf"], "workgroup = SNAPSHOT") {
		t.Fatalf("00-global.conf not restored in snapshot")
	}
	if !strings.Contains(runner.files["/etc/samba/smb.d/managed-includes.conf"], "# Snapshot manifest") {
		t.Fatalf("managed-includes.conf not restored in snapshot")
	}
}

func TestDeleteSambaBackups(t *testing.T) {
	ctx := context.Background()
	runner := newFakeEditRunner("[global]\n\tworkgroup = LAB\n")
	runner.files["/etc/samba/backups/00-global.conf.20261229T180000.000000002.bak"] = "a"
	runner.files["/etc/samba/backups/managed-includes.conf.20261229T180000.000000002.bak"] = "b"

	for _, bad := range []string{"", "../smb.conf.bak", "sub/a.bak", "a.txt"} {
		if err := sambashares.DeleteBackups(ctx, runner, []string{bad}); err == nil {
			t.Fatalf("DeleteBackups(%q) succeeded, want error", bad)
		}
	}
	if err := sambashares.DeleteBackups(ctx, runner, []string{
		"00-global.conf.20261229T180000.000000002.bak",
		"managed-includes.conf.20261229T180000.000000002.bak",
	}); err != nil {
		t.Fatalf("DeleteBackups() error = %v", err)
	}
	if _, exists := runner.files["/etc/samba/backups/00-global.conf.20261229T180000.000000002.bak"]; exists {
		t.Fatal("expected backup file to be deleted")
	}
}

func TestFindDuplicateSnapshotFiles(t *testing.T) {
	h1 := strings.Repeat("a", 64)
	h2 := strings.Repeat("b", 64)
	h3 := strings.Repeat("c", 64)

	output := strings.Join([]string{
		h1 + "  /etc/samba/backups/00-global.conf.20261229T180000.000000001.bak",
		h2 + "  /etc/samba/backups/managed-includes.conf.20261229T180000.000000001.bak",
		h1 + " */etc/samba/backups/00-global.conf.20261229T180500.000000002.bak",
		h2 + "  /etc/samba/backups/managed-includes.conf.20261229T180500.000000002.bak",
		h1 + "  /etc/samba/backups/00-global.conf.20261229T181000.000000003.bak",
		h3 + "  /etc/samba/backups/managed-includes.conf.20261229T181000.000000003.bak",
		h1 + "  /etc/samba/backups/00-global.conf.20261229T181500.000000004.bak",
		"not-a-hash  /etc/samba/backups/00-global.conf.20261229T182000.000000005.bak",
	}, "\n")

	// Multi-file snapshot matching both target names and hashes is detected as duplicate.
	dups := sambashares.FindDuplicateSnapshotFiles(output, "20261229T180500.000000002")
	if len(dups) != 2 || dups[0] != "00-global.conf.20261229T180500.000000002.bak" || dups[1] != "managed-includes.conf.20261229T180500.000000002.bak" {
		t.Fatalf("FindDuplicateSnapshotFiles(match) = %v", dups)
	}

	// Partial overlap (different managed-includes hash) is NOT a duplicate.
	if dups := sambashares.FindDuplicateSnapshotFiles(output, "20261229T181000.000000003"); len(dups) != 0 {
		t.Fatalf("expected no duplicate for partial overlap, got %v", dups)
	}

	// Different file set (1-file vs 2-file snapshot) is NOT a duplicate.
	if dups := sambashares.FindDuplicateSnapshotFiles(output, "20261229T181500.000000004"); len(dups) != 0 {
		t.Fatalf("expected no duplicate for 1-file vs 2-file snapshot, got %v", dups)
	}

	// Single-file duplicate IS detected when another 1-file snapshot matches.
	singleDupOutput := strings.Join([]string{
		h1 + "  /etc/samba/backups/00-global.conf.20261229T180000.000000001.bak",
		h1 + "  /etc/samba/backups/00-global.conf.20261229T180500.000000002.bak",
	}, "\n")
	if dups := sambashares.FindDuplicateSnapshotFiles(singleDupOutput, "20261229T180500.000000002"); len(dups) != 1 || dups[0] != "00-global.conf.20261229T180500.000000002.bak" {
		t.Fatalf("expected single-file duplicate, got %v", dups)
	}
}

func TestRestoreBackupDeduplicatesIdenticalSnapshots(t *testing.T) {
	ctx := context.Background()
	runner := newFakeEditRunner("[global]\n\tworkgroup = LAB\ninclude = /etc/samba/smb.d/managed-includes.conf\ninclude = /etc/samba/smb.d/00-global.conf\n")
	runner.files["/etc/samba/smb.d/00-global.conf"] = "[global]\n\tworkgroup = STATE_B\n"
	runner.files["/etc/samba/smb.d/managed-includes.conf"] = "# Manifest B\n"
	runner.files["/etc/samba/backups/00-global.conf.20261229T180000.000000001.bak"] = "[global]\n\tworkgroup = STATE_A\n"
	runner.files["/etc/samba/backups/managed-includes.conf.20261229T180000.000000001.bak"] = "# Manifest A\n"

	countBackups := func() int {
		n := 0
		for p := range runner.files {
			if strings.HasPrefix(p, "/etc/samba/backups/") && strings.HasSuffix(p, ".bak") {
				n++
			}
		}
		return n
	}

	// 1. Restore STATE_A while STATE_B is active -> STATE_B is backed up as a new snapshot (total 4 files).
	if _, err := sambashares.RestoreBackupFilesWithRetention(ctx, runner, []string{
		"00-global.conf.20261229T180000.000000001.bak",
		"managed-includes.conf.20261229T180000.000000001.bak",
	}, 30); err != nil {
		t.Fatalf("first restore error = %v", err)
	}
	if got := countBackups(); got != 4 {
		t.Fatalf("after first restore backup count = %d, want 4", got)
	}

	var stateBSnapshot []string
	for p := range runner.files {
		if strings.HasPrefix(p, "/etc/samba/backups/") && !strings.Contains(p, "20261229T180000.000000001") {
			stateBSnapshot = append(stateBSnapshot, strings.TrimPrefix(p, "/etc/samba/backups/"))
		}
	}

	// 2. Restore STATE_B while STATE_A is active -> pre-restore backup of STATE_A matches T0, so it is deduplicated.
	time.Sleep(2 * time.Millisecond)
	if _, err := sambashares.RestoreBackupFilesWithRetention(ctx, runner, stateBSnapshot, 30); err != nil {
		t.Fatalf("second restore error = %v", err)
	}
	if got := countBackups(); got != 4 {
		t.Fatalf("after second restore backup count = %d, want 4 (duplicate should be removed)", got)
	}

	// 3. Re-restore STATE_B while STATE_B is already active -> pre-restore backup matches STATE_B snapshot, deduplicated.
	time.Sleep(2 * time.Millisecond)
	if _, err := sambashares.RestoreBackupFilesWithRetention(ctx, runner, stateBSnapshot, 30); err != nil {
		t.Fatalf("third restore error = %v", err)
	}
	if got := countBackups(); got != 4 {
		t.Fatalf("after third restore backup count = %d, want 4 (idempotent restore should not add backups)", got)
	}
}
