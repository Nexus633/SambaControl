package mcpserver

import (
	"encoding/json"
	"fmt"
)

func (s *Server) registerAllTools() {
	s.registerReadAndProfileTools()
	s.registerWriteAndCriticalTools()
}

func objSchema(props map[string]any, required ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	schema := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func strProp(desc string) map[string]any  { return map[string]any{"type": "string", "description": desc} }
func intProp(desc string) map[string]any  { return map[string]any{"type": "integer", "description": desc} }
func boolProp(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }

func readOnlyHints(title string) *ToolAnnotations {
	return &ToolAnnotations{Title: title, ReadOnlyHint: true, IdempotentHint: true}
}

func writeHints(title string, idempotent bool) *ToolAnnotations {
	return &ToolAnnotations{Title: title, IdempotentHint: idempotent}
}

func criticalHints(title string, destructive bool) *ToolAnnotations {
	return &ToolAnnotations{Title: title, DestructiveHint: destructive}
}

func simplePreview(actionTitle string) previewBuilder {
	return func(raw json.RawMessage) ConfirmRequest {
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		target, _ := m["profileId"].(string)
		if target == "" {
			target, _ = m["driveLetter"].(string)
		}
		if target == "" {
			target, _ = m["path"].(string)
		}
		if target == "" {
			target = "local"
		}
		return ConfirmRequest{
			ActionTitle: actionTitle,
			Target:      target,
			Summary:     fmt.Sprintf("%s on %s", actionTitle, target),
		}
	}
}

func (s *Server) registerReadAndProfileTools() {
	pid := strProp("Server profile ID")

	s.registerTool(toolEntry{
		spec: Tool{Name: "list_server_profiles", Description: "List all saved Samba server profiles without secrets.", InputSchema: objSchema(nil), Annotations: readOnlyHints("List Server Profiles")},
		tier: TierReadOnly, handler: s.toolListServerProfiles,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_connection_status", Description: "Get active SSH sessions, app version, OS, and MCP mode.", InputSchema: objSchema(nil), Annotations: readOnlyHints("Get Connection Status")},
		tier: TierReadOnly, handler: s.toolGetConnectionStatus,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_ssh_agent_status", Description: "Check local SSH agent availability and loaded public key fingerprints.", InputSchema: objSchema(nil), Annotations: readOnlyHints("Get SSH Agent Status")},
		tier: TierReadOnly, handler: s.toolGetSSHAgentStatus,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_server_settings", Description: "Get per-server preferences and share defaults.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("Get Server Settings")},
		tier: TierReadOnly, handler: s.toolGetServerSettings,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_app_settings", Description: "Read global Samba Control application settings (language, theme, storage units, special shares, update checks, autostart, tray behavior, and read-only mcpEnabled status). mcpEnabled can never be modified via MCP.", InputSchema: objSchema(nil), Annotations: readOnlyHints("Get App Settings")},
		tier: TierReadOnly, handler: s.toolGetAppSettings,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_app_logs", Description: "Read recent local Samba Control application and MCP audit logs.", InputSchema: objSchema(map[string]any{"limit": intProp("Max entries (1-200, default 50)")}), Annotations: readOnlyHints("Get App Logs")},
		tier: TierReadOnly, handler: s.toolGetAppLogs,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "export_backup", Description: "Export non-secret profiles, settings, and logs to a JSON file.", InputSchema: objSchema(map[string]any{"path": strProp("Destination JSON file path")}, "path"), Annotations: readOnlyHints("Export Backup")},
		tier: TierReadOnly, handler: s.toolExportBackup,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "probe_server", Description: "Inspect Linux OS, Samba version, systemd services, ACL/SELinux, and firewall status.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("Probe Server")},
		tier: TierReadOnly, handler: s.toolProbeServer,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "list_shares", Description: "List configured Samba shares with disk usage and convenience options.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("List Shares")},
		tier: TierReadOnly, handler: s.toolListShares,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "list_directories", Description: "List subdirectories on the remote Linux server.", InputSchema: objSchema(map[string]any{"profileId": pid, "path": strProp("Remote POSIX directory path")}, "profileId", "path"), Annotations: readOnlyHints("List Directories")},
		tier: TierReadOnly, handler: s.toolListDirectories,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "check_directory_access", Description: "Check Linux permissions, POSIX ACLs, and SELinux context for a share path.", InputSchema: objSchema(map[string]any{"profileId": pid, "path": strProp("Remote directory path"), "validUsers": strProp("Optional Samba valid users list")}, "profileId", "path"), Annotations: readOnlyHints("Check Directory Access")},
		tier: TierReadOnly, handler: s.toolCheckDirectoryAccess,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "list_samba_users", Description: "List Samba user accounts on the server.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("List Samba Users")},
		tier: TierReadOnly, handler: s.toolListSambaUsers,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "list_samba_groups", Description: "List local Linux groups and members.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("List Samba Groups")},
		tier: TierReadOnly, handler: s.toolListSambaGroups,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_samba_config", Description: "Read the managed global Samba configuration (00-global.conf).", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("Get Samba Config")},
		tier: TierReadOnly, handler: s.toolGetSambaConfig,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_samba_connections", Description: "List active SMB client connections (smbstatus).", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("Get Samba Connections")},
		tier: TierReadOnly, handler: s.toolGetSambaConnections,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "get_samba_logs", Description: "Read Samba server logs from automatic, journald, smbd, or client log sources.", InputSchema: objSchema(map[string]any{"profileId": pid, "lines": intProp("Number of lines (default 200)"), "source": strProp("Optional source: auto|journald|smbd|client"), "clientFile": strProp("Client log file name when source=client")}, "profileId"), Annotations: readOnlyHints("Get Samba Logs")},
		tier: TierReadOnly, handler: s.toolGetSambaLogs,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "list_samba_backups", Description: "List configuration backup snapshots in /etc/samba/backups.", InputSchema: objSchema(map[string]any{"profileId": pid}, "profileId"), Annotations: readOnlyHints("List Samba Backups")},
		tier: TierReadOnly, handler: s.toolListSambaBackups,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "preview_samba_backup", Description: "Preview a backup file and its diff against the live Samba configuration.", InputSchema: objSchema(map[string]any{"profileId": pid, "fileName": strProp("Backup file name")}, "profileId", "fileName"), Annotations: readOnlyHints("Preview Samba Backup")},
		tier: TierReadOnly, handler: s.toolPreviewSambaBackup,
	})
	s.registerTool(toolEntry{
		spec: Tool{Name: "list_local_mounts", Description: "List active local SMB mounts / network drives and free drive letters.", InputSchema: objSchema(nil), Annotations: readOnlyHints("List Local Mounts")},
		tier: TierReadOnly, handler: s.toolListLocalMounts,
	})
}
