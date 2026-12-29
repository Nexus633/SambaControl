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
	Source            string   `json:"source"`
	SourceKind        string   `json:"sourceKind,omitempty"`
	Entries           []string `json:"entries"`
	Truncated         bool     `json:"truncated"`
	ClientFiles       []string `json:"clientFiles,omitempty"`
	EmptyClientFiles  []string `json:"emptyClientFiles,omitempty"`
	ConfiguredLogFile string   `json:"configuredLogFile,omitempty"`
	Warning           string   `json:"warning,omitempty"`
}

type sourceCmd struct {
	name string
	kind string
	cmd  string
}

var ansiPattern = regexp.MustCompile("\x1b\\[[0-?]*[ -/]*[@-~]")

// Fetch reads the recent Samba service logs, preferring journald and falling
// back to log.smbd on hosts without systemd or without journal access.
func Fetch(ctx context.Context, runner Runner, lines int) (Result, error) {
	return FetchWithOptions(ctx, runner, Options{Lines: lines, Source: SourceAuto})
}

// FetchWithLogFile also uses the configured log file. A path containing %m is
// treated as a per-client log directory pattern; all matching files are read.
func FetchWithLogFile(ctx context.Context, runner Runner, lines int, logFile string) (Result, error) {
	return FetchWithOptions(ctx, runner, Options{Lines: lines, LogFile: logFile, Source: SourceAuto})
}

// FetchWithOptions reads Samba logs from the selected source (auto, journald,
// smbd, or client) and discovers available per-client log files.
func FetchWithOptions(ctx context.Context, runner Runner, opts Options) (Result, error) {
	if runner == nil {
		return Result{}, fmt.Errorf("log runner is unavailable")
	}
	source, err := ValidateSource(opts.Source)
	if err != nil {
		return Result{}, err
	}
	clientFile := strings.TrimSpace(opts.ClientFile)
	if clientFile != "" {
		if err := ValidateClientLogName(clientFile); err != nil {
			return Result{}, err
		}
	}
	lines := clampLogLines(opts.Lines)
	logFile := strings.TrimSpace(opts.LogFile)
	clientFiles, emptyClientFiles := DiscoverClientFiles(ctx, runner, logFile)
	candidates := buildSourceCommands(lines, logFile, source, clientFile)

	var lastError string
	for _, item := range candidates {
		output, err := runner.Execute(ctx, item.cmd, "")
		if err != nil {
			lastError = sanitize(err.Error())
			continue
		}
		output = strings.TrimSpace(output)
		if isEmptyLogOutput(output) {
			lastError = "no Samba log entries found"
			continue
		}
		entries, truncated := parseEntries(output, lines)
		if len(entries) == 0 {
			lastError = "no readable Samba log entries"
			continue
		}
		return Result{
			Source:            item.name,
			SourceKind:        item.kind,
			Entries:           entries,
			Truncated:         truncated,
			ClientFiles:       clientFiles,
			EmptyClientFiles:  emptyClientFiles,
			ConfiguredLogFile: logFile,
		}, nil
	}
	if source == SourceClient {
		lastError = "client-logs-empty"
	} else if lastError == "" {
		lastError = "no Samba logs available"
	}
	return Result{
		Source:            "unavailable",
		SourceKind:        source,
		Entries:           []string{},
		ClientFiles:       clientFiles,
		EmptyClientFiles:  emptyClientFiles,
		ConfiguredLogFile: logFile,
		Warning:           lastError,
	}, nil
}

func clampLogLines(lines int) int {
	if lines < 1 {
		return 200
	}
	if lines > 2000 {
		return 2000
	}
	return lines
}

func buildSourceCommands(lines int, logFile, source, clientFile string) []sourceCmd {
	normalizedLog := strings.ReplaceAll(logFile, "\\", "/")
	dir, pattern, hasConfiguredPercentM := clientLogPattern(logFile)

	switch source {
	case SourceJournald:
		return []sourceCmd{{name: "systemd-journald", kind: SourceJournald, cmd: journaldCommand(lines)}}
	case SourceSmbd:
		cmds := make([]sourceCmd, 0, 3)
		if normalizedLog != "" && !strings.Contains(normalizedLog, "%m") &&
			normalizedLog != "/var/log/samba/log.smbd" && normalizedLog != "/var/log/samba/log.smb" {
			cmds = append(cmds, sourceCmd{
				name: logFile,
				kind: SourceSmbd,
				cmd:  fmt.Sprintf("tail -n %d %s 2>&1", lines, shellQuoteLog(normalizedLog)),
			})
		}
		cmds = append(cmds,
			sourceCmd{name: "/var/log/samba/log.smbd", kind: SourceSmbd, cmd: fmt.Sprintf("tail -n %d /var/log/samba/log.smbd 2>&1", lines)},
			sourceCmd{name: "/var/log/samba/log.smb", kind: SourceSmbd, cmd: fmt.Sprintf("tail -n %d /var/log/samba/log.smb 2>&1", lines)},
			sourceCmd{name: "/var/log/samba/log.", kind: SourceSmbd, cmd: fmt.Sprintf("tail -n %d /var/log/samba/log. 2>&1", lines)},
		)
		return cmds
	case SourceClient:
		if clientFile != "" {
			target := path.Join(dir, clientFile)
			return []sourceCmd{{
				name: target,
				kind: SourceClient,
				cmd:  fmt.Sprintf("tail -n %d %s 2>&1", lines, shellQuoteLog(target)),
			}}
		}
		label := "/var/log/samba/log.%m (per client)"
		if hasConfiguredPercentM {
			label = logFile + " (per client)"
		}
		return []sourceCmd{{
			name: label,
			kind: SourceClient,
			cmd:  clientFindCommand(dir, pattern, lines),
		}}
	default:
		cmds := make([]sourceCmd, 0, 5)
		if normalizedLog != "" {
			if hasConfiguredPercentM {
				cmds = append(cmds, sourceCmd{
					name: logFile + " (per client)",
					kind: SourceClient,
					cmd:  clientFindCommand(dir, pattern, lines),
				})
			} else {
				cmds = append(cmds, sourceCmd{
					name: logFile,
					kind: "configured",
					cmd:  fmt.Sprintf("tail -n %d %s 2>&1", lines, shellQuoteLog(normalizedLog)),
				})
			}
		}
		cmds = append(cmds,
			sourceCmd{name: "systemd-journald", kind: SourceJournald, cmd: journaldCommand(lines)},
			sourceCmd{name: "/var/log/samba/log.smbd", kind: SourceSmbd, cmd: fmt.Sprintf("tail -n %d /var/log/samba/log.smbd 2>&1", lines)},
			sourceCmd{name: "/var/log/samba/log.smb", kind: SourceSmbd, cmd: fmt.Sprintf("tail -n %d /var/log/samba/log.smb 2>&1", lines)},
		)
		if !hasConfiguredPercentM {
			cmds = append(cmds, sourceCmd{
				name: "/var/log/samba/log.%m (per client)",
				kind: SourceClient,
				cmd:  clientFindCommand("/var/log/samba", "log.*", lines),
			})
		}
		return cmds
	}
}

func isEmptyLogOutput(output string) bool {
	if output == "" {
		return true
	}
	return strings.Contains(output, "No journal files were found") ||
		strings.Contains(output, "No entries") ||
		strings.Contains(output, "cannot open") ||
		strings.Contains(output, "No such file or directory")
}

func parseEntries(output string, limit int) ([]string, bool) {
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
	return entries, truncated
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
