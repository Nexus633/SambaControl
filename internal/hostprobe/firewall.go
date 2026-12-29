package hostprobe

import (
	"context"
	"fmt"
	"strings"

	"SambaClient/internal/remoteerr"
)

const (
	// FirewallFirewalld identifies firewalld as the active firewall.
	FirewallFirewalld = "firewalld"
	// FirewallUFW identifies ufw as the active firewall.
	FirewallUFW = "ufw"

	// FirewallStatusInactive indicates no active firewall was detected.
	FirewallStatusInactive = "inactive"
	// FirewallStatusAllowed indicates Samba/SMB traffic is permitted.
	FirewallStatusAllowed = "allowed"
	// FirewallStatusBlocked indicates an active firewall is blocking Samba/SMB.
	FirewallStatusBlocked = "blocked"
	// FirewallStatusUnknown indicates an active firewall whose Samba rule could not be verified.
	FirewallStatusUnknown = "unknown"
)

// FirewallProbeCommand is the fixed, read-only shell snippet used to inspect
// active firewalld or ufw rules for Samba/SMB.
const FirewallProbeCommand = `fwc=$(command -v firewall-cmd 2>/dev/null || ([ -x /usr/bin/firewall-cmd ] && printf '/usr/bin/firewall-cmd') || true)
if [ -n "$fwc" ] && [ "$("$fwc" --state 2>/dev/null || true)" = "running" ]; then
  if "$fwc" --query-service=samba >/dev/null 2>&1 || "$fwc" --list-ports 2>/dev/null | grep -Eq '(^|[[:space:]])445/tcp([[:space:]]|$)'; then
    printf 'firewalld=allowed\n'
  else
    printf 'firewalld=blocked\n'
  fi
else
  ufwc=$(command -v ufw 2>/dev/null || ([ -x /usr/sbin/ufw ] && printf '/usr/sbin/ufw') || true)
  if [ -n "$ufwc" ]; then
    ufw_out=$("$ufwc" status 2>/dev/null || true)
    if printf '%s\n' "$ufw_out" | grep -q '^Status: active'; then
      if printf '%s\n' "$ufw_out" | grep -Eqi '(Samba|445(/tcp)?).*ALLOW'; then
        printf 'ufw=allowed\n'
      else
        printf 'ufw=blocked\n'
      fi
    elif printf '%s\n' "$ufw_out" | grep -q '^Status: inactive'; then
      printf 'ufw=inactive\n'
    fi
  fi
fi`

// ParseFirewallProbeOutput parses the `backend=status` output of FirewallProbeCommand.
func ParseFirewallProbeOutput(raw string) (backend, status, command string) {
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		b := strings.ToLower(strings.TrimSpace(k))
		s := strings.ToLower(strings.TrimSpace(v))
		if b != FirewallFirewalld && b != FirewallUFW {
			continue
		}
		switch s {
		case FirewallStatusAllowed, FirewallStatusBlocked, FirewallStatusInactive, FirewallStatusUnknown:
			backend = b
			status = s
		}
		break
	}
	if status == FirewallStatusBlocked {
		switch backend {
		case FirewallFirewalld:
			command = "firewall-cmd --permanent --add-service=samba && firewall-cmd --reload"
		case FirewallUFW:
			command = "ufw allow Samba"
		}
	}
	return backend, status, command
}

func detectFirewall(ctx context.Context, runner Runner) (string, string, string) {
	output, err := probeOutput(ctx, runner, FirewallProbeCommand)
	if err != nil && strings.TrimSpace(output) == "" {
		return "", "", ""
	}
	return ParseFirewallProbeOutput(output)
}

func resolveFirewallBinary(ctx context.Context, runner ExecuteRunner, name, fallback string) (string, bool) {
	out, err := runner.Execute(ctx, "command -v "+name, "")
	if err == nil && strings.TrimSpace(out) != "" {
		return name, true
	}
	if _, err := runner.Execute(ctx, "test -x "+fallback, ""); err == nil {
		return fallback, true
	}
	return "", false
}

// AllowSambaFirewall opens Samba/SMB in the active host firewall (firewalld or ufw)
// on explicit user opt-in.
func AllowSambaFirewall(ctx context.Context, runner ExecuteRunner) (string, error) {
	if runner == nil {
		return "", fmt.Errorf("keine aktive Firewall (firewalld oder ufw) erkannt")
	}
	if fwc, ok := resolveFirewallBinary(ctx, runner, "firewall-cmd", "/usr/bin/firewall-cmd"); ok {
		if stateOut, stateErr := runner.Execute(ctx, fwc+" --state", ""); stateErr == nil && strings.EqualFold(strings.TrimSpace(stateOut), "running") {
			if out, err := runner.Execute(ctx, fwc+" --permanent --add-service=samba", ""); err != nil {
				return "", fmt.Errorf("Firewall-Freigabe (firewalld) fehlgeschlagen: %s", combineFirewallError(out, err))
			}
			if out, err := runner.Execute(ctx, fwc+" --reload", ""); err != nil {
				return "", fmt.Errorf("Firewall-Freigabe (firewalld) fehlgeschlagen: %s", combineFirewallError(out, err))
			}
			if out, err := runner.Execute(ctx, fwc+" --query-service=samba", ""); err != nil {
				return "", fmt.Errorf("Firewall-Freigabe (firewalld) fehlgeschlagen: %s", combineFirewallError(out, err))
			}
			return FirewallFirewalld, nil
		}
	}

	if ufwc, ok := resolveFirewallBinary(ctx, runner, "ufw", "/usr/sbin/ufw"); ok {
		statusOut, statusErr := runner.Execute(ctx, ufwc+" status", "")
		if statusErr == nil && strings.Contains(statusOut, "Status: active") {
			allowCmd := ufwc + " allow 445/tcp"
			if _, appErr := runner.Execute(ctx, ufwc+" app info Samba >/dev/null 2>&1", ""); appErr == nil {
				allowCmd = ufwc + " allow Samba"
			}
			if out, err := runner.Execute(ctx, allowCmd, ""); err != nil {
				return "", fmt.Errorf("Firewall-Freigabe (ufw) fehlgeschlagen: %s", combineFirewallError(out, err))
			}
			verifyOut, verifyErr := runner.Execute(ctx, ufwc+" status", "")
			if verifyErr != nil {
				return "", fmt.Errorf("Firewall-Freigabe (ufw) fehlgeschlagen: %s", combineFirewallError(verifyOut, verifyErr))
			}
			if !ufwStatusAllowsSamba(verifyOut) {
				return "", fmt.Errorf("Firewall-Freigabe (ufw) fehlgeschlagen: Samba-Regel nicht aktiv")
			}
			return FirewallUFW, nil
		}
	}

	return "", fmt.Errorf("keine aktive Firewall (firewalld oder ufw) erkannt")
}

// RemoveSambaFirewall removes Samba/SMB access from the active host firewall
// (firewalld or ufw) on explicit user request.
func RemoveSambaFirewall(ctx context.Context, runner ExecuteRunner) (string, error) {
	if runner == nil {
		return "", fmt.Errorf("keine aktive Firewall (firewalld oder ufw) erkannt")
	}
	if fwc, ok := resolveFirewallBinary(ctx, runner, "firewall-cmd", "/usr/bin/firewall-cmd"); ok {
		if stateOut, stateErr := runner.Execute(ctx, fwc+" --state", ""); stateErr == nil && strings.EqualFold(strings.TrimSpace(stateOut), "running") {
			if out, err := runner.Execute(ctx, fwc+" --permanent --remove-service=samba", ""); err != nil {
				return "", fmt.Errorf("Firewall-Entfernung (firewalld) fehlgeschlagen: %s", combineFirewallError(out, err))
			}
			if out, err := runner.Execute(ctx, fwc+" --reload", ""); err != nil {
				return "", fmt.Errorf("Firewall-Entfernung (firewalld) fehlgeschlagen: %s", combineFirewallError(out, err))
			}
			return FirewallFirewalld, nil
		}
	}

	if ufwc, ok := resolveFirewallBinary(ctx, runner, "ufw", "/usr/sbin/ufw"); ok {
		statusOut, statusErr := runner.Execute(ctx, ufwc+" status", "")
		if statusErr == nil && strings.Contains(statusOut, "Status: active") {
			upper := strings.ToUpper(statusOut)
			removedAny := false
			var lastOut string
			var lastErr error
			if strings.Contains(upper, "SAMBA") {
				out, err := runner.Execute(ctx, ufwc+" delete allow Samba", "")
				if err == nil {
					removedAny = true
				} else {
					lastOut, lastErr = out, err
				}
			}
			if strings.Contains(upper, "445") {
				out, err := runner.Execute(ctx, ufwc+" delete allow 445/tcp", "")
				if err == nil {
					removedAny = true
				} else {
					lastOut, lastErr = out, err
				}
			}
			if !removedAny && lastErr != nil {
				return "", fmt.Errorf("Firewall-Entfernung (ufw) fehlgeschlagen: %s", combineFirewallError(lastOut, lastErr))
			}
			verifyOut, verifyErr := runner.Execute(ctx, ufwc+" status", "")
			if verifyErr != nil {
				return "", fmt.Errorf("Firewall-Entfernung (ufw) fehlgeschlagen: %s", combineFirewallError(verifyOut, verifyErr))
			}
			if ufwStatusAllowsSamba(verifyOut) {
				return "", fmt.Errorf("Firewall-Entfernung (ufw) fehlgeschlagen: Samba-Regel weiterhin aktiv")
			}
			return FirewallUFW, nil
		}
	}

	return "", fmt.Errorf("keine aktive Firewall (firewalld oder ufw) erkannt")
}

func ufwStatusAllowsSamba(statusOutput string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(statusOutput, "\r\n", "\n"), "\n") {
		upper := strings.ToUpper(line)
		if strings.Contains(upper, "ALLOW") && (strings.Contains(upper, "SAMBA") || strings.Contains(upper, "445")) {
			return true
		}
	}
	return false
}

func combineFirewallError(out string, err error) string {
	trimmed := strings.TrimSpace(out)
	if trimmed != "" {
		return remoteerr.Clean(trimmed)
	}
	if err != nil {
		return remoteerr.Clean(err.Error())
	}
	return ""
}
