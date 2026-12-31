package mcpserver

func (s *Server) registerWriteAndCriticalTools() {
	pid := strProp("Server profile ID")
	shareOpts := map[string]any{
		"type":        "object",
		"description": "Optional share convenience toggles (hidden, recycleBin, recycleDir, recycleExcludeTemp, hideRecycleDir, macOS, timeMachine, showDotFiles, blockJunkFiles, guestOK).",
	}

	// Tier 1: Control & non-destructive writes
	s.registerTool(toolEntry{
		spec: Tool{Name: "connect_server", Description: "Open an SSH session using saved credentials, SSH agent, key, or SAMBACONTROL_* env vars. Never auto-trusts unknown host keys.", InputSchema: objSchema(map[string]any{
			"profileId": pid, "authMethod": strProp("auto|saved_password|ssh_agent|private_key|password_env"),
			"passwordEnv": strProp("Env var name (must match SAMBACONTROL_*)"), "passphraseEnv": strProp("Env var name (SAMBACONTROL_*)"),
			"sudoPasswordEnv": strProp("Optional sudo password env var (SAMBACONTROL_*)"),
		}, "profileId"), Annotations: writeHints("Connect Server", true)},
		tier: TierWrite, handler: s.toolConnectServer,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "disconnect_server", Description: "Close an active SSH session.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: writeHints("Disconnect Server", true)},
		tier: TierWrite, handler: s.toolDisconnectServer,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "upsert_server_profile", Description: "Create or update a non-secret server profile.", InputSchema: objSchema(map[string]any{
			"id": strProp("Optional existing profile ID"), "name": strProp("Display name"), "host": strProp("Hostname or IP"),
			"port": intProp("SSH port (default 22)"), "username": strProp("SSH username"), "keyPath": strProp("Optional private key path"), "useSshAgent": boolProp("Use local SSH agent"),
		}, "name", "host", "port", "username"), Annotations: writeHints("Upsert Server Profile", true)},
		tier: TierWrite, notifyScope: "profiles", handler: s.toolUpsertServerProfile,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "save_server_settings", Description: "Update per-server preferences (logLines, backupRetentionDays, shareDefaults).", InputSchema: objSchema(map[string]any{
			"profileId": pid, "logLines": intProp("Default Samba log lines to fetch"),
			"backupRetentionDays": intProp("Retention days for /etc/samba/backups"),
			"shareDefaults":       shareOpts,
		}, "profileId"), Annotations: writeHints("Save Server Settings", true)},
		tier: TierWrite, notifyScope: "serverSettings", handler: s.toolSaveServerSettings,
	})
	s.registerTool(toolEntry{
		spec: Tool{
			Name:        "save_app_settings",
			Description: "Update global Samba Control application settings (language, theme, storage units, special shares, update checks, autostart, tray behavior). FORBIDDEN: mcpEnabled is strictly read-only for agents and cannot be enabled or disabled via MCP.",
			InputSchema: objSchema(map[string]any{
				"language":              strProp("UI language ('', 'de', or 'en'; empty uses system language)"),
				"theme":                 strProp("Color theme ('system', 'light', or 'dark')"),
				"showSpecialShares":     boolProp("Show Samba special shares (homes, printers, print$) in share list"),
				"autoCheckUpdates":      boolProp("Automatically check for application updates"),
				"storageUnitSystem":     strProp("Disk usage unit system ('binary', 'decimal', or 'windows')"),
				"storageUnitScale":      strProp("Disk usage scale ('auto', 'k', 'm', 'g', or 't')"),
				"startWithWindows":      boolProp("Start Samba Control automatically with Windows"),
				"minimizeToTrayOnClose": boolProp("Minimize window to system tray instead of exiting on close"),
			}),
			Annotations: writeHints("Save App Settings", true),
		},
		tier: TierWrite, notifyScope: "appSettings", handler: s.toolSaveAppSettings,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "set_sudo_password", Description: "Verify and cache an in-memory sudo password from a SAMBACONTROL_* env var for an active non-root SSH session.", InputSchema: objSchema(map[string]any{
			"profileId": pid, "sudoPasswordEnv": strProp("Env var name (must match SAMBACONTROL_*, default SAMBACONTROL_SUDO_PASSWORD)"),
		}, "profileId"), Annotations: writeHints("Set Sudo Password", true)},
		tier: TierWrite, handler: s.toolSetSudoPassword,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "create_directory", Description: "Create a directory on the remote Linux server.", InputSchema: objSchema(map[string]any{"profileId": pid, "path": strProp("Remote POSIX path")}, "profileId", "path"), Annotations: writeHints("Create Directory", true)},
		tier: TierWrite, handler: s.toolCreateDirectory,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "update_samba_user_description", Description: "Update the description/comment of a Samba user.", InputSchema: objSchema(map[string]any{"profileId": pid, "username": strProp("Username"), "description": strProp("Description")}, "profileId", "username"), Annotations: writeHints("Update User Description", true)},
		tier: TierWrite, notifyScope: "users", handler: s.toolUpdateSambaUserDescription,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "create_samba_group", Description: "Create a new Linux group for Samba permissions.", InputSchema: objSchema(map[string]any{"profileId": pid, "name": strProp("Group name"), "description": strProp("Optional local description")}, "profileId", "name"), Annotations: writeHints("Create Group", false)},
		tier: TierWrite, notifyScope: "groups", handler: s.toolCreateSambaGroup,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "add_samba_group_member", Description: "Add a Linux user to a Samba group.", InputSchema: objSchema(map[string]any{"profileId": pid, "group": strProp("Group name"), "username": strProp("Username")}, "profileId", "group", "username"), Annotations: writeHints("Add Group Member", true)},
		tier: TierWrite, notifyScope: "groups", handler: s.toolAddSambaGroupMember,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "remove_samba_group_member", Description: "Remove a user from a Samba group.", InputSchema: objSchema(map[string]any{"profileId": pid, "group": strProp("Group name"), "username": strProp("Username")}, "profileId", "group", "username"), Annotations: writeHints("Remove Group Member", true)},
		tier: TierWrite, notifyScope: "groups", handler: s.toolRemoveSambaGroupMember,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "update_samba_group_description", Description: "Update or clear a group's local description.", InputSchema: objSchema(map[string]any{"profileId": pid, "group": strProp("Group name"), "description": strProp("Description")}, "profileId", "group"), Annotations: writeHints("Update Group Description", true)},
		tier: TierWrite, notifyScope: "groups", handler: s.toolUpdateSambaGroupDescription,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "mount_share", Description: "Mount a Samba share locally (using guest or passwordEnv matching SAMBACONTROL_*).", InputSchema: objSchema(map[string]any{
			"profileId": pid, "shareName": strProp("Samba share name"), "driveLetter": strProp("Drive letter on Windows (e.g. Z:)"),
			"guest": boolProp("Connect as guest without credentials"), "username": strProp("Samba username"),
			"passwordEnv": strProp("Env var name (SAMBACONTROL_*) holding the SMB password"), "savePassword": boolProp("Persist mapping"),
		}, "profileId", "shareName"), Annotations: writeHints("Mount Share", false)},
		tier: TierWrite, handler: s.toolMountShare,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "unmount_share", Description: "Safely disconnect a local SMB mount without forcing open files.", InputSchema: objSchema(map[string]any{"driveLetter": strProp("Drive letter (e.g. Z:)"), "mountTarget": strProp("Platform mount path")}, "driveLetter"), Annotations: writeHints("Unmount Share", true)},
		tier: TierWrite, handler: s.toolUnmountShare,
	})

	// Tier 2: Security-critical actions (always require explicit confirmation)
	s.registerTool(toolEntry{
		spec: Tool{Name: "delete_server_profile", Description: "Delete a saved server profile and its stored credentials.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: criticalHints("Delete Server Profile", true)},
		tier: TierCritical, notifyScope: "profiles", preview: simplePreview("Delete Server Profile"), handler: s.toolDeleteServerProfile,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "import_backup", Description: "Import profiles and settings from a JSON backup file.", InputSchema: objSchema(map[string]any{"path": strProp("Backup JSON path")}, "path"), Annotations: criticalHints("Import Backup", false)},
		tier: TierCritical, notifyScope: "all", preview: simplePreview("Import Backup"), handler: s.toolImportBackup,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "prepare_server", Description: "Install missing Samba/ACL/SELinux packages and initialize /etc/samba/smb.d.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: criticalHints("Prepare Server", false)},
		tier: TierCritical, notifyScope: "probe", preview: simplePreview("Prepare Server"), handler: s.toolPrepareServer,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "allow_samba_firewall", Description: "Open Samba ports in the host firewall (firewalld/ufw).", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: criticalHints("Allow Samba Firewall", false)},
		tier: TierCritical, notifyScope: "probe", preview: simplePreview("Allow Samba in Firewall"), handler: s.toolAllowSambaFirewall,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "remove_samba_firewall", Description: "Remove Samba firewall rules on the host.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: criticalHints("Remove Samba Firewall", true)},
		tier: TierCritical, notifyScope: "probe", preview: simplePreview("Remove Samba Firewall Rules"), handler: s.toolRemoveSambaFirewall,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "apply_share_selinux_context", Description: "Apply persistent samba_share_t SELinux context and restorecon.", InputSchema: objSchema(map[string]any{"profileId": pid, "path": strProp("Directory path")}, "profileId", "path"), Annotations: criticalHints("Apply SELinux Context", false)},
		tier: TierCritical, notifyScope: "shares", preview: simplePreview("Apply SELinux samba_share_t"), handler: s.toolApplyShareSELinuxContext,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "save_samba_config", Description: "Validate, backup, and apply changes to global Samba configuration (00-global.conf).", InputSchema: objSchema(map[string]any{"profileId": pid, "content": strProp("Full 00-global.conf content")}, "profileId", "content"), Annotations: criticalHints("Save Samba Config", false)},
		tier: TierCritical, notifyScope: "serverSettings", preview: simplePreview("Save Global Samba Config"), handler: s.toolSaveSambaConfig,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "create_share", Description: "Create a new transactional Samba share drop-in with ACL/SELinux setup.", InputSchema: objSchema(map[string]any{
			"profileId": pid, "name": strProp("Share name"), "path": strProp("Remote POSIX path"),
			"comment": strProp("Optional comment"), "readOnly": boolProp("Read-only flag"),
			"validUsers": strProp("Comma-separated users or @groups"), "options": shareOpts,
		}, "profileId", "name", "path"), Annotations: criticalHints("Create Share", false)},
		tier: TierCritical, notifyScope: "shares", preview: simplePreview("Create Samba Share"), handler: s.toolCreateShare,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "update_share", Description: "Update an existing Samba share drop-in transactionally.", InputSchema: objSchema(map[string]any{
			"profileId": pid, "name": strProp("Share name"), "path": strProp("Remote POSIX path"),
			"comment": strProp("Optional comment"), "readOnly": boolProp("Read-only flag"),
			"validUsers": strProp("Comma-separated users or @groups"), "options": shareOpts,
		}, "profileId", "name", "path"), Annotations: criticalHints("Update Share", false)},
		tier: TierCritical, notifyScope: "shares", preview: simplePreview("Update Samba Share"), handler: s.toolUpdateShare,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "delete_share", Description: "Delete a Samba share drop-in (preserves underlying directory).", InputSchema: objSchema(map[string]any{"profileId": pid, "name": strProp("Share name")}, "profileId", "name"), Annotations: criticalHints("Delete Share", true)},
		tier: TierCritical, notifyScope: "shares", preview: simplePreview("Delete Samba Share"), handler: s.toolDeleteShare,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "create_samba_user", Description: "Create a Samba user with an auto-generated cryptographic one-time password.", InputSchema: objSchema(map[string]any{"profileId": pid, "username": strProp("Linux/Samba username"), "description": strProp("Optional description")}, "profileId", "username"), Annotations: criticalHints("Create Samba User", false)},
		tier: TierCritical, notifyScope: "users", preview: simplePreview("Create Samba User"), handler: s.toolCreateSambaUser,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "reset_samba_user_password", Description: "Reset a Samba user's password with an auto-generated cryptographic one-time password.", InputSchema: objSchema(map[string]any{"profileId": pid, "username": strProp("Username")}, "profileId", "username"), Annotations: criticalHints("Reset Samba Password", false)},
		tier: TierCritical, notifyScope: "users", preview: simplePreview("Reset Samba User Password"), handler: s.toolResetSambaUserPassword,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "delete_samba_user", Description: "Remove a user from the Samba SAM database.", InputSchema: objSchema(map[string]any{"profileId": pid, "username": strProp("Username")}, "profileId", "username"), Annotations: criticalHints("Delete Samba User", true)},
		tier: TierCritical, notifyScope: "users", preview: simplePreview("Delete Samba User"), handler: s.toolDeleteSambaUser,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "delete_samba_group", Description: "Delete an empty Linux group.", InputSchema: objSchema(map[string]any{"profileId": pid, "group": strProp("Group name")}, "profileId", "group"), Annotations: criticalHints("Delete Samba Group", true)},
		tier: TierCritical, notifyScope: "groups", preview: simplePreview("Delete Samba Group"), handler: s.toolDeleteSambaGroup,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "restore_samba_backup_snapshot", Description: "Atomically restore a Samba configuration backup snapshot.", InputSchema: objSchema(map[string]any{"profileId": pid, "fileNames": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "profileId", "fileNames"), Annotations: criticalHints("Restore Samba Backup", false)},
		tier: TierCritical, notifyScope: "all", preview: simplePreview("Restore Samba Backup Snapshot"), handler: s.toolRestoreSambaBackupSnapshot,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "delete_samba_backups", Description: "Delete selected Samba configuration backup files.", InputSchema: objSchema(map[string]any{"profileId": pid, "fileNames": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "profileId", "fileNames"), Annotations: criticalHints("Delete Samba Backups", true)},
		tier: TierCritical, notifyScope: "serverSettings", preview: simplePreview("Delete Samba Backups"), handler: s.toolDeleteSambaBackups,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "force_unmount_share", Description: "Force disconnect a local SMB mount even with open files.", InputSchema: objSchema(map[string]any{"driveLetter": strProp("Drive letter (e.g. Z:)"), "mountTarget": strProp("Platform mount path")}, "driveLetter"), Annotations: criticalHints("Force Unmount Share", true)},
		tier: TierCritical, preview: simplePreview("Force Unmount SMB Share"), handler: s.toolForceUnmountShare,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "cleanup_server_sessions", Description: "Disconnect all local Windows SMB / IPC$ sessions for a server.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: criticalHints("Cleanup Server Sessions", true)},
		tier: TierCritical, notifyScope: "mounts", preview: simplePreview("Cleanup Local Server SMB Sessions"), handler: s.toolCleanupServerSessions,
	})
}
