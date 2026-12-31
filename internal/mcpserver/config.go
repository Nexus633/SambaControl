package mcpserver

import (
	"fmt"
	"runtime"
	"strings"
	"time"
)

// DefaultIdleTimeout disconnects idle MCP SSH sessions after 30 minutes of inactivity.
const (
	DefaultIdleTimeout = 30 * time.Minute
	minIdleTimeout     = 1 * time.Minute
	maxIdleTimeout     = 24 * time.Hour
)

// ConfirmMode controls how Tier 2 (security-critical) actions are confirmed.
type ConfirmMode string

const (
	// ConfirmDialog shows a native desktop confirmation prompt (Windows default).
	ConfirmDialog ConfirmMode = "dialog"
	// ConfirmChat uses a 2-step preview + single-use confirmToken flow.
	ConfirmChat ConfirmMode = "chat"
)

// Config holds parsed CLI flags for `SambaControl mcp`.
type Config struct {
	AllowWrite  bool
	ConfirmMode ConfirmMode
	DataDir     string
	IdleTimeout time.Duration
	ShowHelp    bool
	ShowVersion bool
}

// DefaultConfirmMode returns ConfirmDialog on Windows and ConfirmChat elsewhere.
func DefaultConfirmMode() ConfirmMode {
	if runtime.GOOS == "windows" {
		return ConfirmDialog
	}
	return ConfirmChat
}

// ParseArgs parses CLI flags passed after the `mcp` subcommand.
func ParseArgs(args []string) (Config, error) {
	cfg := Config{
		ConfirmMode: DefaultConfirmMode(),
		IdleTimeout: DefaultIdleTimeout,
	}
	for i := 0; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		if arg == "" {
			continue
		}
		switch {
		case arg == "-h" || arg == "--help":
			cfg.ShowHelp = true
		case arg == "-v" || arg == "--version":
			cfg.ShowVersion = true
		case arg == "--allow-write":
			cfg.AllowWrite = true
		case arg == "--confirm":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("--confirm requires a value (dialog or chat)")
			}
			i++
			mode, err := parseConfirmMode(args[i])
			if err != nil {
				return cfg, err
			}
			cfg.ConfirmMode = mode
		case strings.HasPrefix(arg, "--confirm="):
			mode, err := parseConfirmMode(strings.TrimPrefix(arg, "--confirm="))
			if err != nil {
				return cfg, err
			}
			cfg.ConfirmMode = mode
		case arg == "--data-dir":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("--data-dir requires a directory path")
			}
			i++
			cfg.DataDir = strings.TrimSpace(args[i])
			if cfg.DataDir == "" {
				return cfg, fmt.Errorf("--data-dir cannot be empty")
			}
		case strings.HasPrefix(arg, "--data-dir="):
			cfg.DataDir = strings.TrimSpace(strings.TrimPrefix(arg, "--data-dir="))
			if cfg.DataDir == "" {
				return cfg, fmt.Errorf("--data-dir cannot be empty")
			}
		case arg == "--idle-timeout":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("--idle-timeout requires a duration (e.g. 30m)")
			}
			i++
			d, err := parseIdleTimeout(args[i])
			if err != nil {
				return cfg, err
			}
			cfg.IdleTimeout = d
		case strings.HasPrefix(arg, "--idle-timeout="):
			d, err := parseIdleTimeout(strings.TrimPrefix(arg, "--idle-timeout="))
			if err != nil {
				return cfg, err
			}
			cfg.IdleTimeout = d
		default:
			return cfg, fmt.Errorf("unknown flag: %s", arg)
		}
	}
	return cfg, nil
}

func parseConfirmMode(raw string) (ConfirmMode, error) {
	switch ConfirmMode(strings.ToLower(strings.TrimSpace(raw))) {
	case ConfirmDialog:
		return ConfirmDialog, nil
	case ConfirmChat:
		return ConfirmChat, nil
	default:
		return "", fmt.Errorf("invalid --confirm mode %q (expected dialog or chat)", raw)
	}
}

func parseIdleTimeout(raw string) (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || d < minIdleTimeout || d > maxIdleTimeout {
		return 0, fmt.Errorf("invalid --idle-timeout %q (expected duration between 1m and 24h)", raw)
	}
	return d, nil
}

// UsageText returns the CLI help text for `SambaControl mcp`.
func UsageText() string {
	return `Samba Control Embedded MCP Server (stdio JSON-RPC 2.0)

Usage:
  SambaControl.exe mcp [flags]

Flags:
  --allow-write          Enable Tier 1 & Tier 2 write/control tools (default: read-only Tier 0)
  --confirm=dialog|chat  Confirmation mode for Tier 2 critical actions (default: dialog on Windows, chat otherwise)
  --idle-timeout <dur>   Auto-disconnect idle MCP SSH sessions (1m-24h, default: 30m)
  --data-dir <path>      Override Samba Control data directory (same as SAMBA_CONTROL_HOME)
  -h, --help             Show this help and exit
  -v, --version          Show version and exit

Security Environment Variables (never pass secrets as MCP tool arguments):
  SAMBACONTROL_SSH_PASSWORD          SSH password for password-based server connections
  SAMBACONTROL_SSH_KEY_PASSPHRASE    Passphrase for encrypted private SSH keys
  SAMBACONTROL_SUDO_PASSWORD         Sudo password for non-root SSH administration
  SAMBACONTROL_*                     Any custom env var starting with SAMBACONTROL_ (for passwordEnv)
`
}
