package tests

import (
	"context"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func aclCommands(runner *fakeEditRunner) []string {
	commands := make([]string, 0)
	for _, command := range runner.commands {
		if strings.HasPrefix(command, "setfacl ") {
			commands = append(commands, command)
		}
	}
	return commands
}

func TestCreateSambaShareGrantsAclForUsersAndGroups(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", Comment: "Long term", ReadOnly: false, ValidUsers: "staff @team",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	commands := aclCommands(runner)
	if len(commands) != 1 {
		t.Fatalf("setfacl commands = %d, want recursive ACL: %v", len(commands), commands)
	}
	for _, want := range []string{"'u:staff:rwx,g:team:rwx,m:rwx'", "setfacl -R"} {
		if !strings.Contains(commands[0], want) {
			t.Errorf("ACL command missing %q: %s", want, commands[0])
		}
	}
	defaultACL := false
	for _, command := range runner.commands {
		if strings.Contains(command, "find ") && strings.Contains(command, "setfacl -d") {
			defaultACL = true
		}
	}
	if !defaultACL {
		t.Errorf("default ACL for new directories not set: %v", runner.commands)
	}
	if len(runner.contents) != 4 {
		t.Fatalf("writes = %d, want drop-in, main config, manifest and global", len(runner.contents))
	}
	written := runner.contents[0]
	if manifest := runner.contents[2]; !strings.Contains(manifest, "include = /etc/samba/smb.d/archive.conf") {
		t.Errorf("archive missing from manifest:\n%s", manifest)
	}
	if !strings.Contains(written, "create mask = 0660") || !strings.Contains(written, "directory mask = 0770") {
		t.Errorf("write masks missing\n%s", written)
	}
	sawReload := false
	sawCloseShare := false
	for _, command := range runner.commands {
		if command == "smbcontrol all reload-config" {
			sawReload = true
		}
		if strings.HasPrefix(command, "smbcontrol all close-share ") {
			sawCloseShare = true
		}
	}
	if !sawReload {
		t.Fatalf("reload not executed in %v", runner.commands)
	}
	if !sawCloseShare {
		t.Fatalf("existing connections to archive were not closed: %v", runner.commands)
	}
}

func TestCreateSambaShareDoesNotGrantAclWhenReadOnly(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", ReadOnly: true, ValidUsers: "staff",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if commands := aclCommands(runner); len(commands) != 0 {
		t.Fatalf("setfacl commands for read-only share = %v, want none", commands)
	}
}

func TestCreateSambaShareDeactivatesWritableShareWithoutPeers(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", ReadOnly: false, ValidUsers: "",
	})
	if err != nil {
		t.Fatalf("Create() error = %v, want deactivation instead of error", err)
	}
	written := runner.contents[0]
	if !strings.Contains(written, "available = no") {
		t.Errorf("deactivated share is not marked available = no\n%s", written)
	}
	if strings.Contains(written[strings.Index(written, "[archive]"):], "valid users") {
		t.Errorf("expected no valid users for deactivated share\n%s", written)
	}
	if commands := aclCommands(runner); len(commands) != 0 {
		t.Errorf("ACLs granted for deactivated share: %v", commands)
	}
}

func TestCreateSambaShareReportsAclFailureBeforeWritingConfig(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig, aclFail: true}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", ReadOnly: false, ValidUsers: "staff",
	})
	if err == nil || !strings.Contains(err.Error(), "Schreibrechte") {
		t.Fatalf("Create() error = %v, want ACL failure", err)
	}
	if len(runner.contents) != 0 {
		t.Fatalf("config was written before ACLs were granted")
	}
}

func TestCreateSambaShareRollsBackWhenReloadIsNotEffective(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig, verifySeesOld: true}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", ReadOnly: false, ValidUsers: "staff",
	})
	if err == nil || !strings.Contains(err.Error(), "nicht wirksam") {
		t.Fatalf("Create() error = %v, want ineffective-change rollback", err)
	}
	restored := false
	for _, command := range runner.commands {
		if strings.HasPrefix(command, "cp -a ") && strings.Contains(command, ".bak") && strings.HasSuffix(command, " '/etc/samba/smb.conf'") {
			restored = true
		}
	}
	if !restored {
		t.Fatalf("no restore command after ineffective change: %v", runner.commands)
	}
}

func TestUpdateSambaShareRollsBackWhenReadOnlyChangeIsNotEffective(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig, verifySeesOld: true}
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/archive", Comment: "Updated", ReadOnly: true, ValidUsers: "staff",
	})
	if err == nil || !strings.Contains(err.Error(), "nicht wirksam") {
		t.Fatalf("Update() error = %v, want ineffective read-only rollback", err)
	}
}

func TestCreateSambaShareDeactivatesWhenGroupHasNoMembers(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", ReadOnly: false, ValidUsers: "@emptyteam",
	})
	if err != nil {
		t.Fatalf("Create() error = %v, want deactivation instead of error", err)
	}
	written := runner.contents[0]
	if !strings.Contains(written, "available = no") {
		t.Errorf("empty group did not deactivate share\n%s", written)
	}
	if commands := aclCommands(runner); len(commands) != 0 {
		t.Errorf("ACLs granted for empty group: %v", commands)
	}
}

func TestUpdateSambaShareDeactivatesWritableWhenLastPeerRemoved(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/public", Comment: "Updated", ReadOnly: false, ValidUsers: "",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	written := runner.contents[0]
	if !strings.Contains(written, "available = no") {
		t.Errorf("writable share was not deactivated\n%s", written)
	}
	if commands := aclCommands(runner); len(commands) != 0 {
		t.Errorf("ACLs granted for deactivated writable share: %v", commands)
	}
}

func TestUpdateSambaShareGrantsAclWhenWritable(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/archive", Comment: "Updated", ReadOnly: false, ValidUsers: "staff @team",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	commands := aclCommands(runner)
	if len(commands) != 1 {
		t.Fatalf("setfacl commands = %d, want recursive ACL: %v", len(commands), commands)
	}
	if !strings.Contains(commands[0], "u:staff:rwx") || !strings.Contains(commands[0], "g:team:rwx") {
		t.Fatalf("ACL entries missing peers: %s", commands[0])
	}
}

func TestPrepareShareDirectoryRejectsShellMetacharacters(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)
	for _, invalid := range []string{"staff;id", "$(whoami)"} {
		err := sambashares.PrepareShareDirectory(context.Background(), runner, "/srv/archive", invalid, false, false)
		if err == nil || !strings.Contains(err.Error(), "ungültiger Benutzer") {
			t.Fatalf("PrepareShareDirectory(%q) error = %v, want invalid principal error", invalid, err)
		}
	}
	if commands := aclCommands(runner); len(commands) != 0 {
		t.Fatalf("setfacl executed for invalid principal: %v", commands)
	}
}

func TestCreateSambaShareActiveForPrimaryGroupOnly(t *testing.T) {
	runner := &fakeEditRunner{config: editTestConfig}
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", ReadOnly: false, ValidUsers: "@primaryonly",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	written := runner.contents[0]
	if strings.Contains(written, "available = no") {
		t.Errorf("share with primary-group member was deactivated:\n%s", written)
	}
	if commands := aclCommands(runner); len(commands) != 1 {
		t.Errorf("ACLs not granted for primary-group share: %v", commands)
	}
}
