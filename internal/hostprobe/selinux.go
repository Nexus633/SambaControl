package hostprobe

import (
	"context"
	"strings"
)

const (
	// SELinuxEnforcing indicates SELinux is active and enforcing policy.
	SELinuxEnforcing = "enforcing"
	// SELinuxPermissive indicates SELinux logs denials without enforcing.
	SELinuxPermissive = "permissive"
	// SELinuxDisabled indicates SELinux is disabled.
	SELinuxDisabled = "disabled"

	selinuxEnforcingWarning = "SELinux ist aktiv (Enforcing); Samba-Freigaben benötigen ggf. passende SELinux-Kontexte (samba_share_t)."
)

// NormalizeSELinuxMode normalizes raw `getenforce` output to a stable mode constant.
func NormalizeSELinuxMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case SELinuxEnforcing:
		return SELinuxEnforcing
	case SELinuxPermissive:
		return SELinuxPermissive
	case SELinuxDisabled:
		return SELinuxDisabled
	default:
		return ""
	}
}

func detectSELinuxMode(ctx context.Context, runner Runner) string {
	output, err := probeOutput(ctx, runner, "command -v getenforce >/dev/null 2>&1 && getenforce")
	if err != nil {
		return ""
	}
	return NormalizeSELinuxMode(output)
}

func hasSELinuxTools(facts Facts) bool {
	return facts.Binaries["semanage"] != "" && facts.Binaries["restorecon"] != ""
}

func probeSELinuxBinaries(ctx context.Context, runner Runner, facts *Facts) error {
	if facts == nil || facts.SELinuxMode != SELinuxEnforcing {
		return nil
	}
	for _, binary := range []string{"semanage", "restorecon"} {
		path, err := probeOutput(ctx, runner, "command -v "+binary)
		if err != nil || path == "" {
			path, err = findBinaryPath(ctx, runner, binary)
		}
		if err == nil && path != "" {
			facts.Binaries[binary] = path
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

func appendSELinuxWarning(facts *Facts) {
	if facts == nil {
		return
	}
	if facts.SELinuxMode == SELinuxEnforcing && !hasSELinuxTools(*facts) {
		facts.Warnings = append(facts.Warnings, selinuxEnforcingWarning)
	}
}
