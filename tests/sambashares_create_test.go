package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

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
