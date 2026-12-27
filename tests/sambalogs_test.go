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
		"journalctl -u smbd -u nmbd --no-pager -n 100 --output=short-iso 2>&1": {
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
		"journalctl -u smbd -u nmbd --no-pager -n 100 --output=short-iso 2>&1": {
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
	if len(runner.commands) == 0 {
		t.Fatal("no log command was executed")
	}
	if !strings.Contains(runner.commands[0], "'/var/log/samba'") || strings.Contains(runner.commands[0], `\var\log\samba`) {
		t.Fatalf("first command did not use POSIX path: %q", runner.commands[0])
	}
	if !strings.Contains(runner.commands[0], "find") || !strings.Contains(runner.commands[0], "log.*") || !strings.Contains(runner.commands[0], "tail") {
		t.Fatalf("first command does not read the per-client log directory: %q", runner.commands[0])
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
		"journalctl -u smbd -u nmbd --no-pager -n 100 --output=short-iso 2>&1": {err: context.DeadlineExceeded},
		"tail -n 100 /var/log/samba/log.smbd 2>&1":                             {err: context.DeadlineExceeded},
	}}
	result, err := sambalogs.Fetch(context.Background(), runner, 100)
	if err != nil {
		t.Fatalf("Fetch() error = %v, want result with warning", err)
	}
	if result.Source != "unavailable" || len(result.Entries) != 0 || result.Warning == "" {
		t.Fatalf("result = %#v, want unavailable with warning", result)
	}
}
