package tests

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestRenderDeleteRemovesSectionAndKeepsTrailingComments(t *testing.T) {
	content := "[global]\n   workgroup = WORKGROUP\n\n[public]\n   path = /srv/public\n   read only = yes\n\n# keep me\n[archive]\n   path = /srv/archive\n"
	got, err := sambashares.RenderDelete(content, "public")
	if err != nil {
		t.Fatalf("RenderDelete() error = %v", err)
	}
	if strings.Contains(got, "[public]") {
		t.Fatalf("deleted section still present:\n%s", got)
	}
	if !strings.Contains(got, "[archive]") || !strings.Contains(got, "# keep me") {
		t.Fatalf("following section or comment was lost:\n%s", got)
	}
}

type deleteTestRunner struct {
	config   string
	files    map[string]string
	written  string
	contents []string
	closes   int
}

func splitDeleteFields(command string) []string {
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

func deleteUnquote(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '\'' && value[len(value)-1] == '\'') || (value[0] == '"' && value[len(value)-1] == '"') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

func (r *deleteTestRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	if r.files == nil {
		r.files = map[string]string{"/etc/samba/smb.conf": r.config}
	}
	switch {
	case command == "id -un":
		return "root", nil
	case command == "id -u":
		return "0", nil
	case strings.HasPrefix(command, "testparm -s --parameter-name="):
		return "Load smb config files from /etc/samba/smb.conf\n", nil
	case strings.HasPrefix(command, "cat > "):
		target := deleteUnquote(strings.TrimPrefix(command, "cat > "))
		if index := strings.Index(target, ".tmp-"); index > 0 {
			target = target[:index]
		}
		r.files[target] = stdin
		r.written = stdin
		r.contents = append(r.contents, stdin)
		return "", nil
	case strings.HasPrefix(command, "mv "):
		parts := splitDeleteFields(command)
		if len(parts) >= 3 {
			if content, ok := r.files[parts[1]]; ok {
				r.files[parts[2]] = content
			}
			delete(r.files, parts[1])
		}
		return "", nil
	case strings.HasPrefix(command, "cp -a "), strings.HasPrefix(command, "install -m 0600 "):
		parts := splitDeleteFields(command)
		if len(parts) >= 4 || (len(parts) == 3 && strings.HasPrefix(command, "cp -a ")) {
			src := parts[len(parts)-2]
			dst := parts[len(parts)-1]
			if content, ok := r.files[src]; ok {
				r.files[dst] = content
			}
		}
		return "", nil
	case strings.HasPrefix(command, "rm -f "):
		delete(r.files, deleteUnquote(strings.TrimPrefix(command, "rm -f ")))
		return "", nil
	case strings.HasPrefix(command, "/bin/cat "), strings.HasPrefix(command, "/usr/bin/cat "), strings.HasPrefix(command, "cat "):
		path := deleteUnquote(strings.TrimSpace(strings.TrimPrefix(command, "cat ")))
		if content, ok := r.files[path]; ok {
			return content, nil
		}
		return "", fmt.Errorf("no such file: %s", path)
	case strings.HasPrefix(command, "for f in "):
		return "", nil
	case command == "testparm -s":
		var effective strings.Builder
		if main, ok := r.files["/etc/samba/smb.conf"]; ok {
			effective.WriteString(main)
			if !strings.HasSuffix(main, "\n") {
				effective.WriteString("\n")
			}
		}
		return effective.String(), nil
	case strings.HasPrefix(command, "testparm -s ") && !strings.Contains(command, "--parameter-name"):
		if main, ok := r.files["/etc/samba/smb.conf"]; ok {
			return main, nil
		}
		return "", nil
	case strings.HasPrefix(command, "test -e "):
		if _, ok := r.files[deleteUnquote(strings.TrimPrefix(command, "test -e "))]; ok {
			return "", nil
		}
		return "", fmt.Errorf("no such file")
	case strings.HasPrefix(command, "test -d "):
		return "", nil
	case strings.HasPrefix(command, "mkdir -p "), strings.HasPrefix(command, "chmod "),
		strings.HasPrefix(command, "setfacl "), strings.HasPrefix(command, "find "),
		strings.HasPrefix(command, "smbcontrol all reload-config"):
		return "", nil
	case strings.HasPrefix(command, "smbcontrol all close-share "):
		r.closes++
		return "", nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func TestDeleteRemovesShareAndKeepsDirectory(t *testing.T) {
	runner := &deleteTestRunner{
		config: "[global]\n   workgroup = WORKGROUP\n\n[public]\n   path = /srv/public\n   read only = yes\n\n[archive]\n   path = /srv/archive\n",
	}
	if err := sambashares.Delete(context.Background(), runner, "public"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	foundMain := false
	for _, content := range runner.contents {
		if strings.Contains(content, "[archive]") && !strings.Contains(content, "[public]") {
			foundMain = true
			break
		}
	}
	if !foundMain {
		t.Fatalf("following share missing from rewritten config: %#v", runner.contents)
	}
	if runner.closes != 1 {
		t.Fatalf("close-share calls = %d, want 1", runner.closes)
	}
}

func TestDeleteRejectsSpecialShare(t *testing.T) {
	err := sambashares.Delete(context.Background(), &deleteTestRunner{}, "homes")
	if err == nil || !strings.Contains(err.Error(), "Sonderfreigabe") {
		t.Fatalf("Delete() error = %v, want special-share error", err)
	}
}
