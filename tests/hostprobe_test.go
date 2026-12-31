package tests

import (
	"context"
	"errors"
	"testing"

	"SambaClient/internal/hostprobe"
)

func TestProbeReportsMissingAclAndInstallsPackage(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": `NAME="Debian GNU/Linux"
ID=debian
VERSION_ID="12"
ID_LIKE=debian`,
		"cat /proc/1/comm":                           "systemd\n",
		"command -v smbd":                            "/usr/sbin/smbd\n",
		"command -v nmbd":                            "/usr/sbin/nmbd\n",
		"command -v smbcontrol":                      "/usr/bin/smbcontrol\n",
		"command -v pdbedit":                         "/usr/bin/pdbedit\n",
		"command -v smbpasswd":                       "/usr/bin/smbpasswd\n",
		"command -v testparm":                        "/usr/bin/testparm\n",
		"command -v samba":                           "/usr/bin/samba\n",
		"command -v apt-get":                         "/usr/bin/apt-get\n",
		"command -v smbstatus":                       "/usr/bin/smbstatus\n",
		"command -v getent":                          "/usr/bin/getent\n",
		"command -v id":                              "/usr/bin/id\n",
		"command -v find":                            "/usr/bin/find\n",
		"command -v groupadd":                        "/usr/sbin/groupadd\n",
		"command -v useradd":                         "/usr/sbin/useradd\n",
		"command -v usermod":                         "/usr/sbin/usermod\n",
		"command -v gpasswd":                         "/usr/bin/gpasswd\n",
		"command -v groupdel":                        "/usr/sbin/groupdel\n",
		"smbd -V":                                    "Version 4.17.12-Debian\n",
		"testparm -s --parameter-name='config file'": "/etc/samba/smb.conf\n",
		"testparm -s >/dev/null 2>&1":                "",
	}}

	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.Ready {
		t.Fatalf("Ready = true, want false without ACL tools: %#v", facts)
	}
	if !containsString(facts.MissingCommands, "setfacl") || !containsString(facts.MissingCommands, "getfacl") {
		t.Fatalf("MissingCommands = %v, want ACL tools", facts.MissingCommands)
	}
	if !containsString(facts.MissingPackages, "acl") {
		t.Fatalf("MissingPackages = %v, want acl", facts.MissingPackages)
	}
	if !containsString(facts.InstallCommands, "apt-get update") {
		t.Fatalf("InstallCommands = %v, want apt-get update", facts.InstallCommands)
	}
	if facts.ACLStatus != "missing" {
		t.Fatalf("ACLStatus = %q, want missing", facts.ACLStatus)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestProbeBuildsHostFactsFromReadOnlyCommands(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": `NAME="Debian GNU/Linux"
ID=debian
VERSION_ID="12"
ID_LIKE=debian`,
		"cat /proc/1/comm":      "systemd\n",
		"command -v smbd":       "/usr/sbin/smbd\n",
		"command -v nmbd":       "/usr/sbin/nmbd\n",
		"command -v smbcontrol": "/usr/bin/smbcontrol\n",
		"command -v smbstatus":  "/usr/bin/smbstatus\n",
		"command -v pdbedit":    "/usr/bin/pdbedit\n",
		"command -v smbpasswd":  "/usr/bin/smbpasswd\n",
		"command -v testparm":   "/usr/bin/testparm\n",
		"command -v samba":      "/usr/bin/samba\n",
		"command -v setfacl":    "/usr/bin/setfacl\n",
		"command -v getfacl":    "/usr/bin/getfacl\n",
		"command -v getent":     "/usr/bin/getent\n",
		"command -v id":         "/usr/bin/id\n",
		"command -v groupadd":   "/usr/sbin/groupadd\n",
		"command -v useradd":    "/usr/sbin/useradd\n",
		"command -v usermod":    "/usr/sbin/usermod\n",
		"command -v gpasswd":    "/usr/bin/gpasswd\n",
		"command -v groupdel":   "/usr/sbin/groupdel\n",
		"command -v find":       "/usr/bin/find\n",
		"command -v sudo":       "/usr/bin/sudo\n",
		"tmpdir=$(mktemp -d) && setfacl -m u:nobody:rwx \"$tmpdir\" >/dev/null 2>&1; rc=$?; rm -rf \"$tmpdir\"; exit $rc": "",
		"smbd -V": "Version 4.17.12-Debian\n",
		"testparm -s --parameter-name='config file'": "/etc/samba/smb.conf\n",
		"testparm -s >/dev/null 2>&1":                "",
		"test -d /etc/samba/smb.d && test -d /etc/samba/backups && test -f /etc/samba/smb.d/00-global.conf && test -f /etc/samba/smb.d/managed-includes.conf": "",
	}}

	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.OSName != "Debian GNU/Linux" || facts.OSVersion != "12" || facts.OSFamily != "debian" {
		t.Fatalf("OS facts = (%q, %q, %q), want Debian GNU/Linux 12 debian", facts.OSName, facts.OSVersion, facts.OSFamily)
	}
	if facts.InitSystem != "systemd" || facts.SambaVersion != "4.17.12" {
		t.Fatalf("runtime facts = (%q, %q), want systemd and 4.17.12", facts.InitSystem, facts.SambaVersion)
	}
	if facts.ConfigPath != "/etc/samba/smb.conf" || !facts.ConfigValid || !facts.PreflightPassed {
		t.Fatalf("Samba preflight facts = %#v, want valid config and passing preflight", facts)
	}
	if facts.SmbdPath != "/usr/sbin/smbd" || facts.TestparmPath != "/usr/bin/testparm" {
		t.Fatalf("required binary paths = (%q, %q)", facts.SmbdPath, facts.TestparmPath)
	}
	if facts.Warnings == nil {
		t.Fatal("Warnings is nil; the Wails response would serialize this as null")
	}
	if len(facts.ServiceNames) == 0 || facts.ServiceNames[0] != "smbd" {
		t.Fatalf("service candidates = %v, want Debian smbd first", facts.ServiceNames)
	}
	allowedCommands := map[string]bool{
		"cat /etc/os-release": true, "cat /proc/1/comm": true, "uname -s": true,
		"command -v smbd": true, "command -v nmbd": true, "command -v smbcontrol": true,
		"command -v smbstatus": true, "command -v pdbedit": true, "command -v smbpasswd": true,
		"command -v testparm": true, "command -v samba": true, "command -v setfacl": true,
		"command -v getfacl": true, "command -v getent": true, "command -v id": true,
		"command -v groupadd": true, "command -v useradd": true, "command -v usermod": true,
		"command -v gpasswd": true, "command -v groupdel": true, "command -v find": true, "command -v sudo": true,
		"command -v apt-get": true, "command -v dnf": true, "command -v yum": true, "command -v zypper": true,
		"smbd -V": true, "samba -V": true,
		"systemctl list-unit-files smbd.service --no-legend":                                                              true,
		"systemctl is-active --quiet smbd.service":                                                                        true,
		"systemctl list-unit-files nmbd.service --no-legend":                                                              true,
		"systemctl is-active --quiet nmbd.service":                                                                        true,
		"tmpdir=$(mktemp -d) && setfacl -m u:nobody:rwx \"$tmpdir\" >/dev/null 2>&1; rc=$?; rm -rf \"$tmpdir\"; exit $rc": true,
		"testparm -s --parameter-name='config file'":                                                                      true, "testparm -s >/dev/null 2>&1": true,
		"command -v getenforce >/dev/null 2>&1 && getenforce":                                                               true,
		hostprobe.FirewallProbeCommand:                                                                                    true,
		"test -d /etc/samba/smb.d && test -d /etc/samba/backups && test -f /etc/samba/smb.d/00-global.conf && test -f /etc/samba/smb.d/managed-includes.conf": true,
	}
	for _, command := range runner.commands {
		if !allowedCommands[command] {
			t.Fatalf("host probe issued a command outside its fixed read-only allowlist: %q", command)
		}
	}
}

func TestProbeClassifiesFamilyFromIDLike(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": `NAME="Rocky Linux"
ID=rocky
ID_LIKE="rhel fedora"
VERSION_ID="9.4"`,
	}}
	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.OSFamily != "rhel" || facts.OSVersion != "9.4" {
		t.Fatalf("OS family/version = (%q, %q), want rhel 9.4", facts.OSFamily, facts.OSVersion)
	}
	if len(facts.ServiceNames) == 0 || facts.ServiceNames[0] != "smb" {
		t.Fatalf("service candidates = %v, want RHEL smb first", facts.ServiceNames)
	}
}

func TestProbeFallsBackToUnameAndMarksMissingSambaTools(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{"uname -s": "Linux\n", "cat /proc/1/comm": "init\n"}}
	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.OSName != "Linux" || facts.OSFamily != "other" || facts.InitSystem != "sysvinit" {
		t.Fatalf("fallback OS facts = (%q, %q, %q), want Linux/other/sysvinit", facts.OSName, facts.OSFamily, facts.InitSystem)
	}
	if facts.PreflightPassed || facts.ConfigValid || len(facts.Warnings) == 0 {
		t.Fatalf("missing Samba tools should block preflight: %#v", facts)
	}
}

func TestProbeFindsSmbdOutsideRestrictedPath(t *testing.T) {
	pathCheck := "if [ -x /usr/sbin/smbd ]; then printf '%s\\n' /usr/sbin/smbd; fi"
	versionFallback := "if [ -x /usr/sbin/smbd ]; then /usr/sbin/smbd -V; elif [ -x /usr/bin/smbd ]; then /usr/bin/smbd -V; else exit 127; fi"
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": `NAME="Debian GNU/Linux"
ID=debian
VERSION_ID="13"`,
		"cat /proc/1/comm":    "systemd",
		pathCheck:             "/usr/sbin/smbd",
		versionFallback:       "Version 4.22.0-Debian",
		"command -v testparm": "/usr/bin/testparm",
		"testparm -s --parameter-name='config file'": "/etc/samba/smb.conf",
		"testparm -s >/dev/null 2>&1":                "",
	}}

	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.SmbdPath != "/usr/sbin/smbd" || facts.SambaVersion != "4.22.0" || !facts.PreflightPassed {
		t.Fatalf("preflight facts = %#v, want /usr/sbin fallback and passing Debian check", facts)
	}
	if facts.InstallCommands == nil || facts.ServiceCommands == nil {
		t.Fatalf("command arrays = nil, want empty non-nil slices: %#v", facts)
	}
}

func TestProbeStopsBeforeCommandsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	runner := &fakeHostRunner{outputs: map[string]string{}}
	_, err := hostprobe.Probe(ctx, runner)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Probe() error = %v, want context.Canceled", err)
	}
	if len(runner.commands) != 0 {
		t.Fatalf("Probe() ran commands after cancellation: %v", runner.commands)
	}
}

func TestProbeReadyWithoutAdDcSambaBinary(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": "NAME=\"Debian GNU/Linux\"\nID=debian\nVERSION_ID=\"13\"\nID_LIKE=debian",
		"cat /proc/1/comm":    "systemd\n",
		"command -v smbd":     "/usr/sbin/smbd\n",
		"command -v nmbd":     "/usr/sbin/nmbd\n",
		"command -v smbcontrol": "/usr/bin/smbcontrol\n",
		"command -v smbstatus":  "/usr/bin/smbstatus\n",
		"command -v pdbedit":    "/usr/bin/pdbedit\n",
		"command -v smbpasswd":  "/usr/bin/smbpasswd\n",
		"command -v testparm":   "/usr/bin/testparm\n",
		"command -v setfacl":    "/usr/bin/setfacl\n",
		"command -v getfacl":    "/usr/bin/getfacl\n",
		"command -v getent":     "/usr/bin/getent\n",
		"command -v id":         "/usr/bin/id\n",
		"command -v groupadd":   "/usr/sbin/groupadd\n",
		"command -v useradd":    "/usr/sbin/useradd\n",
		"command -v usermod":    "/usr/sbin/usermod\n",
		"command -v gpasswd":    "/usr/bin/gpasswd\n",
		"command -v groupdel":   "/usr/sbin/groupdel\n",
		"command -v find":       "/usr/bin/find\n",
		"command -v sudo":       "/usr/bin/sudo\n",
		"tmpdir=$(mktemp -d) && setfacl -m u:nobody:rwx \"$tmpdir\" >/dev/null 2>&1; rc=$?; rm -rf \"$tmpdir\"; exit $rc": "",
		"smbd -V": "Version 4.22.11-Debian\n",
		"testparm -s --parameter-name='config file'": "/etc/samba/smb.conf\n",
		"testparm -s >/dev/null 2>&1":                "",
		"test -d /etc/samba/smb.d && test -d /etc/samba/backups && test -f /etc/samba/smb.d/00-global.conf && test -f /etc/samba/smb.d/managed-includes.conf": "",
	}}

	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if !facts.Ready || len(facts.MissingCommands) != 0 {
		t.Fatalf("Ready = %v, MissingCommands = %v, want ready without AD-DC samba binary", facts.Ready, facts.MissingCommands)
	}
}

func TestProbeReportsMissingManagedConfigLayout(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": "NAME=\"Debian GNU/Linux\"\nID=debian\nVERSION_ID=\"13\"\nID_LIKE=debian",
		"cat /proc/1/comm":    "systemd\n",
		"command -v smbd":     "/usr/sbin/smbd\n",
		"command -v nmbd":     "/usr/sbin/nmbd\n",
		"command -v smbcontrol": "/usr/bin/smbcontrol\n",
		"command -v smbstatus":  "/usr/bin/smbstatus\n",
		"command -v pdbedit":    "/usr/bin/pdbedit\n",
		"command -v smbpasswd":  "/usr/bin/smbpasswd\n",
		"command -v testparm":   "/usr/bin/testparm\n",
		"command -v setfacl":    "/usr/bin/setfacl\n",
		"command -v getfacl":    "/usr/bin/getfacl\n",
		"command -v getent":     "/usr/bin/getent\n",
		"command -v id":         "/usr/bin/id\n",
		"command -v groupadd":   "/usr/sbin/groupadd\n",
		"command -v useradd":    "/usr/sbin/useradd\n",
		"command -v usermod":    "/usr/sbin/usermod\n",
		"command -v gpasswd":    "/usr/bin/gpasswd\n",
		"command -v groupdel":   "/usr/sbin/groupdel\n",
		"command -v find":       "/usr/bin/find\n",
		"command -v sudo":       "/usr/bin/sudo\n",
		"tmpdir=$(mktemp -d) && setfacl -m u:nobody:rwx \"$tmpdir\" >/dev/null 2>&1; rc=$?; rm -rf \"$tmpdir\"; exit $rc": "",
		"smbd -V": "Version 4.22.11-Debian\n",
		"testparm -s --parameter-name='config file'": "/etc/samba/smb.conf\n",
		"testparm -s >/dev/null 2>&1":                "",
	}}

	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.ConfigPrepared || facts.Ready {
		t.Fatalf("ConfigPrepared=%v Ready=%v, want both false", facts.ConfigPrepared, facts.Ready)
	}
	if !containsString(facts.Issues, "Samba-Konfigurationsstruktur (/etc/samba/smb.d, /etc/samba/backups) ist noch nicht eingerichtet.") {
		t.Fatalf("Issues = %v, want missing config layout issue", facts.Issues)
	}
}

func TestProbeIgnoresMultilineTestparmBannerInConfigPath(t *testing.T) {
	runner := &fakeHostRunner{outputs: map[string]string{
		"cat /etc/os-release": "NAME=\"Debian GNU/Linux\"\nID=debian\nVERSION_ID=\"13\"\nID_LIKE=debian",
		"cat /proc/1/comm":    "systemd\n",
		"command -v testparm": "/usr/bin/testparm\n",
		"testparm -s --parameter-name='config file'": "Load smb config files from /etc/samba/smb.conf\nLoaded services file OK.\nWeak crypto is allowed by GnuTLS (e.g. NTLM as a compatibility fallback)\n/etc/samba/smb.conf",
	}}
	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if facts.ConfigPath != "/etc/samba/smb.conf" {
		t.Fatalf("ConfigPath = %q, want /etc/samba/smb.conf fallback", facts.ConfigPath)
	}
}

type fakeHostRunner struct {
	outputs  map[string]string
	commands []string
}

func (r *fakeHostRunner) Output(_ context.Context, command string) (string, error) {
	r.commands = append(r.commands, command)
	output, ok := r.outputs[command]
	if !ok {
		return "", errors.New("command unavailable in test fixture")
	}
	return output, nil
}
