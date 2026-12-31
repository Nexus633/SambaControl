package hostprobe

import (
	"context"
	"strings"
)

func detectPackageManager(ctx context.Context, runner Runner) string {
	for _, manager := range []string{"apt-get", "dnf", "yum", "zypper"} {
		if output, err := probeOutput(ctx, runner, "command -v "+manager); err == nil && strings.TrimSpace(output) != "" {
			return manager
		}
	}
	return ""
}

func missingCommands(facts Facts) []string {
	required := []string{
		"smbd", "nmbd", "smbcontrol", "smbstatus", "pdbedit", "smbpasswd", "testparm",
		"setfacl", "getfacl", "getent", "id", "groupadd", "useradd", "usermod", "gpasswd", "groupdel", "find",
	}
	if facts.SELinuxMode == SELinuxEnforcing {
		required = append(required, "semanage", "restorecon")
	}
	if facts.PrivilegeMode == PrivilegeRoot {
		required = append(required, "sudo")
	}
	missing := make([]string, 0)
	seen := make(map[string]bool)
	for _, command := range required {
		if _, ok := facts.Binaries[command]; ok || seen[command] {
			continue
		}
		seen[command] = true
		missing = append(missing, command)
	}
	return missing
}

func missingPackages(facts Facts, missing []string) []string {
	packages := make([]string, 0)
	seen := make(map[string]bool)
	for _, command := range missing {
		pkg := packageForCommand(command, facts.OSFamily)
		if pkg == "" || seen[pkg] {
			continue
		}
		seen[pkg] = true
		packages = append(packages, pkg)
	}
	return packages
}

func packageForCommand(command, family string) string {
	switch command {
	case "setfacl", "getfacl":
		return "acl"
	case "smbd", "nmbd", "smbcontrol", "smbstatus", "pdbedit", "smbpasswd", "testparm", "samba":
		return "samba"
	case "groupadd", "useradd", "usermod", "gpasswd", "groupdel":
		switch family {
		case "debian":
			return "passwd"
		case "rhel":
			return "shadow-utils"
		case "suse":
			return "shadow"
		}
	case "id":
		return "coreutils"
	case "find":
		return "findutils"
	case "semanage":
		return "policycoreutils-python-utils"
	case "restorecon":
		return "policycoreutils"
	case "sudo":
		return "sudo"
	}
	return ""
}

func buildInstallCommands(facts Facts) []string {
	if len(facts.MissingPackages) == 0 {
		return []string{}
	}
	packages := strings.Join(facts.MissingPackages, " ")
	switch facts.PackageManager {
	case "apt-get":
		return []string{"apt-get update", "DEBIAN_FRONTEND=noninteractive apt-get install -y " + packages}
	case "dnf":
		return []string{"dnf install -y " + packages}
	case "yum":
		return []string{"yum install -y " + packages}
	case "zypper":
		return []string{"zypper install -y " + packages}
	}
	return []string{}
}

func checkServices(ctx context.Context, runner Runner, facts Facts) []ServiceStatus {
	if facts.InitSystem != "systemd" {
		return []ServiceStatus{}
	}
	services := make([]ServiceStatus, 0, len(facts.ServiceNames))
	for _, name := range facts.ServiceNames {
		if name == "" {
			continue
		}
		unit := name + ".service"
		if output, err := probeOutput(ctx, runner, "systemctl list-unit-files "+unit+" --no-legend"); err != nil || strings.TrimSpace(output) == "" {
			continue
		}
		_, activeErr := probeOutput(ctx, runner, "systemctl is-active --quiet "+unit)
		services = append(services, ServiceStatus{Name: name, Active: activeErr == nil})
	}
	return services
}

func buildServiceCommands(facts Facts) []string {
	if facts.InitSystem != "systemd" {
		return []string{}
	}
	missing := make([]string, 0)
	for _, service := range facts.Services {
		if !service.Active {
			missing = append(missing, service.Name)
		}
	}
	if len(missing) == 0 {
		return []string{}
	}
	return []string{"systemctl enable --now " + strings.Join(missing, " ")}
}

func checkACLSupport(ctx context.Context, runner Runner, facts Facts) string {
	if _, ok := facts.Binaries["setfacl"]; !ok {
		return "missing"
	}
	command := "tmpdir=$(mktemp -d) && setfacl -m u:nobody:rwx \"$tmpdir\" >/dev/null 2>&1; rc=$?; rm -rf \"$tmpdir\"; exit $rc"
	if _, err := probeOutput(ctx, runner, command); err != nil {
		return "unsupported"
	}
	return "ok"
}

// ApplyPrivilegeMode updates PrivilegeMode, missing packages/commands, Issues, and Ready on facts.
func ApplyPrivilegeMode(facts *Facts, mode string) {
	if facts == nil {
		return
	}
	facts.PrivilegeMode = mode
	facts.MissingCommands = missingCommands(*facts)
	facts.MissingPackages = missingPackages(*facts, facts.MissingCommands)
	facts.InstallCommands = buildInstallCommands(*facts)
	facts.Issues = buildIssues(*facts)
	facts.Ready = isFactsReady(*facts)
}

func applyRunnerPrivilegeMode(facts *Facts, runner any) {
	provider, ok := runner.(PrivilegeModeProvider)
	if !ok {
		return
	}
	if mode := provider.PrivilegeMode(); mode != "" {
		ApplyPrivilegeMode(facts, mode)
	}
}

func isFactsReady(facts Facts) bool {
	if facts.PrivilegeMode == PrivilegeSudoPasswordRequired || facts.PrivilegeMode == PrivilegeSudoUnavailable {
		return false
	}
	return len(facts.MissingCommands) == 0 &&
		len(facts.MissingPackages) == 0 &&
		len(facts.InstallCommands) == 0 &&
		len(facts.ServiceCommands) == 0 &&
		facts.ConfigValid &&
		facts.ConfigPrepared &&
		facts.SambaVersion != "" &&
		facts.ACLStatus != "unsupported"
}

func buildIssues(facts Facts) []string {
	issues := make([]string, 0)
	if facts.PrivilegeMode == PrivilegeSudoPasswordRequired {
		issues = append(issues, "Sudo-Passwort erforderlich, um Verwaltungsbefehle als Nicht-Root-Benutzer auszuführen.")
	} else if facts.PrivilegeMode == PrivilegeSudoUnavailable {
		issues = append(issues, "sudo ist auf diesem Server nicht verfügbar oder der Benutzer hat keine sudo-Berechtigung.")
	}
	for _, command := range facts.MissingCommands {
		issues = append(issues, "Fehlt: "+command)
	}
	for _, pkg := range facts.MissingPackages {
		issues = append(issues, "Paket fehlt: "+pkg)
	}
	for _, service := range facts.Services {
		if !service.Active {
			issues = append(issues, "Dienst nicht aktiv: "+service.Name)
		}
	}
	if facts.ACLStatus == "missing" {
		issues = append(issues, "ACL-Werkzeuge fehlen (Paket acl).")
	} else if facts.ACLStatus == "unsupported" {
		issues = append(issues, "POSIX-ACLs könnten auf dem Dateisystem nicht verfügbar sein.")
	}
	if !facts.ConfigValid {
		issues = append(issues, "Samba-Konfiguration ist ungültig oder nicht lesbar.")
	}
	if !facts.ConfigPrepared {
		issues = append(issues, "Samba-Konfigurationsstruktur (/etc/samba/smb.d, /etc/samba/backups) ist noch nicht eingerichtet.")
	}
	if facts.PackageManager == "" && len(facts.MissingPackages) > 0 {
		issues = append(issues, "Paketmanager nicht erkannt; Installation manuell durchführen.")
	}
	return issues
}

func serviceCandidates(family string) []string {
	switch family {
	case "debian":
		return []string{"smbd", "nmbd"}
	case "rhel", "suse":
		return []string{"smb", "nmb"}
	default:
		return []string{"smbd", "smb", "nmbd", "nmb"}
	}
}
