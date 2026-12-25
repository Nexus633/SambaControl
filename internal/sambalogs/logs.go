package sambalogs

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

type Runner interface {
	Execute(ctx context.Context, command, stdin string) (string, error)
}

type Result struct {
	Source    string   `json:"source"`
	Entries   []string `json:"entries"`
	Truncated bool     `json:"truncated"`
	Warning   string   `json:"warning,omitempty"`
}

var ansiPattern = regexp.MustCompile("\x1b\\[[0-?]*[ -/]*[@-~]")

// Fetch reads the recent Samba service logs, preferring journald and falling
// back to log.smbd on hosts without systemd or without journal access.
func Fetch(ctx context.Context, runner Runner, lines int) (Result, error) {
	if lines < 1 {
		lines = 200
	}
	if lines > 2000 {
		lines = 2000
	}

	type source struct {
		name string
		cmd  string
	}
	sources := []source{
		{"systemd-journald", fmt.Sprintf("journalctl -u smbd -u nmbd --no-pager -n %d --output=short-iso 2>&1", lines)},
		{"/var/log/samba/log.smbd", fmt.Sprintf("tail -n %d /var/log/samba/log.smbd 2>&1", lines)},
	}

	var lastError string
	for _, item := range sources {
		output, err := runner.Execute(ctx, item.cmd, "")
		if err != nil {
			lastError = sanitize(err.Error())
			continue
		}
		output = strings.TrimSpace(output)
		if output == "" || strings.Contains(output, "No journal files were found") || strings.Contains(output, "No entries") {
			lastError = "no Samba log entries found"
			continue
		}
		entries := parseEntries(output, lines)
		if len(entries) == 0 {
			lastError = "no readable Samba log entries"
			continue
		}
		return Result{Source: item.name, Entries: entries}, nil
	}
	if lastError == "" {
		lastError = "no Samba logs available"
	}
	return Result{Source: "unavailable", Entries: []string{}, Warning: lastError}, nil
}

func parseEntries(output string, limit int) []string {
	lines := strings.Split(output, "\n")
	entries := make([]string, 0, len(lines))
	truncated := false
	for _, raw := range lines {
		line := sanitize(raw)
		if line == "" {
			continue
		}
		if len(entries) >= limit {
			truncated = true
			break
		}
		entries = append(entries, line)
	}
	if truncated {
		entries = append(entries, fmt.Sprintf("... output truncated after %d lines", limit))
	}
	if entries == nil {
		entries = []string{}
	}
	return entries
}

func sanitize(value string) string {
	value = ansiPattern.ReplaceAllString(value, "")
	value = strings.Map(func(r rune) rune {
		if r == '\r' || r == '\t' || r == '\n' {
			return r
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, value)
	value = strings.TrimSpace(value)
	if len(value) > 2000 {
		value = value[:2000] + "..."
	}
	return value
}
