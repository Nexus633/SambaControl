package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

type fakeEditRunner struct {
	config        string
	testparmErr   error
	nonRoot       bool
	missingDir    bool
	aclFail       bool
	testparmCalls int
	verifySeesOld bool
	commands      []string
	contents      []string
}

func (r *fakeEditRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	r.commands = append(r.commands, command)
	if strings.HasPrefix(command, "cat > ") {
		r.contents = append(r.contents, stdin)
		return "", nil
	}
	if strings.HasPrefix(command, "/bin/cat ") || strings.HasPrefix(command, "/usr/bin/cat ") || strings.HasPrefix(command, "cat ") {
		return r.config, nil
	}
	switch command {
	case "id -un":
		if r.nonRoot {
			return "samba-test", nil
		}
		return "root", nil
	case "id -u":
		if r.nonRoot {
			return "1000", nil
		}
		return "0", nil
	case "testparm -s --parameter-name='config file'":
		return testparmBanner, nil
	case "getent group 'team'":
		return "team:x:1001:staff", nil
	case "getent group 'emptyteam'":
		return "emptyteam:x:1002:", nil
	case "testparm -s":
		if r.testparmErr != nil {
			return "", r.testparmErr
		}
		r.testparmCalls++
		if r.verifySeesOld && r.testparmCalls > 1 {
			return r.config, nil
		}
		if len(r.contents) > 0 {
			return r.contents[len(r.contents)-1], nil
		}
		return r.config, nil
	}
	if r.aclFail && strings.HasPrefix(command, "setfacl ") {
		return "", errors.New("setfacl: Operation not supported")
	}
	if strings.HasPrefix(command, "test -d ") && r.missingDir {
		return "", errors.New("No such file or directory")
	}
	return "", nil
}

const editTestConfig = "[global]\n   workgroup = LAB\n\n[public]\n   path = /srv/public\n   comment = Public\n   read only = yes\n   valid users = staff\n"

const testparmBanner = "Load smb config files from /etc/samba/smb.conf\nLoaded services file OK.\nWeak crypto is allowed by GnuTLS (e.g. NTLM as a compatibility fallback)\n"

func TestCreateSambaShareAppendsSectionAndReloads(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}

	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", Comment: "Long term", ReadOnly: true, ValidUsers: "staff",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(runner.contents) != 1 {
		t.Fatalf("writes = %d, want 1", len(runner.contents))
	}
	written := runner.contents[0]
	for _, want := range []string{"[archive]", "path = /srv/archive", "comment = Long term", "read only = yes", "valid users = staff"} {
		if !strings.Contains(written, want) {
			t.Errorf("written config missing %q\n%s", want, written)
		}
	}
	if !strings.HasPrefix(written, editTestConfig) {
		t.Error("existing configuration was not preserved")
	}
	configRead := false
	for _, command := range runner.commands {
		if strings.HasPrefix(command, "/bin/cat ") && strings.Contains(command, " '/etc/samba/smb.conf'") {
			configRead = true
		}
	}
	if !configRead {
		t.Fatalf("config path was not parsed from the testparm banner: %v", runner.commands)
	}
	sawReload := false
	for _, command := range runner.commands {
		if command == "smbcontrol all reload-config" {
			sawReload = true
		}
	}
	if !sawReload {
		t.Fatalf("reload not executed in %v", runner.commands)
	}
}

func TestCreateSambaShareRejectsDuplicate(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{Name: "public", Path: "/srv/public", ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "existiert bereits") {
		t.Fatalf("Create() error = %v, want duplicate", err)
	}
	if len(runner.contents) != 0 {
		t.Fatalf("writes = %d, want 0", len(runner.contents))
	}
}

func TestCreateSambaShareRequiresExistingDirectory(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig, missingDir: true}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{Name: "archive", Path: "/srv/archive", ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "existiert nicht") {
		t.Fatalf("Create() error = %v, want missing directory", err)
	}
	for _, command := range runner.commands {
		if strings.HasPrefix(command, "cp -a ") {
			t.Fatalf("backup was created before directory check: %v", runner.commands)
		}
	}
}

func TestCreateSambaShareRequiresRoot(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig, nonRoot: true}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{Name: "archive", Path: "/srv/archive", ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("Create() error = %v, want root requirement", err)
	}
	if len(runner.contents) != 0 {
		t.Fatalf("writes = %d, want 0", len(runner.contents))
	}
}

func TestCreateSambaShareRollsBackInvalidConfiguration(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig, testparmErr: errors.New("syntax error")}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{Name: "archive", Path: "/srv/archive", ReadOnly: false, ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "zurückgerollt") {
		t.Fatalf("Create() error = %v, want rollback", err)
	}
	restored := false
	for _, command := range runner.commands {
		if strings.HasPrefix(command, "cp -a ") && strings.Contains(command, ".bak-") && strings.HasSuffix(command, " '/etc/samba/smb.conf'") {
			restored = true
		}
	}
	if !restored {
		t.Fatalf("no restore command in %v", runner.commands)
	}
}

func TestUpdateSambaShareChangesValuesAndKeepsPeers(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/archive", Comment: "Updated", ReadOnly: false, ValidUsers: "staff",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if len(runner.contents) != 1 {
		t.Fatalf("writes = %d, want 1", len(runner.contents))
	}
	written := runner.contents[0]
	for _, want := range []string{"path = /srv/archive", "comment = Updated", "read only = no", "valid users = staff"} {
		if !strings.Contains(written, want) {
			t.Errorf("written config missing %q\n%s", want, written)
		}
	}
	if !strings.Contains(written, "[global]") || !strings.Contains(written, "[public]") {
		t.Errorf("sections were not preserved\n%s", written)
	}
}

func TestUpdateSambaShareDeactivatesWhenLastPeerRemoved(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/archive", Comment: "Updated", ReadOnly: true, ValidUsers: "",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	written := runner.contents[0]
	if !strings.Contains(written, "available = no") {
		t.Errorf("share was not deactivated\n%s", written)
	}
	if strings.Contains(written, "valid users") {
		t.Errorf("expected valid users to be removed\n%s", written)
	}
}

func TestUpdateSambaShareUsesWritableDirectiveWhenPresent(t *testing.T) {
	config := "[public]\n   path = /srv/public\n   writable = yes\n   read only = yes\n"
	runner := &fakeEditRunner{config: config}
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/public", ReadOnly: true, ValidUsers: "staff",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	written := runner.contents[0]
	if !strings.Contains(written, "writable = no") {
		t.Errorf("writable was not updated\n%s", written)
	}
	if strings.Contains(written, "read only") {
		t.Errorf("conflicting read only remains\n%s", written)
	}
}

func TestUpdateSambaShareRequiresExistingSection(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Update(context.Background(), runner, "missing", sambashares.ShareInput{Name: "missing", Path: "/srv/missing", ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "nicht gefunden") {
		t.Fatalf("Update() error = %v, want missing section", err)
	}
	if len(runner.contents) != 0 {
		t.Fatalf("writes = %d, want 0", len(runner.contents))
	}
}
