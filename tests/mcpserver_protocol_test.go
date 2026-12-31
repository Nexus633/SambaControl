package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/mcpipc"
	"SambaClient/internal/mcpserver"
	"SambaClient/internal/serverprofile"
)

func newMCPEnabledApp(t *testing.T) *appcore.App {
	t.Helper()
	app := appcore.NewHeadlessAppWithDataDir(t.TempDir())
	if _, err := app.SaveAppSettings(appsettings.Settings{MCPEnabled: true}); err != nil {
		t.Fatalf("SaveAppSettings failed: %v", err)
	}
	return app
}

type fakeConfirmer struct {
	allow bool
	calls int
}

func (f *fakeConfirmer) Confirm(_ context.Context, _ mcpserver.ConfirmRequest) (bool, error) {
	f.calls++
	return f.allow, nil
}

type recordingNotifier struct {
	events []mcpipc.Event
}

func (n *recordingNotifier) Notify(ev mcpipc.Event) error {
	n.events = append(n.events, ev)
	return nil
}

func runMCPRequests(t *testing.T, app *appcore.App, cfg mcpserver.Config, confirmer mcpserver.Confirmer, notifier mcpipc.Notifier, requests []string) []mcpserver.RPCResponse {
	t.Helper()
	input := strings.Join(requests, "\n") + "\n"
	var out bytes.Buffer
	srv := mcpserver.NewServer(mcpserver.ServerOptions{
		App:       app,
		Config:    cfg,
		Confirmer: confirmer,
		Notifier:  notifier,
		In:        strings.NewReader(input),
		Out:       &out,
	})
	if err := srv.Run(context.Background()); err != nil {
		t.Fatalf("server.Run failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
	resps := make([]mcpserver.RPCResponse, 0, len(lines))
	for _, line := range lines {
		var r mcpserver.RPCResponse
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("invalid JSON-RPC output line %q: %v", line, err)
		}
		resps = append(resps, r)
	}
	return resps
}

func TestMCPProtocolHandshakeAndReadOnlyEnforcement(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)

	resps := runMCPRequests(t, app, mcpserver.Config{ConfirmMode: mcpserver.ConfirmChat}, nil, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":4,"method":"resources/list"}`,
		`{"jsonrpc":"2.0","id":5,"method":"prompts/list"}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"upsert_server_profile","arguments":{"name":"NAS","host":"10.0.0.5","port":22,"username":"admin"}}}`,
	})
	if len(resps) != 6 {
		t.Fatalf("expected 6 responses (notification produces none), got %d", len(resps))
	}

	rawInit, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(rawInit), "instructions") || !strings.Contains(string(rawInit), "2025-03-26") {
		t.Fatalf("unexpected initialize result: %s", string(rawInit))
	}

	rawDenied, _ := json.Marshal(resps[5].Result)
	if !strings.Contains(string(rawDenied), "--allow-write") || !strings.Contains(string(rawDenied), `"isError":true`) {
		t.Fatalf("expected read-only denial for Tier 1 tool, got: %s", string(rawDenied))
	}
}

func TestMCPChatTwoStepConfirmationAndDialogMode(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)
	notifier := &recordingNotifier{}

	// 1) Create profile in Tier 1, then request Tier 2 delete_server_profile in chat mode.
	resps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, notifier, []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"upsert_server_profile","arguments":{"id":"p1","name":"NAS","host":"10.0.0.5","port":22,"username":"admin"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"delete_server_profile","arguments":{"profileId":"p1"}}}`,
	})
	if len(resps) != 2 {
		t.Fatalf("expected 2 responses, got %d", len(resps))
	}
	if len(notifier.events) != 1 || notifier.events[0].Scope != "profiles" {
		t.Fatalf("expected profiles IPC notification, got %+v", notifier.events)
	}

	var callResult mcpserver.CallToolResult
	raw, _ := json.Marshal(resps[1].Result)
	_ = json.Unmarshal(raw, &callResult)
	var preview struct {
		ConfirmationRequired bool   `json:"confirmationRequired"`
		ConfirmToken         string `json:"confirmToken"`
	}
	if err := json.Unmarshal([]byte(callResult.Content[0].Text), &preview); err != nil {
		t.Fatalf("failed to parse preview: %v", err)
	}
	if !preview.ConfirmationRequired || preview.ConfirmToken == "" {
		t.Fatalf("expected confirmationRequired + confirmToken, got %+v", preview)
	}

	// 2) Test dialog mode denial & approval.
	if _, err := app.CreateServerProfile(serverprofile.Profile{ID: "p2", Name: "NAS2", Host: "10.0.0.6", Port: 22, Username: "admin"}); err != nil {
		t.Fatal(err)
	}
	denyConfirmer := &fakeConfirmer{allow: false}
	denyResps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmDialog}, denyConfirmer, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"delete_server_profile","arguments":{"profileId":"p2"}}}`,
	})
	if denyConfirmer.calls != 1 {
		t.Fatalf("expected 1 confirmer call, got %d", denyConfirmer.calls)
	}
	rawDeny, _ := json.Marshal(denyResps[0].Result)
	if !strings.Contains(string(rawDeny), `"isError":true`) {
		t.Fatalf("expected denial error, got %s", string(rawDeny))
	}
}

func TestMCPMountRejectsPlaintextPassword(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)

	resps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"mount_share","arguments":{"profileId":"p1","shareName":"media","driveLetter":"Z:","username":"alice","password":"plaintext-leak"}}}`,
	})
	raw, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(raw), `"isError":true`) || !strings.Contains(string(raw), "forbidden") {
		t.Fatalf("expected plaintext password rejection, got %s", string(raw))
	}
}

func TestMCPSaveServerSettingsAndSetSudoPasswordGuards(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)
	notifier := &recordingNotifier{}

	resps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, notifier, []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"upsert_server_profile","arguments":{"id":"p1","name":"NAS","host":"10.0.0.5","port":22,"username":"admin"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"save_server_settings","arguments":{"profileId":"p1","logLines":400,"backupRetentionDays":14,"shareDefaults":{"recycleBin":true,"recycleDir":".trash"}}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_server_settings","arguments":{"profileId":"p1"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"set_sudo_password","arguments":{"profileId":"p1","password":"secret"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"set_sudo_password","arguments":{"profileId":"p1","sudoPasswordEnv":"PATH"}}}`,
	})
	if len(resps) != 5 {
		t.Fatalf("expected 5 responses, got %d", len(resps))
	}
	rawGet, _ := json.Marshal(resps[2].Result)
	if !strings.Contains(string(rawGet), "400") || !strings.Contains(string(rawGet), ".trash") {
		t.Fatalf("expected updated server settings, got %s", string(rawGet))
	}
	if len(notifier.events) < 2 || notifier.events[1].Scope != "serverSettings" {
		t.Fatalf("expected IPC notification with scope=serverSettings, got %+v", notifier.events)
	}
	rawPlain, _ := json.Marshal(resps[3].Result)
	if !strings.Contains(string(rawPlain), `"isError":true`) || !strings.Contains(string(rawPlain), "forbidden") {
		t.Fatalf("expected plaintext sudo password rejection, got %s", string(rawPlain))
	}
	rawEnv, _ := json.Marshal(resps[4].Result)
	if !strings.Contains(string(rawEnv), `"isError":true`) || !strings.Contains(string(rawEnv), "SAMBACONTROL_") {
		t.Fatalf("expected allowlist rejection for PATH, got %s", string(rawEnv))
	}
}

func TestMCPDirectRootSecurityWarning(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)

	resps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"upsert_server_profile","arguments":{"id":"r1","name":"RootBox","host":"10.0.0.9","port":22,"username":"root"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"upsert_server_profile","arguments":{"id":"s1","name":"SudoBox","host":"10.0.0.10","port":22,"username":"samba-test"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_server_profiles","arguments":{}}}`,
	})
	if len(resps) != 4 {
		t.Fatalf("expected 4 responses, got %d", len(resps))
	}
	rawInit, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(rawInit), "Direct Root Login Security Warning") {
		t.Fatalf("expected direct root warning in initialize instructions, got %s", string(rawInit))
	}

	var listRes mcpserver.CallToolResult
	rawList, _ := json.Marshal(resps[3].Result)
	_ = json.Unmarshal(rawList, &listRes)
	var parsed struct {
		Profiles []struct {
			ID              string `json:"id"`
			DirectRootLogin bool   `json:"directRootLogin"`
			SecurityWarning string `json:"securityWarning"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal([]byte(listRes.Content[0].Text), &parsed); err != nil {
		t.Fatalf("parse list_server_profiles: %v", err)
	}
	for _, p := range parsed.Profiles {
		if p.ID == "r1" && (!p.DirectRootLogin || !strings.Contains(p.SecurityWarning, "SECURITY WARNING")) {
			t.Fatalf("expected directRootLogin + SECURITY WARNING on root profile, got %+v", p)
		}
		if p.ID == "s1" && (p.DirectRootLogin || p.SecurityWarning != "") {
			t.Fatalf("did not expect directRootLogin warning on non-root profile, got %+v", p)
		}
	}
}

func TestMCPDisabledByDefaultOptIn(t *testing.T) {
	app := appcore.NewHeadlessAppWithDataDir(t.TempDir())
	defer appcore.Shutdown(app, nil)

	// Fresh app defaults to mcpEnabled=false: tool and resource calls must be denied,
	// while handshake and discovery remain available.
	deniedResps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_server_profiles","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"sambacontrol://profiles"}}`,
	})
	if len(deniedResps) != 3 {
		t.Fatalf("expected 3 responses, got %d", len(deniedResps))
	}
	rawTool, _ := json.Marshal(deniedResps[1].Result)
	if !strings.Contains(string(rawTool), `"isError":true`) || !strings.Contains(string(rawTool), "disabled") {
		t.Fatalf("expected disabled error for tools/call, got %s", string(rawTool))
	}
	if deniedResps[2].Error == nil || !strings.Contains(deniedResps[2].Error.Message, "disabled") {
		t.Fatalf("expected disabled error for resources/read, got %+v", deniedResps[2].Error)
	}

	// Enabling MCP in AppSettings immediately unlocks calls without restarting.
	if _, err := app.SaveAppSettings(appsettings.Settings{MCPEnabled: true}); err != nil {
		t.Fatalf("SaveAppSettings failed: %v", err)
	}
	allowedResps := runMCPRequests(t, app, mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat}, nil, nil, []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_server_profiles","arguments":{}}}`,
	})
	rawAllowed, _ := json.Marshal(allowedResps[0].Result)
	if strings.Contains(string(rawAllowed), `"isError":true`) {
		t.Fatalf("expected tools/call to succeed after enabling MCP, got %s", string(rawAllowed))
	}
}
