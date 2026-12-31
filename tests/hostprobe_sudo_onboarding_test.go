package tests

import (
	"slices"
	"strings"
	"testing"

	"SambaClient/internal/hostprobe"
)

func baseReadyBatchOutput(pkgMgr, osID, withSudo string) string {
	binaries := "smbd=/usr/sbin/smbd\nnmbd=/usr/sbin/nmbd\nsmbcontrol=/usr/bin/smbcontrol\nsmbstatus=/usr/bin/smbstatus\npdbedit=/usr/bin/pdbedit\nsmbpasswd=/usr/bin/smbpasswd\ntestparm=/usr/bin/testparm\nsetfacl=/usr/bin/setfacl\ngetfacl=/usr/bin/getfacl\ngetent=/usr/bin/getent\nid=/usr/bin/id\ngroupadd=/usr/sbin/groupadd\nuseradd=/usr/sbin/useradd\nusermod=/usr/sbin/usermod\ngpasswd=/usr/sbin/gpasswd\ngroupdel=/usr/sbin/groupdel\nfind=/usr/bin/find\n"
	if withSudo != "" {
		binaries += "sudo=" + withSudo + "\n"
	}
	return "===SC_SECTION:OS_RELEASE===\nID=" + osID + "\nNAME=\"" + osID + "\"\nVERSION_ID=\"12\"\n" +
		"===SC_SECTION:UNAME_S===\nLinux\n" +
		"===SC_SECTION:PID1===\nsystemd\n" +
		"===SC_SECTION:BINARIES===\n" + binaries +
		"===SC_SECTION:SMBD_VER===\nVersion 4.19.0\n" +
		"===SC_SECTION:CONFIG_PATH===\n/etc/samba/smb.conf\n" +
		"===SC_SECTION:CONFIG_VALID===\n1\n" +
		"===SC_SECTION:PKG_MGR===\n" + pkgMgr + "\n" +
		"===SC_SECTION:SERVICES===\nsmbd=active\n" +
		"===SC_SECTION:ACL_STATUS===\nok\n" +
		"===SC_SECTION:SELINUX===\nDisabled\n" +
		"===SC_SECTION:LAYOUT_OK===\n1\n" +
		"===SC_SECTION:FIREWALL===\n"
}

func TestRootOnboardingChecksAndInstallsSudoWhenMissing(t *testing.T) {
	if !strings.Contains(hostprobe.BuildBatchProbeScript(), " sudo;") {
		t.Fatal("expected batch probe script to check sudo binary")
	}

	// Debian minimal as root without sudo -> must include sudo in install commands and Ready=false.
	debFacts := hostprobe.ParseBatchProbeOutput(baseReadyBatchOutput("apt-get", "debian", ""))
	hostprobe.ApplyPrivilegeMode(&debFacts, hostprobe.PrivilegeRoot)
	if debFacts.Ready {
		t.Fatal("expected Ready=false when root is connected and sudo is missing")
	}
	if !slices.Contains(debFacts.MissingCommands, "sudo") {
		t.Fatalf("expected sudo in MissingCommands, got %v", debFacts.MissingCommands)
	}
	if !slices.Contains(debFacts.MissingPackages, "sudo") {
		t.Fatalf("expected sudo in MissingPackages, got %v", debFacts.MissingPackages)
	}
	if !slices.Contains(debFacts.InstallCommands, "DEBIAN_FRONTEND=noninteractive apt-get install -y sudo") {
		t.Fatalf("expected apt-get install sudo in InstallCommands, got %v", debFacts.InstallCommands)
	}

	// RHEL minimal as root without sudo -> dnf install -y sudo.
	rhelFacts := hostprobe.ParseBatchProbeOutput(baseReadyBatchOutput("dnf", "rocky", ""))
	hostprobe.ApplyPrivilegeMode(&rhelFacts, hostprobe.PrivilegeRoot)
	if !slices.Contains(rhelFacts.InstallCommands, "dnf install -y sudo") {
		t.Fatalf("expected dnf install -y sudo in InstallCommands, got %v", rhelFacts.InstallCommands)
	}

	// Once sudo is present -> Ready=true and no install commands.
	readyFacts := hostprobe.ParseBatchProbeOutput(baseReadyBatchOutput("apt-get", "debian", "/usr/bin/sudo"))
	if readyFacts.Binaries["sudo"] != "/usr/bin/sudo" {
		t.Fatalf("expected Binaries[sudo]=/usr/bin/sudo, got %q", readyFacts.Binaries["sudo"])
	}
	hostprobe.ApplyPrivilegeMode(&readyFacts, hostprobe.PrivilegeRoot)
	if !readyFacts.Ready || len(readyFacts.InstallCommands) != 0 {
		t.Fatalf("expected Ready=true with sudo present, got Ready=%v InstallCommands=%v", readyFacts.Ready, readyFacts.InstallCommands)
	}
}

func TestNonRootWithoutSudoReportsUnavailableWithoutInstallCommand(t *testing.T) {
	facts := hostprobe.ParseBatchProbeOutput(baseReadyBatchOutput("apt-get", "debian", ""))
	hostprobe.ApplyPrivilegeMode(&facts, hostprobe.PrivilegeSudoUnavailable)
	if facts.Ready {
		t.Fatal("expected Ready=false when PrivilegeSudoUnavailable")
	}
	if slices.Contains(facts.InstallCommands, "DEBIAN_FRONTEND=noninteractive apt-get install -y sudo") {
		t.Fatalf("did not expect sudo install command for non-root user without sudo, got %v", facts.InstallCommands)
	}
	foundIssue := false
	for _, issue := range facts.Issues {
		if strings.Contains(issue, "sudo") {
			foundIssue = true
			break
		}
	}
	if !foundIssue {
		t.Fatalf("expected missing-sudo issue in Issues, got %v", facts.Issues)
	}
}
