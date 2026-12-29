package appcore

import (
	"strings"

	"SambaClient/internal/sambashares"
)

// ListSambaBackups returns available Samba configuration backups under /etc/samba/backups.
func (a *App) ListSambaBackups(profileID string) ([]sambashares.BackupEntry, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	entries, err := sambashares.ListBackups(ctx, runner)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.sambaBackupsReadFailed", profileID+": "+err.Error())
		}
		return nil, err
	}
	return entries, nil
}

// PreviewSambaBackup reads a backup snapshot and its active target file for diffing.
func (a *App) PreviewSambaBackup(profileID, fileName string) (sambashares.BackupPreview, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return sambashares.BackupPreview{}, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	preview, err := sambashares.PreviewBackup(ctx, runner, fileName)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.sambaBackupPreviewFailed", fileName+": "+err.Error())
		}
		return sambashares.BackupPreview{}, err
	}
	return preview, nil
}

// RestoreSambaBackup restores a Samba configuration backup transactionally.
func (a *App) RestoreSambaBackup(profileID, fileName string) (sambashares.BackupEntry, error) {
	entries, err := a.RestoreSambaBackupSnapshot(profileID, []string{fileName})
	if err != nil {
		return sambashares.BackupEntry{}, err
	}
	return entries[0], nil
}

// RestoreSambaBackupSnapshot restores one or more backup files belonging to a
// snapshot atomically in a single transaction.
func (a *App) RestoreSambaBackupSnapshot(profileID string, fileNames []string) ([]sambashares.BackupEntry, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return nil, err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	entries, err := sambashares.RestoreBackupFilesWithRetention(ctx, runner, fileNames, settings.BackupRetentionDays)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.sambaBackupRestoreFailed", strings.Join(fileNames, ", ")+": "+err.Error())
		}
		return nil, err
	}
	if a.logs != nil && len(entries) > 0 {
		a.logs.InfoWithParams("log.sambaBackupRestored", map[string]string{
			"file":   entries[0].FileName,
			"target": entries[0].TargetPath,
		}, "")
	}
	return entries, nil
}

// DeleteSambaBackups removes one or more backup files under /etc/samba/backups.
func (a *App) DeleteSambaBackups(profileID string, fileNames []string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	if err := sambashares.DeleteBackups(ctx, runner, fileNames); err != nil {
		if a.logs != nil {
			a.logs.Error("log.sambaBackupDeleteFailed", strings.Join(fileNames, ", ")+": "+err.Error())
		}
		return err
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.sambaBackupDeleted", map[string]string{
			"files": strings.Join(fileNames, ", "),
		}, "")
	}
	return nil
}
