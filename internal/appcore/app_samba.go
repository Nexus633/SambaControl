package appcore

import (
	"strings"

	"SambaClient/internal/sambaconnections"
	"SambaClient/internal/sambagroups"
	"SambaClient/internal/sambalogs"
	"SambaClient/internal/sambashares"
	"SambaClient/internal/sambausers"
	"SambaClient/internal/serversettings"
)

// GetSambaLogs reads recent Samba service logs through the active SSH session.
func (a *App) GetSambaLogs(profileID string, lines int) (sambalogs.Result, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return sambalogs.Result{}, err
	}
	if lines < 1 {
		lines = 200
	}
	if lines > 2000 {
		lines = 2000
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	logFile, _ := sambashares.EffectiveParameter(ctx, runner, "log file")
	result, err := sambalogs.FetchWithLogFile(ctx, runner, lines, logFile)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.sambaLogsReadFailed", profileID+": "+err.Error())
		}
		return result, err
	}
	if result.Warning != "" && a.logs != nil {
		a.logs.Info("log.sambaLogsUnavailable", profileID+": "+result.Warning)
	}
	return result, nil
}

// GetSambaConnections returns active SMB sessions from smbstatus -j.
func (a *App) GetSambaConnections(profileID string) ([]sambaconnections.Connection, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	connections, err := sambaconnections.List(ctx, runner)
	if err != nil && a.logs != nil {
		a.logs.Error("log.sambaConnectionsReadFailed", profileID+": "+err.Error())
	}
	return connections, err
}

// GetSambaConfig returns the active global settings drop-in. Share drop-ins
// are included by the manifest and are managed by the share views.
func (a *App) GetSambaConfig(profileID string) (string, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return "", err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	content, err := sambashares.ReadGlobalConfig(ctx, runner)
	if err != nil && a.logs != nil {
		a.logs.Error("log.sambaConfigReadFailed", profileID+": "+err.Error())
	}
	return content, err
}

// SaveSambaConfig validates and reloads the global drop-in. The main smb.conf
// is only updated with the include lines, backed up in /etc/samba/backups for
// the configured retention and a failed write is rolled back.
func (a *App) SaveSambaConfig(profileID, content string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	if err := sambashares.SaveGlobalConfigWithRetention(ctx, runner, content, settings.BackupRetentionDays); err != nil {
		if a.logs != nil {
			a.logs.Error("log.sambaConfigSaveFailed", profileID+": "+err.Error())
		}
		return err
	}
	if a.logs != nil {
		a.logs.Info("log.sambaConfigSaved", profileID)
	}
	return nil
}

// ListShares returns read-only summaries of the shares configured on the server.
// It runs `testparm -s` over the active SSH session and enriches shares with
// best-effort filesystem usage from `df`; the server is not modified.
func (a *App) ListShares(profileID string) ([]sambashares.Share, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return []sambashares.Share{}, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	shares, err := sambashares.List(ctx, runner)
	if err != nil {
		return []sambashares.Share{}, err
	}
	sambashares.AttachDiskUsage(ctx, runner, shares)
	return shares, nil
}

// ListSambaUsers returns the accounts from the Samba SAM database.
func (a *App) ListSambaUsers(profileID string) ([]sambausers.User, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return []sambausers.User{}, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.List(ctx, runner)
}

// CreateSambaUser adds an existing Linux account to the Samba database and sets its password.
// The password is only written to the command's stdin, never to the command line.
func (a *App) CreateSambaUser(profileID, username, password, description string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.CreateWithDescription(ctx, runner, username, password, description)
}

// ChangeSambaUserPassword sets a new password for an existing Samba account.
func (a *App) ChangeSambaUserPassword(profileID, username, newPassword string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.ChangePassword(ctx, runner, username, newPassword)
}

// UpdateSambaUserDescription updates the optional description/comment for a Samba user.
func (a *App) UpdateSambaUserDescription(profileID, username, description string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.UpdateDescription(ctx, runner, username, description)
}

// DeleteSambaUser removes the Samba account, leaving the Linux account untouched.
func (a *App) DeleteSambaUser(profileID, username string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.Delete(ctx, runner, username)
}

// ListSambaGroups returns regular local groups with their members and optional descriptions.
func (a *App) ListSambaGroups(profileID string) ([]sambagroups.Group, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	groups, err := sambagroups.ListForAdmin(ctx, runner, a.getSessionUser(profileID))
	if err != nil {
		return nil, err
	}
	if settings, settingsErr := a.GetServerSettings(profileID); settingsErr == nil && len(settings.GroupDescriptions) > 0 {
		for i := range groups {
			if desc := settings.GroupDescriptions[groups[i].Name]; desc != "" {
				groups[i].Description = desc
			}
		}
	}
	return groups, nil
}

// CreateSambaGroup creates an empty local group and stores an optional description locally.
func (a *App) CreateSambaGroup(profileID, name, description string) error {
	cleanDesc, err := serversettings.ValidateDescription(description)
	if err != nil {
		return err
	}
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	if err := sambagroups.Create(ctx, runner, name); err != nil {
		return err
	}
	if cleanDesc != "" && a.settings != nil {
		return a.settings.SetGroupDescription(profileID, strings.TrimSpace(name), cleanDesc)
	}
	return nil
}

// AddSambaGroupMember adds an existing Linux user to a group.
func (a *App) AddSambaGroupMember(profileID, group, user string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambagroups.AddMember(ctx, runner, group, user)
}

// RemoveSambaGroupMember removes a supplementary group membership.
func (a *App) RemoveSambaGroupMember(profileID, group, user string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambagroups.RemoveMember(ctx, runner, group, user)
}

// DeleteSambaGroup removes an empty group that is not a primary group.
func (a *App) DeleteSambaGroup(profileID, group string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	if err := sambagroups.Delete(ctx, runner, group); err != nil {
		return err
	}
	if a.settings != nil {
		_ = a.settings.DeleteGroupDescription(profileID, group)
	}
	return nil
}

// UpdateSambaGroupDescription updates or clears the optional local description for a group.
func (a *App) UpdateSambaGroupDescription(profileID, group, description string) error {
	group = strings.TrimSpace(group)
	cleanDesc, err := serversettings.ValidateDescription(description)
	if err != nil {
		return err
	}
	if _, err := a.activeSession(profileID); err != nil {
		return err
	}
	if a.settings == nil {
		return nil
	}
	return a.settings.SetGroupDescription(profileID, group, cleanDesc)
}

// ListSambaDirectories lists subdirectories below a path.
func (a *App) ListSambaDirectories(profileID, path string) ([]sambashares.DirectoryEntry, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.ListDirectories(ctx, runner, path)
}

// CreateSambaDirectory creates one directory below an existing parent.
func (a *App) CreateSambaDirectory(profileID, path string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.CreateDirectory(ctx, runner, path)
}

// CreateSambaShare appends a share section after backing up, validating and
// reloading the Samba configuration.
func (a *App) CreateSambaShare(profileID, name, path, comment string, readOnly bool, validUsers string, options sambashares.ShareOptions) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.CreateWithRetention(ctx, runner, sambashares.ShareInput{
		Name: name, Path: path, Comment: comment, ReadOnly: readOnly, ValidUsers: validUsers, Options: options,
	}, settings.BackupRetentionDays)
}

// UpdateSambaShare changes an existing share section with backup, validation
// and rollback.
func (a *App) UpdateSambaShare(profileID, name, path, comment string, readOnly bool, validUsers string, options sambashares.ShareOptions) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.UpdateWithRetention(ctx, runner, name, sambashares.ShareInput{
		Name: name, Path: path, Comment: comment, ReadOnly: readOnly, ValidUsers: validUsers, Options: options,
	}, settings.BackupRetentionDays)
}

// DeleteSambaShare removes a share section. The share directory is kept,
// so deleting a share never deletes user data.
func (a *App) DeleteSambaShare(profileID, name string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.DeleteWithRetention(ctx, runner, name, settings.BackupRetentionDays)
}

// CheckDirectoryAccess reports Unix write-access and SELinux context problems
// for the configured users/groups without changing anything.
func (a *App) CheckDirectoryAccess(profileID, path, validUsers string) ([]sambashares.DirectoryAccessIssue, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.CheckDirectoryAccess(ctx, runner, path, validUsers)
}

// ApplyShareSELinuxContext explicitly registers and applies the samba_share_t
// SELinux context for path on SELinux-enforcing servers.
func (a *App) ApplyShareSELinuxContext(profileID, path string) error {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	if err := sambashares.ApplySELinuxShareContext(ctx, runner, path); err != nil {
		if a.logs != nil {
			a.logs.Error("log.shareSelinuxApplyFailed", profileID+": "+err.Error())
		}
		return err
	}
	if a.logs != nil {
		a.logs.Info("log.shareSelinuxApplied", profileID+": "+strings.TrimSpace(path))
	}
	return nil
}
