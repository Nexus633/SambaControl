package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/hostprobe"
)

func TestParseBatchProbeOutputFirewallModesDoNotBlockReady(t *testing.T) {
	readyBatch := `===SC_SECTION:OS_RELEASE===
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
semanage=/usr/sbin/semanage
restorecon=/usr/sbin/restorecon
===SC_SECTION:SMBD_VER===
Version 4.24.5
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
===SC_SECTION:SELINUX===
Enforcing
===SC_SECTION:LAYOUT_OK===
1
===SC_SECTION:FIREWALL===
`

	blocked := hostprobe.ParseBatchProbeOutput(readyBatch + "firewalld=blocked\n")
	if !blocked.Ready {
		t.Fatalf("expected Ready=true when firewalld=blocked (strict opt-in), got %+v", blocked)
	}
	if blocked.FirewallBackend != hostprobe.FirewallFirewalld || blocked.FirewallStatus != hostprobe.FirewallStatusBlocked {
		t.Fatalf("unexpected firewall facts: %+v", blocked)
	}
	if blocked.FirewallCommand != "firewall-cmd --permanent --add-service=samba && firewall-cmd --reload" {
		t.Fatalf("FirewallCommand = %q", blocked.FirewallCommand)
	}

	ufwBlocked := hostprobe.ParseBatchProbeOutput(readyBatch + "ufw=blocked\n")
	if ufwBlocked.FirewallBackend != hostprobe.FirewallUFW || ufwBlocked.FirewallStatus != hostprobe.FirewallStatusBlocked {
		t.Fatalf("unexpected ufw blocked facts: %+v", ufwBlocked)
	}
	if ufwBlocked.FirewallCommand != "ufw allow Samba" {
		t.Fatalf("ufw FirewallCommand = %q", ufwBlocked.FirewallCommand)
	}

	allowed := hostprobe.ParseBatchProbeOutput(readyBatch + "firewalld=allowed\n")
	if allowed.FirewallStatus != hostprobe.FirewallStatusAllowed || allowed.FirewallCommand != "" {
		t.Fatalf("unexpected allowed facts: %+v", allowed)
	}
}

type fakeFirewallRunner struct {
	firewalldRunning bool
	ufwActive        bool
	ufwHasSambaApp   bool
	ufwAllowed       bool
	cmds             []string
}

func (r *fakeFirewallRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.cmds = append(r.cmds, command)
	switch command {
	case "command -v firewall-cmd":
		if r.firewalldRunning {
			return "/usr/bin/firewall-cmd", nil
		}
		return "", errors.New("not found")
	case "test -x /usr/bin/firewall-cmd":
		return "", errors.New("not found")
	case "firewall-cmd --state":
		if r.firewalldRunning {
			return "running", nil
		}
		return "not running", errors.New("not running")
	case "firewall-cmd --permanent --add-service=samba", "firewall-cmd --permanent --remove-service=samba", "firewall-cmd --reload", "firewall-cmd --query-service=samba":
		return "success", nil
	case "command -v ufw":
		if r.ufwActive {
			return "/usr/sbin/ufw", nil
		}
		return "", errors.New("not found")
	case "test -x /usr/sbin/ufw":
		return "", errors.New("not found")
	case "ufw status":
		if !r.ufwActive {
			return "Status: inactive", nil
		}
		if r.ufwAllowed {
			return "Status: active\nTo Action From\n-- ------ ----\nSamba ALLOW Anywhere\n", nil
		}
		return "Status: active\n", nil
	case "ufw app info Samba >/dev/null 2>&1":
		if r.ufwHasSambaApp {
			return "", nil
		}
		return "", errors.New("no profile")
	case "ufw allow Samba", "ufw allow 445/tcp":
		r.ufwAllowed = true
		return "Rules updated", nil
	case "ufw delete allow Samba", "ufw delete allow 445/tcp":
		r.ufwAllowed = false
		return "Rule deleted", nil
	}
	return "", errors.New("unexpected command: " + command)
}

func TestAllowSambaFirewallBackends(t *testing.T) {
	ctx := context.Background()

	fw := &fakeFirewallRunner{firewalldRunning: true}
	backend, err := hostprobe.AllowSambaFirewall(ctx, fw)
	if err != nil || backend != hostprobe.FirewallFirewalld {
		t.Fatalf("AllowSambaFirewall(firewalld) = (%q, %v)", backend, err)
	}
	if !containsString(fw.cmds, "firewall-cmd --permanent --add-service=samba") || !containsString(fw.cmds, "firewall-cmd --reload") {
		t.Fatalf("missing firewalld commands: %v", fw.cmds)
	}

	ufwApp := &fakeFirewallRunner{ufwActive: true, ufwHasSambaApp: true}
	backend, err = hostprobe.AllowSambaFirewall(ctx, ufwApp)
	if err != nil || backend != hostprobe.FirewallUFW {
		t.Fatalf("AllowSambaFirewall(ufw app) = (%q, %v)", backend, err)
	}
	if !containsString(ufwApp.cmds, "ufw allow Samba") {
		t.Fatalf("expected ufw allow Samba in %v", ufwApp.cmds)
	}

	ufwPort := &fakeFirewallRunner{ufwActive: true, ufwHasSambaApp: false}
	backend, err = hostprobe.AllowSambaFirewall(ctx, ufwPort)
	if err != nil || backend != hostprobe.FirewallUFW {
		t.Fatalf("AllowSambaFirewall(ufw port) = (%q, %v)", backend, err)
	}
	if !containsString(ufwPort.cmds, "ufw allow 445/tcp") {
		t.Fatalf("expected ufw allow 445/tcp fallback in %v", ufwPort.cmds)
	}

	none := &fakeFirewallRunner{}
	if _, err := hostprobe.AllowSambaFirewall(ctx, none); err == nil || !strings.Contains(err.Error(), "keine aktive Firewall") {
		t.Fatalf("AllowSambaFirewall(none) error = %v", err)
	}
}

func TestRemoveSambaFirewallBackends(t *testing.T) {
	ctx := context.Background()

	fw := &fakeFirewallRunner{firewalldRunning: true}
	backend, err := hostprobe.RemoveSambaFirewall(ctx, fw)
	if err != nil || backend != hostprobe.FirewallFirewalld {
		t.Fatalf("RemoveSambaFirewall(firewalld) = (%q, %v)", backend, err)
	}
	if !containsString(fw.cmds, "firewall-cmd --permanent --remove-service=samba") || !containsString(fw.cmds, "firewall-cmd --reload") {
		t.Fatalf("missing firewalld remove commands: %v", fw.cmds)
	}

	ufwApp := &fakeFirewallRunner{ufwActive: true, ufwAllowed: true}
	backend, err = hostprobe.RemoveSambaFirewall(ctx, ufwApp)
	if err != nil || backend != hostprobe.FirewallUFW {
		t.Fatalf("RemoveSambaFirewall(ufw) = (%q, %v)", backend, err)
	}
	if !containsString(ufwApp.cmds, "ufw delete allow Samba") {
		t.Fatalf("expected ufw delete allow Samba in %v", ufwApp.cmds)
	}

	none := &fakeFirewallRunner{}
	if _, err := hostprobe.RemoveSambaFirewall(ctx, none); err == nil || !strings.Contains(err.Error(), "keine aktive Firewall") {
		t.Fatalf("RemoveSambaFirewall(none) error = %v", err)
	}
}
