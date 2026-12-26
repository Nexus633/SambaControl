package tests

import (
	"context"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

const globalTestConfig = "[global]\n" +
	"   workgroup = LAB\n" +
	"   # original comment that must stay in smb.conf\n" +
	"   security = user\n" +
	"include = /etc/samba/smb.d/other.conf\n" +
	"\n" +
	"[public]\n" +
	"   path = /srv/public\n"

func TestGlobalConfigMigrationAndSaveLeavesMainSettings(t *testing.T) {
	ctx := context.Background()
	runner := newFakeEditRunner(globalTestConfig)

	global, err := sambashares.ReadGlobalConfig(ctx, runner)
	if err != nil {
		t.Fatalf("ReadGlobalConfig() error = %v", err)
	}
	for _, want := range []string{"workgroup = LAB", "security = user", "[global]"} {
		if !strings.Contains(global, want) {
			t.Errorf("migrated global missing %q:\n%s", want, global)
		}
	}
	for _, unwanted := range []string{"# original comment", "include =", "[public]"} {
		if strings.Contains(global, unwanted) {
			t.Errorf("global migration leaked %q:\n%s", unwanted, global)
		}
	}

	updated := strings.Replace(global, "workgroup = LAB", "workgroup = NEW", 1)
	if err := sambashares.SaveGlobalConfigWithRetention(ctx, runner, updated, 30); err != nil {
		t.Fatalf("SaveGlobalConfigWithRetention() error = %v", err)
	}

	main := runner.files["/etc/samba/smb.conf"]
	if !strings.HasPrefix(main, "[global]\n   workgroup = LAB") {
		t.Errorf("main global settings were rewritten:\n%s", main)
	}
	if !strings.Contains(main, "include = /etc/samba/smb.d/managed-includes.conf") ||
		!strings.Contains(main, "include = /etc/samba/smb.d/00-global.conf") {
		t.Errorf("main is missing the managed includes:\n%s", main)
	}
	if !strings.Contains(main, "[public]") {
		t.Errorf("main share section was lost:\n%s", main)
	}

	savedGlobal := runner.files["/etc/samba/smb.d/00-global.conf"]
	if !strings.Contains(savedGlobal, "workgroup = NEW") {
		t.Errorf("global drop-in was not updated:\n%s", savedGlobal)
	}
	manifest := runner.files["/etc/samba/smb.d/managed-includes.conf"]
	if strings.Contains(manifest, "00-global.conf") {
		t.Errorf("global drop-in leaked into share manifest:\n%s", manifest)
	}

	reloaded, err := sambashares.ReadGlobalConfig(ctx, runner)
	if err != nil {
		t.Fatalf("ReadGlobalConfig() after save error = %v", err)
	}
	if !strings.Contains(reloaded, "workgroup = NEW") {
		t.Errorf("global drop-in not reloaded into the editor:\n%s", reloaded)
	}
}
