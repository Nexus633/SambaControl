package sambashares

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

type parameterRunner struct {
	output string
}

func (r parameterRunner) Execute(_ context.Context, command, _ string) (string, error) {
	if strings.Contains(command, "--parameter-name") && strings.Contains(command, "log file") {
		return r.output, nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func TestEffectiveParameterExtractsValueWithoutBanner(t *testing.T) {
	runner := parameterRunner{output: "Load smb config files from /etc/samba/smb.conf\nlog file = /var/log/samba/log.%m\n"}

	got, err := EffectiveParameter(context.Background(), runner, "log file")
	if err != nil {
		t.Fatalf("EffectiveParameter() error = %v", err)
	}
	if got != "/var/log/samba/log.%m" {
		t.Fatalf("EffectiveParameter() = %q, want only the parameter value", got)
	}
}

func TestEffectiveParameterMissing(t *testing.T) {
	runner := parameterRunner{output: "Load smb config files from /etc/samba/smb.conf\nLoaded services file OK.\n"}

	if _, err := EffectiveParameter(context.Background(), runner, "log file"); err == nil {
		t.Fatal("EffectiveParameter() error = nil, want missing-parameter error")
	}
}

type configPathRunner struct {
	output string
}

func (r configPathRunner) Execute(_ context.Context, command, _ string) (string, error) {
	if strings.Contains(command, "config file") {
		return r.output, nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func TestEffectiveParameterNormalizesBackslashes(t *testing.T) {
	runner := parameterRunner{output: "log file = \\var\\log\\samba\\log.%m\n"}

	got, err := EffectiveParameter(context.Background(), runner, "log file")
	if err != nil {
		t.Fatalf("EffectiveParameter() error = %v", err)
	}
	if got != "/var/log/samba/log.%m" {
		t.Fatalf("EffectiveParameter() = %q, want normalized forward-slash path", got)
	}
}

func TestConfigPathNormalizesBackslashes(t *testing.T) {
	runner := configPathRunner{output: "Load smb config files from \\etc\\samba\\smb.conf\n"}

	got, err := configPath(context.Background(), runner)
	if err != nil {
		t.Fatalf("configPath() error = %v", err)
	}
	if got != "/etc/samba/smb.conf" {
		t.Fatalf("configPath() = %q, want normalized forward-slash path", got)
	}
}
