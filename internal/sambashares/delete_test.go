package sambashares

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestRenderDeleteRemovesSectionAndKeepsTrailingComments(t *testing.T) {
	content := "[global]\n   workgroup = WORKGROUP\n\n[public]\n   path = /srv/public\n   read only = yes\n\n# keep me\n[archive]\n   path = /srv/archive\n"
	got, err := renderDelete(content, "public")
	if err != nil {
		t.Fatalf("renderDelete() error = %v", err)
	}
	if strings.Contains(got, "[public]") {
		t.Fatalf("deleted section still present:\n%s", got)
	}
	if !strings.Contains(got, "[archive]") || !strings.Contains(got, "# keep me") {
		t.Fatalf("following section or comment was lost:\n%s", got)
	}
}

type deleteTestRunner struct {
	config  string
	written string
	closes  int
}

func (r *deleteTestRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	switch {
	case command == "id -un":
		return "root", nil
	case command == "id -u":
		return "0", nil
	case strings.HasPrefix(command, "testparm -s --parameter-name="):
		return "Load smb config files from /etc/samba/smb.conf\n", nil
	case strings.HasPrefix(command, "/bin/cat "):
		return r.config, nil
	case strings.HasPrefix(command, "cat > "):
		r.written = stdin
		return "", nil
	case strings.HasPrefix(command, "cp -a "), strings.HasPrefix(command, "mv "):
		return "", nil
	case command == "testparm -s":
		return "[archive]\n   path = /srv/archive\n", nil
	case command == "smbcontrol all reload-config":
		return "", nil
	case strings.HasPrefix(command, "smbcontrol all close-share "):
		r.closes++
		return "", nil
	default:
		return "", fmt.Errorf("unexpected command: %s", command)
	}
}

func TestDeleteRemovesShareAndKeepsDirectory(t *testing.T) {
	runner := &deleteTestRunner{
		config: "[global]\n   workgroup = WORKGROUP\n\n[public]\n   path = /srv/public\n   read only = yes\n\n[archive]\n   path = /srv/archive\n",
	}
	if err := Delete(context.Background(), runner, "public"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if !strings.Contains(runner.written, "[archive]") {
		t.Fatalf("following share missing from rewritten config:\n%s", runner.written)
	}
	if strings.Contains(runner.written, "[public]") {
		t.Fatalf("deleted share still present in rewritten config:\n%s", runner.written)
	}
	if runner.closes != 1 {
		t.Fatalf("close-share calls = %d, want 1", runner.closes)
	}
}

func TestDeleteRejectsSpecialShare(t *testing.T) {
	err := Delete(context.Background(), &deleteTestRunner{}, "homes")
	if err == nil || !strings.Contains(err.Error(), "Sonderfreigabe") {
		t.Fatalf("Delete() error = %v, want special-share error", err)
	}
}