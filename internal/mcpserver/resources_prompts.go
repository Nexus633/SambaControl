package mcpserver

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"

	"SambaClient/internal/appversion"
)

func (s *Server) listResources() []Resource {
	return []Resource{
		{
			URI:         "sambacontrol://profiles",
			Name:        "Server Profiles",
			Description: "Saved Samba server profiles (non-secret metadata only).",
			MimeType:    "application/json",
		},
		{
			URI:         "sambacontrol://status",
			Name:        "MCP Server Status",
			Description: "Active SSH sessions, app version, OS, and MCP access mode.",
			MimeType:    "application/json",
		},
		{
			URI:         "sambacontrol://logs/app",
			Name:        "Application Audit Logs",
			Description: "Recent local application and MCP audit log entries.",
			MimeType:    "application/json",
		},
	}
}

func (s *Server) readResource(raw json.RawMessage) (map[string]any, *RPCError) {
	var params struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(raw, &params); err != nil || strings.TrimSpace(params.URI) == "" {
		return nil, &RPCError{Code: errCodeInvalidParams, Message: "resource uri is required"}
	}
	if !s.mcpAllowed() {
		s.disconnectOnDisable()
		s.audit("info", "log.mcpDisabledDenied", map[string]string{"tool": params.URI}, "")
		return nil, &RPCError{Code: errCodeInvalidRequest, Message: mcpDisabledMessage}
	}
	s.touchActivity()
	var payload any
	var err error
	switch params.URI {
	case "sambacontrol://profiles":
		payload, _, err = s.toolListServerProfiles(nil, nil)
	case "sambacontrol://status":
		payload = map[string]any{
			"version":             appversion.Version,
			"os":                  runtime.GOOS,
			"allowWrite":          s.cfg.AllowWrite,
			"confirmMode":         s.cfg.ConfirmMode,
			"connectedProfileIds": s.app.ActiveConnectedProfileIDs(),
		}
	case "sambacontrol://logs/app":
		payload, _, err = s.toolGetAppLogs(nil, json.RawMessage(`{"limit":100}`))
	default:
		return nil, &RPCError{Code: errCodeInvalidParams, Message: fmt.Sprintf("unknown resource URI: %s", params.URI)}
	}
	if err != nil {
		return nil, &RPCError{Code: errCodeInternal, Message: err.Error()}
	}
	encoded, _ := json.MarshalIndent(payload, "", "  ")
	return map[string]any{
		"contents": []ResourceContents{{
			URI:      params.URI,
			MimeType: "application/json",
			Text:     string(encoded),
		}},
	}, nil
}

func (s *Server) listPrompts() []Prompt {
	return []Prompt{
		{
			Name:        "server_health_check",
			Description: "Inspect Samba host readiness, firewall, SELinux, shares, and recent logs.",
			Arguments: []PromptArgument{{
				Name:        "profileId",
				Description: "Target server profile ID",
				Required:    true,
			}},
		},
		{
			Name:        "create_share_wizard",
			Description: "Safely guide creation of a new Samba share including directory, permissions, and SELinux check.",
			Arguments: []PromptArgument{{
				Name:        "profileId",
				Description: "Target server profile ID",
				Required:    true,
			}},
		},
		{
			Name:        "diagnose_access_issue",
			Description: "Troubleshoot why a user cannot access a Samba share.",
			Arguments: []PromptArgument{
				{Name: "profileId", Description: "Target server profile ID", Required: true},
				{Name: "path", Description: "Share directory path", Required: true},
			},
		},
	}
}

func (s *Server) getPrompt(raw json.RawMessage) (map[string]any, *RPCError) {
	var params struct {
		Name      string            `json:"name"`
		Arguments map[string]string `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &params); err != nil || strings.TrimSpace(params.Name) == "" {
		return nil, &RPCError{Code: errCodeInvalidParams, Message: "prompt name is required"}
	}
	profileID := strings.TrimSpace(params.Arguments["profileId"])
	switch params.Name {
	case "server_health_check":
		return map[string]any{
			"description": "Run a read-only health check on a Samba server.",
			"messages": []PromptMessage{{
				Role: "user",
				Content: ContentItem{
					Type: "text",
					Text: fmt.Sprintf("Inspect server profile %q: connect if needed, run probe_server, list_shares, get_samba_connections, and get_samba_logs (lines=100), then summarize any warnings or issues.", profileID),
				},
			}},
		}, nil
	case "create_share_wizard":
		return map[string]any{
			"description": "Create a new Samba share safely.",
			"messages": []PromptMessage{{
				Role: "user",
				Content: ContentItem{
					Type: "text",
					Text: fmt.Sprintf("Help me create a new Samba share on profile %q. First call probe_server, list_shares, list_samba_users, and list_samba_groups, then ask for share name, path, allowed users, and convenience options before calling create_share.", profileID),
				},
			}},
		}, nil
	case "diagnose_access_issue":
		path := strings.TrimSpace(params.Arguments["path"])
		return map[string]any{
			"description": "Diagnose Samba share access issues.",
			"messages": []PromptMessage{{
				Role: "user",
				Content: ContentItem{
					Type: "text",
					Text: fmt.Sprintf("Diagnose access issues on profile %q for path %q: call probe_server, list_shares, check_directory_access, and get_samba_logs, then explain root causes and safe fixes.", profileID, path),
				},
			}},
		}, nil
	default:
		return nil, &RPCError{Code: errCodeInvalidParams, Message: fmt.Sprintf("unknown prompt: %s", params.Name)}
	}
}
