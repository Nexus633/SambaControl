package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/mcpserver"
)

func TestParseArgsIdleTimeout(t *testing.T) {
	cfg, err := mcpserver.ParseArgs(nil)
	if err != nil {
		t.Fatalf("ParseArgs(nil) error = %v", err)
	}
	if cfg.IdleTimeout != mcpserver.DefaultIdleTimeout {
		t.Fatalf("default IdleTimeout = %v, want %v", cfg.IdleTimeout, mcpserver.DefaultIdleTimeout)
	}

	cfg, err = mcpserver.ParseArgs([]string{"--idle-timeout=15m"})
	if err != nil || cfg.IdleTimeout != 15*time.Minute {
		t.Fatalf("ParseArgs(--idle-timeout=15m) = (%+v, %v), want 15m", cfg, err)
	}

	cfg, err = mcpserver.ParseArgs([]string{"--idle-timeout", "45m"})
	if err != nil || cfg.IdleTimeout != 45*time.Minute {
		t.Fatalf("ParseArgs(--idle-timeout 45m) = (%+v, %v), want 45m", cfg, err)
	}

	for _, bad := range [][]string{{"--idle-timeout"}, {"--idle-timeout=0"}, {"--idle-timeout=-5m"}, {"--idle-timeout=30s"}, {"--idle-timeout=48h"}, {"--idle-timeout=abc"}} {
		if _, err := mcpserver.ParseArgs(bad); err == nil {
			t.Fatalf("ParseArgs(%v) expected error, got nil", bad)
		}
	}
}

func TestMCPHardKillDisconnectsActiveSessionsOnDisable(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)

	appcore.RegisterTestSession(app, "srv-1", "samba", "secret-sudo")
	appcore.RegisterTestSession(app, "srv-2", "samba-test", "")

	notifier := &recordingNotifier{}
	srv := mcpserver.NewServer(mcpserver.ServerOptions{
		App:      app,
		Config:   mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat},
		Notifier: notifier,
		In:       strings.NewReader(""),
		Out:      &bytes.Buffer{},
	})

	if _, err := app.SaveAppSettings(appsettings.Settings{MCPEnabled: false}); err != nil {
		t.Fatalf("SaveAppSettings(false) failed: %v", err)
	}

	enabled, closed, reason := srv.EnforceGuards()
	if enabled || closed != 2 || reason != "disabled" {
		t.Fatalf("EnforceGuards() = (%v, %d, %q), want (false, 2, disabled)", enabled, closed, reason)
	}
	if ids := app.ActiveConnectedProfileIDs(); len(ids) != 0 {
		t.Fatalf("expected all sessions closed, still got %v", ids)
	}

	// Re-enable, seed another session, disable again, and verify an immediate tools/call also hard-kills it.
	if _, err := app.SaveAppSettings(appsettings.Settings{MCPEnabled: true}); err != nil {
		t.Fatalf("SaveAppSettings(true) failed: %v", err)
	}
	appcore.RegisterTestSession(app, "srv-3", "samba", "pw")
	if _, err := app.SaveAppSettings(appsettings.Settings{MCPEnabled: false}); err != nil {
		t.Fatalf("SaveAppSettings(false #2) failed: %v", err)
	}

	var out bytes.Buffer
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_server_profiles","arguments":{}}}` + "\n")
	srv2 := mcpserver.NewServer(mcpserver.ServerOptions{
		App:      app,
		Config:   mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat},
		Notifier: notifier,
		In:       in,
		Out:      &out,
	})
	if err := srv2.Run(context.Background()); err != nil {
		t.Fatalf("srv2.Run error = %v", err)
	}
	if ids := app.ActiveConnectedProfileIDs(); len(ids) != 0 {
		t.Fatalf("expected immediate hard-kill on rejected call, still got %v", ids)
	}

	logs, err := app.GetAppLogs(20)
	if err != nil {
		t.Fatalf("GetAppLogs failed: %v", err)
	}
	foundAudit := false
	for _, entry := range logs {
		if entry.Message == "log.mcpDisabledDisconnected" {
			foundAudit = true
			break
		}
	}
	if !foundAudit {
		t.Fatalf("expected log.mcpDisabledDisconnected audit entry, got %+v", logs)
	}
}

func TestMCPIdleTimeoutAutoDisconnects(t *testing.T) {
	app := newMCPEnabledApp(t)
	defer appcore.Shutdown(app, nil)

	now := time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	notifier := &recordingNotifier{}
	var out bytes.Buffer
	srv := mcpserver.NewServer(mcpserver.ServerOptions{
		App:      app,
		Config:   mcpserver.Config{AllowWrite: true, ConfirmMode: mcpserver.ConfirmChat, IdleTimeout: 30 * time.Minute},
		Notifier: notifier,
		Now:      func() time.Time { return now },
		In:       strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_connection_status","arguments":{}}}` + "\n"),
		Out:      &out,
	})

	appcore.RegisterTestSession(app, "srv-idle", "samba", "pw")

	// Advance 29 minutes: session must remain alive.
	now = now.Add(29 * time.Minute)
	enabled, closed, reason := srv.EnforceGuards()
	if !enabled || closed != 0 || reason != "" {
		t.Fatalf("at 29m EnforceGuards() = (%v, %d, %q), want (true, 0, '')", enabled, closed, reason)
	}
	if len(app.ActiveConnectedProfileIDs()) != 1 {
		t.Fatalf("expected session still active at 29m")
	}

	// Authorized tool call at 29m resets the idle timer.
	if err := srv.Run(context.Background()); err != nil {
		t.Fatalf("srv.Run error = %v", err)
	}
	var resp mcpserver.RPCResponse
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	var callRes mcpserver.CallToolResult
	rawResult, _ := json.Marshal(resp.Result)
	if err := json.Unmarshal(rawResult, &callRes); err != nil || len(callRes.Content) == 0 {
		t.Fatalf("unmarshal CallToolResult: %v (%s)", err, string(rawResult))
	}
	if !strings.Contains(callRes.Content[0].Text, `"idleTimeoutMinutes": 30`) {
		t.Fatalf("expected idleTimeoutMinutes: 30 in get_connection_status, got %s", callRes.Content[0].Text)
	}

	// Advance 29 minutes after activity (total 58m): still active.
	now = now.Add(29 * time.Minute)
	enabled, closed, _ = srv.EnforceGuards()
	if !enabled || closed != 0 || len(app.ActiveConnectedProfileIDs()) != 1 {
		t.Fatalf("expected session active 29m after tool call")
	}

	// Advance 1 more minute (30m since last activity): auto-disconnects.
	now = now.Add(1 * time.Minute)
	enabled, closed, reason = srv.EnforceGuards()
	if !enabled || closed != 1 || reason != "idle_timeout" {
		t.Fatalf("at 30m idle EnforceGuards() = (%v, %d, %q), want (true, 1, idle_timeout)", enabled, closed, reason)
	}
	if len(app.ActiveConnectedProfileIDs()) != 0 {
		t.Fatalf("expected 0 active sessions after idle timeout")
	}

	logs, _ := app.GetAppLogs(20)
	foundAudit := false
	for _, entry := range logs {
		if entry.Message == "log.mcpIdleTimeoutDisconnected" {
			foundAudit = true
			break
		}
	}
	if !foundAudit {
		t.Fatalf("expected log.mcpIdleTimeoutDisconnected audit entry, got %+v", logs)
	}
}
