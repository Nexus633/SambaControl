package appcore

import (
	"context"
	"fmt"
	"strings"
	"time"

	"SambaClient/internal/applog"
	"SambaClient/internal/hostprobe"
	"SambaClient/internal/sambashares"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const prepareProgressEvent = "server:prepare:progress"

// PrepareStepEvent describes the live state of one onboarding step.
type PrepareStepEvent struct {
	ProfileID string `json:"profileId"`
	StepID    string `json:"stepId"`
	Status    string `json:"status"`
	Detail    string `json:"detail,omitempty"`
	DetailKey string `json:"detailKey,omitempty"`
}

// PrepareRunner executes host probe and Samba config commands during setup.
type PrepareRunner interface {
	hostprobe.Runner
	sambashares.EditorRunner
}

// PrepareServer installs the packages and starts the services reported as missing by the
// last probe, then re-probes the server. It is explicit, user-confirmed work.
func (a *App) PrepareServer(profileID string) (hostprobe.Facts, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return hostprobe.Facts{}, fmt.Errorf("server profile ID is invalid")
	}
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return hostprobe.Facts{}, err
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.serverSettingsLoadFailed", profileID+": "+err.Error())
		}
		return hostprobe.Facts{}, err
	}
	emit := func(event PrepareStepEvent) {
		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, prepareProgressEvent, event)
		}
	}
	facts, err := PrepareHost(ctx, runner, settings.BackupRetentionDays, profileID, a.logs, emit)
	if err == nil {
		if mode := a.getSessionPrivilegeMode(profileID); mode != "" {
			hostprobe.ApplyPrivilegeMode(&facts, mode)
		}
	}
	return facts, err
}

// AllowSambaFirewall enables Samba/SMB access in the active host firewall
// (firewalld or ufw) upon explicit user opt-in and re-probes the server.
func (a *App) AllowSambaFirewall(profileID string) (hostprobe.Facts, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return hostprobe.Facts{}, fmt.Errorf("server profile ID is invalid")
	}
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return hostprobe.Facts{}, err
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	backend, err := hostprobe.AllowSambaFirewall(ctx, runner)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.firewallSambaAllowFailed", profileID+": "+err.Error())
		}
		return hostprobe.Facts{}, err
	}
	if a.logs != nil {
		a.logs.Info("log.firewallSambaAllowed", profileID+": "+backend)
	}
	facts, err := hostprobe.Probe(ctx, runner)
	if err == nil {
		if mode := a.getSessionPrivilegeMode(profileID); mode != "" {
			hostprobe.ApplyPrivilegeMode(&facts, mode)
		}
	}
	return facts, err
}

// RemoveSambaFirewall removes Samba/SMB access from the active host firewall
// (firewalld or ufw) upon explicit user request and re-probes the server.
func (a *App) RemoveSambaFirewall(profileID string) (hostprobe.Facts, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return hostprobe.Facts{}, fmt.Errorf("server profile ID is invalid")
	}
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return hostprobe.Facts{}, err
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	backend, err := hostprobe.RemoveSambaFirewall(ctx, runner)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.firewallSambaRemoveFailed", profileID+": "+err.Error())
		}
		return hostprobe.Facts{}, err
	}
	if a.logs != nil {
		a.logs.Info("log.firewallSambaRemoved", profileID+": "+backend)
	}
	facts, err := hostprobe.Probe(ctx, runner)
	if err == nil {
		if mode := a.getSessionPrivilegeMode(profileID); mode != "" {
			hostprobe.ApplyPrivilegeMode(&facts, mode)
		}
	}
	return facts, err
}

func activeServiceNames(facts hostprobe.Facts) []string {
	active := make([]string, 0, len(facts.Services))
	for _, service := range facts.Services {
		if service.Active && service.Name != "" {
			active = append(active, service.Name)
		}
	}
	return active
}

// PrepareHost runs the 5-step onboarding sequence and emits progress events.
func PrepareHost(ctx context.Context, runner PrepareRunner, retentionDays int, profileID string, logs *applog.Logger, emit func(PrepareStepEvent)) (hostprobe.Facts, error) {
	send := func(stepID, status, detail, detailKey string) {
		if emit != nil {
			emit(PrepareStepEvent{ProfileID: profileID, StepID: stepID, Status: status, Detail: detail, DetailKey: detailKey})
		}
	}
	sendServicesAlreadyHandled := func(f hostprobe.Facts) {
		if active := activeServiceNames(f); len(active) > 0 {
			send("services", "done", strings.Join(active, ", "), "services-already-active")
			return
		}
		send("services", "skipped", "", "services-no-systemd")
	}
	if logs != nil {
		logs.Info("log.serverPrepareStarted", profileID)
	}

	send("probe", "running", "", "")
	facts, err := hostprobe.Probe(ctx, runner)
	if err != nil {
		send("probe", "error", err.Error(), "")
		if logs != nil {
			logs.Error("log.serverPrepareProbeFailed", profileID+": "+err.Error())
		}
		return facts, err
	}
	send("probe", "done", "", "")

	if facts.PrivilegeMode == hostprobe.PrivilegeSudoUnavailable || facts.PrivilegeMode == hostprobe.PrivilegeSudoPasswordRequired {
		msg := "sudo ist auf diesem Server nicht verfügbar oder erfordert ein Passwort"
		send("packages", "error", msg, "")
		if logs != nil {
			logs.Error("log.serverPrepareFailed", profileID+": "+msg)
		}
		return facts, fmt.Errorf("%s", msg)
	}

	cleanupBackups := func() {
		if err := sambashares.CleanupBackups(ctx, runner, retentionDays); err != nil && logs != nil {
			logs.Error("log.backupsCleanupFailed", profileID+": "+err.Error())
		}
	}

	if facts.Ready {
		send("packages", "done", "", "packages-already-installed")
		sendServicesAlreadyHandled(facts)
		send("config", "running", "/etc/samba/smb.d, /etc/samba/backups", "")
		if err := sambashares.EnsureShareConfigWithRetention(ctx, runner, retentionDays); err != nil {
			send("config", "error", err.Error(), "")
			if logs != nil {
				logs.Error("log.serverPrepareDropInFailed", profileID+": "+err.Error())
			}
			return facts, err
		}
		send("config", "done", "", "")
		send("verify", "running", "", "")
		cleanupBackups()
		send("verify", "done", "", "")
		if logs != nil {
			logs.Info("log.serverAlreadyPrepared", profileID)
		}
		return facts, nil
	}

	if len(facts.InstallCommands) == 0 {
		if len(facts.MissingPackages) == 0 {
			send("packages", "done", "", "packages-already-installed")
		} else {
			send("packages", "skipped", "", "")
		}
	} else {
		for _, command := range facts.InstallCommands {
			send("packages", "running", command, "")
			output, err := runner.Execute(ctx, command, "")
			if err != nil {
				send("packages", "error", command, "")
				if logs != nil {
					logs.Error("log.serverPrepareFailed", profileID+": "+command+"\n"+strings.TrimSpace(output))
				}
				return facts, fmt.Errorf("Befehl fehlgeschlagen: %s\n%s", command, strings.TrimSpace(output))
			}
		}
		send("packages", "done", "", "")

		facts, err = hostprobe.Probe(ctx, runner)
		if err != nil {
			send("services", "error", err.Error(), "")
			if logs != nil {
				logs.Error("log.serverPrepareReprobeFailed", profileID+": "+err.Error())
			}
			return facts, err
		}
	}

	if len(facts.ServiceCommands) == 0 {
		sendServicesAlreadyHandled(facts)
	} else {
		for _, command := range facts.ServiceCommands {
			send("services", "running", command, "")
			output, err := runner.Execute(ctx, command, "")
			if err != nil {
				send("services", "error", command, "")
				if logs != nil {
					logs.Error("log.serverPrepareFailed", profileID+": "+command+"\n"+strings.TrimSpace(output))
				}
				return facts, fmt.Errorf("Befehl fehlgeschlagen: %s\n%s", command, strings.TrimSpace(output))
			}
		}
		send("services", "done", "", "")
	}

	send("config", "running", "/etc/samba/smb.d, /etc/samba/backups", "")
	if err := sambashares.EnsureShareConfigWithRetention(ctx, runner, retentionDays); err != nil {
		send("config", "error", err.Error(), "")
		if logs != nil {
			logs.Error("log.serverPrepareDropInFailed", profileID+": "+err.Error())
		}
		return facts, err
	}
	send("config", "done", "", "")

	send("verify", "running", "", "")
	cleanupBackups()
	facts, err = hostprobe.Probe(ctx, runner)
	if err != nil {
		send("verify", "error", err.Error(), "")
		if logs != nil {
			logs.Error("log.serverPrepareReprobeFailed", profileID+": "+err.Error())
		}
		return facts, err
	}
	send("verify", "done", "", "")
	if logs != nil {
		logs.Info("log.serverPrepareFinished", profileID)
	}
	return facts, nil
}
