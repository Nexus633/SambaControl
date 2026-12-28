package tests

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"SambaClient/internal/hostprobe"
)

type pipeShellProcess struct {
	stdinW  *io.PipeWriter
	stdoutR *io.PipeReader
	stderrR *io.PipeReader
	closeFn func() error
}

func (p *pipeShellProcess) Stdin() io.WriteCloser { return p.stdinW }
func (p *pipeShellProcess) Stdout() io.Reader     { return p.stdoutR }
func (p *pipeShellProcess) Stderr() io.Reader     { return p.stderrR }
func (p *pipeShellProcess) Close() error          { return p.closeFn() }

func newFakeShellFactory(
	requirePassword bool,
	validPassword string,
	lecture string,
	onCommand func(cmd string) (stdout, stderr string, rc int),
) hostprobe.ShellFactory {
	return func(shellCmd string) (hostprobe.ShellProcess, error) {
		stdinR, stdinW := io.Pipe()
		stdoutR, stdoutW := io.Pipe()
		stderrR, stderrW := io.Pipe()

		var closeOnce sync.Once
		closeAll := func() error {
			closeOnce.Do(func() {
				_ = stdinW.Close()
				_ = stdinR.Close()
				_ = stdoutW.Close()
				_ = stderrW.Close()
			})
			return nil
		}

		go func() {
			defer closeAll()
			reader := bufio.NewReader(stdinR)

			if strings.HasPrefix(shellCmd, "sudo -n") && requirePassword {
				_, _ = io.WriteString(stderrW, "sudo: a password is required\n")
				return
			}
			if strings.HasPrefix(shellCmd, "sudo -k -S") {
				pwLine, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				pw := strings.TrimRight(pwLine, "\r\n")
				if pw == "denied" {
					_, _ = io.WriteString(stderrW, "alice is not in the sudoers file.\n")
					return
				}
				if pw != validPassword {
					_, _ = io.WriteString(stderrW, fmt.Sprintf("Sorry, try again. bad=%s\n", pw))
					return
				}
				if lecture != "" {
					_, _ = io.WriteString(stderrW, lecture+"\n")
				}
			}

			lastRC := 0
			for {
				line, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				trimmed := strings.TrimRight(line, "\r\n")
				switch {
				case trimmed == "exit":
					return
				case strings.HasPrefix(trimmed, "printf '\\n__SC_READY_") && !strings.Contains(trimmed, ">&2"):
					tok := strings.TrimSuffix(strings.TrimPrefix(trimmed, "printf '\\n__SC_READY_"), "__\\n'")
					_, _ = io.WriteString(stdoutW, "\n__SC_READY_"+tok+"__\n")
				case strings.HasPrefix(trimmed, "printf '\\n__SC_READY_ERR_"):
					tok := strings.TrimSuffix(strings.TrimPrefix(trimmed, "printf '\\n__SC_READY_ERR_"), "__\\n' >&2")
					_, _ = io.WriteString(stderrW, "\n__SC_READY_ERR_"+tok+"__\n")
				case strings.HasPrefix(trimmed, "sh -c ") && strings.HasSuffix(trimmed, " </dev/null"):
					quoted := strings.TrimSuffix(strings.TrimPrefix(trimmed, "sh -c "), " </dev/null")
					cmd := unquoteShell(quoted)
					out, errOut, rc := onCommand(cmd)
					lastRC = rc
					if out != "" {
						_, _ = io.WriteString(stdoutW, out)
					}
					if errOut != "" {
						_, _ = io.WriteString(stderrW, errOut)
					}
				case strings.HasPrefix(trimmed, "printf '\\n__SC_OUT_"):
					tok := strings.TrimSuffix(strings.TrimPrefix(trimmed, "printf '\\n__SC_OUT_"), "__%d__\\n' \"$__sc_rc\"")
					_, _ = io.WriteString(stdoutW, fmt.Sprintf("\n__SC_OUT_%s__%d__\n", tok, lastRC))
				case strings.HasPrefix(trimmed, "printf '\\n__SC_ERR_"):
					tok := strings.TrimSuffix(strings.TrimPrefix(trimmed, "printf '\\n__SC_ERR_"), "__\\n' >&2")
					_, _ = io.WriteString(stderrW, "\n__SC_ERR_"+tok+"__\n")
				}
			}
		}()

		return &pipeShellProcess{
			stdinW:  stdinW,
			stdoutR: stdoutR,
			stderrR: stderrR,
			closeFn: closeAll,
		}, nil
	}
}

func unquoteShell(quoted string) string {
	if len(quoted) >= 2 && quoted[0] == '\'' && quoted[len(quoted)-1] == '\'' {
		inner := quoted[1 : len(quoted)-1]
		return strings.ReplaceAll(inner, "'\\''", "'")
	}
	return quoted
}

func TestPersistentShellStartAndSequentialCommands(t *testing.T) {
	ctx := context.Background()
	lecture := "We trust you have received the usual lecture from the local System Administrator."
	factory := newFakeShellFactory(true, "good-pw", lecture, func(cmd string) (string, string, int) {
		switch cmd {
		case "echo no-newline":
			return "hello", "", 0
		case "echo multi":
			return "line1\nline2\n", "warn1\n", 0
		case "fail-cmd":
			return "partial", "permission denied", 2
		default:
			return "", "", 0
		}
	})

	sh := hostprobe.NewPersistentShellWithFactory(factory)
	defer sh.Close()

	if err := sh.Start(ctx, false, ""); err == nil || err.Error() != hostprobe.PrivilegeSudoPasswordRequired {
		t.Fatalf("Start(nopass) = %v, want %q", err, hostprobe.PrivilegeSudoPasswordRequired)
	}

	if err := sh.Start(ctx, true, "good-pw"); err != nil {
		t.Fatalf("Start(password) error = %v", err)
	}
	if !sh.IsAlive() {
		t.Fatal("expected shell IsAlive() == true after Start")
	}

	out, errOut, err := sh.Run(ctx, "echo no-newline")
	if err != nil || out != "hello" || errOut != "" {
		t.Fatalf("Run(no-newline) = (%q, %q, %v), want (hello, '', nil)", out, errOut, err)
	}

	out, errOut, err = sh.Run(ctx, "echo multi")
	if err != nil || out != "line1\nline2" || errOut != "warn1" {
		t.Fatalf("Run(multi) = (%q, %q, %v)", out, errOut, err)
	}

	out, errOut, err = sh.Run(ctx, "fail-cmd")
	if err == nil || !strings.Contains(err.Error(), "2") || out != "partial" || errOut != "permission denied" {
		t.Fatalf("Run(fail-cmd) = (%q, %q, %v)", out, errOut, err)
	}
}

func TestPersistentShellRedactsPasswordAndHandlesDenied(t *testing.T) {
	ctx := context.Background()
	factory := newFakeShellFactory(true, "good-pw", "", func(string) (string, string, int) {
		return "", "", 0
	})
	sh := hostprobe.NewPersistentShellWithFactory(factory)
	defer sh.Close()

	secret := "wrong-secret-pw"
	err := sh.Start(ctx, true, secret)
	if err == nil || err.Error() != "sudo-password-invalid" {
		t.Fatalf("Start(wrong pw) = %v, want sudo-password-invalid", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked password: %v", err)
	}

	err = sh.Start(ctx, true, "denied")
	if err == nil || err.Error() != hostprobe.PrivilegeSudoUnavailable {
		t.Fatalf("Start(denied) = %v, want %q", err, hostprobe.PrivilegeSudoUnavailable)
	}
}

func TestPersistentShellContextCancelAndRestart(t *testing.T) {
	factory := newFakeShellFactory(false, "", "", func(cmd string) (string, string, int) {
		if cmd == "hang" {
			time.Sleep(200 * time.Millisecond)
		}
		return "ok\n", "", 0
	})
	sh := hostprobe.NewPersistentShellWithFactory(factory)
	defer sh.Close()

	if err := sh.Start(context.Background(), false, ""); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	cancelCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, _, err := sh.Run(cancelCtx, "hang")
	if err == nil {
		t.Fatal("expected context deadline error")
	}
	if sh.IsAlive() {
		t.Fatal("expected shell to close on context cancellation")
	}

	if err := sh.Start(context.Background(), false, ""); err != nil {
		t.Fatalf("restart Start() error = %v", err)
	}
	out, _, err := sh.Run(context.Background(), "fast")
	if err != nil || out != "ok" {
		t.Fatalf("Run after restart = (%q, %v), want (ok, nil)", out, err)
	}
}

func TestParsePrivilegeProbeOutput(t *testing.T) {
	cases := []struct {
		name   string
		output string
		want   string
	}{
		{
			name:   "root",
			output: "UID=0\n",
			want:   hostprobe.PrivilegeRoot,
		},
		{
			name:   "no sudo binary",
			output: "UID=1000\nSUDO=\n",
			want:   hostprobe.PrivilegeSudoUnavailable,
		},
		{
			name:   "nopasswd",
			output: "UID=1000\nSUDO=/usr/bin/sudo\nNOPASS_RC=0\nNOPASS_OUT=\n",
			want:   hostprobe.PrivilegeSudoNoPasswd,
		},
		{
			name:   "password required",
			output: "UID=1000\nSUDO=/usr/bin/sudo\nNOPASS_RC=1\nNOPASS_OUT=sudo: a password is required\n",
			want:   hostprobe.PrivilegeSudoPasswordRequired,
		},
		{
			name:   "denied",
			output: "UID=1000\nSUDO=/usr/bin/sudo\nNOPASS_RC=1\nNOPASS_OUT=alice is not in the sudoers file.\n",
			want:   hostprobe.PrivilegeSudoUnavailable,
		},
	}

	for _, tc := range cases {
		if got := hostprobe.ParsePrivilegeProbeOutput(tc.output); got != tc.want {
			t.Fatalf("%s: ParsePrivilegeProbeOutput() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
