package hostprobe

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

const (
	// PrivilegeRoot indicates an SSH session running directly as root (uid 0).
	PrivilegeRoot = "root"
	// PrivilegeSudoNoPasswd indicates non-root SSH with passwordless sudo.
	PrivilegeSudoNoPasswd = "sudo-nopasswd"
	// PrivilegeSudoPassword indicates non-root SSH with verified sudo password.
	PrivilegeSudoPassword = "sudo-password"
	// PrivilegeSudoPasswordRequired indicates non-root SSH that requires a sudo password.
	PrivilegeSudoPasswordRequired = "sudo-password-required"
	// PrivilegeSudoUnavailable indicates non-root SSH without usable sudo access.
	PrivilegeSudoUnavailable = "sudo-unavailable"
)

// ExecuteRunner runs remote commands with optional stdin.
type ExecuteRunner interface {
	Execute(ctx context.Context, command, stdin string) (string, error)
}

// PrivilegeModeProvider optionally exposes the detected privilege mode of a runner.
type PrivilegeModeProvider interface {
	PrivilegeMode() string
}

// PrivilegeMode returns the privilege mode detected for this SSH runner.
func (r *SSHRunner) PrivilegeMode() string {
	if r == nil {
		return ""
	}
	return r.privilegeMode
}

// ShellQuote wraps value in POSIX single quotes for safe shell interpolation.
func ShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

// BuildSudoNoPassCommand wraps command for non-interactive sudo execution.
func BuildSudoNoPassCommand(command string) string {
	return `sudo -n -- env PATH="/usr/sbin:/sbin:$PATH" sh -c ` + ShellQuote(command)
}

// BuildSudoPasswordCommand wraps command for password-authenticated sudo execution.
// Using -k forces sudo to ignore any cached timestamp and always consume exactly
// the first stdin line (the password), passing any remaining stdin to command.
func BuildSudoPasswordCommand(command string, _ bool) string {
	return `sudo -k -S -p '' -- env PATH="/usr/sbin:/sbin:$PATH" sh -c ` + ShellQuote(command)
}

// ValidateSudoPassword checks that a session sudo password is non-empty and free of control chars.
func ValidateSudoPassword(password string) error {
	if password == "" {
		return fmt.Errorf("password is required")
	}
	if len(password) > 256 {
		return fmt.Errorf("password is too long")
	}
	if strings.ContainsAny(password, "\r\n\x00") {
		return fmt.Errorf("Passwort darf keine Zeilenumbrüche oder Nullbytes enthalten")
	}
	return nil
}

// RedactSudoSecret scrubs non-empty secret substrings from output or error messages.
func RedactSudoSecret(value, secret string) string {
	if secret == "" {
		return value
	}
	return strings.ReplaceAll(value, secret, "***")
}

// IsSudoPasswordRequiredError reports whether sudo failed because a password is needed.
func IsSudoPasswordRequiredError(output string) bool {
	lower := strings.ToLower(output)
	for _, marker := range []string{
		"a password is required",
		"password is required",
		"no tty present",
		"a terminal is required to read the password",
		"passwort ist erforderlich",
		"kein tty vorhanden",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// IsSudoDeniedError reports whether the user is not permitted to use sudo.
func IsSudoDeniedError(output string) bool {
	lower := strings.ToLower(output)
	for _, marker := range []string{
		"not in the sudoers file",
		"may not run sudo",
		"is not allowed to execute",
		"darf",
		"nicht als root ausführen",
		"nicht in der datei sudoers",
	} {
		if strings.Contains(lower, marker) {
			if marker == "darf" && !strings.Contains(lower, "nicht") {
				continue
			}
			return true
		}
	}
	return false
}

func isSudoInvalidPasswordError(output string) bool {
	lower := strings.ToLower(output)
	for _, marker := range []string{
		"incorrect password",
		"sorry, try again",
		"authentication failure",
		"falsches passwort",
		"passwort",
		"versuchen sie es erneut",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

const privilegeProbeScript = `uid=$(id -u 2>/dev/null)
printf 'UID=%s\n' "$uid"
if [ "$uid" = "0" ]; then exit 0; fi
sudo_bin=$(command -v sudo 2>/dev/null || true)
printf 'SUDO=%s\n' "$sudo_bin"
if [ -z "$sudo_bin" ]; then exit 0; fi
nopass_out=$(sudo -n true 2>&1)
nopass_rc=$?
printf 'NOPASS_RC=%d\n' "$nopass_rc"
printf 'NOPASS_OUT=%s\n' "$nopass_out"`

// ParsePrivilegeProbeOutput classifies privilege mode from privilegeProbeScript output.
func ParsePrivilegeProbeOutput(output string) string {
	var uid, sudoBin, nopassRC string
	var nopassOutLines []string
	inOut := false
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "UID="):
			uid = strings.TrimSpace(strings.TrimPrefix(line, "UID="))
			inOut = false
		case strings.HasPrefix(line, "SUDO="):
			sudoBin = strings.TrimSpace(strings.TrimPrefix(line, "SUDO="))
			inOut = false
		case strings.HasPrefix(line, "NOPASS_RC="):
			nopassRC = strings.TrimSpace(strings.TrimPrefix(line, "NOPASS_RC="))
			inOut = false
		case strings.HasPrefix(line, "NOPASS_OUT="):
			nopassOutLines = append(nopassOutLines, strings.TrimPrefix(line, "NOPASS_OUT="))
			inOut = true
		case inOut:
			nopassOutLines = append(nopassOutLines, line)
		}
	}
	if uid == "0" {
		return PrivilegeRoot
	}
	if sudoBin == "" {
		return PrivilegeSudoUnavailable
	}
	if nopassRC == "0" {
		return PrivilegeSudoNoPasswd
	}
	if IsSudoDeniedError(strings.Join(nopassOutLines, "\n")) {
		return PrivilegeSudoUnavailable
	}
	return PrivilegeSudoPasswordRequired
}

// DetectPrivilegeBase checks root, sudo availability, and passwordless sudo in one SSH call.
func DetectPrivilegeBase(ctx context.Context, raw ExecuteRunner) string {
	if raw == nil {
		return PrivilegeSudoUnavailable
	}
	out, err := raw.Execute(ctx, privilegeProbeScript, "")
	if strings.TrimSpace(out) != "" {
		return ParsePrivilegeProbeOutput(out)
	}
	if err != nil {
		return PrivilegeSudoUnavailable
	}
	return PrivilegeSudoUnavailable
}

// DetectPrivilegeSSH detects privilege mode in 1 SSH call (plus 1 if sudoPassword must be verified).
func DetectPrivilegeSSH(ctx context.Context, client *ssh.Client, sudoPassword string) string {
	raw := NewSSHRunner(client)
	mode := DetectPrivilegeBase(ctx, raw)
	if mode != PrivilegeSudoPasswordRequired || sudoPassword == "" {
		return mode
	}
	if verifyErr := VerifySudoPassword(ctx, raw, sudoPassword); verifyErr == nil {
		return PrivilegeSudoPassword
	} else if verifyErr.Error() == PrivilegeSudoUnavailable {
		return PrivilegeSudoUnavailable
	}
	return PrivilegeSudoPasswordRequired
}

// DetectPrivilege checks whether the connected SSH user is root or can elevate via sudo.
func DetectPrivilege(ctx context.Context, raw ExecuteRunner, sudoPassword string) string {
	if raw == nil {
		return PrivilegeSudoUnavailable
	}
	if uid, err := raw.Execute(ctx, "id -u", ""); err == nil && strings.TrimSpace(uid) == "0" {
		return PrivilegeRoot
	}
	if path, err := raw.Execute(ctx, "command -v sudo", ""); err != nil || strings.TrimSpace(path) == "" {
		return PrivilegeSudoUnavailable
	}
	out, err := raw.Execute(ctx, "sudo -n true", "")
	if err == nil {
		return PrivilegeSudoNoPasswd
	}
	combined := out
	if err != nil {
		combined += " " + err.Error()
	}
	if IsSudoDeniedError(combined) {
		return PrivilegeSudoUnavailable
	}
	if sudoPassword != "" {
		if verifyErr := VerifySudoPassword(ctx, raw, sudoPassword); verifyErr == nil {
			return PrivilegeSudoPassword
		} else if verifyErr.Error() == PrivilegeSudoUnavailable {
			return PrivilegeSudoUnavailable
		}
	}
	return PrivilegeSudoPasswordRequired
}

// VerifySudoPassword validates password against sudo on the remote host without caching it on disk.
func VerifySudoPassword(ctx context.Context, raw ExecuteRunner, password string) error {
	if err := ValidateSudoPassword(password); err != nil {
		return err
	}
	if raw == nil {
		return fmt.Errorf("SSH client is unavailable")
	}
	out, err := raw.Execute(ctx, "sudo -k -S -p '' -v", password+"\n")
	if err == nil {
		return nil
	}
	combined := RedactSudoSecret(out+" "+err.Error(), password)
	if IsSudoDeniedError(combined) {
		return fmt.Errorf(PrivilegeSudoUnavailable)
	}
	return fmt.Errorf("sudo-password-invalid")
}
