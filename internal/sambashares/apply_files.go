package sambashares

import (
	"context"
	"fmt"
	"path"
	"time"

	"SambaClient/internal/remoteerr"
)

type fileChange struct {
	path    string
	content string
	remove  bool
}

// applyFiles writes/removes all files as one transaction. Backups live in
// /etc/samba/backups and are pruned according to retentionDays; any validation,
// reload or verification failure restores every previous file and reloads Samba.
func applyFiles(ctx context.Context, runner EditorRunner, changes []fileChange, mainPath string, verify func() error, closeShare string, retentionDays int) error {
	if len(changes) == 0 {
		return nil
	}
	if err := ensureSambaDirectories(ctx, runner); err != nil {
		return err
	}
	if err := cleanupBackups(ctx, runner, retentionDays); err != nil {
		return err
	}

	type backup struct {
		path    string
		backup  string
		existed bool
	}
	backups := make([]backup, 0, len(changes))
	timestamp := time.Now().UTC().Format("20060102T150405.000000000")

	restore := func() {
		for i := len(backups) - 1; i >= 0; i-- {
			entry := backups[i]
			if entry.existed {
				_, _ = runner.Execute(ctx, "cp -a "+shellQuote(entry.backup)+" "+shellQuote(entry.path), "")
				continue
			}
			_, _ = runner.Execute(ctx, "rm -f "+shellQuote(entry.path), "")
		}
		_, _ = runner.Execute(ctx, "smbcontrol all reload-config", "")
	}

	for _, change := range changes {
		existed := false
		if _, err := runner.Execute(ctx, "test -e "+shellQuote(change.path), ""); err == nil {
			existed = true
		}
		if existed {
			backupPath := fmt.Sprintf("%s/%s.%s.bak", SambaBackupDir, path.Base(change.path), timestamp)
			if _, err := runner.Execute(ctx, "install -m 0600 "+shellQuote(change.path)+" "+shellQuote(backupPath), ""); err != nil {
				restore()
				return remoteerr.Wrap(err, "Samba-Backup konnte nicht erstellt werden")
			}
			backups = append(backups, backup{path: change.path, backup: backupPath, existed: true})
			continue
		}
		backups = append(backups, backup{path: change.path, existed: false})
	}

	for _, change := range changes {
		if change.remove {
			if _, err := runner.Execute(ctx, "rm -f "+shellQuote(change.path), ""); err != nil {
				restore()
				return remoteerr.Wrap(err, "Samba-Konfigurationsdatei konnte nicht entfernt werden")
			}
			continue
		}
		temp := fmt.Sprintf("%s.tmp-%s", change.path, timestamp)
		if _, err := runner.Execute(ctx, "cat > "+shellQuote(temp), change.content); err != nil {
			restore()
			return remoteerr.Wrap(err, "Samba-Konfiguration konnte nicht geschrieben werden")
		}
		if _, err := runner.Execute(ctx, "chmod 0644 "+shellQuote(temp), ""); err != nil {
			restore()
			return remoteerr.Wrap(err, "Samba-Konfigurationsdatei konnte nicht gesichert werden")
		}
		if _, err := runner.Execute(ctx, "mv "+shellQuote(temp)+" "+shellQuote(change.path), ""); err != nil {
			restore()
			return remoteerr.Wrap(err, "Samba-Konfigurationsdatei konnte nicht übernommen werden")
		}
	}

	if out, err := runner.Execute(ctx, "testparm -s "+shellQuote(mainPath), ""); err != nil {
		restore()
		return fmt.Errorf("Samba-Konfiguration ist ungültig, Änderung wurde zurückgerollt: %s", remoteerr.Clean(out))
	}
	if err := ReloadSamba(ctx, runner); err != nil {
		restore()
		return fmt.Errorf("Reload fehlgeschlagen, Änderung wurde zurückgerollt: %s", remoteerr.Clean(err.Error()))
	}
	if verify != nil {
		if err := verify(); err != nil {
			restore()
			return fmt.Errorf("Änderung wurde nicht wirksam, ursprüngliche Konfiguration wurde wiederhergestellt: %s", err)
		}
	}
	if closeShare != "" {
		if _, err := runner.Execute(ctx, "smbcontrol all close-share "+shellQuote(closeShare), ""); err != nil {
			restore()
			if _, reloadErr := runner.Execute(ctx, "smbcontrol all reload-config", ""); reloadErr != nil {
				return fmt.Errorf("Verbindungen zu %s konnten nicht geschlossen werden, Rollback und Reload fehlgeschlagen: %s", closeShare, remoteerr.Clean(reloadErr.Error()))
			}
			return fmt.Errorf("Verbindungen zu %s konnten nicht geschlossen werden, ursprüngliche Konfiguration wurde wiederhergestellt: %s", closeShare, err)
		}
	}
	createdBackups := make([]string, 0, len(backups))
	for _, entry := range backups {
		if entry.existed && entry.backup != "" {
			createdBackups = append(createdBackups, entry.backup)
		}
	}
	deduplicateSnapshotBackups(ctx, runner, timestamp, createdBackups)
	return nil
}

const DefaultBackupRetentionDays = 30

func cleanupBackups(ctx context.Context, runner EditorRunner, retentionDays int) error {
	if retentionDays <= 0 {
		return nil
	}
	if err := migrateLegacyBackups(ctx, runner); err != nil {
		return err
	}
	minutes := retentionDays * 24 * 60
	command := fmt.Sprintf("find %s -maxdepth 1 -type f -name '*.bak*' -mmin +%d -delete", shellQuote(SambaBackupDir), minutes)
	if _, err := runner.Execute(ctx, command, ""); err != nil {
		return remoteerr.Wrap(err, "Alte Samba-Backups konnten nicht bereinigt werden")
	}
	return nil
}

// migrateLegacyBackups moves old backups that were written next to smb.conf
// into the managed backup folder so the retention policy covers them too.
func migrateLegacyBackups(ctx context.Context, runner EditorRunner) error {
	command := fmt.Sprintf("find %s -maxdepth 1 -type f -name '*.bak*' -exec mv -t %s -- {} +", shellQuote("/etc/samba"), shellQuote(SambaBackupDir))
	if _, err := runner.Execute(ctx, command, ""); err != nil {
		return remoteerr.Wrap(err, "Alte Samba-Backups konnten nicht nach /etc/samba/backups verschoben werden")
	}
	return nil
}

// CleanupBackups removes backups older than retentionDays. It is used when the
// retention setting changes and before a new configuration backup is taken.
func CleanupBackups(ctx context.Context, runner EditorRunner, retentionDays int) error {
	if err := ensureSambaDirectories(ctx, runner); err != nil {
		return err
	}
	return cleanupBackups(ctx, runner, retentionDays)
}

// ReloadSamba reloads the running Samba configuration.
func ReloadSamba(ctx context.Context, runner EditorRunner) error {
	_, firstErr := runner.Execute(ctx, "smbcontrol all reload-config", "")
	if firstErr == nil {
		return nil
	}
	for _, cmd := range []string{"systemctl reload smbd", "systemctl reload smb", "systemctl reload samba"} {
		if _, err := runner.Execute(ctx, cmd, ""); err == nil {
			return nil
		}
	}
	return firstErr
}

func ensureSambaDirectories(ctx context.Context, runner EditorRunner) error {
	if _, err := runner.Execute(ctx, "mkdir -p "+shellQuote(ShareDropInDir)+" && chmod 0755 "+shellQuote(ShareDropInDir), ""); err != nil {
		return remoteerr.Wrap(err, "SMB-Include-Verzeichnis konnte nicht vorbereitet werden")
	}
	if _, err := runner.Execute(ctx, "mkdir -p "+shellQuote(SambaBackupDir)+" && chmod 0700 "+shellQuote(SambaBackupDir), ""); err != nil {
		return remoteerr.Wrap(err, "Backup-Verzeichnis konnte nicht vorbereitet werden")
	}
	return nil
}
