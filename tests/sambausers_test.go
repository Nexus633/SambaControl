package tests

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"SambaClient/internal/sambausers"
)

func TestListSambaUsersParsesPdBeditOutput(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"pdbedit -L": "samba-test:1000:Backup Account\nroot:0:\n",
	}}

	users, err := sambausers.List(context.Background(), runner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	want := []sambausers.User{
		{Name: "samba-test", UID: "1000", Description: "Backup Account"},
		{Name: "root", UID: "0"},
	}
	if !reflect.DeepEqual(users, want) {
		t.Fatalf("List() = %#v, want %#v", users, want)
	}
	if !reflect.DeepEqual(runner.commands, []string{"id -un", "id -u", "pdbedit -L"}) {
		t.Fatalf("commands = %v, want root check and pdbedit -L", runner.commands)
	}
}

func TestListSambaUsersReturnsEmptySliceOnSuccess(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{}}
	users, err := sambausers.List(context.Background(), runner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if users == nil {
		t.Fatal("List() = nil, want empty slice")
	}
	if len(users) != 0 {
		t.Fatalf("List() = %#v, want empty", users)
	}
}

func TestListSambaUsersRequiresRoot(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{
			"id -un": "samba-test",
			"id -u":  "1000",
		},
	}
	_, err := sambausers.List(context.Background(), runner)
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("List() error = %v, want root requirement", err)
	}
	if !strings.Contains(err.Error(), "samba-test") || !strings.Contains(err.Error(), "uid 1000") {
		t.Fatalf("List() error = %v, want user and uid", err)
	}
	if len(runner.commands) != 2 || runner.commands[0] != "id -un" || runner.commands[1] != "id -u" {
		t.Fatalf("commands = %v, want only root check", runner.commands)
	}
}

func TestListSambaUsersReturnsRemoteError(t *testing.T) {
	wantErr := errors.New("pdbedit failed")
	_, err := sambausers.List(context.Background(), &fakeUserRunner{errs: map[string]error{"pdbedit -L": wantErr}})
	if err == nil || !strings.Contains(err.Error(), "pdbedit failed") {
		t.Fatalf("List() error = %v, want remote failure", err)
	}
}

func TestCreateSambaUserPasswordsViaStdinAndRootCheck(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                    "0",
		"id -u 'alice'":            "1000",
		"getent group 'alice'":     "alice:x:1000:\n",
		"pdbedit -a -u 'alice' -t": "Added user alice.\n",
	}}

	if err := sambausers.Create(context.Background(), runner, "alice", "samba-secret"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	wantCommands := []string{"id -un", "id -u", "getent group 'alice'", "id -u 'alice'", "usermod -aG 'alice' 'alice'", "pdbedit -a -u 'alice' -t"}
	if !reflect.DeepEqual(runner.commands, wantCommands) {
		t.Fatalf("commands = %v, want %v", runner.commands, wantCommands)
	}
	if got := runner.inputs[5]; got != "samba-secret\nsamba-secret\n" {
		t.Fatalf("stdin = %q, want password twice", got)
	}
	if strings.Contains(runner.commands[2], "samba-secret") {
		t.Fatal("password leaked into the command line")
	}
}

func TestCreateSambaUserRejectsInvalidUsername(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{"id -u": "0"}}
	err := sambausers.Create(context.Background(), runner, "alice; id", "secret")
	if err == nil {
		t.Fatal("Create() succeeded for invalid username")
	}
	if len(runner.commands) != 0 {
		t.Fatalf("commands = %v, want none", runner.commands)
	}
}

func TestCreateSambaUserRequiresRoot(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{"id -u": "1000"}}
	err := sambausers.Create(context.Background(), runner, "alice", "secret")
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("Create() error = %v, want root requirement", err)
	}
	if !reflect.DeepEqual(runner.commands, []string{"id -un", "id -u"}) {
		t.Fatalf("commands = %v, want only root check", runner.commands)
	}
}

func TestCreateSambaUserCreatesMissingLinuxUser(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{
			"id -u":            "0",
			"groupadd 'alice'": "groupadd: group ...\n",
			"useradd -m -s /usr/sbin/nologin -g 'alice' 'alice'": "useradd: user ...\n",
			"pdbedit -a -u 'alice' -t":                           "Added user alice.\n",
		},
		errs: map[string]error{"id -u 'alice'": errors.New("id: 'alice': no such user")},
	}

	if err := sambausers.Create(context.Background(), runner, "alice", "secret"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	wantCommands := []string{
		"id -un",
		"id -u",
		"getent group 'alice'",
		"groupadd 'alice'",
		"id -u 'alice'",
		"useradd -m -s /usr/sbin/nologin -g 'alice' 'alice'",
		"pdbedit -a -u 'alice' -t",
	}
	if !reflect.DeepEqual(runner.commands, wantCommands) {
		t.Fatalf("commands = %v, want %v", runner.commands, wantCommands)
	}
	if got := runner.inputs[6]; got != "secret\nsecret\n" {
		t.Fatalf("stdin = %q, want password twice", got)
	}
}

func TestCreateSambaUserReportsGroupCreationFailure(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{"id -u": "0"},
		errs: map[string]error{
			"id -u 'alice'":        errors.New("no such user"),
			"getent group 'alice'": errors.New("group not found"),
			"groupadd 'alice'":     errors.New("groupadd failed"),
		},
	}
	err := sambausers.Create(context.Background(), runner, "alice", "secret")
	if err == nil || !strings.Contains(err.Error(), "Gruppe alice") {
		t.Fatalf("Create() error = %v, want group creation failure", err)
	}
}

func TestCreateSambaUserReportsLinuxUserCreationFailure(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{
			"id -u":                "0",
			"getent group 'alice'": "alice:x:1000:\n",
		},
		errs: map[string]error{
			"id -u 'alice'": errors.New("no such user"),
			"useradd -m -s /usr/sbin/nologin -g 'alice' 'alice'": errors.New("useradd failed"),
		},
	}
	err := sambausers.Create(context.Background(), runner, "alice", "secret")
	if err == nil || !strings.Contains(err.Error(), "konnte nicht angelegt werden") {
		t.Fatalf("Create() error = %v, want useradd failure", err)
	}
}

func TestChangeSambaUserPasswordUsesSmbpasswdStdin(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                "0",
		"smbstatus -j":         `{"sessions":{}}`,
		"smbpasswd -s 'alice'": "Changed password for user alice.\n",
	}}

	if err := sambausers.ChangePassword(context.Background(), runner, "alice", "new-secret"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	wantCommands := []string{"id -un", "id -u", "smbstatus -j", "smbpasswd -s 'alice'", "smbstatus -j"}
	if !reflect.DeepEqual(runner.commands, wantCommands) {
		t.Fatalf("commands = %v, want %v", runner.commands, wantCommands)
	}
	if got := runner.inputs[3]; got != "new-secret\nnew-secret\n" {
		t.Fatalf("stdin = %q, want new password twice", got)
	}
}

func TestChangeSambaUserPasswordDisconnectsSessions(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                "0",
		"smbstatus -j":         `{"sessions":{"1":{"username":"alice","remote_machine":"192.168.1.50","hostname":"ipv4:192.168.1.50:1234"}}}`,
		"smbpasswd -s 'alice'": "Changed password for user alice.\n",
	}}

	if err := sambausers.ChangePassword(context.Background(), runner, "alice", "new-secret"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	wantCommands := []string{
		"id -un", "id -u",
		"smbstatus -j",
		"smbcontrol smbd kill-client-ip '192.168.1.50'",
		"smbstatus -j",
		"smbpasswd -s 'alice'",
		"smbstatus -j",
	}
	if !reflect.DeepEqual(runner.commands, wantCommands) {
		t.Fatalf("commands = %v, want %v", runner.commands, wantCommands)
	}
}

func TestDeleteSambaUserDisconnectsSessionsBeforeDeletion(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                 "0",
		"smbstatus -j":          `{"sessions":{"1":{"username":"alice","remote_machine":"192.168.1.50"},"2":{"username":"alice","remote_machine":"192.168.1.51"}}}`,
		"pdbedit -x -u 'alice'": "Deleted user alice.\n",
	}}

	if err := sambausers.Delete(context.Background(), runner, "alice"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	wantCommands := []string{
		"id -un", "id -u",
		"smbstatus -j",
		"smbcontrol smbd kill-client-ip '192.168.1.50'",
		"smbcontrol smbd kill-client-ip '192.168.1.51'",
		"smbstatus -j",
		"pdbedit -x -u 'alice'",
		"smbstatus -j",
		"getent passwd 'alice'",
	}
	if !reflect.DeepEqual(runner.commands, wantCommands) {
		t.Fatalf("commands = %v, want %v", runner.commands, wantCommands)
	}
}

func TestChangeSambaUserPasswordAbortsWhenSessionLookupFails(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{"id -u": "0"},
		errs: map[string]error{
			"smbstatus -u 'alice' -j": errors.New("smbstatus failed"),
			"smbstatus -u 'alice'":    errors.New("smbstatus failed"),
		},
	}
	err := sambausers.ChangePassword(context.Background(), runner, "alice", "new-secret")
	if err == nil || !strings.Contains(err.Error(), "abgebrochen") {
		t.Fatalf("ChangePassword() error = %v, want abort", err)
	}
	for _, command := range runner.commands {
		if command == "smbpasswd -s 'alice'" {
			t.Fatal("password was changed before sessions could be checked")
		}
	}
}

func TestDeleteSambaUserAbortsWhenSessionLookupFails(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{"id -u": "0"},
		errs: map[string]error{
			"smbstatus -u 'alice' -j": errors.New("smbstatus failed"),
			"smbstatus -u 'alice'":    errors.New("smbstatus failed"),
		},
	}
	err := sambausers.Delete(context.Background(), runner, "alice")
	if err == nil || !strings.Contains(err.Error(), "nicht gelöscht") {
		t.Fatalf("Delete() error = %v, want aborted deletion", err)
	}
	for _, command := range runner.commands {
		if command == "pdbedit -x -u 'alice'" {
			t.Fatal("user was deleted before sessions could be checked")
		}
	}
}

func TestChangeSambaUserPasswordAbortsBeforeChangeWhenSessionKillNotVerified(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{
			"id -u":                "0",
			"smbstatus -j":         `{"sessions":{"1":{"username":"alice","remote_machine":"192.168.1.50"}}}`,
			"smbpasswd -s 'alice'": "Changed password for user alice.\n",
		},
		errs: map[string]error{
			"smbcontrol smbd kill-client-ip '192.168.1.50'": errors.New("kill failed"),
		},
	}
	err := sambausers.ChangePassword(context.Background(), runner, "alice", "new-secret")
	if err == nil || !strings.Contains(err.Error(), "abgebrochen") {
		t.Fatalf("ChangePassword() error = %v, want abort", err)
	}
	for _, command := range runner.commands {
		if command == "smbpasswd -s 'alice'" {
			t.Fatal("password was changed before sessions could be verified closed")
		}
	}
}

func TestChangeSambaUserPasswordMatchesCaseInsensitiveUsername(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                "0",
		"smbstatus -j":         `{"sessions":{"1":{"username":"Alice","remote_machine":"192.168.1.50"},"2":{"username":"bob","remote_machine":"192.168.1.51"}}}`,
		"smbpasswd -s 'alice'": "Changed password for user alice.\n",
	}}

	if err := sambausers.ChangePassword(context.Background(), runner, "alice", "new-secret"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	aliceKilled := false
	bobKilled := false
	for _, command := range runner.commands {
		if command == "smbcontrol smbd kill-client-ip '192.168.1.50'" {
			aliceKilled = true
		}
		if command == "smbcontrol smbd kill-client-ip '192.168.1.51'" {
			bobKilled = true
		}
	}
	if !aliceKilled {
		t.Fatalf("commands = %v, want kill for case-insensitive username Alice", runner.commands)
	}
	if bobKilled {
		t.Fatalf("commands = %v, must not kill Bob", runner.commands)
	}
}

func TestDeleteSambaUserAbortsBeforeDeletionWhenSessionKillNotVerified(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{
			"id -u":                 "0",
			"smbstatus -j":          `{"sessions":{"1":{"username":"alice","remote_machine":"192.168.1.50"}}}`,
			"pdbedit -x -u 'alice'": "Deleted user alice.\n",
		},
		sessionsRemainAfterKill: true,
	}

	err := sambausers.Delete(context.Background(), runner, "alice")
	if err == nil || !strings.Contains(err.Error(), "nicht geschlossen") {
		t.Fatalf("Delete() error = %v, want session-close abort", err)
	}
	for _, command := range runner.commands {
		if command == "pdbedit -x -u 'alice'" {
			t.Fatal("user was deleted before sessions could be verified closed")
		}
	}
}

func TestDeleteSambaUserRunsPdBeditDelete(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{
		"id -u":                 "0",
		"smbstatus -j":          `{"sessions":{}}`,
		"pdbedit -x -u 'alice'": "Deleted user alice.\n",
	}}

	if err := sambausers.Delete(context.Background(), runner, "alice"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	wantCommands := []string{"id -un", "id -u", "smbstatus -j", "pdbedit -x -u 'alice'", "smbstatus -j", "getent passwd 'alice'"}
	if !reflect.DeepEqual(runner.commands, wantCommands) {
		t.Fatalf("commands = %v, want %v", runner.commands, wantCommands)
	}
}

type fakeUserRunner struct {
	commands                []string
	inputs                  []string
	outputs                 map[string]string
	errs                    map[string]error
	err                     error
	sessionsKilled          bool
	sessionsRemainAfterKill bool
}

func (r *fakeUserRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	r.commands = append(r.commands, command)
	r.inputs = append(r.inputs, stdin)
	if r.err != nil {
		return "", r.err
	}
	if command == "smbstatus -j" {
		if r.sessionsRemainAfterKill {
			if output, ok := r.outputs[command]; ok {
				return output, nil
			}
			return `{"sessions":{}}`, nil
		}
		if r.sessionsKilled {
			return `{"sessions":{}}`, nil
		}
		if output, ok := r.outputs[command]; ok {
			return output, nil
		}
		return "", errors.New("smbstatus -j failed")
	}
	if strings.HasPrefix(command, "smbcontrol smbd kill-client-ip ") {
		if err, ok := r.errs[command]; ok {
			return "", err
		}
		r.sessionsKilled = !r.sessionsRemainAfterKill
		return "", nil
	}
	if err, ok := r.errs[command]; ok {
		return "", err
	}
	if output, ok := r.outputs[command]; ok {
		return output, nil
	}
	if strings.HasPrefix(command, "getent group ") {
		return "", errors.New("getent: group not found")
	}
	switch command {
	case "id -un":
		return "samba-test", nil
	case "id -u":
		return "0", nil
	}
	return "", nil
}

func TestCreateSambaUserWithDescriptionPassesCommentAndFullName(t *testing.T) {
	runner := &fakeUserRunner{
		outputs: map[string]string{},
		errs: map[string]error{
			"id -u 'alice'": errors.New("no such user"),
		},
	}
	if err := sambausers.CreateWithDescription(context.Background(), runner, "alice", "samba-secret", "Backup Konto"); err != nil {
		t.Fatalf("CreateWithDescription() error = %v", err)
	}
	wantCommands := []string{
		"id -un",
		"id -u",
		"getent group 'alice'",
		"groupadd 'alice'",
		"id -u 'alice'",
		"useradd -m -s /usr/sbin/nologin -c 'Backup Konto' -g 'alice' 'alice'",
		"pdbedit -a -u 'alice' -f 'Backup Konto' -t",
	}
	if !reflect.DeepEqual(runner.commands, wantCommands) {
		t.Fatalf("commands = %v, want %v", runner.commands, wantCommands)
	}
}

func TestCreateSambaUserRejectsColonInDescription(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{"id -u": "0"}}
	err := sambausers.CreateWithDescription(context.Background(), runner, "alice", "secret", "bad:desc")
	if err == nil || !strings.Contains(err.Error(), "Doppelpunkt") {
		t.Fatalf("CreateWithDescription() error = %v, want colon rejection", err)
	}
}

func TestUpdateSambaUserDescription(t *testing.T) {
	runner := &fakeUserRunner{outputs: map[string]string{"id -u 'alice'": "1001"}}
	if err := sambausers.UpdateDescription(context.Background(), runner, "alice", "Neue Notiz"); err != nil {
		t.Fatalf("UpdateDescription() error = %v", err)
	}
	want := []string{
		"id -un",
		"id -u",
		"pdbedit -r -u 'alice' -f 'Neue Notiz'",
		"id -u 'alice'",
		"usermod -c 'Neue Notiz' 'alice'",
	}
	if !reflect.DeepEqual(runner.commands, want) {
		t.Fatalf("commands = %v, want %v", runner.commands, want)
	}
	if err := sambausers.UpdateDescription(context.Background(), runner, "alice", "bad:desc"); err == nil {
		t.Fatal("UpdateDescription() allowed colon in description")
	}
}
