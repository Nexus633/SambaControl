package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

type fakeAccessRunner struct {
	outputs map[string]string
	errs    map[string]error
	cmds    []string
}

func (r *fakeAccessRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	r.cmds = append(r.cmds, command)
	if out, ok := r.outputs[command]; ok {
		return out, nil
	}
	if err, ok := r.errs[command]; ok {
		return "", err
	}
	return "", nil
}

func newAccessRunner() *fakeAccessRunner {
	return &fakeAccessRunner{
		outputs: map[string]string{
			"id -un":               "root",
			"id -u":                "0",
			"test -d '/srv/share'": "",
			"id -u 'staff'":        "1000",
			"id -u 'alice'":        "1000",
			"getent group 'team'":  "team:x:1001:alice,bob",
		},
		errs: map[string]error{
			"runuser -u 'staff' -- test -w '/srv/share'": errors.New("permission denied"),
		},
	}
}

func TestCheckDirectoryAccessReportsUnwritableUserAndWritableGroup(t *testing.T) {
	runner := newAccessRunner()
	issues, err := sambashares.CheckDirectoryAccess(context.Background(), runner, "/srv/share", "staff @team")
	if err != nil {
		t.Fatalf("CheckDirectoryAccess() error = %v", err)
	}
	if len(issues) != 1 {
		t.Fatalf("issues = %v, want exactly staff", issues)
	}
	if issues[0].Principal != "staff" || !strings.Contains(issues[0].Reason, "kein Schreibrecht") {
		t.Fatalf("issue = %+v, want staff without write access", issues[0])
	}
}

func TestCheckDirectoryAccessRequiresRoot(t *testing.T) {
	runner := &fakeAccessRunner{
		outputs: map[string]string{"id -un": "samba-test", "id -u": "1000"},
	}
	_, err := sambashares.CheckDirectoryAccess(context.Background(), runner, "/srv/share", "staff")
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("CheckDirectoryAccess() error = %v, want root requirement", err)
	}
}

func TestCheckDirectoryAccessReportsMissingGroupAndEmptyGroup(t *testing.T) {
	runner := newAccessRunner()
	runner.outputs["getent group 'missing'"] = ""
	runner.errs["getent group 'missing'"] = errors.New("no such group")
	issues, err := sambashares.CheckDirectoryAccess(context.Background(), runner, "/srv/share", "@missing")
	if err != nil {
		t.Fatalf("CheckDirectoryAccess() error = %v", err)
	}
	if len(issues) != 1 || issues[0].Principal != "@missing" {
		t.Fatalf("issues = %+v, want @missing", issues)
	}

	runner.outputs["getent group 'empty'"] = "empty:x:1002:"
	issues, err = sambashares.CheckDirectoryAccess(context.Background(), runner, "/srv/share", "@empty")
	if err != nil {
		t.Fatalf("CheckDirectoryAccess() error = %v", err)
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Reason, "keine Mitglieder") {
		t.Fatalf("issues = %+v, want empty group warning", issues)
	}
}

func TestCheckDirectoryAccessIncludesPrimaryGroupMembers(t *testing.T) {
	runner := newAccessRunner()
	runner.outputs["getent group 'primaryonly'"] = "primaryonly:x:1005:"
	runner.outputs["getent passwd"] = "alice:x:1000:1005::/home/alice:/bin/bash\n"

	issues, err := sambashares.CheckDirectoryAccess(context.Background(), runner, "/srv/share", "@primaryonly")
	if err != nil {
		t.Fatalf("CheckDirectoryAccess() error = %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("issues = %+v, want 0 issues when primary member can write", issues)
	}
}
