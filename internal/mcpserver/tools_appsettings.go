package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const mcpEnabledReadOnlyNotice = "READ-ONLY FOR AGENTS: mcpEnabled cannot be enabled or disabled via MCP. Only the user can toggle MCP access manually in the Samba Control desktop app (App Settings -> AI Agents (MCP))."

func (s *Server) toolGetAppSettings(_ context.Context, _ json.RawMessage) (any, string, error) {
	s.app.ReloadStores()
	settings, err := s.app.GetAppSettings()
	if err != nil {
		return nil, "", err
	}
	return map[string]any{
		"settings":         settings,
		"mcpEnabledPolicy": mcpEnabledReadOnlyNotice,
	}, "", nil
}

func (s *Server) toolSaveAppSettings(_ context.Context, raw json.RawMessage) (any, string, error) {
	if len(strings.TrimSpace(string(raw))) > 0 {
		var rawMap map[string]json.RawMessage
		if err := json.Unmarshal(raw, &rawMap); err != nil {
			return nil, "", err
		}
		for key := range rawMap {
			if strings.EqualFold(key, "mcpEnabled") {
				return nil, "", fmt.Errorf("mcpEnabled cannot be modified by an MCP agent: enabling or disabling MCP access is strictly restricted to manual user action in the Samba Control desktop app (App Settings -> AI Agents (MCP))")
			}
		}
	}

	var args struct {
		Language              *string `json:"language"`
		Theme                 *string `json:"theme"`
		ShowSpecialShares     *bool   `json:"showSpecialShares"`
		AutoCheckUpdates      *bool   `json:"autoCheckUpdates"`
		StorageUnitSystem     *string `json:"storageUnitSystem"`
		StorageUnitScale      *string `json:"storageUnitScale"`
		StartWithWindows      *bool   `json:"startWithWindows"`
		MinimizeToTrayOnClose *bool   `json:"minimizeToTrayOnClose"`
	}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, "", err
		}
	}

	s.app.ReloadStores()
	current, err := s.app.GetAppSettings()
	if err != nil {
		return nil, "", err
	}
	preservedMCP := current.MCPEnabled

	if args.Language != nil {
		current.Language = *args.Language
	}
	if args.Theme != nil {
		current.Theme = *args.Theme
	}
	if args.ShowSpecialShares != nil {
		current.ShowSpecialShares = *args.ShowSpecialShares
	}
	if args.AutoCheckUpdates != nil {
		current.AutoCheckUpdates = *args.AutoCheckUpdates
	}
	if args.StorageUnitSystem != nil {
		current.StorageUnitSystem = *args.StorageUnitSystem
	}
	if args.StorageUnitScale != nil {
		current.StorageUnitScale = *args.StorageUnitScale
	}
	if args.StartWithWindows != nil {
		current.StartWithWindows = *args.StartWithWindows
	}
	if args.MinimizeToTrayOnClose != nil {
		current.MinimizeToTrayOnClose = *args.MinimizeToTrayOnClose
	}
	current.MCPEnabled = preservedMCP

	saved, err := s.app.SaveAppSettings(current)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{
		"settings":         saved,
		"mcpEnabledPolicy": mcpEnabledReadOnlyNotice,
	}, "", nil
}
