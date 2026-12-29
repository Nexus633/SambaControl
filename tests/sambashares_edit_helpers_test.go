package tests

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"
	"strings"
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
		for _, target := range splitQuoteFields(strings.TrimPrefix(command, "rm -f ")) {
			delete(r.files, target)
		}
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
	case command == "getent group 'primaryonly'":
		return "primaryonly:x:1005:", nil
	case command == "getent passwd":
		return "staff:x:1000:1005::/home/staff:/bin/bash\n", nil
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
	case strings.Contains(command, "sha256sum"):
		return r.backupChecksums(), nil
	}
	return "", fmt.Errorf("unexpected command: %s", command)
}

func (r *fakeEditRunner) backupChecksums() string {
	paths := make([]string, 0)
	for path := range r.files {
		if strings.HasPrefix(path, "/etc/samba/backups/") && strings.HasSuffix(path, ".bak") {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	var builder strings.Builder
	for _, path := range paths {
		fmt.Fprintf(&builder, "%x  %s\n", sha256.Sum256([]byte(r.files[path])), path)
	}
	return builder.String()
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
