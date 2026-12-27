package hostprobe

import (
	"bytes"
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

// NewSudoSSHRunner creates an SSHRunner that elevates commands with sudo when useSudo is true.
func NewSudoSSHRunner(client *ssh.Client, useSudo bool, getPassword func() string) *SSHRunner {
	return &SSHRunner{
		client:          client,
		useSudo:         useSudo,
		getSudoPassword: getPassword,
	}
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

func (r *SSHRunner) executeRaw(ctx context.Context, command, stdin string) (string, error) {
	stdout, stderr, err := r.executeRawSplit(ctx, command, stdin)
	if stdout != "" && stderr != "" {
		return stdout + "\n" + stderr, err
	}
	if stdout != "" {
		return stdout, err
	}
	return stderr, err
}

func (r *SSHRunner) executeRawSplit(ctx context.Context, command, stdin string) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	session, err := r.client.NewSession()
	if err != nil {
		return "", "", err
	}
	defer session.Close()

	session.Stdin = strings.NewReader(stdin)
	var stdoutBuf, stderrBuf bytes.Buffer
	session.Stdout = &stdoutBuf
	session.Stderr = &stderrBuf
	var commandErr error
	done := make(chan struct{})
	go func() {
		commandErr = session.Run(command)
		close(done)
	}()
	select {
	case <-done:
		return strings.TrimSpace(stdoutBuf.String()), strings.TrimSpace(stderrBuf.String()), commandErr
	case <-ctx.Done():
		_ = session.Close()
		return "", "", ctx.Err()
	}
}

func sudoSuccessOutput(stdout, stderr string, stdoutOnly bool) string {
	if stdoutOnly || stdout != "" {
		return stdout
	}
	return stderr
}

func combineOutput(stdout, stderr string) string {
	if stdout != "" && stderr != "" {
		return stderr + "\n" + stdout
	}
	if stderr != "" {
		return stderr
	}
	return stdout
}

func (r *SSHRunner) executeWithSudo(ctx context.Context, command, stdin string, stdoutOnly bool) (string, error) {
	stdout, stderr, err := r.executeRawSplit(ctx, BuildSudoNoPassCommand(command), stdin)
	if err == nil {
		return sudoSuccessOutput(stdout, stderr, stdoutOnly), nil
	}
	combined := combineOutput(stdout, stderr) + " " + err.Error()
	if !IsSudoPasswordRequiredError(combined) {
		if IsSudoDeniedError(combined) {
			return "", fmt.Errorf(PrivilegeSudoUnavailable)
		}
		return combineOutput(stdout, stderr), err
	}
	var password string
	if r.getSudoPassword != nil {
		password = r.getSudoPassword()
	}
	if password == "" {
		return "", fmt.Errorf(PrivilegeSudoPasswordRequired)
	}
	stdout, stderr, err = r.executeRawSplit(ctx, BuildSudoPasswordCommand(command, stdin != ""), password+"\n"+stdin)
	if err == nil {
		return sudoSuccessOutput(stdout, stderr, stdoutOnly), nil
	}
	out := RedactSudoSecret(combineOutput(stdout, stderr), password)
	scrubbedErr := RedactSudoSecret(err.Error(), password)
	errCombined := out + " " + scrubbedErr
	if IsSudoDeniedError(errCombined) {
		return "", fmt.Errorf(PrivilegeSudoUnavailable)
	}
	if isSudoInvalidPasswordError(errCombined) {
		return "", fmt.Errorf("sudo-password-invalid")
	}
	if out != "" {
		return out, fmt.Errorf("%s: %s", scrubbedErr, out)
	}
	return out, fmt.Errorf("%s", scrubbedErr)
}
