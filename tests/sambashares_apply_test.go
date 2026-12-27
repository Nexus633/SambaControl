package tests

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

type shareParameterRunner struct {
	output string
}

func (r shareParameterRunner) Execute(_ context.Context, command, _ string) (string, error) {
	if strings.Contains(command, "--parameter-name") && strings.Contains(command, "log file") {
		return r.output, nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func TestEffectiveParameterExtractsValueWithoutBanner(t *testing.T) {
	runner := shareParameterRunner{output: "Load smb config files from /etc/samba/smb.conf\nlog file = /var/log/samba/log.%m\n"}

	got, err := sambashares.EffectiveParameter(context.Background(), runner, "log file")
	if err != nil {
		t.Fatalf("EffectiveParameter() error = %v", err)
	}
	if got != "/var/log/samba/log.%m" {
		t.Fatalf("EffectiveParameter() = %q, want only the parameter value", got)
	}
}

func TestEffectiveParameterMissing(t *testing.T) {
	runner := shareParameterRunner{output: "Load smb config files from /etc/samba/smb.conf\nLoaded services file OK.\n"}

	if _, err := sambashares.EffectiveParameter(context.Background(), runner, "log file"); err == nil {
		t.Fatal("EffectiveParameter() error = nil, want missing-parameter error")
	}
}

type shareConfigPathRunner struct {
	output string
}

func (r shareConfigPathRunner) Execute(_ context.Context, command, _ string) (string, error) {
	if strings.Contains(command, "config file") {
		return r.output, nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func TestEffectiveParameterNormalizesBackslashes(t *testing.T) {
	runner := shareParameterRunner{output: "log file = \\var\\log\\samba\\log.%m\n"}

	got, err := sambashares.EffectiveParameter(context.Background(), runner, "log file")
	if err != nil {
		t.Fatalf("EffectiveParameter() error = %v", err)
	}
	if got != "/var/log/samba/log.%m" {
		t.Fatalf("EffectiveParameter() = %q, want normalized forward-slash path", got)
	}
}

func TestConfigPathNormalizesBackslashes(t *testing.T) {
	runner := shareConfigPathRunner{output: "Load smb config files from \\etc\\samba\\smb.conf\n"}

	got, err := sambashares.ConfigPath(context.Background(), runner)
	if err != nil {
		t.Fatalf("ConfigPath() error = %v", err)
	}
	if got != "/etc/samba/smb.conf" {
		t.Fatalf("ConfigPath() = %q, want normalized forward-slash path", got)
	}
}

type shareReloadRunner struct {
	commands []string
	succeed  string
}

func (r *shareReloadRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.commands = append(r.commands, command)
	if command == r.succeed {
		return "", nil
	}
	return "", fmt.Errorf("failed: %s", command)
}

func TestReloadSambaFallsBackToSmbdService(t *testing.T) {
	runner := &shareReloadRunner{succeed: "systemctl reload smbd"}
	if err := sambashares.ReloadSamba(context.Background(), runner); err != nil {
		t.Fatalf("ReloadSamba() error = %v", err)
	}
	if len(runner.commands) != 2 || runner.commands[0] != "smbcontrol all reload-config" || runner.commands[1] != "systemctl reload smbd" {
		t.Fatalf("commands = %v, want smbcontrol then systemctl reload smbd", runner.commands)
	}
}
