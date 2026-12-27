package tests

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"SambaClient/internal/hostprobe"
)

type fakeExecRunner struct {
	fn func(command, stdin string) (string, error)
}

func (f *fakeExecRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	return f.fn(command, stdin)
}

func TestSudoCommandBuildersAndValidation(t *testing.T) {
	noPass := hostprobe.BuildSudoNoPassCommand("testparm -s")
	if !strings.HasPrefix(noPass, "sudo -n -- env PATH=") || !strings.Contains(noPass, "'testparm -s'") {
		t.Fatalf("unexpected BuildSudoNoPassCommand: %q", noPass)
	}

	withPassNoStdin := hostprobe.BuildSudoPasswordCommand("id -u", false)
	if !strings.HasPrefix(withPassNoStdin, "sudo -k -S -p '' -- env PATH=") {
		t.Fatalf("unexpected BuildSudoPasswordCommand(false): %q", withPassNoStdin)
	}

	withPassStdin := hostprobe.BuildSudoPasswordCommand("pdbedit -a -u 'alice' -t", true)
	if !strings.HasPrefix(withPassStdin, "sudo -k -S -p '' -- env PATH=") || !strings.Contains(withPassStdin, "pdbedit") {
		t.Fatalf("unexpected BuildSudoPasswordCommand(true): %q", withPassStdin)
	}

	if err := hostprobe.ValidateSudoPassword(""); err == nil {
		t.Fatal("expected error for empty password")
	}
	if err := hostprobe.ValidateSudoPassword("bad\npass"); err == nil {
		t.Fatal("expected error for newline in password")
	}
	if err := hostprobe.ValidateSudoPassword("validSudo!1"); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if got := hostprobe.RedactSudoSecret("error for secret123", "secret123"); got != "error for ***" {
		t.Fatalf("RedactSudoSecret = %q", got)
	}
}

func TestDetectPrivilegeModesAndVerifySudoPassword(t *testing.T) {
	ctx := context.Background()

	rootRunner := &fakeExecRunner{fn: func(cmd, _ string) (string, error) {
		if cmd == "id -u" {
			return "0", nil
		}
		return "", nil
	}}
	if got := hostprobe.DetectPrivilege(ctx, rootRunner, ""); got != hostprobe.PrivilegeRoot {
		t.Fatalf("DetectPrivilege(root) = %q", got)
	}

	noSudoRunner := &fakeExecRunner{fn: func(cmd, _ string) (string, error) {
		if cmd == "id -u" {
			return "1000", nil
		}
		return "", fmt.Errorf("not found")
	}}
	if got := hostprobe.DetectPrivilege(ctx, noSudoRunner, ""); got != hostprobe.PrivilegeSudoUnavailable {
		t.Fatalf("DetectPrivilege(no sudo) = %q", got)
	}

	noPasswdRunner := &fakeExecRunner{fn: func(cmd, _ string) (string, error) {
		switch cmd {
		case "id -u":
			return "1000", nil
		case "command -v sudo":
			return "/usr/bin/sudo", nil
		case "sudo -n true":
			return "", nil
		default:
			return "", nil
		}
	}}
	if got := hostprobe.DetectPrivilege(ctx, noPasswdRunner, ""); got != hostprobe.PrivilegeSudoNoPasswd {
		t.Fatalf("DetectPrivilege(nopasswd) = %q", got)
	}

	pwRequiredRunner := &fakeExecRunner{fn: func(cmd, stdin string) (string, error) {
		switch cmd {
		case "id -u":
			return "1000", nil
		case "command -v sudo":
			return "/usr/bin/sudo", nil
		case "sudo -n true":
			return "sudo: a password is required", fmt.Errorf("exit status 1")
		case "sudo -k -S -p '' -v":
			if stdin == "good-pw\n" {
				return "", nil
			}
			return "Sorry, try again.", fmt.Errorf("exit status 1")
		default:
			return "", nil
		}
	}}
	if got := hostprobe.DetectPrivilege(ctx, pwRequiredRunner, ""); got != hostprobe.PrivilegeSudoPasswordRequired {
		t.Fatalf("DetectPrivilege(pw required) = %q", got)
	}
	if got := hostprobe.DetectPrivilege(ctx, pwRequiredRunner, "good-pw"); got != hostprobe.PrivilegeSudoPassword {
		t.Fatalf("DetectPrivilege(good pw) = %q", got)
	}
	if err := hostprobe.VerifySudoPassword(ctx, pwRequiredRunner, "wrong-pw"); err == nil || err.Error() != "sudo-password-invalid" {
		t.Fatalf("VerifySudoPassword(wrong) = %v, want sudo-password-invalid", err)
	}
}

func TestApplyPrivilegeModeAndSELinuxWarning(t *testing.T) {
	facts := hostprobe.Facts{
		OSFamily:       "rhel",
		SambaVersion:   "4.19.0",
		ConfigValid:    true,
		ConfigPrepared: true,
		ACLStatus:      "ok",
	}
	hostprobe.ApplyPrivilegeMode(&facts, hostprobe.PrivilegeSudoPasswordRequired)
	if facts.Ready {
		t.Fatal("expected Ready=false when sudo password is required")
	}
	if len(facts.Issues) == 0 || !strings.Contains(facts.Issues[0], "Sudo-Passwort") {
		t.Fatalf("expected sudo issue in %#v", facts.Issues)
	}
}
