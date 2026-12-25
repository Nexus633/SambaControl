package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"SambaClient/internal/hostprobe"
)

// PrepareServer installs the packages and starts the services reported as missing by the
// last probe, then re-probes the server. It is explicit, user-confirmed work.
func (a *App) PrepareServer(profileID string) (hostprobe.Facts, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return hostprobe.Facts{}, fmt.Errorf("server profile ID is invalid")
	}
	client, err := a.activeSession(profileID)
	if err != nil {
		return hostprobe.Facts{}, err
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	runner := hostprobe.NewSSHRunner(client)
	if a.logs != nil {
		a.logs.Info("Server preparation started", profileID)
	}

	facts, err := hostprobe.Probe(ctx, runner)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("Server preparation failed during probe", profileID+": "+err.Error())
		}
		return facts, err
	}
	if facts.Ready {
		if a.logs != nil {
			a.logs.Info("Server already prepared", profileID)
		}
		return facts, nil
	}
	for _, command := range facts.InstallCommands {
		output, err := runner.Execute(ctx, command, "")
		if err != nil {
			if a.logs != nil {
				a.logs.Error("Server preparation failed", profileID+": "+command+"\n"+strings.TrimSpace(output))
			}
			return facts, fmt.Errorf("Befehl fehlgeschlagen: %s\n%s", command, strings.TrimSpace(output))
		}
	}
	for _, command := range facts.ServiceCommands {
		output, err := runner.Execute(ctx, command, "")
		if err != nil {
			if a.logs != nil {
				a.logs.Error("Server preparation failed", profileID+": "+command+"\n"+strings.TrimSpace(output))
			}
			return facts, fmt.Errorf("Befehl fehlgeschlagen: %s\n%s", command, strings.TrimSpace(output))
		}
	}
	facts, err = hostprobe.Probe(ctx, runner)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("Server preparation failed during re-probe", profileID+": "+err.Error())
		}
		return facts, err
	}
	if a.logs != nil {
		a.logs.Info("Server preparation finished", profileID)
	}
	return facts, nil
}
