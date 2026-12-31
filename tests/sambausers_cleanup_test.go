package tests

import (
	"context"
	"reflect"
	"testing"

	"SambaClient/internal/sambausers"
)

func TestDeleteSambaUserCleansUpManagedNologinUserAndEmptyGroup(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                  "0",
		"smbstatus -j":           `{"sessions":{}}`,
		"getent passwd 'mcptest'": "mcptest:x:1002:1002:MCP:/home/mcptest:/usr/sbin/nologin\n",
		"getent group 'mcptest'":  "mcptest:x:1002:\n",
		"getent passwd":          "root:x:0:0:root:/root:/bin/bash\n",
	}}

	if err := sambausers.Delete(context.Background(), runner, "mcptest"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	want := []string{
		"id -un", "id -u",
		"smbstatus -j",
		"pdbedit -x -u 'mcptest'",
		"smbstatus -j",
		"getent passwd 'mcptest'",
		"userdel 'mcptest'",
		"getent group 'mcptest'",
		"getent passwd",
		"groupdel 'mcptest'",
	}
	if !reflect.DeepEqual(runner.commands, want) {
		t.Fatalf("commands = %v, want %v", runner.commands, want)
	}
}

func TestDeleteSambaUserPreservesSharedGroupWhenOtherMembersExist(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                  "0",
		"smbstatus -j":           `{"sessions":{}}`,
		"getent passwd 'mcptest'": "mcptest:x:1002:1002::/home/mcptest:/usr/sbin/nologin\n",
		"getent group 'mcptest'":  "mcptest:x:1002:bob\n",
		"getent passwd":          "bob:x:1003:1003::/home/bob:/bin/bash\n",
	}}

	if err := sambausers.Delete(context.Background(), runner, "mcptest"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	for _, cmd := range runner.commands {
		if cmd == "groupdel 'mcptest'" {
			t.Fatalf("groupdel must NOT run when other members remain: %v", runner.commands)
		}
	}
}

func TestDeleteSambaUserPreservesInteractiveBashUserAndSystemUsers(t *testing.T) {
	// Interactive bash user with matching primary group -> untouched.
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                 "0",
		"smbstatus -j":          `{"sessions":{}}`,
		"getent passwd 'alice'": "alice:x:1000:1000::/home/alice:/bin/bash\n",
		"getent group 'alice'":  "alice:x:1000:\n",
	}}
	if err := sambausers.Delete(context.Background(), runner, "alice"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	for _, cmd := range runner.commands {
		if cmd == "userdel 'alice'" || cmd == "groupdel 'alice'" {
			t.Fatalf("interactive Linux user must be preserved: %v", runner.commands)
		}
	}

	// System UID < 1000 -> untouched.
	sysRunner := &fakeUserRunner{outputs: map[string]string{
		"id -u":               "0",
		"smbstatus -j":        `{"sessions":{}}`,
		"getent passwd 'svc'": "svc:x:999:999::/var/lib/svc:/usr/sbin/nologin\n",
	}}
	if err := sambausers.Delete(context.Background(), sysRunner, "svc"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	for _, cmd := range sysRunner.commands {
		if cmd == "userdel 'svc'" || cmd == "groupdel 'svc'" {
			t.Fatalf("system UID < 1000 must be preserved: %v", sysRunner.commands)
		}
	}
}
