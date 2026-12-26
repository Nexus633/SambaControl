package sambashares

import (
	"context"
	"fmt"
	"strings"
	"time"

	"SambaClient/internal/remoteerr"
)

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
				return path, nil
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

// applyConfig writes the updated config, validates it and reloads Samba. Any
// failure after the backup restores the previous configuration.
func applyConfig(ctx context.Context, runner EditorRunner, path, content, shareName string, verify func() error, closeShare bool) error {
	timestamp := time.Now().UTC().Format("20060102T150405")
	backup := fmt.Sprintf("%s.bak-%s", path, timestamp)
	temp := fmt.Sprintf("%s.tmp-%s", path, timestamp)

	restore := func() {
		_, _ = runner.Execute(ctx, "cp -a "+shellQuote(backup)+" "+shellQuote(path), "")
	}

	if _, err := runner.Execute(ctx, "cp -a "+shellQuote(path)+" "+shellQuote(backup), ""); err != nil {
		return remoteerr.Wrap(err, "Backup der Samba-Konfiguration konnte nicht erstellt werden")
	}
	if _, err := runner.Execute(ctx, "cat > "+shellQuote(temp), content); err != nil {
		restore()
		return remoteerr.Wrap(err, "Samba-Konfiguration konnte nicht geschrieben werden")
	}
	if _, err := runner.Execute(ctx, "mv "+shellQuote(temp)+" "+shellQuote(path), ""); err != nil {
		restore()
		return remoteerr.Wrap(err, "Samba-Konfiguration konnte nicht übernommen werden")
	}
	if out, err := runner.Execute(ctx, "testparm -s", ""); err != nil {
		restore()
		return fmt.Errorf("Samba-Konfiguration ist ungültig, Änderung wurde zurückgerollt: %s", remoteerr.Clean(out))
	}
	if _, err := runner.Execute(ctx, "smbcontrol all reload-config", ""); err != nil {
		if _, reloadErr := runner.Execute(ctx, "systemctl reload samba", ""); reloadErr != nil {
			restore()
			return fmt.Errorf("Reload fehlgeschlagen, Änderung wurde zurückgerollt: %s", remoteerr.Clean(err.Error()))
		}
	}
	if err := verify(); err != nil {
		restore()
		if _, reloadErr := runner.Execute(ctx, "smbcontrol all reload-config", ""); reloadErr != nil {
			return fmt.Errorf("Änderung nicht wirksam, Rollback und Reload fehlgeschlagen: %s", remoteerr.Clean(reloadErr.Error()))
		}
		return fmt.Errorf("Änderung wurde nicht wirksam, ursprüngliche Konfiguration wurde wiederhergestellt: %s", err)
	}
	if closeShare {
		if _, err := runner.Execute(ctx, "smbcontrol all close-share "+shellQuote(shareName), ""); err != nil {
			restore()
			if _, reloadErr := runner.Execute(ctx, "smbcontrol all reload-config", ""); reloadErr != nil {
				return fmt.Errorf("Verbindungen zu %s konnten nicht geschlossen werden, Rollback und Reload fehlgeschlagen: %s", shareName, remoteerr.Clean(reloadErr.Error()))
			}
			return fmt.Errorf("Änderung wurde wirksam, aber bestehende Verbindungen zu %s konnten nicht geschlossen werden, ursprüngliche Konfiguration wiederhergestellt: %s", shareName, remoteerr.Clean(err.Error()))
		}
	}
	return nil
}
