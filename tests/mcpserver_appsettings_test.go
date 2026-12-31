package tests

import (
	"encoding/json"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/mcpserver"
)

func TestMCPAppSettingsReadWriteAndGuardrail(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)

	notifier := &recordingNotifier{}
	resps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, notifier, []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_app_settings","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"save_app_settings","arguments":{"language":"en","theme":"dark","showSpecialShares":true,"autoCheckUpdates":true,"storageUnitSystem":"windows","storageUnitScale":"g","minimizeToTrayOnClose":true}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"save_app_settings","arguments":{"mcpEnabled":false}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"save_app_settings","arguments":{"mcpEnabled":true}}}`,
	})
	if len(resps) != 6 {
		t.Fatalf("expected 6 responses, got %d", len(resps))
	}

	rawInit, _ := json.Marshal(resps[0].Result)
	initStr := string(rawInit)
	if !strings.Contains(initStr, "App Settings Guardrail") || !strings.Contains(initStr, "User-Friendly Presentation") {
		t.Fatalf("expected App Settings Guardrail and User-Friendly Presentation in initialize instructions, got %s", initStr)
	}

	rawTools, _ := json.Marshal(resps[1].Result)
	if !strings.Contains(string(rawTools), `"get_app_settings"`) || !strings.Contains(string(rawTools), `"save_app_settings"`) {
		t.Fatalf("expected get_app_settings and save_app_settings in tools/list, got %s", string(rawTools))
	}

	var getRes mcpserver.CallToolResult
	rawGet, _ := json.Marshal(resps[2].Result)
	_ = json.Unmarshal(rawGet, &getRes)
	if getRes.IsError || !strings.Contains(getRes.Content[0].Text, "READ-ONLY FOR AGENTS") {
		t.Fatalf("expected get_app_settings policy notice, got %+v", getRes)
	}

	var saveRes mcpserver.CallToolResult
	rawSave, _ := json.Marshal(resps[3].Result)
	_ = json.Unmarshal(rawSave, &saveRes)
	if saveRes.IsError {
		t.Fatalf("unexpected error from save_app_settings: %s", saveRes.Content[0].Text)
	}

	saved, err := app.GetAppSettings()
	if err != nil {
		t.Fatalf("GetAppSettings failed: %v", err)
	}
	if saved.Language != "en" || saved.Theme != appsettings.ThemeDark || !saved.ShowSpecialShares ||
		!saved.AutoCheckUpdates || saved.StorageUnitSystem != appsettings.StorageUnitSystemWindows ||
		saved.StorageUnitScale != "g" || !saved.MinimizeToTrayOnClose || !saved.MCPEnabled {
		t.Fatalf("unexpected saved settings after save_app_settings: %+v", saved)
	}

	for idx, tc := range []string{"mcpEnabled=false", "mcpEnabled=true"} {
		var errRes mcpserver.CallToolResult
		rawErr, _ := json.Marshal(resps[4+idx].Result)
		_ = json.Unmarshal(rawErr, &errRes)
		if !errRes.IsError || !strings.Contains(errRes.Content[0].Text, "mcpEnabled cannot be modified") {
			t.Fatalf("expected mcpEnabled guardrail error for %s, got %+v", tc, errRes)
		}
	}

	afterGuard, _ := app.GetAppSettings()
	if !afterGuard.MCPEnabled {
		t.Fatal("expected MCPEnabled to remain true after rejected guardrail attempts")
	}

	foundNotify := false
	for _, ev := range notifier.events {
		if ev.Scope == "appSettings" {
			foundNotify = true
			break
		}
	}
	if !foundNotify {
		t.Fatalf("expected appSettings live-refresh notification, got %+v", notifier.events)
	}

	roResps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: false, ConfirmMode: mcpserver.ConfirmChat}, nil, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"save_app_settings","arguments":{"theme":"light"}}}`,
	})
	var roRes mcpserver.CallToolResult
	rawRO, _ := json.Marshal(roResps[0].Result)
	_ = json.Unmarshal(rawRO, &roRes)
	if !roRes.IsError || !strings.Contains(roRes.Content[0].Text, "--allow-write") {
		t.Fatalf("expected read-only rejection for save_app_settings, got %+v", roRes)
	}
}
