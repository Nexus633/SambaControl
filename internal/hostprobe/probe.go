package hostprobe

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/crypto/ssh"
)

var sambaVersionPattern = regexp.MustCompile(`(?i)version\s+([0-9]+\.[0-9]+\.[0-9]+)`)

const layoutCheckCommand = "test -d /etc/samba/smb.d && test -d /etc/samba/backups && test -f /etc/samba/smb.d/00-global.conf && test -f /etc/samba/smb.d/managed-includes.conf"

// Facts contains read-only operating-system and Samba discovery results.
type Facts struct {
	OSName          string            `json:"osName"`
	OSVersion       string            `json:"osVersion"`
	OSFamily        string            `json:"osFamily"`
	InitSystem      string            `json:"initSystem"`
	SambaVersion    string            `json:"sambaVersion"`
	ConfigPath      string            `json:"configPath"`
	SmbdPath        string            `json:"smbdPath"`
	TestparmPath    string            `json:"testparmPath"`
	Binaries        map[string]string `json:"binaries"`
	ServiceNames    []string          `json:"serviceNames"`
	ConfigValid     bool              `json:"configValid"`
	ConfigPrepared  bool              `json:"configPrepared"`
	PreflightPassed bool              `json:"preflightPassed"`
	Ready           bool              `json:"ready"`
	PackageManager  string            `json:"packageManager"`
	MissingPackages []string          `json:"missingPackages"`
	MissingCommands []string          `json:"missingCommands"`
	InstallCommands []string          `json:"installCommands"`
	ServiceCommands []string          `json:"serviceCommands"`
	Services        []ServiceStatus   `json:"services"`
	ACLStatus       string            `json:"aclStatus"`
	SELinuxMode     string            `json:"selinuxMode,omitempty"`
	FirewallBackend string            `json:"firewallBackend,omitempty"`
	FirewallStatus  string            `json:"firewallStatus,omitempty"`
	FirewallCommand string            `json:"firewallCommand,omitempty"`
	PrivilegeMode   string            `json:"privilegeMode,omitempty"`
	Issues          []string          `json:"issues"`
	Warnings        []string          `json:"warnings"`
}

// ServiceStatus reports whether a detected Samba systemd unit is active.
type ServiceStatus struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// Runner executes one fixed, read-only diagnostic command on the remote host.
type Runner interface {
	Output(context.Context, string) (string, error)
}

// SSHRunner executes commands through an established SSH client.
type SSHRunner struct {
	client          *ssh.Client
	useSudo         bool
	privilegeMode   string
	preferPassword  atomic.Bool
	getSudoPassword func() string
	shellMu         sync.Mutex
	shell           *PersistentShell
	closed          bool
}

// NewSSHRunner adapts an SSH client to the remote command runner.
func NewSSHRunner(client *ssh.Client) *SSHRunner {
	return &SSHRunner{client: client}
}

// Execute runs a command with optional stdin and returns combined output.
// It is used for Samba user management, which needs to pipe passwords via stdin.
func (r *SSHRunner) Execute(ctx context.Context, command, stdin string) (string, error) {
	if r == nil || r.client == nil {
		return "", fmt.Errorf("SSH client is unavailable")
	}
	if r.useSudo {
		return r.executeWithSudo(ctx, command, stdin, false)
	}
	return r.executeRaw(ctx, command, stdin)
}

// Output runs the supplied diagnostic command and closes its session on cancellation.
func (r *SSHRunner) Output(ctx context.Context, command string) (string, error) {
	if r == nil || r.client == nil {
		return "", fmt.Errorf("SSH client is unavailable")
	}
	if r.useSudo {
		return r.executeWithSudo(ctx, command, "", true)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	session, err := r.client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	var output []byte
	var commandErr error
	done := make(chan struct{})
	go func() {
		output, commandErr = session.Output(command)
		close(done)
	}()
	select {
	case <-done:
		return strings.TrimSpace(string(output)), commandErr
	case <-ctx.Done():
		_ = session.Close()
		return "", ctx.Err()
	}
}

// RunBatchProbe executes the batched host-probe script and returns its raw output.
func (r *SSHRunner) RunBatchProbe(ctx context.Context, script string) (string, error) {
	return r.Output(ctx, script)
}

// Probe collects host facts. It invokes only fixed read-only commands and never uses profile data
// in a remote command string.
func Probe(ctx context.Context, runner Runner) (Facts, error) {
	facts := Facts{Binaries: make(map[string]string), ServiceNames: []string{}, MissingPackages: []string{}, MissingCommands: []string{}, InstallCommands: []string{}, ServiceCommands: []string{}, Services: []ServiceStatus{}, Issues: []string{}, Warnings: []string{}}
	if err := ctx.Err(); err != nil {
		return facts, err
	}
	if runner == nil {
		return facts, fmt.Errorf("host probe runner is unavailable")
	}
	if batchRunner, ok := runner.(BatchProbeRunner); ok {
		return probeWithBatchRunner(ctx, batchRunner)
	}

	osRelease, osReleaseErr := probeOutput(ctx, runner, "cat /etc/os-release")
	if err := ctx.Err(); err != nil {
		return facts, err
	}
	facts.OSName, facts.OSVersion, facts.OSFamily = parseOSRelease(osRelease)
	if facts.OSName == "" || facts.OSFamily == "unknown" {
		uname, _ := probeOutput(ctx, runner, "uname -s")
		if err := ctx.Err(); err != nil {
			return facts, err
		}
		if facts.OSName == "" {
			facts.OSName = strings.TrimSpace(uname)
		}
		if facts.OSFamily == "unknown" && strings.TrimSpace(uname) != "" {
			facts.OSFamily = "other"
		}
	}
	if facts.OSName == "" {
		facts.OSName = "Unknown Linux"
		facts.Warnings = append(facts.Warnings, "Betriebssystem konnte nicht eindeutig erkannt werden.")
	}
	if facts.OSFamily == "unknown" {
		facts.OSFamily = "other"
	}
	if facts.OSFamily == "other" {
		facts.Warnings = append(facts.Warnings, "Betriebssystemfamilie ist nicht Debian, RHEL oder SUSE; Dienstnamen können abweichen.")
	}
	if facts.OSVersion == "" {
		facts.Warnings = append(facts.Warnings, "Betriebssystemversion konnte nicht erkannt werden.")
	}
	if osReleaseErr != nil {
		facts.Warnings = append(facts.Warnings, "/etc/os-release ist nicht verfügbar; Betriebssystem wurde per uname ermittelt.")
	}

	pid1, _ := probeOutput(ctx, runner, "cat /proc/1/comm")
	if err := ctx.Err(); err != nil {
		return facts, err
	}
	facts.InitSystem = detectInitSystem(pid1)
	if facts.InitSystem == "unknown" {
		facts.Warnings = append(facts.Warnings, "Init-System konnte nicht erkannt werden.")
	}

	for _, binary := range []string{"smbd", "nmbd", "smbcontrol", "smbstatus", "pdbedit", "smbpasswd", "testparm", "samba", "setfacl", "getfacl", "getent", "id", "groupadd", "useradd", "usermod", "gpasswd", "groupdel", "find", "sudo"} {
		path, err := probeOutput(ctx, runner, "command -v "+binary)
		if err != nil || path == "" {
			path, err = findBinaryPath(ctx, runner, binary)
		}
		if err == nil && path != "" {
			facts.Binaries[binary] = path
		}
		if err := ctx.Err(); err != nil {
			return facts, err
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

	versionOutput, versionErr := runBinary(ctx, runner, "smbd", "-V")
	if versionErr != nil || parseSambaVersion(versionOutput) == "" {
		versionOutput, versionErr = runBinary(ctx, runner, "samba", "-V")
	}
	if err := ctx.Err(); err != nil {
		return facts, err
	}
	if versionErr == nil {
		facts.SambaVersion = parseSambaVersion(versionOutput)
	}
	if facts.SambaVersion == "" {
		facts.Warnings = append(facts.Warnings, "Samba-Version konnte nicht aus smbd -V oder samba -V gelesen werden.")
	}

	if facts.TestparmPath != "" {
		configPath, pathErr := runBinary(ctx, runner, "testparm", "-s --parameter-name='config file'")
		if pathErr == nil {
			trimmed := strings.TrimSpace(configPath)
			if strings.HasPrefix(trimmed, "/") && !strings.ContainsAny(trimmed, "\r\n") {
				facts.ConfigPath = trimmed
			}
		}
		_, validationErr := runBinary(ctx, runner, "testparm", "-s >/dev/null 2>&1")
		if err := ctx.Err(); err != nil {
			return facts, err
		}
		facts.ConfigValid = validationErr == nil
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
	facts.PackageManager = detectPackageManager(ctx, runner)
	facts.SELinuxMode = detectSELinuxMode(ctx, runner)
	if err := probeSELinuxBinaries(ctx, runner, &facts); err != nil {
		return facts, err
	}
	facts.MissingCommands = missingCommands(facts)
	facts.MissingPackages = missingPackages(facts, facts.MissingCommands)
	facts.InstallCommands = buildInstallCommands(facts)
	facts.Services = checkServices(ctx, runner, facts)
	facts.ServiceCommands = buildServiceCommands(facts)
	facts.ACLStatus = checkACLSupport(ctx, runner, facts)
	facts.FirewallBackend, facts.FirewallStatus, facts.FirewallCommand = detectFirewall(ctx, runner)
	appendSELinuxWarning(&facts)
	_, layoutErr := probeOutput(ctx, runner, layoutCheckCommand)
	if err := ctx.Err(); err != nil {
		return facts, err
	}
	facts.ConfigPrepared = layoutErr == nil
	facts.Issues = buildIssues(facts)
	facts.PreflightPassed = facts.OSName != "" && facts.OSVersion != "" && facts.OSFamily != "other" && facts.InitSystem != "unknown" && facts.SmbdPath != "" && facts.TestparmPath != "" && facts.SambaVersion != "" && facts.ConfigValid
	facts.Ready = isFactsReady(facts)
	applyRunnerPrivilegeMode(&facts, runner)
	return facts, nil
}

// ProbeSSH detects root/sudo privileges for the SSH client and runs Probe using elevation when available.
func ProbeSSH(ctx context.Context, client *ssh.Client, sudoPassword string) (Facts, error) {
	mode := DetectPrivilegeSSH(ctx, client, sudoPassword)
	probeRunner := NewPrivilegeSSHRunner(client, mode, func() string { return sudoPassword })
	defer probeRunner.Close()
	facts, err := Probe(ctx, probeRunner)
	if err != nil {
		return facts, err
	}
	ApplyPrivilegeMode(&facts, mode)
	return facts, nil
}

func findBinaryPath(ctx context.Context, runner Runner, binary string) (string, error) {
	for _, directory := range []string{"/usr/sbin", "/usr/bin"} {
		candidate := directory + "/" + binary
		command := "if [ -x " + candidate + " ]; then printf '%s\\n' " + candidate + "; fi"
		path, err := probeOutput(ctx, runner, command)
		if err == nil && path == candidate {
			return candidate, nil
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("%s was not found in PATH, /usr/sbin, or /usr/bin", binary)
}

func runBinary(ctx context.Context, runner Runner, binary, arguments string) (string, error) {
	output, err := probeOutput(ctx, runner, binary+" "+arguments)
	if err == nil {
		return output, nil
	}
	return probeOutput(ctx, runner, binaryFallbackCommand(binary, arguments))
}

func binaryFallbackCommand(binary, arguments string) string {
	var checks []string
	for index, directory := range []string{"/usr/sbin", "/usr/bin"} {
		path := directory + "/" + binary
		keyword := "elif"
		if index == 0 {
			keyword = "if"
		}
		checks = append(checks, keyword+" [ -x "+path+" ]; then "+path+" "+arguments)
	}
	return strings.Join(checks, "; ") + "; else exit 127; fi"
}

func probeOutput(ctx context.Context, runner Runner, command string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	output, err := runner.Output(ctx, command)
	if contextErr := ctx.Err(); contextErr != nil {
		return "", contextErr
	}
	return strings.TrimSpace(output), err
}

func parseOSRelease(content string) (name, version, family string) {
	values := make(map[string]string)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			if value[0] == '"' {
				if unquoted, err := strconv.Unquote(value); err == nil {
					value = unquoted
				} else {
					value = value[1 : len(value)-1]
				}
			} else {
				value = value[1 : len(value)-1]
			}
		}
		values[key] = value
	}
	name = values["NAME"]
	version = values["VERSION_ID"]
	if version == "" {
		version = values["VERSION"]
	}
	family = identifyFamily(values["ID"], values["ID_LIKE"])
	return name, version, family
}

func identifyFamily(id, idLike string) string {
	for _, token := range strings.Fields(strings.ToLower(id + " " + idLike)) {
		switch token {
		case "debian", "ubuntu", "linuxmint", "raspbian", "kali", "pop":
			return "debian"
		case "rhel", "fedora", "centos", "rocky", "almalinux", "ol", "redhat":
			return "rhel"
		case "suse", "opensuse", "opensuse-leap", "sles", "sled":
			return "suse"
		}
	}
	return "unknown"
}

func detectInitSystem(pid1 string) string {
	pid1 = strings.ToLower(strings.TrimSpace(pid1))
	if strings.Contains(pid1, "systemd") {
		return "systemd"
	}
	if pid1 == "init" || strings.Contains(pid1, "sysvinit") {
		return "sysvinit"
	}
	return "unknown"
}

func parseSambaVersion(output string) string {
	matches := sambaVersionPattern.FindStringSubmatch(output)
	if len(matches) != 2 {
		return ""
	}
	return matches[1]
}
