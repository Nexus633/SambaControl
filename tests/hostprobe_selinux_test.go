package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/hostprobe"
)

func TestProbeDetectsMissingSELinuxToolsOnEnforcingRHEL(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": `NAME="Rocky Linux"
ID=rocky
ID_LIKE="rhel fedora"
VERSION_ID="10.3"`,
		"cat /proc/1/comm":                           "systemd\n",
		"command -v smbd":                            "/usr/sbin/smbd\n",
		"command -v nmbd":                            "/usr/sbin/nmbd\n",
		"command -v smbcontrol":                      "/usr/bin/smbcontrol\n",
		"command -v smbstatus":                       "/usr/bin/smbstatus\n",
		"command -v pdbedit":                         "/usr/bin/pdbedit\n",
		"command -v smbpasswd":                       "/usr/bin/smbpasswd\n",
		"command -v testparm":                        "/usr/bin/testparm\n",
		"command -v setfacl":                         "/usr/bin/setfacl\n",
		"command -v getfacl":                         "/usr/bin/getfacl\n",
		"command -v getent":                          "/usr/bin/getent\n",
		"command -v id":                              "/usr/bin/id\n",
		"command -v groupadd":                        "/usr/sbin/groupadd\n",
		"command -v useradd":                         "/usr/sbin/useradd\n",
		"command -v usermod":                         "/usr/sbin/usermod\n",
		"command -v gpasswd":                         "/usr/sbin/gpasswd\n",
		"command -v groupdel":                        "/usr/sbin/groupdel\n",
		"command -v find":                            "/usr/bin/find\n",
		"command -v dnf":                             "/usr/bin/dnf\n",
		"command -v restorecon":                      "/usr/sbin/restorecon\n",
		"smbd -V":                                    "Version 4.21.3\n",
		"testparm -s --parameter-name='config file'": "/etc/samba/smb.conf\n",
		"testparm -s >/dev/null 2>&1":                "",
		"tmpdir=$(mktemp -d) && setfacl -m u:nobody:rwx \"$tmpdir\" >/dev/null 2>&1; rc=$?; rm -rf \"$tmpdir\"; exit $rc": "",
		"command -v getenforce >/dev/null 2>&1 && getenforce": "Enforcing\n",
		"test -d /etc/samba/smb.d && test -d /etc/samba/backups && test -f /etc/samba/smb.d/00-global.conf && test -f /etc/samba/smb.d/managed-includes.conf": "",
	}}

	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.SELinuxMode != hostprobe.SELinuxEnforcing {
		t.Fatalf("SELinuxMode = %q, want enforcing", facts.SELinuxMode)
	}
	if facts.Ready {
		t.Fatalf("Ready = true, want false when semanage is missing")
	}
	if !containsString(facts.MissingCommands, "semanage") {
		t.Fatalf("MissingCommands = %v, want semanage", facts.MissingCommands)
	}
	if !containsString(facts.MissingPackages, "policycoreutils-python-utils") {
		t.Fatalf("MissingPackages = %v, want policycoreutils-python-utils", facts.MissingPackages)
	}
	if !containsString(facts.InstallCommands, "dnf install -y policycoreutils-python-utils") {
		t.Fatalf("InstallCommands = %v, want dnf install policycoreutils-python-utils", facts.InstallCommands)
	}
	if !strings.Contains(strings.Join(facts.Warnings, "\n"), "SELinux") {
		t.Fatalf("Warnings = %v, want SELinux warning while semanage is missing", facts.Warnings)
	}
}

func TestParseBatchProbeOutputSELinuxModesAndTools(t *testing.T) {
	base := `===SC_SECTION:OS_RELEASE===
NAME="Rocky Linux"
ID=rocky
ID_LIKE="rhel fedora"
VERSION_ID="10.3"
===SC_SECTION:UNAME_S===
Linux
===SC_SECTION:PID1===
systemd
===SC_SECTION:BINARIES===
smbd=/usr/sbin/smbd
nmbd=/usr/sbin/nmbd
smbcontrol=/usr/bin/smbcontrol
smbstatus=/usr/bin/smbstatus
pdbedit=/usr/bin/pdbedit
smbpasswd=/usr/bin/smbpasswd
testparm=/usr/bin/testparm
setfacl=/usr/bin/setfacl
getfacl=/usr/bin/getfacl
getent=/usr/bin/getent
id=/usr/bin/id
groupadd=/usr/sbin/groupadd
useradd=/usr/sbin/useradd
usermod=/usr/sbin/usermod
gpasswd=/usr/sbin/gpasswd
groupdel=/usr/sbin/groupdel
find=/usr/bin/find
`
	tail := `===SC_SECTION:SMBD_VER===
Version 4.21.3
===SC_SECTION:CONFIG_PATH===
/etc/samba/smb.conf
===SC_SECTION:CONFIG_VALID===
1
===SC_SECTION:PKG_MGR===
dnf
===SC_SECTION:SERVICES===
smb=active
===SC_SECTION:ACL_STATUS===
ok
===SC_SECTION:LAYOUT_OK===
1
`

	enforcingReady := hostprobe.ParseBatchProbeOutput(base + "semanage=/usr/sbin/semanage\nrestorecon=/usr/sbin/restorecon\n" + tail + "===SC_SECTION:SELINUX===\nEnforcing\n")
	if enforcingReady.SELinuxMode != hostprobe.SELinuxEnforcing || !enforcingReady.Ready {
		t.Fatalf("enforcingReady = %+v, want SELinuxMode=enforcing Ready=true", enforcingReady)
	}
	if len(enforcingReady.MissingCommands) != 0 || len(enforcingReady.Warnings) != 0 {
		t.Fatalf("unexpected missing commands or warnings when SELinux tools installed: missing=%v warnings=%v", enforcingReady.MissingCommands, enforcingReady.Warnings)
	}

	permissive := hostprobe.ParseBatchProbeOutput(base + tail + "===SC_SECTION:SELINUX===\nPermissive\n")
	if permissive.SELinuxMode != hostprobe.SELinuxPermissive || !permissive.Ready {
		t.Fatalf("permissive = %+v, want SELinuxMode=permissive Ready=true without semanage", permissive)
	}

	disabled := hostprobe.ParseBatchProbeOutput(base + tail + "===SC_SECTION:SELINUX===\nDisabled\n")
	if disabled.SELinuxMode != hostprobe.SELinuxDisabled || !disabled.Ready {
		t.Fatalf("disabled = %+v, want SELinuxMode=disabled Ready=true without semanage", disabled)
	}
}

type fakeRockySELinuxPrepareRunner struct {
	installed bool
	files     map[string]string
	commands  []string
}

func (r *fakeRockySELinuxPrepareRunner) Output(ctx context.Context, command string) (string, error) {
	return r.Execute(ctx, command, "")
}

func (r *fakeRockySELinuxPrepareRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	r.commands = append(r.commands, command)
	if r.files == nil {
		r.files = map[string]string{"/etc/samba/smb.conf": "[global]\n   workgroup = WORKGROUP\n"}
	}
	switch {
	case command == "cat /etc/os-release":
		return "NAME=\"Rocky Linux\"\nID=rocky\nVERSION_ID=\"10.3\"\nID_LIKE=\"rhel fedora\"", nil
	case command == "cat /proc/1/comm":
		return "systemd", nil
	case command == "command -v dnf":
		return "/usr/bin/dnf", nil
	case strings.HasPrefix(command, "command -v apt-get") || strings.HasPrefix(command, "command -v yum") || strings.HasPrefix(command, "command -v zypper"):
		return "", errors.New("missing")
	case command == "command -v getenforce >/dev/null 2>&1 && getenforce":
		return "Enforcing", nil
	case strings.HasPrefix(command, "dnf install -y "):
		r.installed = true
		return "", nil
	case command == "systemctl list-unit-files smb.service --no-legend":
		return "smb.service enabled", nil
	case command == "systemctl is-active --quiet smb.service":
		return "", nil
	case strings.HasPrefix(command, "command -v "):
		bin := strings.TrimPrefix(command, "command -v ")
		switch bin {
		case "smbd", "nmbd", "smbcontrol", "smbstatus", "pdbedit", "smbpasswd", "testparm",
			"setfacl", "getfacl", "getent", "id", "groupadd", "useradd", "usermod", "gpasswd", "groupdel", "find", "restorecon":
			return "/usr/sbin/" + bin, nil
		case "semanage":
			if r.installed {
				return "/usr/sbin/semanage", nil
			}
			return "", errors.New("missing")
		default:
			return "", errors.New("missing")
		}
	case command == "smbd -V":
		return "Version 4.21.3", nil
	case strings.Contains(command, "setfacl -m u:nobody:rwx"):
		return "", nil
	case command == "testparm -s --parameter-name='config file'":
		return "Load smb config files from /etc/samba/smb.conf\n", nil
	case command == "testparm -s >/dev/null 2>&1" || strings.HasPrefix(command, "testparm -s "):
		return "", nil
	case strings.HasPrefix(command, "test -d /etc/samba/smb.d &&"):
		if r.files["/etc/samba/smb.d/00-global.conf"] != "" && r.files["/etc/samba/smb.d/managed-includes.conf"] != "" {
			return "", nil
		}
		return "", errors.New("missing layout")
	case command == "id -un":
		return "root", nil
	case command == "id -u":
		return "0", nil
	case strings.HasPrefix(command, "mkdir -p ") || strings.HasPrefix(command, "chmod ") || strings.HasPrefix(command, "find ") ||
		strings.HasPrefix(command, "install -m 0600 ") || command == "smbcontrol all reload-config":
		return "", nil
	case strings.HasPrefix(command, "test -e "):
		path := strings.Trim(strings.TrimPrefix(command, "test -e "), "'")
		if _, ok := r.files[path]; ok {
			return "", nil
		}
		return "", errors.New("missing")
	case strings.HasPrefix(command, "cat > "):
		target := strings.Trim(strings.TrimPrefix(command, "cat > "), "'")
		if idx := strings.Index(target, ".tmp-"); idx > 0 {
			target = target[:idx]
		}
		r.files[target] = stdin
		return "", nil
	case strings.HasPrefix(command, "mv "):
		parts := strings.Fields(command)
		if len(parts) >= 3 {
			src := strings.Trim(parts[1], "'")
			dst := strings.Trim(parts[2], "'")
			if idx := strings.Index(src, ".tmp-"); idx > 0 {
				src = src[:idx]
			}
			r.files[dst] = r.files[src]
		}
		return "", nil
	case strings.HasPrefix(command, "/bin/cat "):
		path := strings.Trim(strings.TrimPrefix(command, "/bin/cat "), "'")
		return r.files[path], nil
	case strings.Contains(command, "@@FILE@@"):
		return "", nil
	}
	return "", errors.New("unexpected command: " + command)
}

func TestPrepareHostInstallsSELinuxPackageOnRockyEnforcing(t *testing.T) {
	runner := &fakeRockySELinuxPrepareRunner{}
	facts, err := appcore.PrepareHost(context.Background(), runner, 30, "p1", nil, nil)
	if err != nil {
		t.Fatalf("PrepareHost() error = %v", err)
	}
	if !facts.Ready || facts.SELinuxMode != hostprobe.SELinuxEnforcing {
		t.Fatalf("facts = %+v, want Ready=true SELinuxMode=enforcing", facts)
	}
	if !containsString(runner.commands, "dnf install -y policycoreutils-python-utils") {
		t.Fatalf("expected dnf install policycoreutils-python-utils in %v", runner.commands)
	}
}
