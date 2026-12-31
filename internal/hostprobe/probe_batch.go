package hostprobe

import (
	"context"
	"strings"
)

// BatchProbeRunner is optionally implemented by runners that can execute
// the single-roundtrip host probe script.
type BatchProbeRunner interface {
	Runner
	RunBatchProbe(ctx context.Context, script string) (string, error)
}

const batchProbeScript = `printf '===SC_SECTION:OS_RELEASE===\n'
if [ -r /etc/os-release ]; then cat /etc/os-release; else printf '__SC_MISSING__\n'; fi
printf '\n===SC_SECTION:UNAME_S===\n'
uname -s 2>/dev/null || true
printf '\n===SC_SECTION:PID1===\n'
cat /proc/1/comm 2>/dev/null || true
printf '\n===SC_SECTION:BINARIES===\n'
for b in smbd nmbd smbcontrol smbstatus pdbedit smbpasswd testparm samba setfacl getfacl getent id groupadd useradd usermod gpasswd groupdel find semanage restorecon sudo; do
  p=$(command -v "$b" 2>/dev/null || true)
  if [ -z "$p" ]; then
    if [ -x "/usr/sbin/$b" ]; then p="/usr/sbin/$b"
    elif [ -x "/usr/bin/$b" ]; then p="/usr/bin/$b"
    fi
  fi
  if [ -n "$p" ]; then printf '%s=%s\n' "$b" "$p"; fi
done
printf '\n===SC_SECTION:SMBD_VER===\n'
if command -v smbd >/dev/null 2>&1; then smbd -V 2>/dev/null || true
elif [ -x /usr/sbin/smbd ]; then /usr/sbin/smbd -V 2>/dev/null || true
elif [ -x /usr/bin/smbd ]; then /usr/bin/smbd -V 2>/dev/null || true
fi
printf '\n===SC_SECTION:SAMBA_VER===\n'
if command -v samba >/dev/null 2>&1; then samba -V 2>/dev/null || true
elif [ -x /usr/sbin/samba ]; then /usr/sbin/samba -V 2>/dev/null || true
elif [ -x /usr/bin/samba ]; then /usr/bin/samba -V 2>/dev/null || true
fi
printf '\n===SC_SECTION:CONFIG_PATH===\n'
tp=$(command -v testparm 2>/dev/null || true)
if [ -z "$tp" ]; then
  if [ -x /usr/sbin/testparm ]; then tp="/usr/sbin/testparm"
  elif [ -x /usr/bin/testparm ]; then tp="/usr/bin/testparm"
  fi
fi
if [ -n "$tp" ]; then
  "$tp" -s --parameter-name='config file' 2>/dev/null || true
fi
printf '\n===SC_SECTION:CONFIG_VALID===\n'
if [ -n "$tp" ] && "$tp" -s >/dev/null 2>&1; then printf '1\n'; else printf '0\n'; fi
printf '\n===SC_SECTION:PKG_MGR===\n'
for m in apt-get dnf yum zypper; do
  if command -v "$m" >/dev/null 2>&1; then printf '%s\n' "$m"; break; fi
done
printf '\n===SC_SECTION:SERVICES===\n'
if command -v systemctl >/dev/null 2>&1; then
  for s in smbd nmbd smb nmb; do
    if [ -n "$(systemctl list-unit-files "$s.service" --no-legend 2>/dev/null)" ]; then
      if systemctl is-active --quiet "$s.service" 2>/dev/null; then
        printf '%s=active\n' "$s"
      else
        printf '%s=inactive\n' "$s"
      fi
    fi
  done
fi
printf '\n===SC_SECTION:ACL_STATUS===\n'
if ! command -v setfacl >/dev/null 2>&1 && [ ! -x /usr/bin/setfacl ] && [ ! -x /usr/sbin/setfacl ]; then
  printf 'missing\n'
else
  tmpdir=$(mktemp -d 2>/dev/null || true)
  if [ -n "$tmpdir" ] && setfacl -m u:nobody:rwx "$tmpdir" >/dev/null 2>&1; then
    printf 'ok\n'
  else
    printf 'unsupported\n'
  fi
  if [ -n "$tmpdir" ]; then rm -rf "$tmpdir"; fi
fi
printf '\n===SC_SECTION:SELINUX===\n'
if command -v getenforce >/dev/null 2>&1; then getenforce 2>/dev/null || true
elif [ -x /usr/sbin/getenforce ]; then /usr/sbin/getenforce 2>/dev/null || true
fi
printf '\n===SC_SECTION:LAYOUT_OK===\n'
if test -d /etc/samba/smb.d && test -d /etc/samba/backups && test -f /etc/samba/smb.d/00-global.conf && test -f /etc/samba/smb.d/managed-includes.conf; then
  printf '1\n'
else
  printf '0\n'
fi
printf '\n===SC_SECTION:FIREWALL===\n'
` + FirewallProbeCommand

// BuildBatchProbeScript returns the fixed, read-only shell script for single-roundtrip probing.
func BuildBatchProbeScript() string {
	return batchProbeScript
}

func probeWithBatchRunner(ctx context.Context, runner BatchProbeRunner) (Facts, error) {
	if err := ctx.Err(); err != nil {
		return emptyFacts(), err
	}
	output, err := runner.RunBatchProbe(ctx, batchProbeScript)
	if contextErr := ctx.Err(); contextErr != nil {
		return emptyFacts(), contextErr
	}
	if err != nil && strings.TrimSpace(output) == "" {
		return emptyFacts(), err
	}
	facts := ParseBatchProbeOutput(output)
	applyRunnerPrivilegeMode(&facts, runner)
	return facts, nil
}

func emptyFacts() Facts {
	return Facts{
		Binaries:        make(map[string]string),
		ServiceNames:    []string{},
		MissingPackages: []string{},
		MissingCommands: []string{},
		InstallCommands: []string{},
		ServiceCommands: []string{},
		Services:        []ServiceStatus{},
		Issues:          []string{},
		Warnings:        []string{},
	}
}

// ParseBatchProbeOutput parses the sectioned output of BuildBatchProbeScript into Facts.
func ParseBatchProbeOutput(output string) Facts {
	facts := emptyFacts()
	sections := splitBatchSections(output)

	osRelease := strings.TrimSpace(sections["OS_RELEASE"])
	osReleaseMissing := osRelease == "" || osRelease == "__SC_MISSING__"
	if !osReleaseMissing {
		facts.OSName, facts.OSVersion, facts.OSFamily = parseOSRelease(osRelease)
	}
	if facts.OSName == "" || facts.OSFamily == "unknown" || facts.OSFamily == "" {
		uname := strings.TrimSpace(sections["UNAME_S"])
		if facts.OSName == "" {
			facts.OSName = uname
		}
		if (facts.OSFamily == "unknown" || facts.OSFamily == "") && uname != "" {
			facts.OSFamily = "other"
		}
	}
	if facts.OSName == "" {
		facts.OSName = "Unknown Linux"
		facts.Warnings = append(facts.Warnings, "Betriebssystem konnte nicht eindeutig erkannt werden.")
	}
	if facts.OSFamily == "unknown" || facts.OSFamily == "" {
		facts.OSFamily = "other"
	}
	if facts.OSFamily == "other" {
		facts.Warnings = append(facts.Warnings, "Betriebssystemfamilie ist nicht Debian, RHEL oder SUSE; Dienstnamen können abweichen.")
	}
	if facts.OSVersion == "" {
		facts.Warnings = append(facts.Warnings, "Betriebssystemversion konnte nicht erkannt werden.")
	}
	if osReleaseMissing {
		facts.Warnings = append(facts.Warnings, "/etc/os-release ist nicht verfügbar; Betriebssystem wurde per uname ermittelt.")
	}

	facts.InitSystem = detectInitSystem(sections["PID1"])
	if facts.InitSystem == "unknown" {
		facts.Warnings = append(facts.Warnings, "Init-System konnte nicht erkannt werden.")
	}

	for _, line := range strings.Split(sections["BINARIES"], "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, pathVal, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(pathVal) != "" {
			facts.Binaries[strings.TrimSpace(name)] = strings.TrimSpace(pathVal)
		}
	}
	facts.SmbdPath = facts.Binaries["smbd"]
	facts.TestparmPath = facts.Binaries["testparm"]
	if facts.SmbdPath == "" {
		facts.Warnings = append(facts.Warnings, "smbd wurde nicht gefunden.")
	}
	if facts.TestparmPath == "" {
		facts.Warnings = append(facts.Warnings, "testparm wurde nicht gefunden.")
	}

	facts.SambaVersion = parseSambaVersion(sections["SMBD_VER"])
	if facts.SambaVersion == "" {
		facts.SambaVersion = parseSambaVersion(sections["SAMBA_VER"])
	}
	if facts.SambaVersion == "" {
		facts.Warnings = append(facts.Warnings, "Samba-Version konnte nicht aus smbd -V oder samba -V gelesen werden.")
	}

	if facts.TestparmPath != "" {
		trimmedPath := strings.TrimSpace(sections["CONFIG_PATH"])
		if strings.HasPrefix(trimmedPath, "/") && !strings.ContainsAny(trimmedPath, "\r\n") {
			facts.ConfigPath = trimmedPath
		}
		facts.ConfigValid = strings.TrimSpace(sections["CONFIG_VALID"]) == "1"
		if facts.ConfigPath == "" && facts.ConfigValid {
			facts.ConfigPath = "/etc/samba/smb.conf"
		}
		if !facts.ConfigValid {
			facts.Warnings = append(facts.Warnings, "testparm -s meldet eine ungültige oder nicht lesbare Samba-Konfiguration.")
		}
	}
	if facts.ConfigPath == "" {
		facts.ConfigPath = "/etc/samba/smb.conf"
	}

	facts.ServiceNames = serviceCandidates(facts.OSFamily)
	facts.PackageManager = strings.TrimSpace(sections["PKG_MGR"])
	facts.SELinuxMode = NormalizeSELinuxMode(sections["SELINUX"])
	facts.MissingCommands = missingCommands(facts)
	facts.MissingPackages = missingPackages(facts, facts.MissingCommands)
	facts.InstallCommands = buildInstallCommands(facts)
	facts.Services = parseBatchServices(facts, sections["SERVICES"])
	facts.ServiceCommands = buildServiceCommands(facts)

	aclStatus := strings.TrimSpace(sections["ACL_STATUS"])
	if aclStatus == "" {
		if _, ok := facts.Binaries["setfacl"]; !ok {
			aclStatus = "missing"
		} else {
			aclStatus = "unsupported"
		}
	}
	facts.ACLStatus = aclStatus

	appendSELinuxWarning(&facts)

	facts.ConfigPrepared = strings.TrimSpace(sections["LAYOUT_OK"]) == "1"
	facts.FirewallBackend, facts.FirewallStatus, facts.FirewallCommand = ParseFirewallProbeOutput(sections["FIREWALL"])
	facts.Issues = buildIssues(facts)
	facts.PreflightPassed = facts.OSName != "" && facts.OSVersion != "" && facts.OSFamily != "other" && facts.InitSystem != "unknown" && facts.SmbdPath != "" && facts.TestparmPath != "" && facts.SambaVersion != "" && facts.ConfigValid
	facts.Ready = isFactsReady(facts)
	return facts
}

func splitBatchSections(output string) map[string]string {
	sections := make(map[string]string)
	var currentName string
	var currentLines []string
	flush := func() {
		if currentName != "" {
			sections[currentName] = strings.Join(currentLines, "\n")
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "===SC_SECTION:") && strings.HasSuffix(line, "===") {
			flush()
			currentName = strings.TrimSuffix(strings.TrimPrefix(line, "===SC_SECTION:"), "===")
			currentLines = nil
			continue
		}
		if currentName != "" {
			currentLines = append(currentLines, line)
		}
	}
	flush()
	return sections
}

func parseBatchServices(facts Facts, section string) []ServiceStatus {
	if facts.InitSystem != "systemd" {
		return []ServiceStatus{}
	}
	statusByName := make(map[string]bool)
	for _, line := range strings.Split(section, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, state, ok := strings.Cut(line, "=")
		if ok {
			statusByName[strings.TrimSpace(name)] = strings.TrimSpace(state) == "active"
		}
	}
	services := make([]ServiceStatus, 0, len(facts.ServiceNames))
	for _, candidate := range facts.ServiceNames {
		if candidate == "" {
			continue
		}
		if active, exists := statusByName[candidate]; exists {
			services = append(services, ServiceStatus{Name: candidate, Active: active})
		}
	}
	return services
}
