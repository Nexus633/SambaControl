package sambalogs

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Runner executes a read-only remote command on the Samba host.
type Runner interface {
	Execute(ctx context.Context, command, stdin string) (string, error)
}

// Result contains the fetched Samba log lines along with source and truncation info.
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
	return fetch(ctx, runner, lines, "")
}

// FetchWithLogFile also uses the configured log file. A path containing %m is
// treated as a per-client log directory pattern; all matching files are read.
func FetchWithLogFile(ctx context.Context, runner Runner, lines int, logFile string) (Result, error) {
	if strings.TrimSpace(logFile) == "" {
		return Fetch(ctx, runner, lines)
	}
	return fetch(ctx, runner, lines, logFile)
}

func fetch(ctx context.Context, runner Runner, lines int, logFile string) (Result, error) {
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
	sources := make([]source, 0, 4)
	if logFile != "" {
		normalizedLog := strings.ReplaceAll(logFile, "\\", "/")
		if strings.Contains(normalizedLog, "%m") {
			directory := path.Dir(normalizedLog)
			pattern := strings.ReplaceAll(path.Base(normalizedLog), "%m", "*")
			sources = append(sources, source{
				name: logFile + " (per client)",
				cmd: fmt.Sprintf("find %s -maxdepth 1 -type f -name %s -exec tail -n %d {} + 2>&1 | tail -n %d",
					shellQuoteLog(directory), shellQuoteLog(pattern), lines, lines),
			})
		} else {
			sources = append(sources, source{
				name: logFile,
				cmd:  fmt.Sprintf("tail -n %d %s 2>&1", lines, shellQuoteLog(normalizedLog)),
			})
		}
	}
	sources = append(sources,
		source{"systemd-journald", fmt.Sprintf("journalctl -u smbd -u nmbd --no-pager -n %d --output=short-iso 2>&1", lines)},
		source{"/var/log/samba/log.smbd", fmt.Sprintf("tail -n %d /var/log/samba/log.smbd 2>&1", lines)},
	)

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

func shellQuoteLog(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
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
