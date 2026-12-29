package tests

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestValidateSELinuxSharePathAndPattern(t *testing.T) {
	for _, blocked := range []string{"/", "/etc", "/etc/samba", "/usr", "/usr/local", "/home", "/var", "/var/lib", "/root", "/tmp"} {
		if _, err := sambashares.ValidateSELinuxSharePath(blocked); err == nil {
			t.Fatalf("ValidateSELinuxSharePath(%q) succeeded, want rejection", blocked)
		}
	}

	for _, allowed := range []string{"/srv/share", "/srv/samba/team.2026", "/mnt/nas/Mein Ordner", "/home/alice/share", "/var/samba/share"} {
		if _, err := sambashares.ValidateSELinuxSharePath(allowed); err != nil {
			t.Fatalf("ValidateSELinuxSharePath(%q) error = %v", allowed, err)
		}
	}

	pattern, err := sambashares.SELinuxFContextPattern("/srv/samba/team.2026 (v1)+[a]")
	if err != nil {
		t.Fatalf("SELinuxFContextPattern() error = %v", err)
	}
	want := `/srv/samba/team\.2026\x20\(v1\)\+\[a\](/.*)?`
	if pattern != want {
		t.Fatalf("SELinuxFContextPattern() = %q, want %q", pattern, want)
	}
}

func TestParseSELinuxContextTypeAndCompatibility(t *testing.T) {
	if got := sambashares.ParseSELinuxContextType("unconfined_u:object_r:samba_share_t:s0"); got != "samba_share_t" {
		t.Fatalf("ParseSELinuxContextType = %q, want samba_share_t", got)
	}
	if got := sambashares.ParseSELinuxContextType("?"); got != "" {
		t.Fatalf("ParseSELinuxContextType('?') = %q, want empty", got)
	}
	if got := sambashares.ParseSELinuxContextType("(null)"); got != "" {
		t.Fatalf("ParseSELinuxContextType('(null)') = %q, want empty", got)
	}
	if !sambashares.IsSELinuxShareTypeCompatible("samba_share_t") || !sambashares.IsSELinuxShareTypeCompatible("public_content_rw_t") {
		t.Fatal("expected samba_share_t and public_content_rw_t to be compatible")
	}
	if sambashares.IsSELinuxShareTypeCompatible("default_t") {
		t.Fatal("expected default_t to be incompatible")
	}
}

type fakeSELinuxRunner struct {
	enforcing       bool
	semanageMissing bool
	restoreMissing  bool
	alreadyDefined  bool
	modifyErr       error
	restoreErr      error
	statOutput      string
	statOutputs     []string
	statErr         error
	nonRoot         bool
	missingDir      bool
	cmds            []string
}

func (r *fakeSELinuxRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.cmds = append(r.cmds, command)
	switch {
	case command == "id -un":
		if r.nonRoot {
			return "alice", nil
		}
		return "root", nil
	case command == "id -u":
		if r.nonRoot {
			return "1000", nil
		}
		return "0", nil
	case strings.HasPrefix(command, "test -d "):
		if r.missingDir {
			return "", errors.New("no such dir")
		}
		return "", nil
	case strings.Contains(command, "getenforce"):
		if r.enforcing {
			return "Enforcing", nil
		}
		return "Permissive", nil
	case command == "command -v semanage":
		if r.semanageMissing {
			return "", errors.New("not found")
		}
		return "/usr/sbin/semanage", nil
	case command == "test -x /usr/sbin/semanage":
		if r.semanageMissing {
			return "", errors.New("not found")
		}
		return "", nil
	case command == "command -v restorecon":
		if r.restoreMissing {
			return "", errors.New("not found")
		}
		return "/usr/sbin/restorecon", nil
	case command == "test -x /usr/sbin/restorecon":
		if r.restoreMissing {
			return "", errors.New("not found")
		}
		return "", nil
	case strings.HasPrefix(command, "semanage fcontext -a "):
		if r.alreadyDefined {
			return "ValueError: File context for /srv/share(/.*)? already defined", errors.New("exit status 1")
		}
		return "", nil
	case strings.HasPrefix(command, "semanage fcontext -m "):
		if r.modifyErr != nil {
			return "modify failed", r.modifyErr
		}
		return "", nil
	case strings.HasPrefix(command, "restorecon -FRv "):
		if r.restoreErr != nil {
			return "restorecon failed", r.restoreErr
		}
		return "", nil
	case strings.HasPrefix(command, "stat -c %C "):
		if r.statErr != nil {
			return "", r.statErr
		}
		if len(r.statOutputs) > 0 {
			out := r.statOutputs[0]
			r.statOutputs = r.statOutputs[1:]
			return out, nil
		}
		return r.statOutput, nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func TestEnsureSELinuxShareContextLifecycle(t *testing.T) {
	ctx := context.Background()

	// Non-enforcing is a no-op.
	permissive := &fakeSELinuxRunner{enforcing: false}
	if err := sambashares.EnsureSELinuxShareContext(ctx, permissive, "/srv/share"); err != nil {
		t.Fatalf("permissive EnsureSELinuxShareContext() error = %v", err)
	}
	if len(permissive.cmds) != 1 {
		t.Fatalf("expected only getenforce command on non-enforcing host, got %v", permissive.cmds)
	}

	// Enforcing registers and restores context with \x20 space escaping.
	enforcing := &fakeSELinuxRunner{enforcing: true, statOutput: "system_u:object_r:samba_share_t:s0"}
	if err := sambashares.EnsureSELinuxShareContext(ctx, enforcing, "/srv/Mein Ordner"); err != nil {
		t.Fatalf("enforcing EnsureSELinuxShareContext() error = %v", err)
	}
	wantAdd := `semanage fcontext -a -t samba_share_t '/srv/Mein\x20Ordner(/.*)?'`
	wantRestore := `restorecon -FRv '/srv/Mein Ordner'`
	if !containsString(enforcing.cmds, wantAdd) {
		t.Fatalf("missing add command %q in %v", wantAdd, enforcing.cmds)
	}
	if !containsString(enforcing.cmds, wantRestore) {
		t.Fatalf("missing restorecon command %q in %v", wantRestore, enforcing.cmds)
	}

	// Already defined falls back to -m.
	already := &fakeSELinuxRunner{enforcing: true, alreadyDefined: true, statOutput: "system_u:object_r:samba_share_t:s0"}
	if err := sambashares.EnsureSELinuxShareContext(ctx, already, "/srv/share"); err != nil {
		t.Fatalf("alreadyDefined EnsureSELinuxShareContext() error = %v", err)
	}
	if !containsString(already.cmds, `semanage fcontext -m -t samba_share_t '/srv/share(/.*)?'`) {
		t.Fatalf("expected -m fallback in %v", already.cmds)
	}

	// Missing semanage returns clear error.
	noTools := &fakeSELinuxRunner{enforcing: true, semanageMissing: true}
	if err := sambashares.EnsureSELinuxShareContext(ctx, noTools, "/srv/share"); err == nil || !strings.Contains(err.Error(), "policycoreutils-python-utils") {
		t.Fatalf("missing semanage error = %v", err)
	}

	// Protected path is rejected before running semanage.
	protected := &fakeSELinuxRunner{enforcing: true}
	if err := sambashares.EnsureSELinuxShareContext(ctx, protected, "/etc/samba"); err == nil || !strings.Contains(err.Error(), "Systemverzeichnis") {
		t.Fatalf("protected path error = %v", err)
	}
}

func TestCheckSELinuxShareContextAndAccessIntegration(t *testing.T) {
	ctx := context.Background()

	mismatch := &fakeSELinuxRunner{enforcing: true, statOutput: "unconfined_u:object_r:default_t:s0"}
	issues, err := sambashares.CheckDirectoryAccess(ctx, mismatch, "/srv/share", "")
	if err != nil {
		t.Fatalf("CheckDirectoryAccess() error = %v", err)
	}
	if len(issues) != 1 || issues[0].Principal != "SELinux" || issues[0].Reason != "SELinux-Kontext ist default_t statt samba_share_t" {
		t.Fatalf("issues = %+v, want SELinux default_t mismatch", issues)
	}

	okRunner := &fakeSELinuxRunner{enforcing: true, statOutput: "system_u:object_r:samba_share_t:s0"}
	issues, err = sambashares.CheckDirectoryAccess(ctx, okRunner, "/srv/share", "")
	if err != nil {
		t.Fatalf("CheckDirectoryAccess(samba_share_t) error = %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("expected 0 issues for samba_share_t, got %+v", issues)
	}

	noTools := &fakeSELinuxRunner{enforcing: true, semanageMissing: true, statOutput: "system_u:object_r:default_t:s0"}
	issues = sambashares.CheckSELinuxShareContext(ctx, noTools, "/srv/share")
	if len(issues) < 2 {
		t.Fatalf("expected missing semanage + mismatch issues, got %+v", issues)
	}

	nonRoot := &fakeSELinuxRunner{enforcing: true, nonRoot: true}
	if err := sambashares.ApplySELinuxShareContext(ctx, nonRoot, "/srv/share"); err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("ApplySELinuxShareContext(nonRoot) error = %v, want root", err)
	}
}

type selinuxShareEditRunner struct {
	*fakeEditRunner
	enforcing       bool
	semanageMissing bool
}

func (r *selinuxShareEditRunner) Execute(ctx context.Context, command, stdin string) (string, error) {
	switch {
	case strings.Contains(command, "getenforce"):
		if r.enforcing {
			return "Enforcing", nil
		}
		return "Permissive", nil
	case command == "command -v semanage":
		if r.semanageMissing {
			return "", errors.New("missing")
		}
		return "/usr/sbin/semanage", nil
	case command == "test -x /usr/sbin/semanage":
		if r.semanageMissing {
			return "", errors.New("missing")
		}
		return "", nil
	case command == "command -v restorecon":
		return "/usr/sbin/restorecon", nil
	case strings.HasPrefix(command, "semanage fcontext ") || strings.HasPrefix(command, "restorecon "):
		r.commands = append(r.commands, command)
		return "", nil
	}
	return r.fakeEditRunner.Execute(ctx, command, stdin)
}

func TestCreateAndUpdateApplySELinuxForActiveShares(t *testing.T) {
	ctx := context.Background()

	// Read-only active share still gets SELinux context applied.
	runner := &selinuxShareEditRunner{fakeEditRunner: newFakeEditRunner(editTestConfig), enforcing: true}
	if err := sambashares.Create(ctx, runner, sambashares.ShareInput{
		Name: "readonlyshare", Path: "/srv/ro", ReadOnly: true, ValidUsers: "staff",
	}); err != nil {
		t.Fatalf("Create(readOnly) error = %v", err)
	}
	if !containsString(runner.commands, `semanage fcontext -a -t samba_share_t '/srv/ro(/.*)?'`) {
		t.Fatalf("read-only share did not apply SELinux context: %v", runner.commands)
	}

	// Deactivated share (no peers) skips SELinux context.
	deactivated := &selinuxShareEditRunner{fakeEditRunner: newFakeEditRunner(editTestConfig), enforcing: true}
	if err := sambashares.Create(ctx, deactivated, sambashares.ShareInput{
		Name: "inactive", Path: "/srv/inactive", ReadOnly: false, ValidUsers: "",
	}); err != nil {
		t.Fatalf("Create(deactivated) error = %v", err)
	}
	for _, cmd := range deactivated.commands {
		if strings.HasPrefix(cmd, "semanage ") {
			t.Fatalf("deactivated share unexpectedly ran %q", cmd)
		}
	}

	// Missing semanage aborts before writing smb.conf.
	failing := &selinuxShareEditRunner{fakeEditRunner: newFakeEditRunner(editTestConfig), enforcing: true, semanageMissing: true}
	if err := sambashares.Update(ctx, failing, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/public", ReadOnly: false, ValidUsers: "staff",
	}); err == nil || !strings.Contains(err.Error(), "policycoreutils-python-utils") {
		t.Fatalf("Update(semanageMissing) error = %v", err)
	}
	if len(failing.contents) != 0 {
		t.Fatalf("config was written despite SELinux failure")
	}
}

func TestEnsureSELinuxShareContextOverridesExactBaseRule(t *testing.T) {
	ctx := context.Background()

	// Simulate Rocky Linux 10.3 `/srv`: regex rule `/srv(/.*)?` leaves `/srv` as `var_t`,
	// so EnsureSELinuxShareContext adds exact literal `/srv` and re-runs restorecon.
	runner := &fakeSELinuxRunner{
		enforcing:   true,
		statOutputs: []string{"system_u:object_r:var_t:s0", "system_u:object_r:samba_share_t:s0"},
	}
	if err := sambashares.EnsureSELinuxShareContext(ctx, runner, "/srv"); err != nil {
		t.Fatalf("EnsureSELinuxShareContext(/srv) error = %v", err)
	}
	if !containsString(runner.cmds, `semanage fcontext -a -t samba_share_t '/srv(/.*)?'`) {
		t.Fatalf("missing recursive rule in %v", runner.cmds)
	}
	if !containsString(runner.cmds, `semanage fcontext -a -t samba_share_t '/srv'`) {
		t.Fatalf("missing exact literal override in %v", runner.cmds)
	}

	// If context still remains var_t after exact override, return a clear error.
	stuck := &fakeSELinuxRunner{
		enforcing:   true,
		statOutputs: []string{"system_u:object_r:var_t:s0", "system_u:object_r:var_t:s0"},
	}
	if err := sambashares.EnsureSELinuxShareContext(ctx, stuck, "/srv"); err == nil || !strings.Contains(err.Error(), "blieb var_t statt samba_share_t") {
		t.Fatalf("EnsureSELinuxShareContext(stuck) error = %v, want unchanged context error", err)
	}
}
