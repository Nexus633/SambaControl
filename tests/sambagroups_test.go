package tests

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"SambaClient/internal/sambagroups"
)

type fakeGroupRunner struct {
	outputs  map[string]string
	errs     map[string]error
	commands []string
}

func (r *fakeGroupRunner) lookup(command string) (string, error) {
	if err, ok := r.errs[command]; ok {
		return "", err
	}
	if output, ok := r.outputs[command]; ok {
		return output, nil
	}
	switch command {
	case "id -un":
		return "root", nil
	case "id -u":
		return "0", nil
	}
	if strings.HasPrefix(command, "getent group ") && command != "getent group" {
		return "", errors.New("getent: group not found")
	}
	return "", nil
}

func (r *fakeGroupRunner) Output(_ context.Context, command string) (string, error) {
	r.commands = append(r.commands, command)
	return r.lookup(command)
}

func (r *fakeGroupRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.commands = append(r.commands, command)
	return r.lookup(command)
}

const groupEtc = "root:x:0:\ndaemon:x:1:\nusers:x:1000:alice,bob\nsambausers:x:1001:alice,\nempty:x:1002:\nsamba-test:x:1003:\nnogroup:x:65534:\n"

func TestListGroupsParsesRegularGroupsAndMembers(t *testing.T) {
	runner := &fakeGroupRunner{
		outputs: map[string]string{
			"getent group":  groupEtc,
			"getent passwd": "alice:x:1000:1000:/home/alice:/bin/bash\nsamba-test:x:1001:1003:/home/samba-test:/usr/sbin/nologin\n",
		},
	}
	groups, err := sambagroups.List(context.Background(), runner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(groups) != 4 {
		t.Fatalf("List() = %d groups, want 4 regular groups: %#v", len(groups), groups)
	}
	if groups[0].Name != "users" || !reflect.DeepEqual(groups[0].Members, []string{"alice", "bob"}) {
		t.Errorf("users group = %#v", groups[0])
	}
	if groups[1].Name != "sambausers" || !reflect.DeepEqual(groups[1].Members, []string{"alice"}) {
		t.Errorf("sambausers group = %#v", groups[1])
	}
	if groups[2].Name != "empty" || !reflect.DeepEqual(groups[2].Members, []string{}) {
		t.Errorf("empty group = %#v, want empty non-nil member slice", groups[2])
	}
	if groups[3].Name != "samba-test" || !reflect.DeepEqual(groups[3].Members, []string{"samba-test"}) {
		t.Errorf("samba-test group = %#v, want primary member samba-test", groups[3])
	}
}

func TestCreateGroupCreatesWhenMissing(t *testing.T) {
	runner := &fakeGroupRunner{}
	if err := sambagroups.Create(context.Background(), runner, "team"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	want := []string{"id -un", "id -u", "getent group 'team'", "groupadd 'team'"}
	if !reflect.DeepEqual(runner.commands, want) {
		t.Fatalf("commands = %v, want %v", runner.commands, want)
	}
}

func TestCreateGroupRejectsDuplicate(t *testing.T) {
	runner := &fakeGroupRunner{outputs: map[string]string{"getent group 'team'": "team:x:1001:"}}
	err := sambagroups.Create(context.Background(), runner, "team")
	if err == nil || !strings.Contains(err.Error(), "existiert bereits") {
		t.Fatalf("Create() error = %v, want duplicate", err)
	}
	for _, command := range runner.commands {
		if command == "groupadd 'team'" {
			t.Fatalf("groupadd ran for existing group: %v", runner.commands)
		}
	}
}

func TestAddMemberAddsExistingUser(t *testing.T) {
	runner := &fakeGroupRunner{outputs: map[string]string{
		"getent group 'team'": "team:x:1001:",
		"id -u 'alice'":       "1000",
	}}
	if err := sambagroups.AddMember(context.Background(), runner, "team", "alice"); err != nil {
		t.Fatalf("AddMember() error = %v", err)
	}
	if !reflect.DeepEqual(runner.commands, []string{"id -un", "id -u", "getent group 'team'", "id -u 'alice'", "usermod -aG 'team' 'alice'"}) {
		t.Fatalf("commands = %v", runner.commands)
	}
}

func TestAddMemberRejectsMissingUser(t *testing.T) {
	runner := &fakeGroupRunner{
		outputs: map[string]string{"getent group 'team'": "team:x:1001:"},
		errs:    map[string]error{"id -u 'alice'": errors.New("no such user")},
	}
	err := sambagroups.AddMember(context.Background(), runner, "team", "alice")
	if err == nil || !strings.Contains(err.Error(), "existiert nicht") {
		t.Fatalf("AddMember() error = %v, want missing user", err)
	}
	for _, command := range runner.commands {
		if strings.HasPrefix(command, "usermod ") {
			t.Fatalf("usermod ran for missing user: %v", runner.commands)
		}
	}
}

func TestRemoveMemberRemovesSupplementaryMembership(t *testing.T) {
	runner := &fakeGroupRunner{outputs: map[string]string{
		"getent group 'team'": "team:x:1001:",
		"id -u 'alice'":       "1000",
		"id -nG 'alice'":      "alice team other",
		"id -gn 'alice'":      "alice",
	}}
	if err := sambagroups.RemoveMember(context.Background(), runner, "team", "alice"); err != nil {
		t.Fatalf("RemoveMember() error = %v", err)
	}
	if !reflect.DeepEqual(runner.commands, []string{"id -un", "id -u", "getent group 'team'", "id -u 'alice'", "id -nG 'alice'", "id -gn 'alice'", "gpasswd -d 'alice' 'team'"}) {
		t.Fatalf("commands = %v", runner.commands)
	}
}

func TestRemoveMemberRejectsPrimaryGroup(t *testing.T) {
	runner := &fakeGroupRunner{outputs: map[string]string{
		"getent group 'team'": "team:x:1001:",
		"id -u 'alice'":       "1000",
		"id -nG 'alice'":      "alice team",
		"id -gn 'alice'":      "team",
	}}
	err := sambagroups.RemoveMember(context.Background(), runner, "team", "alice")
	if err == nil || !strings.Contains(err.Error(), "primäre Gruppe") {
		t.Fatalf("RemoveMember() error = %v, want primary group refusal", err)
	}
	for _, command := range runner.commands {
		if command == "gpasswd -d 'alice' 'team'" {
			t.Fatalf("gpasswd removed primary group: %v", runner.commands)
		}
	}
}

func TestRemoveMemberRejectsNonMember(t *testing.T) {
	runner := &fakeGroupRunner{outputs: map[string]string{
		"getent group 'team'": "team:x:1001:",
		"id -u 'alice'":       "1000",
		"id -nG 'alice'":      "alice other",
		"id -gn 'alice'":      "alice",
	}}
	err := sambagroups.RemoveMember(context.Background(), runner, "team", "alice")
	if err == nil || !strings.Contains(err.Error(), "nicht Mitglied") {
		t.Fatalf("RemoveMember() error = %v, want non-member", err)
	}
}

func TestDeleteGroupRejectsMembers(t *testing.T) {
	runner := &fakeGroupRunner{outputs: map[string]string{
		"getent group 'team'": "team:x:1001:alice",
	}}
	err := sambagroups.Delete(context.Background(), runner, "team")
	if err == nil || !strings.Contains(err.Error(), "Mitglieder") {
		t.Fatalf("Delete() error = %v, want member refusal", err)
	}
	for _, command := range runner.commands {
		if command == "groupdel 'team'" {
			t.Fatalf("groupdel ran for non-empty group: %v", runner.commands)
		}
	}
}

func TestDeleteGroupDeletesEmptyGroup(t *testing.T) {
	runner := &fakeGroupRunner{outputs: map[string]string{
		"getent group 'team'": "team:x:1001:",
		"getent passwd":       "alice:x:1000:1000:/home/alice:/bin/bash\n",
	}}
	if err := sambagroups.Delete(context.Background(), runner, "team"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if !reflect.DeepEqual(runner.commands, []string{"id -un", "id -u", "getent group 'team'", "getent passwd", "groupdel 'team'"}) {
		t.Fatalf("commands = %v", runner.commands)
	}
}

func TestListForAdminHidesPrivateAdminGroup(t *testing.T) {
	runner := &fakeGroupRunner{
		outputs: map[string]string{
			"getent group":  groupEtc,
			"getent passwd": "alice:x:1000:1000:/home/alice:/bin/bash\nsamba-test:x:1001:1003:/home/samba-test:/usr/sbin/nologin\n",
		},
	}
	groups, err := sambagroups.ListForAdmin(context.Background(), runner, "samba-test")
	if err != nil {
		t.Fatalf("ListForAdmin() error = %v", err)
	}
	for _, group := range groups {
		if group.Name == "samba-test" {
			t.Fatalf("ListForAdmin() included private SSH admin group: %#v", groups)
		}
	}
	if len(groups) != 3 {
		t.Fatalf("ListForAdmin() = %d groups, want 3: %#v", len(groups), groups)
	}
}
