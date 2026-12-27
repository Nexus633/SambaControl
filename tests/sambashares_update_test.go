package tests

import (
	"context"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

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
