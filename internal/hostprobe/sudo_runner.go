package hostprobe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/ssh"
)

// ShellProcess abstracts a started remote shell process for testing without SSH.
type ShellProcess interface {
	Stdin() io.WriteCloser
	Stdout() io.Reader
	Stderr() io.Reader
	Close() error
}

// ShellFactory spawns a remote shell command and returns its stdio streams.
type ShellFactory func(command string) (ShellProcess, error)

type sshShellProcess struct {
	session *ssh.Session
	stdin   io.WriteCloser
	stdout  io.Reader
	stderr  io.Reader
}

func (p *sshShellProcess) Stdin() io.WriteCloser { return p.stdin }
func (p *sshShellProcess) Stdout() io.Reader     { return p.stdout }
func (p *sshShellProcess) Stderr() io.Reader     { return p.stderr }
func (p *sshShellProcess) Close() error {
	if p.stdin != nil {
		_ = p.stdin.Close()
	}
	if p.session != nil {
		return p.session.Close()
	}
	return nil
}

func newSSHShellFactory(client *ssh.Client) ShellFactory {
	return func(command string) (ShellProcess, error) {
		if client == nil {
			return nil, fmt.Errorf("SSH client is unavailable")
		}
		session, err := client.NewSession()
		if err != nil {
			return nil, err
		}
		stdin, err := session.StdinPipe()
		if err != nil {
			_ = session.Close()
			return nil, err
		}
		stdout, err := session.StdoutPipe()
		if err != nil {
			_ = session.Close()
			return nil, err
		}
		stderr, err := session.StderrPipe()
		if err != nil {
			_ = session.Close()
			return nil, err
		}
		if err := session.Start(command); err != nil {
			_ = session.Close()
			return nil, err
		}
		return &sshShellProcess{
			session: session,
			stdin:   stdin,
			stdout:  stdout,
			stderr:  stderr,
		}, nil
	}
}

// NewSudoSSHRunner creates an SSHRunner that elevates commands with sudo when useSudo is true.
func NewSudoSSHRunner(client *ssh.Client, useSudo bool, getPassword func() string) *SSHRunner {
	return &SSHRunner{
		client:          client,
		useSudo:         useSudo,
		getSudoPassword: getPassword,
	}
}

// NewPrivilegeSSHRunner creates a mode-aware SSHRunner that skips unnecessary sudo -n attempts
// when password-authenticated sudo is already known.
func NewPrivilegeSSHRunner(client *ssh.Client, privilegeMode string, getPassword func() string) *SSHRunner {
	useSudo := privilegeMode == PrivilegeSudoNoPasswd || privilegeMode == PrivilegeSudoPassword
	runner := &SSHRunner{
		client:          client,
		useSudo:         useSudo,
		privilegeMode:   privilegeMode,
		getSudoPassword: getPassword,
	}
	if privilegeMode == PrivilegeSudoPassword {
		runner.preferPassword.Store(true)
	}
	return runner
}

// Close terminates any persistent elevated shell held by the runner.
func (r *SSHRunner) Close() error {
	if r == nil {
		return nil
	}
	r.shellMu.Lock()
	r.closed = true
	sh := r.shell
	r.shell = nil
	r.shellMu.Unlock()
	if sh != nil {
		return sh.Close()
	}
	return nil
}

// WarmupWithPassword validates the sudo password by starting and keeping a persistent
// elevated shell open for subsequent commands.
func (r *SSHRunner) WarmupWithPassword(ctx context.Context, password string) error {
	if err := ValidateSudoPassword(password); err != nil {
		return err
	}
	if r == nil || r.client == nil {
		return fmt.Errorf("SSH client is unavailable")
	}
	sh := NewPersistentShell(r.client)
	if err := sh.Start(ctx, true, password); err != nil {
		_ = sh.Close()
		return err
	}
	r.shellMu.Lock()
	if r.closed {
		r.shellMu.Unlock()
		_ = sh.Close()
		return errShellClosed
	}
	prev := r.shell
	r.shell = sh
	r.useSudo = true
	r.privilegeMode = PrivilegeSudoPassword
	r.preferPassword.Store(true)
	r.shellMu.Unlock()
	if prev != nil {
		_ = prev.Close()
	}
	return nil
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

func (r *SSHRunner) ensureShell(ctx context.Context) (*PersistentShell, error) {
	r.shellMu.Lock()
	if r.closed {
		r.shellMu.Unlock()
		return nil, errShellClosed
	}
	if r.shell != nil && r.shell.IsAlive() {
		sh := r.shell
		r.shellMu.Unlock()
		return sh, nil
	}
	r.shellMu.Unlock()

	sh := NewPersistentShell(r.client)
	usePass := r.preferPassword.Load()
	if !usePass {
		err := sh.Start(ctx, false, "")
		if err == nil {
			return r.storeShell(sh)
		}
		if err.Error() != PrivilegeSudoPasswordRequired {
			_ = sh.Close()
			return nil, err
		}
		r.preferPassword.Store(true)
	}

	var password string
	if r.getSudoPassword != nil {
		password = r.getSudoPassword()
	}
	if password == "" {
		_ = sh.Close()
		return nil, fmt.Errorf(PrivilegeSudoPasswordRequired)
	}
	if err := sh.Start(ctx, true, password); err != nil {
		_ = sh.Close()
		return nil, err
	}
	return r.storeShell(sh)
}

func (r *SSHRunner) storeShell(sh *PersistentShell) (*PersistentShell, error) {
	r.shellMu.Lock()
	if r.closed {
		r.shellMu.Unlock()
		_ = sh.Close()
		return nil, errShellClosed
	}
	prev := r.shell
	r.shell = sh
	r.shellMu.Unlock()
	if prev != nil {
		_ = prev.Close()
	}
	return sh, nil
}

func (r *SSHRunner) executeViaPersistentShell(ctx context.Context, command string, stdoutOnly bool) (string, error) {
	for attempt := 0; attempt < 2; attempt++ {
		sh, err := r.ensureShell(ctx)
		if err != nil {
			return "", err
		}
		stdout, stderr, runErr := sh.Run(ctx, command)
		if runErr == nil {
			return sudoSuccessOutput(stdout, stderr, stdoutOnly), nil
		}
		if errors.Is(runErr, errShellClosed) && ctx.Err() == nil && attempt == 0 {
			continue
		}
		var password string
		if r.getSudoPassword != nil {
			password = r.getSudoPassword()
		}
		out := RedactSudoSecret(combineOutput(stdout, stderr), password)
		scrubbedErr := RedactSudoSecret(runErr.Error(), password)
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
	return "", errShellClosed
}

func (r *SSHRunner) executeWithSudo(ctx context.Context, command, stdin string, stdoutOnly bool) (string, error) {
	if stdin == "" {
		return r.executeViaPersistentShell(ctx, command, stdoutOnly)
	}

	var stdout, stderr string
	var err error
	if !r.preferPassword.Load() {
		stdout, stderr, err = r.executeRawSplit(ctx, BuildSudoNoPassCommand(command), stdin)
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
		r.preferPassword.Store(true)
	}

	var password string
	if r.getSudoPassword != nil {
		password = r.getSudoPassword()
	}
	if password == "" {
		return "", fmt.Errorf(PrivilegeSudoPasswordRequired)
	}
	stdout, stderr, err = r.executeRawSplit(ctx, BuildSudoPasswordCommand(command, true), password+"\n"+stdin)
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
