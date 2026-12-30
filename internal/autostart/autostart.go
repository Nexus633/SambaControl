// Package autostart manages user-scoped Windows startup registration.
package autostart

import (
	"fmt"
	"strings"
)

const (
	// RegistryValueName is the HKCU Run value name used by Samba Control.
	RegistryValueName = "SambaControl"
	// AutostartArg is passed when Windows launches the application at sign-in.
	AutostartArg = "--autostart"
	// MinimizedArg forces the application to start hidden in the system tray.
	MinimizedArg = "--minimized"
)

// Manager reads and updates the user's autostart registration.
type Manager interface {
	IsEnabled() (bool, error)
	SetEnabled(enabled bool, exePath string) error
}

// BuildCommand formats the quoted executable command written to HKCU Run.
func BuildCommand(exePath string) (string, error) {
	cleaned := strings.TrimSpace(exePath)
	if cleaned == "" {
		return "", fmt.Errorf("executable path is required")
	}
	if strings.ContainsAny(cleaned, "\r\n\x00\"") {
		return "", fmt.Errorf("executable path contains invalid characters")
	}
	return fmt.Sprintf(`"%s" %s`, cleaned, AutostartArg), nil
}

// HasFlag reports whether flag is present in args (case-insensitive).
func HasFlag(args []string, flag string) bool {
	target := strings.TrimSpace(flag)
	if target == "" {
		return false
	}
	for _, arg := range args {
		if strings.EqualFold(strings.TrimSpace(arg), target) {
			return true
		}
	}
	return false
}

// ShouldStartHidden reports whether the desktop window should start hidden in
// the system tray (when launched via Windows autostart or --minimized).
func ShouldStartHidden(args []string) bool {
	return HasFlag(args, AutostartArg) || HasFlag(args, MinimizedArg)
}
