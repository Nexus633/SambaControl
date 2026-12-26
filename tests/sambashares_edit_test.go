package tests

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

type fakeEditRunner struct {
	config              string
	files               map[string]string
	testparmErr         error
	nonRoot             bool
	missingDir          bool
	aclFail             bool
	testparmCalls       int
	verifySeesOld       bool
	failDefaultTestparm bool
	commands            []string
	contents            []string
}

func newFakeEditRunner(config string) *fakeEditRunner {
	return &fakeEditRunner{config: config, files: map[string]string{"/etc/samba/smb.conf": config}}
}

func (r *fakeEditRunner) ensureFiles() {
	if r.files == nil {
		r.files = map[string]string{"/etc/samba/smb.conf": r.config}
	}
}

func splitQuoteFields(command string) []string {
	parts := strings.Fields(command)
	for i, part := range parts {
		if len(part) >= 2 {
			if (part[0] == '\'' && part[len(part)-1] == '\'') || (part[0] == '"' && part[len(part)-1] == '"') {
				parts[i] = part[1 : len(part)-1]
			}
		}
	}
	return parts
}

func unquoteField(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '\'' && value[len(value)-1] == '\'') || (value[0] == '"' && value[len(value)-1] == '"') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

func (r *fakeEditRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	r.commands = append(r.commands, command)
	r.ensureFiles()

	switch {
	case strings.HasPrefix(command, "cat > "):
		target := unquoteField(strings.TrimPrefix(command, "cat > "))
		if index := strings.Index(target, ".tmp-"); index > 0 {
			target = target[:index]
		}
		r.files[target] = stdin
		r.contents = append(r.contents, stdin)
		return "", nil
	case strings.HasPrefix(command, "mv "):
		parts := splitQuoteFields(command)
		if len(parts) >= 3 {
			if content, ok := r.files[parts[1]]; ok {
				r.files[parts[2]] = content
			}
			delete(r.files, parts[1])
		}
		return "", nil
	case strings.HasPrefix(command, "cp -a "):
		parts := splitQuoteFields(command)
		if len(parts) >= 3 {
			if content, ok := r.files[parts[1]]; ok {
				r.files[parts[2]] = content
			}
		}
		return "", nil
	case strings.HasPrefix(command, "install -m 0600 "):
		parts := splitQuoteFields(command)
		if len(parts) >= 5 {
			if content, ok := r.files[parts[3]]; ok {
				r.files[parts[4]] = content
			}
		}
		return "", nil
	case strings.HasPrefix(command, "rm -f "):
		delete(r.files, unquoteField(strings.TrimPrefix(command, "rm -f ")))
		return "", nil
	case strings.HasPrefix(command, "for f in ") && strings.Contains(command, "@@FILE@@"):
		paths := make([]string, 0)
		for path := range r.files {
			if strings.HasPrefix(path, "/etc/samba/smb.d/") && strings.HasSuffix(path, ".conf") {
				paths = append(paths, path)
			}
		}
		sort.Strings(paths)
		var builder strings.Builder
		for _, path := range paths {
			fmt.Fprintf(&builder, "@@FILE@@%s\n%s@@END@@\n", path, r.files[path])
		}
		return builder.String(), nil
	case strings.HasPrefix(command, "/bin/cat ") || strings.HasPrefix(command, "/usr/bin/cat ") || strings.HasPrefix(command, "cat "):
		path := unquoteField(strings.TrimSpace(strings.TrimPrefix(command, "cat ")))
		if content, ok := r.files[path]; ok {
			return content, nil
		}
		return "", fmt.Errorf("no such file: %s", path)
	case command == "id -un":
		if r.nonRoot {
			return "samba-test", nil
		}
		return "root", nil
	case command == "id -u":
		if r.nonRoot {
			return "1000", nil
		}
		return "0", nil
	case strings.HasPrefix(command, "id -u "):
		return "0", nil
	case command == "testparm -s --parameter-name='config file'":
		return testparmBanner, nil
	case command == "getent group 'team'":
		return "team:x:1001:staff", nil
	case command == "getent group 'emptyteam'":
		return "emptyteam:x:1002:", nil
	case strings.HasPrefix(command, "getent passwd "):
		return "staff:x:1000:1000::/home/staff:/bin/bash", nil
	case command == "testparm -s":
		if r.failDefaultTestparm {
			return "", errors.New("default config unavailable")
		}
		if r.testparmErr != nil {
			return "", r.testparmErr
		}
		r.testparmCalls++
		if r.verifySeesOld && r.testparmCalls > 1 {
			return r.config, nil
		}
		return r.effectiveConfig(), nil
	case strings.HasPrefix(command, "testparm -s ") && !strings.Contains(command, "--parameter-name"):
		if r.testparmErr != nil {
			return "", r.testparmErr
		}
		r.testparmCalls++
		if r.verifySeesOld && r.testparmCalls > 1 {
			return r.config, nil
		}
		return r.effectiveConfig(), nil
	case strings.HasPrefix(command, "test -e "):
		if _, ok := r.files[unquoteField(strings.TrimPrefix(command, "test -e "))]; ok {
			return "", nil
		}
		return "", errors.New("no such file")
	case strings.HasPrefix(command, "test -d "):
		path := unquoteField(strings.TrimPrefix(command, "test -d "))
		if r.missingDir && path == "/srv/archive" {
			return "", errors.New("No such file or directory")
		}
		return "", nil
	case strings.HasPrefix(command, "mkdir -p ") || strings.HasPrefix(command, "chmod ") ||
		command == "command -v setfacl" || strings.HasPrefix(command, "setfacl ") ||
		strings.HasPrefix(command, "find ") || strings.HasPrefix(command, "smbcontrol all reload-config") ||
		strings.HasPrefix(command, "smbcontrol all close-share "):
		if r.aclFail && strings.HasPrefix(command, "setfacl ") {
			return "", errors.New("setfacl: Operation not supported")
		}
		return "", nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func (r *fakeEditRunner) effectiveConfig() string {
	var effective strings.Builder
	if main, ok := r.files["/etc/samba/smb.conf"]; ok {
		effective.WriteString(main)
		if !strings.HasSuffix(main, "\n") {
			effective.WriteString("\n")
		}
	}
	paths := make([]string, 0)
	for path := range r.files {
		if strings.HasPrefix(path, "/etc/samba/smb.d/") && strings.HasSuffix(path, ".conf") {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	for _, path := range paths {
		effective.WriteString("\n")
		effective.WriteString(r.files[path])
	}
	return effective.String()
}

const editTestConfig = "[global]\n   workgroup = LAB\n\n[public]\n   path = /srv/public\n   comment = Public\n   read only = yes\n   valid users = staff\n"

const testparmBanner = "Load smb config files from /etc/samba/smb.conf\nLoaded services file OK.\nWeak crypto is allowed by GnuTLS (e.g. NTLM as a compatibility fallback)\n"

func TestCreatePrunesBackupsAccordingToRetention(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)

	err := sambashares.CreateWithRetention(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", Comment: "Long term", ReadOnly: true, ValidUsers: "staff",
	}, 7)
	if err != nil {
		t.Fatalf("CreateWithRetention() error = %v", err)
	}
	cleanup := ""
	for _, command := range runner.commands {
		if strings.Contains(command, "find ") && strings.Contains(command, "-delete") {
			cleanup = command
		}
	}
	if !strings.Contains(cleanup, "/etc/samba/backups") {
		t.Errorf("cleanup command does not use /etc/samba/backups: %q", cleanup)
	}
	if !strings.Contains(cleanup, "-mmin +10080") {
		t.Errorf("cleanup command does not use a 7-day retention: %q", cleanup)
	}
	migrated := false
	for _, command := range runner.commands {
		if strings.Contains(command, "mv -t") && strings.Contains(command, "/etc/samba/backups") {
			migrated = true
			break
		}
	}
	if !migrated {
		t.Error("legacy backups were not migrated into /etc/samba/backups")
	}
	foundBackup := false
	for path := range runner.files {
		if strings.HasPrefix(path, "/etc/samba/backups/") && strings.HasSuffix(path, ".bak") {
			foundBackup = true
			break
		}
	}
	if !foundBackup {
		t.Error("new backup was not created under /etc/samba/backups")
	}
}

func TestEnsureShareConfigAddsGlobalIncludeWithRetention(t *testing.T) {
	runner := newFakeEditRunner("[global]\n   workgroup = TEST\n")

	if err := sambashares.EnsureShareConfigWithRetention(context.Background(), runner, 30); err != nil {
		t.Fatalf("EnsureShareConfigWithRetention() error = %v", err)
	}
	main := runner.files["/etc/samba/smb.conf"]
	if !strings.Contains(main, "include = /etc/samba/smb.d/managed-includes.conf") {
		t.Errorf("global manifest include missing after prepare:\n%s", main)
	}
	if !strings.Contains(main, "include = /etc/samba/smb.d/00-global.conf") {
		t.Errorf("global include missing after prepare:\n%s", main)
	}
	if !strings.Contains(main, "workgroup = TEST") {
		t.Errorf("existing global content was not preserved:\n%s", main)
	}
	global := runner.files["/etc/samba/smb.d/00-global.conf"]
	if !strings.Contains(global, "workgroup = TEST") {
		t.Errorf("global drop-in was not migrated:\n%s", global)
	}
	manifest := runner.files["/etc/samba/smb.d/managed-includes.conf"]
	if !strings.Contains(manifest, "Generated file") {
		t.Errorf("generated manifest missing:\n%s", manifest)
	}
	foundBackup := false
	for path := range runner.files {
		if strings.HasPrefix(path, "/etc/samba/backups/") && strings.HasSuffix(path, ".bak") {
			foundBackup = true
			break
		}
	}
	if !foundBackup {
		t.Error("preparing the include did not create a backup under /etc/samba/backups")
	}

	before := len(runner.files)
	if err := sambashares.EnsureShareConfigWithRetention(context.Background(), runner, 30); err != nil {
		t.Fatalf("second EnsureShareConfigWithRetention() error = %v", err)
	}
	if len(runner.files) != before {
		t.Errorf("second prepare wrote the include again: %d files before, %d after", before, len(runner.files))
	}
}

func TestCreateVerifiesConfiguredMainPath(t *testing.T) {
	runner := newFakeEditRunner("[global]\n   workgroup = LAB\ninclude /etc/samba/smb.d/*.conf\n[public]\n   path = /srv/public\n")
	runner.failDefaultTestparm = true

	err := sambashares.CreateWithRetention(context.Background(), runner, sambashares.ShareInput{
		Name: "test4", Path: "/srv/test4", ReadOnly: true, ValidUsers: "staff",
	}, 30)
	if err != nil {
		t.Fatalf("CreateWithRetention() error = %v", err)
	}
	if runner.files["/etc/samba/smb.d/test4.conf"] == "" {
		t.Fatalf("test4 drop-in was not created")
	}
	if !strings.Contains(runner.files["/etc/samba/smb.d/test4.conf"], "[test4]") {
		t.Errorf("test4 drop-in missing section:\n%s", runner.files["/etc/samba/smb.d/test4.conf"])
	}
}

func TestCreateTestrNormalizesBroadDropInInclude(t *testing.T) {
	runner := newFakeEditRunner("[global]\n   workgroup = LAB\ninclude /etc/samba/smb.d/\n[public]\n   path = /srv/public\n")
	runner.files["/etc/samba/smb.d/gdbcommands"] = "bt\nquit\n"

	err := sambashares.CreateWithRetention(context.Background(), runner, sambashares.ShareInput{
		Name: "Testr", Path: "/srv/testr", ReadOnly: true, ValidUsers: "staff",
	}, 30)
	if err != nil {
		t.Fatalf("CreateWithRetention() error = %v", err)
	}
	main := runner.files["/etc/samba/smb.conf"]
	if !strings.Contains(main, "include = /etc/samba/smb.d/managed-includes.conf") {
		t.Errorf("manifest include missing:\n%s", main)
	}
	if !strings.Contains(main, "include = /etc/samba/smb.d/00-global.conf") {
		t.Errorf("global include missing:\n%s", main)
	}
	if strings.Contains(main, "*.conf") {
		t.Errorf("wildcard include still present:\n%s", main)
	}
	if runner.files["/etc/samba/smb.d/00-global.conf"] == "" {
		t.Errorf("global drop-in was not migrated")
	}
	if runner.files["/etc/samba/smb.d/gdbcommands"] != "bt\nquit\n" {
		t.Errorf("gdbcommands was modified: %q", runner.files["/etc/samba/smb.d/gdbcommands"])
	}
	manifest := runner.files["/etc/samba/smb.d/managed-includes.conf"]
	if !strings.Contains(manifest, "include = /etc/samba/smb.d/Testr.conf") {
		t.Errorf("Testr missing from manifest:\n%s", manifest)
	}
	if strings.Contains(manifest, "gdbcommands") {
		t.Errorf("gdbcommands leaked into manifest:\n%s", manifest)
	}
	dropIn := runner.files["/etc/samba/smb.d/Testr.conf"]
	if dropIn == "" {
		t.Fatalf("Testr drop-in was not created")
	}
	for _, want := range []string{"[Testr]", "path = /srv/testr", "read only = yes", "valid users = staff"} {
		if !strings.Contains(dropIn, want) {
			t.Errorf("Testr drop-in missing %q:\n%s", want, dropIn)
		}
	}
}

func TestCreateSambaShareAppendsSectionAndReloads(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)

	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{
		Name: "archive", Path: "/srv/archive", Comment: "Long term", ReadOnly: true, ValidUsers: "staff",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(runner.contents) != 4 {
		t.Fatalf("writes = %d, want drop-in, main config, manifest and global: %d", len(runner.contents), len(runner.contents))
	}
	dropIn := runner.contents[0]
	main := runner.contents[1]
	manifest := runner.contents[2]
	global := runner.contents[3]
	for _, want := range []string{"[archive]", "path = /srv/archive", "comment = Long term", "read only = yes", "valid users = staff"} {
		if !strings.Contains(dropIn, want) {
			t.Errorf("drop-in missing %q\n%s", want, dropIn)
		}
	}
	if !strings.HasPrefix(main, editTestConfig) {
		t.Errorf("existing main configuration was not preserved:\n%s", main)
	}
	if !strings.Contains(main, "include = /etc/samba/smb.d/managed-includes.conf") {
		t.Errorf("global manifest include missing:\n%s", main)
	}
	if !strings.Contains(manifest, "include = /etc/samba/smb.d/archive.conf") {
		t.Errorf("archive missing from manifest:\n%s", manifest)
	}
	if !strings.Contains(global, "[global]") || !strings.Contains(global, "workgroup = LAB") {
		t.Errorf("global drop-in was not migrated:\n%s", global)
	}
	if !strings.Contains(main, "[public]") {
		t.Errorf("existing share disappeared from main config:\n%s", main)
	}
	if runner.files["/etc/samba/smb.d/archive.conf"] != dropIn {
		t.Errorf("drop-in file not stored as written")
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
	runner := newFakeEditRunner(editTestConfig)
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{Name: "public", Path: "/srv/public", ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "existiert bereits") {
		t.Fatalf("Create() error = %v, want duplicate", err)
	}
	if len(runner.contents) != 0 {
		t.Fatalf("writes = %d, want 0", len(runner.contents))
	}
}

func TestCreateSambaShareRequiresExistingDirectory(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)
	runner.missingDir = true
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
	runner := newFakeEditRunner(editTestConfig)
	runner.nonRoot = true
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{Name: "archive", Path: "/srv/archive", ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("Create() error = %v, want root requirement", err)
	}
	if len(runner.contents) != 0 {
		t.Fatalf("writes = %d, want 0", len(runner.contents))
	}
}

func TestCreateSambaShareRollsBackInvalidConfiguration(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)
	runner.testparmErr = errors.New("syntax error")
	err := sambashares.Create(context.Background(), runner, sambashares.ShareInput{Name: "archive", Path: "/srv/archive", ReadOnly: false, ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "zurückgerollt") {
		t.Fatalf("Create() error = %v, want rollback", err)
	}
	restored := false
	for _, command := range runner.commands {
		if strings.HasPrefix(command, "cp -a ") && strings.Contains(command, ".bak") && strings.HasSuffix(command, " '/etc/samba/smb.conf'") {
			restored = true
		}
	}
	if !restored {
		t.Fatalf("no restore command in %v", runner.commands)
	}
}

func TestUpdateSambaShareChangesValuesAndKeepsPeers(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/archive", Comment: "Updated", ReadOnly: false, ValidUsers: "staff",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if len(runner.contents) != 4 {
		t.Fatalf("writes = %d, want drop-in, main config, manifest and global: %d", len(runner.contents), len(runner.contents))
	}
	dropIn := runner.contents[0]
	main := runner.contents[1]
	manifest := runner.contents[2]
	global := runner.contents[3]
	for _, want := range []string{"path = /srv/archive", "comment = Updated", "read only = no", "valid users = staff"} {
		if !strings.Contains(dropIn, want) {
			t.Errorf("drop-in missing %q\n%s", want, dropIn)
		}
	}
	if strings.Contains(dropIn, "[global]") {
		t.Errorf("drop-in should contain only the share:\n%s", dropIn)
	}
	if !strings.Contains(main, "include = /etc/samba/smb.d/managed-includes.conf") {
		t.Errorf("global manifest include missing:\n%s", main)
	}
	if !strings.Contains(manifest, "include = /etc/samba/smb.d/public.conf") {
		t.Errorf("public missing from manifest:\n%s", manifest)
	}
	if !strings.Contains(global, "[global]") || !strings.Contains(global, "workgroup = LAB") {
		t.Errorf("global drop-in was not migrated:\n%s", global)
	}
	if strings.Contains(main, "[public]") {
		t.Errorf("share was not migrated out of the main config:\n%s", main)
	}
	if !strings.Contains(main, "[global]") {
		t.Errorf("global section missing from main config:\n%s", main)
	}
}

func TestUpdateSambaShareDeactivatesWhenLastPeerRemoved(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)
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
	runner := newFakeEditRunner(config)
	err := sambashares.Update(context.Background(), runner, "public", sambashares.ShareInput{
		Name: "public", Path: "/srv/public", ReadOnly: true, ValidUsers: "staff",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	written := runner.contents[0]
	if !strings.Contains(written, "read only = yes") {
		t.Errorf("read only was not updated\n%s", written)
	}
	if strings.Contains(written, "writable") {
		t.Errorf("stale writable directive remains\n%s", written)
	}
	if strings.Contains(runner.contents[1], "[public]") {
		t.Errorf("share was not migrated out of the main config:\n%s", runner.contents[1])
	}
}

func TestUpdateSambaShareRequiresExistingSection(t *testing.T) {
	runner := newFakeEditRunner(editTestConfig)
	err := sambashares.Update(context.Background(), runner, "missing", sambashares.ShareInput{Name: "missing", Path: "/srv/missing", ValidUsers: "staff"})
	if err == nil || !strings.Contains(err.Error(), "nicht gefunden") {
		t.Fatalf("Update() error = %v, want missing section", err)
	}
	if len(runner.contents) != 0 {
		t.Fatalf("writes = %d, want 0", len(runner.contents))
	}
}
