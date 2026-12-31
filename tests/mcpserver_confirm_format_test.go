package tests

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/mcpserver"
	"SambaClient/internal/serverprofile"
)

type capturingConfirmer struct {
	allow bool
	reqs  []mcpserver.ConfirmRequest
}

func (c *capturingConfirmer) Confirm(_ context.Context, req mcpserver.ConfirmRequest) (bool, error) {
	c.reqs = append(c.reqs, req)
	return c.allow, nil
}

func TestFormatConfirmDialogDEAndEN(t *testing.T) {
	deTitle, deBody := mcpserver.FormatConfirmDialog(mcpserver.ConfirmRequest{
		Language:    "de",
		Tool:        "delete_share",
		ActionTitle: "Samba-Freigabe löschen",
		Target:      "Samba-Test RHEL (192.168.178.115)",
		Summary:     "Freigabe „MCPDemo“ auf „Samba-Test RHEL (192.168.178.115)“ löschen (Verzeichnis bleibt erhalten).",
	})
	if !strings.Contains(deTitle, "Sicherheitsabfrage") {
		t.Fatalf("expected German title, got %q", deTitle)
	}
	for _, want := range []string{"Aktion: Samba-Freigabe löschen", "Ziel: Samba-Test RHEL (192.168.178.115)", "MCPDemo", "Möchtest du diese Aktion erlauben?"} {
		if !strings.Contains(deBody, want) {
			t.Fatalf("expected %q in German body, got %s", want, deBody)
		}
	}

	enTitle, enBody := mcpserver.FormatConfirmDialog(mcpserver.ConfirmRequest{
		Language:    "en",
		Tool:        "delete_samba_user",
		ActionTitle: "Delete Samba User",
		Target:      "Samba-Test RHEL (192.168.178.115)",
		Summary:     "Delete Samba user \"alice\" on \"Samba-Test RHEL (192.168.178.115)\".",
	})
	if !strings.Contains(enTitle, "MCP Confirmation") {
		t.Fatalf("expected English title, got %q", enTitle)
	}
	for _, want := range []string{"Action: Delete Samba User", "Target: Samba-Test RHEL (192.168.178.115)", "alice", "Allow this action?"} {
		if !strings.Contains(enBody, want) {
			t.Fatalf("expected %q in English body, got %s", want, enBody)
		}
	}
}

func TestMCPConfirmRequestResolvesLanguageAndServerName(t *testing.T) {
	app := appcore.NewHeadlessAppWithDataDir(t.TempDir())
	defer appcore.Shutdown(app, nil)

	if _, err := app.SaveAppSettings(appsettings.Settings{Language: "de", MCPEnabled: true}); err != nil {
		t.Fatalf("SaveAppSettings failed: %v", err)
	}
	if _, err := app.CreateServerProfile(serverprofile.Profile{
		ID:       "p-rhel",
		Name:     "Samba-Test RHEL",
		Host:     "192.168.178.115",
		Port:     22,
		Username: "samba",
	}); err != nil {
		t.Fatalf("CreateServerProfile failed: %v", err)
	}

	confirmer := &capturingConfirmer{allow: false}
	runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmDialog}, confirmer, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"delete_share","arguments":{"profileId":"p-rhel","name":"MCPDemo"}}}`,
	})
	if len(confirmer.reqs) != 1 {
		t.Fatalf("expected 1 confirm request, got %d", len(confirmer.reqs))
	}
	req := confirmer.reqs[0]
	if req.Language != "de" || req.ActionTitle != "Samba-Freigabe löschen" {
		t.Fatalf("unexpected DE confirm request: %+v", req)
	}
	if req.Target != "Samba-Test RHEL (192.168.178.115)" {
		t.Fatalf("expected human-readable server target, got %q", req.Target)
	}
	if !strings.Contains(req.Summary, "MCPDemo") || strings.Contains(req.Summary, "p-rhel") {
		t.Fatalf("expected share name without raw profile UUID in summary, got %q", req.Summary)
	}

	if _, err := app.SaveAppSettings(appsettings.Settings{Language: "en", MCPEnabled: true}); err != nil {
		t.Fatalf("SaveAppSettings(en) failed: %v", err)
	}
	runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmDialog}, confirmer, nil, []string{
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"delete_samba_user","arguments":{"profileId":"p-rhel","username":"alice"}}}`,
	})
	if len(confirmer.reqs) != 2 {
		t.Fatalf("expected 2 confirm requests, got %d", len(confirmer.reqs))
	}
	enReq := confirmer.reqs[1]
	if enReq.Language != "en" || enReq.ActionTitle != "Delete Samba User" {
		t.Fatalf("unexpected EN confirm request: %+v", enReq)
	}
	if !strings.Contains(enReq.Summary, "alice") || !strings.Contains(enReq.Summary, "Samba-Test RHEL (192.168.178.115)") {
		t.Fatalf("expected username and server label in EN summary, got %q", enReq.Summary)
	}

	chatResps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, nil, []string{
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"delete_share","arguments":{"profileId":"p-rhel","name":"MCPDemo"}}}`,
	})
	var chatResult mcpserver.CallToolResult
	rawChat, _ := json.Marshal(chatResps[0].Result)
	_ = json.Unmarshal(rawChat, &chatResult)
	if !strings.Contains(chatResult.Content[0].Text, "Samba-Test RHEL (192.168.178.115)") || strings.Contains(chatResult.Content[0].Text, `"target": "p-rhel"`) {
		t.Fatalf("expected resolved server name in chat preview, got %s", chatResult.Content[0].Text)
	}
}
