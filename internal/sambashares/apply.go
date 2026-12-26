package sambashares

import (
	"context"
	"fmt"
	"strings"

	"SambaClient/internal/remoteerr"
)

// EffectiveParameter returns the current value of a Samba parameter as
// reported by testparm, including values from included drop-ins.
func EffectiveParameter(ctx context.Context, runner EditorRunner, name string) (string, error) {
	output, err := runner.Execute(ctx, "testparm -s --parameter-name="+shellQuote(name), "")
	if err != nil {
		return "", err
	}
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		key, value, ok := strings.Cut(line, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(key), name) {
			continue
		}
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		value = strings.ReplaceAll(value, "\\", "/")
		if value != "" {
			return value, nil
		}
	}
	return "", fmt.Errorf("Parameter %q nicht in der effektiven Konfiguration gefunden", name)
}

// configPath asks testparm for the active configuration file. testparm prints
// a banner before the path, so the file name must be extracted from the
// "Load smb config files from ..." line.
func configPath(ctx context.Context, runner EditorRunner) (string, error) {
	out, err := runner.Execute(ctx, "testparm -s --parameter-name='config file'", "")
	if err != nil {
		return "", remoteerr.Wrap(err, "Samba-Konfigurationsdatei konnte nicht ermittelt werden")
	}
	const prefix = "Load smb config files from "
	for _, rawLine := range strings.Split(out, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, prefix) {
			path := strings.TrimSpace(strings.TrimPrefix(line, prefix))
			if path != "" {
				return strings.ReplaceAll(path, "\\", "/"), nil
			}
		}
	}
	lines := make([]string, 0, 3)
	for _, rawLine := range strings.Split(out, "\n") {
		if line := strings.TrimSpace(rawLine); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 1 {
		return lines[0], nil
	}
	return "", fmt.Errorf("Samba-Konfigurationsdatei wurde nicht ermittelt. Ausgabe: %s", remoteerr.Clean(out))
}

func readConfig(ctx context.Context, runner EditorRunner, path string) (string, error) {
	commands := []string{
		"/bin/cat " + shellQuote(path),
		"/usr/bin/cat " + shellQuote(path),
		"cat " + shellQuote(path),
	}
	var lastErr error
	for _, command := range commands {
		out, err := runner.Execute(ctx, command, "")
		if err == nil {
			return out, nil
		}
		lastErr = err
	}
	diag, _ := runner.Execute(ctx, "ls -l "+shellQuote(path)+" 2>&1; test -f "+shellQuote(path)+" && echo EXISTS || echo MISSING", "")
	return "", remoteerr.Wrap(fmt.Errorf("%w; ls: %s", lastErr, remoteerr.Clean(diag)), "Samba-Konfigurationsdatei konnte nicht gelesen werden")
}

func ensureDirectory(ctx context.Context, runner EditorRunner, path string) error {
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(path), ""); err != nil {
		return fmt.Errorf("Verzeichnis existiert nicht: %s", path)
	}
	return nil
}
