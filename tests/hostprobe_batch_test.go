package tests

import (
	"context"
	"strings"
	"testing"

	"SambaClient/internal/hostprobe"
)

type fakeBatchRunner struct {
	output string
	err    error
	calls  int
}

func (f *fakeBatchRunner) Output(context.Context, string) (string, error) {
	f.calls++
	return f.output, f.err
}

func (f *fakeBatchRunner) RunBatchProbe(context.Context, string) (string, error) {
	f.calls++
	return f.output, f.err
}

func TestBuildBatchProbeScriptHasAllSections(t *testing.T) {
	script := hostprobe.BuildBatchProbeScript()
	for _, section := range []string{
		"OS_RELEASE", "UNAME_S", "PID1", "BINARIES", "SMBD_VER", "SAMBA_VER",
		"CONFIG_PATH", "CONFIG_VALID", "PKG_MGR", "SERVICES", "ACL_STATUS", "SELINUX", "LAYOUT_OK",
	} {
		if !strings.Contains(script, "===SC_SECTION:"+section+"===") {
			t.Fatalf("batch script missing section %s", section)
		}
	}
}

func TestProbeUsesSingleBatchRoundtrip(t *testing.T) {
	batchOut := `===SC_SECTION:OS_RELEASE===
NAME="Debian GNU/Linux"
ID=debian
VERSION_ID="13"
ID_LIKE=debian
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
gpasswd=/usr/bin/gpasswd
groupdel=/usr/sbin/groupdel
find=/usr/bin/find
===SC_SECTION:SMBD_VER===
Version 4.22.11-Debian
===SC_SECTION:SAMBA_VER===

===SC_SECTION:CONFIG_PATH===
/etc/samba/smb.conf
===SC_SECTION:CONFIG_VALID===
1
===SC_SECTION:PKG_MGR===
apt-get
===SC_SECTION:SERVICES===
smbd=active
nmbd=active
===SC_SECTION:ACL_STATUS===
ok
===SC_SECTION:SELINUX===

===SC_SECTION:LAYOUT_OK===
1`

	runner := &fakeBatchRunner{output: batchOut}
	facts, err := hostprobe.Probe(context.Background(), runner)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("batch runner calls = %d, want 1", runner.calls)
	}
	if !facts.Ready || !facts.PreflightPassed || !facts.ConfigPrepared {
		t.Fatalf("expected Ready=true, PreflightPassed=true, ConfigPrepared=true: %+v", facts)
	}
	if facts.OSFamily != "debian" || facts.OSVersion != "13" || facts.SambaVersion != "4.22.11" {
		t.Fatalf("unexpected OS/Samba facts: %+v", facts)
	}
	if len(facts.Services) != 2 || !facts.Services[0].Active {
		t.Fatalf("unexpected Services: %+v", facts.Services)
	}
}

func TestParseBatchProbeOutputEdgeCases(t *testing.T) {
	missingACL := `===SC_SECTION:OS_RELEASE===
NAME="Rocky Linux"
ID=rocky
ID_LIKE="rhel fedora"
VERSION_ID="9.4"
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
getent=/usr/bin/getent
id=/usr/bin/id
groupadd=/usr/sbin/groupadd
useradd=/usr/sbin/useradd
usermod=/usr/sbin/usermod
gpasswd=/usr/bin/gpasswd
groupdel=/usr/sbin/groupdel
find=/usr/bin/find
===SC_SECTION:SMBD_VER===
Version 4.19.5
===SC_SECTION:CONFIG_PATH===
Load smb config files from /etc/samba/smb.conf
Loaded services file OK.
/etc/samba/smb.conf
===SC_SECTION:CONFIG_VALID===
1
===SC_SECTION:PKG_MGR===
dnf
===SC_SECTION:SERVICES===
smb=active
smbd=inactive
===SC_SECTION:ACL_STATUS===
missing
===SC_SECTION:SELINUX===
Enforcing
===SC_SECTION:LAYOUT_OK===
0`

	facts := hostprobe.ParseBatchProbeOutput(missingACL)
	if facts.Ready || facts.ConfigPrepared {
		t.Fatalf("expected Ready=false and ConfigPrepared=false, got %+v", facts)
	}
	if facts.ConfigPath != "/etc/samba/smb.conf" {
		t.Fatalf("ConfigPath = %q, want fallback /etc/samba/smb.conf", facts.ConfigPath)
	}
	if facts.ACLStatus != "missing" || !containsString(facts.MissingPackages, "acl") {
		t.Fatalf("expected missing acl package, got ACLStatus=%q MissingPackages=%v", facts.ACLStatus, facts.MissingPackages)
	}
	if len(facts.Services) != 1 || facts.Services[0].Name != "smb" {
		t.Fatalf("expected only RHEL candidate 'smb', got %+v", facts.Services)
	}
	if len(facts.Warnings) == 0 || !strings.Contains(strings.Join(facts.Warnings, "\n"), "SELinux") {
		t.Fatalf("expected SELinux warning, got %v", facts.Warnings)
	}

	noOSRelease := `===SC_SECTION:OS_RELEASE===
__SC_MISSING__
===SC_SECTION:UNAME_S===
Linux
===SC_SECTION:PID1===
init`
	fallback := hostprobe.ParseBatchProbeOutput(noOSRelease)
	if fallback.OSName != "Linux" || fallback.OSFamily != "other" || fallback.InitSystem != "sysvinit" {
		t.Fatalf("unexpected fallback facts: %+v", fallback)
	}
}
