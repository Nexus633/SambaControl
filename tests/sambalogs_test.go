package tests

import (
	"context"
	"strings"
	"testing"

	"SambaClient/internal/sambalogs"
)

type fakeRunner struct {
	commands map[string]fakeResult
}

type fakeResult struct {
	output string
	err    error
}

func (r fakeRunner) Execute(_ context.Context, command, _ string) (string, error) {
	result, ok := r.commands[command]
	if !ok {
		return "", context.DeadlineExceeded
	}
	return result.output, result.err
}

func TestSambaLogsPreferJournaldAndSanitize(t *testing.T) {
	runner := fakeRunner{commands: map[string]fakeResult{
		"journalctl -u smbd -u nmbd -u smb -u nmb --no-pager -n 100 --output=short-iso 2>&1": {
			output: "\x1b[31m2026-12-25INFO samba test\x1b[0m\nsecond line\n",
		},
	}}
	result, err := sambalogs.Fetch(context.Background(), runner, 100)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if result.Source != "systemd-journald" {
		t.Fatalf("Source = %q, want systemd-journald", result.Source)
	}
	if len(result.Entries) != 2 {
		t.Fatalf("Entries = %#v, want two sanitized lines", result.Entries)
	}
	if result.Entries[0] == "\x1b[31m2026-12-25INFO samba test\x1b[0m" {
		t.Fatalf("ANSI escape still present: %q", result.Entries[0])
	}
}

func TestSambaLogsFallbackToSambaLogFile(t *testing.T) {
	runner := fakeRunner{commands: map[string]fakeResult{
		"journalctl -u smbd -u nmbd -u smb -u nmb --no-pager -n 100 --output=short-iso 2>&1": {
			output: "No journal files were found.",
		},
		"tail -n 100 /var/log/samba/log.smbd 2>&1": {output: "smbd started\n"},
	}}
	result, err := sambalogs.Fetch(context.Background(), runner, 100)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if result.Source != "/var/log/samba/log.smbd" {
		t.Fatalf("Source = %q, want log.smbd fallback", result.Source)
	}
	if len(result.Entries) != 1 || result.Entries[0] != "smbd started" {
		t.Fatalf("Entries = %#v, want smbd started", result.Entries)
	}
}

func TestSambaLogsUsesConfiguredLogFile(t *testing.T) {
	runner := fakeRunner{commands: map[string]fakeResult{
		"tail -n 100 '/var/log/samba/log.custom' 2>&1": {output: "custom log\n"},
	}}
	result, err := sambalogs.FetchWithLogFile(context.Background(), runner, 100, "/var/log/samba/log.custom")
	if err != nil {
		t.Fatalf("FetchWithLogFile() error = %v", err)
	}
	if result.Source != "/var/log/samba/log.custom" {
		t.Fatalf("Source = %q, want configured log file", result.Source)
	}
	if len(result.Entries) != 1 || result.Entries[0] != "custom log" {
		t.Fatalf("Entries = %#v, want custom log", result.Entries)
	}
}

type recordingRunner struct {
	commands []string
}

func (r *recordingRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.commands = append(r.commands, command)
	return "client log\n", nil
}

func TestSambaLogsExpandsPercentMToClientLogs(t *testing.T) {
	runner := &recordingRunner{}
	result, err := sambalogs.FetchWithLogFile(context.Background(), runner, 100, "/var/log/samba/log.%m")
	if err != nil {
		t.Fatalf("FetchWithLogFile() error = %v", err)
	}
	if len(runner.commands) < 2 {
		t.Fatalf("expected discovery and log commands, got %v", runner.commands)
	}
	logCmd := runner.commands[1]
	if !strings.Contains(logCmd, "'/var/log/samba'") || strings.Contains(logCmd, `\var\log\samba`) {
		t.Fatalf("log command did not use POSIX path: %q", logCmd)
	}
	if !strings.Contains(logCmd, "find") || !strings.Contains(logCmd, "log.*") || !strings.Contains(logCmd, "tail") {
		t.Fatalf("log command does not read the per-client log directory: %q", logCmd)
	}
	if !strings.Contains(result.Source, "log.%m") {
		t.Fatalf("Source = %q, want configured per-client log pattern", result.Source)
	}
	if len(result.Entries) != 1 || result.Entries[0] != "client log" {
		t.Fatalf("Entries = %#v, want client log", result.Entries)
	}
}

func TestSambaLogsReturnWarningWhenUnavailable(t *testing.T) {
	runner := fakeRunner{commands: map[string]fakeResult{
		"journalctl -u smbd -u nmbd -u smb -u nmb --no-pager -n 100 --output=short-iso 2>&1": {err: context.DeadlineExceeded},
		"tail -n 100 /var/log/samba/log.smbd 2>&1":                                          {err: context.DeadlineExceeded},
	}}
	result, err := sambalogs.Fetch(context.Background(), runner, 100)
	if err != nil {
		t.Fatalf("Fetch() error = %v, want result with warning", err)
	}
	if result.Source != "unavailable" || len(result.Entries) != 0 || result.Warning == "" {
		t.Fatalf("result = %#v, want unavailable with warning", result)
	}
}

func TestSambaLogsSelectableSourcesAndClientDiscovery(t *testing.T) {
	const discoverCmd = "find '/var/log/samba' -maxdepth 1 -type f -name 'log.*' -exec sh -c 'for p; do [ -s \"$p\" ] && printf \"1:%s\\n\" \"$p\" || printf \"0:%s\\n\" \"$p\"; done' _ {} + 2>/dev/null"
	runner := fakeRunner{commands: map[string]fakeResult{
		discoverCmd: {
			output: "1:/var/log/samba/log.\n1:/var/log/samba/log.smbd\n1:/var/log/samba/log.nmbd\n1:/var/log/samba/log.rpcd_lsad\n1:/var/log/samba/log.samba-dcerpcd\n1:/var/log/samba/log.winbindd-idmap\n1:/var/log/samba/log.win11\n0:/var/log/samba/log.192.168.178.93\n1:/var/log/samba/log.win11.1\n1:/var/log/samba/log.old.gz\n",
		},
		"tail -n 100 /var/log/samba/log.smbd 2>&1": {
			output: "cannot open '/var/log/samba/log.smbd': No such file or directory",
		},
		"tail -n 100 /var/log/samba/log.smb 2>&1": {
			output: "smb daemon ready\n",
		},
		"tail -n 100 '/var/log/samba/log.win11' 2>&1": {
			output: "win11 connected\n",
		},
		"tail -n 100 '/var/log/samba/log.192.168.178.93' 2>&1": {
			output: "",
		},
	}}

	// SourceSmbd falls back from log.smbd to log.smb and discovers only real client files (non-empty first).
	smbdRes, err := sambalogs.FetchWithOptions(context.Background(), runner, sambalogs.Options{
		Lines:   100,
		LogFile: "/var/log/samba/log.%m",
		Source:  sambalogs.SourceSmbd,
	})
	if err != nil {
		t.Fatalf("FetchWithOptions(smbd) error = %v", err)
	}
	if smbdRes.Source != "/var/log/samba/log.smb" || len(smbdRes.Entries) != 1 || smbdRes.Entries[0] != "smb daemon ready" {
		t.Fatalf("smbd result = %+v", smbdRes)
	}
	if len(smbdRes.ClientFiles) != 2 || smbdRes.ClientFiles[0] != "log.win11" || smbdRes.ClientFiles[1] != "log.192.168.178.93" {
		t.Fatalf("ClientFiles = %#v, want [log.win11 log.192.168.178.93]", smbdRes.ClientFiles)
	}
	if len(smbdRes.EmptyClientFiles) != 1 || smbdRes.EmptyClientFiles[0] != "log.192.168.178.93" {
		t.Fatalf("EmptyClientFiles = %#v, want [log.192.168.178.93]", smbdRes.EmptyClientFiles)
	}

	// SourceClient with explicit ClientFile reads that file directly.
	clientRes, err := sambalogs.FetchWithOptions(context.Background(), runner, sambalogs.Options{
		Lines:      100,
		LogFile:    "/var/log/samba/log.%m",
		Source:     sambalogs.SourceClient,
		ClientFile: "log.win11",
	})
	if err != nil {
		t.Fatalf("FetchWithOptions(client) error = %v", err)
	}
	if clientRes.Source != "/var/log/samba/log.win11" || len(clientRes.Entries) != 1 || clientRes.Entries[0] != "win11 connected" {
		t.Fatalf("client result = %+v", clientRes)
	}

	// Empty client log returns client-logs-empty warning.
	emptyRes, err := sambalogs.FetchWithOptions(context.Background(), runner, sambalogs.Options{
		Lines:      100,
		LogFile:    "/var/log/samba/log.%m",
		Source:     sambalogs.SourceClient,
		ClientFile: "log.192.168.178.93",
	})
	if err != nil {
		t.Fatalf("FetchWithOptions(empty client) error = %v", err)
	}
	if emptyRes.Warning != "client-logs-empty" {
		t.Fatalf("emptyRes.Warning = %q, want client-logs-empty", emptyRes.Warning)
	}
}

func TestSambaLogsRejectsInvalidSourceAndUnsafeClientFile(t *testing.T) {
	runner := &recordingRunner{}
	if _, err := sambalogs.FetchWithOptions(context.Background(), runner, sambalogs.Options{Source: "evil"}); err == nil {
		t.Fatal("expected invalid source error")
	}
	for _, bad := range []string{"../etc/passwd", "sub/log.win11", "log;id", "a\\b"} {
		if _, err := sambalogs.FetchWithOptions(context.Background(), runner, sambalogs.Options{
			Source:     sambalogs.SourceClient,
			ClientFile: bad,
		}); err == nil {
			t.Fatalf("expected unsafe client file %q to fail", bad)
		}
	}
	if len(runner.commands) != 0 {
		t.Fatalf("expected 0 commands executed for invalid input, got %v", runner.commands)
	}
}
