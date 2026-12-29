package sambashares

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"SambaClient/internal/remoteerr"
)

// SELinuxShareType is the SELinux file context type required for Samba shares.
const SELinuxShareType = "samba_share_t"

var (
	protectedSELinuxExactPaths = map[string]bool{
		"/":        true,
		"/bin":     true,
		"/boot":    true,
		"/dev":     true,
		"/etc":     true,
		"/home":    true,
		"/lib":     true,
		"/lib64":   true,
		"/opt":     true,
		"/proc":    true,
		"/root":    true,
		"/run":     true,
		"/sbin":    true,
		"/sys":     true,
		"/tmp":     true,
		"/usr":     true,
		"/var":     true,
		"/var/lib": true,
		"/var/log": true,
		"/var/run": true,
	}
	protectedSELinuxPrefixes = []string{
		"/bin/",
		"/boot/",
		"/dev/",
		"/etc/",
		"/lib/",
		"/lib64/",
		"/proc/",
		"/root/",
		"/run/",
		"/sbin/",
		"/sys/",
		"/usr/",
	}
)

// ValidateSELinuxSharePath ensures that samba_share_t is never applied to
// critical system directories.
func ValidateSELinuxSharePath(rawPath string) (string, error) {
	cleanPath, err := NormalizeSharePath(rawPath)
	if err != nil {
		return "", err
	}
	if protectedSELinuxExactPaths[cleanPath] {
		return "", fmt.Errorf("SELinux-Kontext samba_share_t darf nicht auf das Systemverzeichnis %s angewendet werden", cleanPath)
	}
	for _, prefix := range protectedSELinuxPrefixes {
		if strings.HasPrefix(cleanPath, prefix) {
			return "", fmt.Errorf("SELinux-Kontext samba_share_t darf nicht auf das Systemverzeichnis %s angewendet werden", cleanPath)
		}
	}
	return cleanPath, nil
}

// SELinuxFContextPattern builds an escaped semanage fcontext regex pattern
// matching the directory and all descendants below it.
func SELinuxFContextPattern(rawPath string) (string, error) {
	exact, err := SELinuxExactFContextPattern(rawPath)
	if err != nil {
		return "", err
	}
	return exact + "(/.*)?", nil
}

// SELinuxExactFContextPattern builds an escaped semanage fcontext literal
// pattern for the directory itself (without `(/.*)?`) to override exact-match
// base policy rules such as `/srv -> var_t`.
func SELinuxExactFContextPattern(rawPath string) (string, error) {
	cleanPath, err := ValidateSELinuxSharePath(rawPath)
	if err != nil {
		return "", err
	}
	escaped := regexp.QuoteMeta(cleanPath)
	// semanage rejects literal spaces in file specifications (ValueError).
	escaped = strings.ReplaceAll(escaped, " ", `\x20`)
	escaped = strings.ReplaceAll(escaped, "\t", `\x09`)
	return escaped, nil
}

// ParseSELinuxContextType extracts the SELinux type (3rd colon-separated field)
// from `stat -c %C` output such as `unconfined_u:object_r:samba_share_t:s0`.
func ParseSELinuxContextType(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "?" || trimmed == "(null)" {
		return ""
	}
	parts := strings.Split(trimmed, ":")
	if len(parts) < 3 {
		return ""
	}
	return strings.TrimSpace(parts[2])
}

// IsSELinuxShareTypeCompatible reports whether selinuxType permits Samba access.
func IsSELinuxShareTypeCompatible(selinuxType string) bool {
	return selinuxType == SELinuxShareType || selinuxType == "public_content_rw_t"
}

func isSELinuxAlreadyDefinedError(output string, err error) bool {
	combined := strings.ToLower(output)
	if err != nil {
		combined += "\n" + strings.ToLower(err.Error())
	}
	return strings.Contains(combined, "already defined") || strings.Contains(combined, "already exists")
}

func detectSELinuxEnforcing(ctx context.Context, runner EditorRunner) bool {
	out, err := runner.Execute(ctx, "if command -v getenforce >/dev/null 2>&1; then getenforce; elif [ -x /usr/sbin/getenforce ]; then /usr/sbin/getenforce; fi", "")
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(out), "Enforcing")
}

func resolveSELinuxBinary(ctx context.Context, runner EditorRunner, name string) (string, bool) {
	out, err := runner.Execute(ctx, "command -v "+name, "")
	if err == nil && strings.TrimSpace(out) != "" {
		return name, true
	}
	fallback := "/usr/sbin/" + name
	if _, err := runner.Execute(ctx, "test -x "+fallback, ""); err == nil {
		return fallback, true
	}
	return "", false
}

func combineSELinuxError(out string, err error) string {
	trimmed := strings.TrimSpace(out)
	if trimmed != "" {
		return remoteerr.Clean(trimmed)
	}
	if err != nil {
		return remoteerr.Clean(err.Error())
	}
	return ""
}

func registerSELinuxFContext(ctx context.Context, runner EditorRunner, semanageBin, cleanPath, pattern string) error {
	out, err := runner.Execute(ctx, semanageBin+" fcontext -a -t "+SELinuxShareType+" "+shellQuote(pattern), "")
	if err == nil {
		return nil
	}
	if isSELinuxAlreadyDefinedError(out, err) {
		modOut, modErr := runner.Execute(ctx, semanageBin+" fcontext -m -t "+SELinuxShareType+" "+shellQuote(pattern), "")
		if modErr != nil {
			return fmt.Errorf("SELinux-Kontext für %s konnte nicht aktualisiert werden: %s", cleanPath, combineSELinuxError(modOut, modErr))
		}
		return nil
	}
	return fmt.Errorf("SELinux-Kontext für %s konnte nicht registriert werden: %s", cleanPath, combineSELinuxError(out, err))
}

func actualSELinuxTypeOrUnknown(ctxType string) string {
	if ctxType == "" {
		return "unbekannt"
	}
	return ctxType
}

// EnsureSELinuxShareContext registers a persistent samba_share_t rule via
// semanage fcontext and applies it recursively with restorecon when SELinux is
// enforcing. On non-enforcing systems it is a no-op.
func EnsureSELinuxShareContext(ctx context.Context, runner EditorRunner, path string) error {
	if !detectSELinuxEnforcing(ctx, runner) {
		return nil
	}
	pattern, err := SELinuxFContextPattern(path)
	if err != nil {
		return err
	}
	cleanPath, _ := NormalizeSharePath(path)
	if err := ensureDirectory(ctx, runner, cleanPath); err != nil {
		return err
	}
	semanageBin, ok := resolveSELinuxBinary(ctx, runner, "semanage")
	if !ok {
		return fmt.Errorf("SELinux-Verwaltung fehlt auf dem Server (Paket policycoreutils-python-utils installieren)")
	}
	restoreconBin, ok := resolveSELinuxBinary(ctx, runner, "restorecon")
	if !ok {
		return fmt.Errorf("SELinux-Werkzeug restorecon fehlt auf dem Server (Paket policycoreutils installieren)")
	}

	if err := registerSELinuxFContext(ctx, runner, semanageBin, cleanPath, pattern); err != nil {
		return err
	}
	if rOut, rErr := runner.Execute(ctx, restoreconBin+" -FRv "+shellQuote(cleanPath), ""); rErr != nil {
		return fmt.Errorf("SELinux-Kontext für %s konnte nicht angewendet werden: %s", cleanPath, combineSELinuxError(rOut, rErr))
	}

	statOut, statErr := runner.Execute(ctx, "stat -c %C "+shellQuote(cleanPath), "")
	actualType := ParseSELinuxContextType(statOut)
	if statErr == nil && !IsSELinuxShareTypeCompatible(actualType) {
		// Exact-match base rules (e.g. `/srv -> var_t`) take precedence over regex
		// rules (`^/srv(/.*)?`). Register an exact literal override and re-apply.
		exactPattern, exactErr := SELinuxExactFContextPattern(cleanPath)
		if exactErr != nil {
			return exactErr
		}
		if err := registerSELinuxFContext(ctx, runner, semanageBin, cleanPath, exactPattern); err != nil {
			return err
		}
		if rOut, rErr := runner.Execute(ctx, restoreconBin+" -FRv "+shellQuote(cleanPath), ""); rErr != nil {
			return fmt.Errorf("SELinux-Kontext für %s konnte nicht angewendet werden: %s", cleanPath, combineSELinuxError(rOut, rErr))
		}
		statOut, statErr = runner.Execute(ctx, "stat -c %C "+shellQuote(cleanPath), "")
		actualType = ParseSELinuxContextType(statOut)
		if statErr == nil && !IsSELinuxShareTypeCompatible(actualType) {
			return fmt.Errorf("SELinux-Kontext für %s blieb %s statt samba_share_t", cleanPath, actualSELinuxTypeOrUnknown(actualType))
		}
	}
	return nil
}

// ApplySELinuxShareContext explicitly applies samba_share_t to path after
// verifying root privileges and directory existence.
func ApplySELinuxShareContext(ctx context.Context, runner EditorRunner, path string) error {
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	cleanPath, err := NormalizeSharePath(path)
	if err != nil {
		return err
	}
	if err := ensureDirectory(ctx, runner, cleanPath); err != nil {
		return err
	}
	return EnsureSELinuxShareContext(ctx, runner, cleanPath)
}

// CheckSELinuxShareContext inspects the active SELinux context of path without
// modifying anything on the server.
func CheckSELinuxShareContext(ctx context.Context, runner EditorRunner, path string) []DirectoryAccessIssue {
	if !detectSELinuxEnforcing(ctx, runner) {
		return nil
	}
	cleanPath, err := ValidateSELinuxSharePath(path)
	if err != nil {
		return []DirectoryAccessIssue{{Principal: "SELinux", Reason: err.Error()}}
	}

	issues := make([]DirectoryAccessIssue, 0)
	if _, ok := resolveSELinuxBinary(ctx, runner, "semanage"); !ok {
		issues = append(issues, DirectoryAccessIssue{
			Principal: "SELinux",
			Reason:    "SELinux-Verwaltung fehlt auf dem Server (Paket policycoreutils-python-utils installieren)",
		})
	}
	if _, ok := resolveSELinuxBinary(ctx, runner, "restorecon"); !ok {
		issues = append(issues, DirectoryAccessIssue{
			Principal: "SELinux",
			Reason:    "SELinux-Werkzeug restorecon fehlt auf dem Server (Paket policycoreutils installieren)",
		})
	}

	out, err := runner.Execute(ctx, "stat -c %C "+shellQuote(cleanPath), "")
	if err != nil {
		issues = append(issues, DirectoryAccessIssue{
			Principal: "SELinux",
			Reason:    "SELinux-Kontext konnte nicht gelesen werden: " + remoteerr.Clean(err.Error()),
		})
		return issues
	}

	ctxType := ParseSELinuxContextType(out)
	if ctxType == "" {
		issues = append(issues, DirectoryAccessIssue{
			Principal: "SELinux",
			Reason:    "SELinux-Kontext samba_share_t fehlt",
		})
	} else if !IsSELinuxShareTypeCompatible(ctxType) {
		issues = append(issues, DirectoryAccessIssue{
			Principal: "SELinux",
			Reason:    fmt.Sprintf("SELinux-Kontext ist %s statt samba_share_t", ctxType),
		})
	}
	return issues
}
