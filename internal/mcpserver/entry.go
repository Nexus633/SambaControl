package mcpserver

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appversion"
	"SambaClient/internal/mcpipc"
)

// RunCLI executes the `SambaControl mcp` headless stdio MCP server and returns an exit code.
func RunCLI(args []string) int {
	cfg, err := ParseArgs(args)
	if err != nil {
		AttachParentConsole()
		fmt.Fprintf(os.Stderr, "Error: %v\n\n%s", err, UsageText())
		return 2
	}
	if cfg.ShowHelp {
		AttachParentConsole()
		fmt.Fprint(os.Stdout, UsageText())
		return 0
	}
	if cfg.ShowVersion {
		AttachParentConsole()
		fmt.Fprintf(os.Stdout, "Samba Control MCP %s\n", appversion.Version)
		return 0
	}

	var app *appcore.App
	if cfg.DataDir != "" {
		app = appcore.NewHeadlessAppWithDataDir(cfg.DataDir)
	} else {
		app = appcore.NewHeadlessApp()
	}

	modeLabel := "read-only"
	if cfg.AllowWrite {
		modeLabel = "allow-write"
	}
	app.RecordMCPEvent("info", "log.mcpServerStarted", map[string]string{
		"mode":    modeLabel,
		"confirm": string(cfg.ConfirmMode),
	}, "")

	notifier := mcpipc.NewNotifier(app.DataDir())
	srv := NewServer(ServerOptions{
		App:       app,
		Config:    cfg,
		Notifier:  notifier,
		SendToast: sendFallbackToast,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	wasEnabled := app.IsMCPEnabled()
	if wasEnabled {
		_ = notifier.Notify(mcpipc.Event{
			Scope:               "mcpSession",
			Action:              "started",
			ConnectedProfileIDs: app.ActiveConnectedProfileIDs(),
			Timestamp:           time.Now().UTC().Format(time.RFC3339),
		})
	}
	hbDone := make(chan struct{})
	go func() {
		defer close(hbDone)
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		tickCount := 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				tickCount++
				enabled, disconnected, reason := srv.EnforceGuards()
				if !enabled {
					if wasEnabled || disconnected > 0 {
						wasEnabled = false
						_ = notifier.Notify(mcpipc.Event{
							Scope:     "mcpSession",
							Action:    "stopped",
							Timestamp: time.Now().UTC().Format(time.RFC3339),
						})
					}
					continue
				}
				if !wasEnabled || reason == "idle_timeout" || tickCount%5 == 0 {
					wasEnabled = true
					_ = notifier.Notify(mcpipc.Event{
						Scope:               "mcpSession",
						Action:              "heartbeat",
						ConnectedProfileIDs: app.ActiveConnectedProfileIDs(),
						Timestamp:           time.Now().UTC().Format(time.RFC3339),
					})
				}
			}
		}
	}()

	runErr := srv.Run(ctx)
	stop()
	<-hbDone
	app.RecordMCPEvent("info", "log.mcpServerStopped", nil, "")
	appcore.Shutdown(app, nil)
	_ = notifier.Notify(mcpipc.Event{
		Scope:     "mcpSession",
		Action:    "stopped",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})

	if runErr != nil && runErr != context.Canceled {
		fmt.Fprintf(os.Stderr, "Samba Control MCP error: %v\n", runErr)
		return 1
	}
	return 0
}
