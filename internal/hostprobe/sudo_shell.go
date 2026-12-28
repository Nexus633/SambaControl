package hostprobe

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
)

const maxShellStreamBytes = 16 << 20 // 16 MiB per stream per command

var errShellClosed = errors.New("persistent sudo shell closed")

// PersistentShell maintains a single elevated `sh -s` process over SSH so
// consecutive commands avoid repeated sudo/PAM authentication overhead.
type PersistentShell struct {
	sem     chan struct{}
	factory ShellFactory
	mu      sync.Mutex
	proc    ShellProcess
	stdin   io.WriteCloser
	stdoutR *bufio.Reader
	stderrR *bufio.Reader
	closed  bool
}

// NewPersistentShell creates a persistent elevated shell backed by an SSH client.
func NewPersistentShell(client *ssh.Client) *PersistentShell {
	return NewPersistentShellWithFactory(newSSHShellFactory(client))
}

// NewPersistentShellWithFactory creates a persistent shell using a custom factory.
func NewPersistentShellWithFactory(factory ShellFactory) *PersistentShell {
	return &PersistentShell{
		sem:     make(chan struct{}, 1),
		factory: factory,
	}
}

func (s *PersistentShell) acquire(ctx context.Context) error {
	select {
	case s.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *PersistentShell) release() {
	<-s.sem
}

// IsAlive reports whether the underlying shell process is currently open.
func (s *PersistentShell) IsAlive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.closed && s.proc != nil
}

// Close terminates the persistent shell process.
func (s *PersistentShell) Close() error {
	s.mu.Lock()
	s.closed = true
	proc := s.proc
	stdin := s.stdin
	s.proc = nil
	s.stdin = nil
	s.stdoutR = nil
	s.stderrR = nil
	s.mu.Unlock()

	if stdin != nil {
		_, _ = io.WriteString(stdin, "exit\n")
		_ = stdin.Close()
	}
	if proc != nil {
		return proc.Close()
	}
	return nil
}

func (s *PersistentShell) closeLocked() {
	s.mu.Lock()
	proc := s.proc
	stdin := s.stdin
	s.proc = nil
	s.stdin = nil
	s.stdoutR = nil
	s.stderrR = nil
	s.mu.Unlock()

	if stdin != nil {
		_ = stdin.Close()
	}
	if proc != nil {
		_ = proc.Close()
	}
}

// Start spawns the elevated `sh -s` session and waits until sudo authentication
// and stream synchronization succeed.
func (s *PersistentShell) Start(ctx context.Context, usePassword bool, password string) error {
	if err := s.acquire(ctx); err != nil {
		return err
	}
	defer s.release()
	return s.startLocked(ctx, usePassword, password)
}

func (s *PersistentShell) startLocked(ctx context.Context, usePassword bool, password string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.closeLocked()

	s.mu.Lock()
	closed := s.closed
	factory := s.factory
	s.mu.Unlock()
	if closed || factory == nil {
		return errShellClosed
	}

	shellCmd := `sudo -n -- env PATH="/usr/sbin:/sbin:$PATH" sh -s`
	if usePassword {
		shellCmd = `sudo -k -S -p '' -- env PATH="/usr/sbin:/sbin:$PATH" sh -s`
	}

	proc, err := factory(shellCmd)
	if err != nil {
		return err
	}

	tok, err := randomSentinelToken()
	if err != nil {
		_ = proc.Close()
		return err
	}

	stdin := proc.Stdin()
	stdoutR := bufio.NewReader(proc.Stdout())
	stderrR := bufio.NewReader(proc.Stderr())

	readyOut := "__SC_READY_" + tok + "__"
	readyErr := "__SC_READY_ERR_" + tok + "__"
	var bootstrap strings.Builder
	if usePassword {
		bootstrap.WriteString(password)
		bootstrap.WriteByte('\n')
	}
	bootstrap.WriteString("printf '\\n" + readyOut + "\\n'\n")
	bootstrap.WriteString("printf '\\n" + readyErr + "\\n' >&2\n")

	outCh := make(chan streamResult, 1)
	errCh := make(chan streamResult, 1)
	go readUntilMarker(stdoutR, readyOut, false, outCh)
	go readUntilMarker(stderrR, readyErr, false, errCh)

	writeCh := make(chan error, 1)
	payload := bootstrap.String()
	go func() {
		_, writeErr := io.WriteString(stdin, payload)
		writeCh <- writeErr
	}()

	var outRes, errRes streamResult
	var outDone, errDone bool
	for !outDone || !errDone {
		select {
		case res := <-outCh:
			outRes = res
			outDone = true
		case res := <-errCh:
			errRes = res
			errDone = true
		case <-ctx.Done():
			_ = proc.Close()
			return ctx.Err()
		}
	}

	if outRes.err != nil || errRes.err != nil {
		_ = proc.Close()
		rawOut := strings.TrimSpace(outRes.data)
		rawErr := strings.TrimSpace(errRes.data)
		combined := combineOutput(rawOut, rawErr)
		if outRes.err != nil && !errors.Is(outRes.err, io.EOF) {
			combined = combineOutput(combined, outRes.err.Error())
		}
		if errRes.err != nil && !errors.Is(errRes.err, io.EOF) {
			combined = combineOutput(combined, errRes.err.Error())
		}
		combined = RedactSudoSecret(combined, password)
		if !usePassword && IsSudoPasswordRequiredError(combined) {
			return fmt.Errorf(PrivilegeSudoPasswordRequired)
		}
		if IsSudoDeniedError(combined) {
			return fmt.Errorf(PrivilegeSudoUnavailable)
		}
		if usePassword && isSudoInvalidPasswordError(combined) {
			return fmt.Errorf("sudo-password-invalid")
		}
		if combined == "" {
			return fmt.Errorf("%w: failed to start elevated shell", errShellClosed)
		}
		return fmt.Errorf("%s", combined)
	}

	if writeErr := <-writeCh; writeErr != nil {
		_ = proc.Close()
		return fmt.Errorf("%w: %v", errShellClosed, writeErr)
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		_ = proc.Close()
		return errShellClosed
	}
	s.proc = proc
	s.stdin = stdin
	s.stdoutR = stdoutR
	s.stderrR = stderrR
	s.mu.Unlock()
	return nil
}

// Run executes command inside the active persistent shell and returns trimmed stdout/stderr.
func (s *PersistentShell) Run(ctx context.Context, command string) (string, string, error) {
	if err := s.acquire(ctx); err != nil {
		return "", "", err
	}
	defer s.release()

	if err := ctx.Err(); err != nil {
		return "", "", err
	}

	s.mu.Lock()
	proc := s.proc
	stdin := s.stdin
	stdoutR := s.stdoutR
	stderrR := s.stderrR
	closed := s.closed
	s.mu.Unlock()

	if closed || proc == nil || stdin == nil || stdoutR == nil || stderrR == nil {
		return "", "", errShellClosed
	}

	tok, err := randomSentinelToken()
	if err != nil {
		return "", "", err
	}

	outPrefix := "__SC_OUT_" + tok + "__"
	errMarker := "__SC_ERR_" + tok + "__"

	var script strings.Builder
	script.WriteString("sh -c ")
	script.WriteString(ShellQuote(command))
	script.WriteString(" </dev/null\n__sc_rc=$?\n")
	script.WriteString("printf '\\n" + outPrefix + "%d__\\n' \"$__sc_rc\"\n")
	script.WriteString("printf '\\n" + errMarker + "\\n' >&2\n")

	outCh := make(chan streamResult, 1)
	errCh := make(chan streamResult, 1)
	go readUntilMarker(stdoutR, outPrefix, true, outCh)
	go readUntilMarker(stderrR, errMarker, false, errCh)

	writeCh := make(chan error, 1)
	payload := script.String()
	go func() {
		_, writeErr := io.WriteString(stdin, payload)
		writeCh <- writeErr
	}()

	var outRes, errRes streamResult
	var outDone, errDone bool
	for !outDone || !errDone {
		select {
		case res := <-outCh:
			outRes = res
			outDone = true
		case res := <-errCh:
			errRes = res
			errDone = true
		case <-ctx.Done():
			s.closeLocked()
			return "", "", ctx.Err()
		}
	}

	if outRes.err != nil || errRes.err != nil {
		s.closeLocked()
		if outRes.err != nil {
			return "", "", fmt.Errorf("%w: %v", errShellClosed, outRes.err)
		}
		return "", "", fmt.Errorf("%w: %v", errShellClosed, errRes.err)
	}
	if writeErr := <-writeCh; writeErr != nil {
		s.closeLocked()
		return "", "", fmt.Errorf("%w: %v", errShellClosed, writeErr)
	}

	stdout := strings.TrimSpace(outRes.data)
	stderr := strings.TrimSpace(errRes.data)
	if outRes.exitCode != 0 {
		return stdout, stderr, fmt.Errorf("Process exited with status %d", outRes.exitCode)
	}
	return stdout, stderr, nil
}

type streamResult struct {
	data     string
	exitCode int
	err      error
}

func readUntilMarker(r *bufio.Reader, marker string, withExitCode bool, ch chan<- streamResult) {
	var buf bytes.Buffer
	for {
		line, err := r.ReadString('\n')
		if line != "" {
			trimmed := strings.TrimRight(line, "\r\n")
			if withExitCode {
				if strings.HasPrefix(trimmed, marker) && strings.HasSuffix(trimmed, "__") {
					codeStr := strings.TrimSuffix(strings.TrimPrefix(trimmed, marker), "__")
					rc, parseErr := strconv.Atoi(codeStr)
					if parseErr == nil {
						data := stripTrailingNewline(buf.Bytes())
						ch <- streamResult{data: data, exitCode: rc}
						return
					}
				}
			} else if trimmed == marker {
				data := stripTrailingNewline(buf.Bytes())
				ch <- streamResult{data: data}
				return
			}
			if buf.Len()+len(line) > maxShellStreamBytes {
				ch <- streamResult{data: buf.String(), err: fmt.Errorf("command output exceeded %d bytes", maxShellStreamBytes)}
				return
			}
			buf.WriteString(line)
		}
		if err != nil {
			ch <- streamResult{data: buf.String(), err: err}
			return
		}
	}
}

func stripTrailingNewline(raw []byte) string {
	if len(raw) > 0 && raw[len(raw)-1] == '\n' {
		raw = raw[:len(raw)-1]
	}
	if len(raw) > 0 && raw[len(raw)-1] == '\r' {
		raw = raw[:len(raw)-1]
	}
	return string(raw)
}

func randomSentinelToken() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate shell sentinel: %w", err)
	}
	return hex.EncodeToString(buf[:]), nil
}
