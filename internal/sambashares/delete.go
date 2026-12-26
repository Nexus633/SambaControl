package sambashares

import (
	"context"
	"fmt"
	"strings"

	"SambaClient/internal/remoteerr"
)

// Delete removes a share section from smb.conf. The share directory is
// deliberately not touched: deleting a share must never delete user data.
func Delete(ctx context.Context, runner EditorRunner, name string) error {
	name = strings.TrimSpace(name)
	if !shareNamePattern.MatchString(name) || strings.EqualFold(name, "global") {
		return fmt.Errorf("Freigabename ist ungültig")
	}
	if isSpecialShare(name) {
		return fmt.Errorf("Sonderfreigabe %q kann nicht gelöscht werden", name)
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	path, err := configPath(ctx, runner)
	if err != nil {
		return err
	}
	content, err := readConfig(ctx, runner, path)
	if err != nil {
		return err
	}
	if !sectionExists(content, name) {
		return fmt.Errorf("Freigabe %q wurde nicht gefunden", name)
	}
	updated, err := renderDelete(content, name)
	if err != nil {
		return err
	}
	if err := applyConfig(ctx, runner, path, updated, name, func() error {
		return verifyShareDeleted(ctx, runner, name)
	}, false); err != nil {
		return err
	}
	// Best effort: removing the section is already successful. If Samba cannot
	// close an existing connection, the deletion should still stand.
	_, _ = runner.Execute(ctx, "smbcontrol all close-share "+shellQuote(name), "")
	return nil
}

// renderDelete removes the named section and its key/value lines. Comments and
// blank lines after the section stay in place so they remain attached to the
// following section.
func renderDelete(content string, name string) (string, error) {
	lines := strings.Split(content, "\n")
	sec, ok := findSection(parseSections(content), name)
	if !ok {
		return "", fmt.Errorf("Freigabe %q wurde nicht gefunden", name)
	}
	end := sec.start + 1
	for i := sec.start + 1; i < sec.end; i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			break
		}
		end = i + 1
	}
	result := make([]string, 0, len(lines)-(end-sec.start))
	result = append(result, lines[:sec.start]...)
	result = append(result, lines[end:]...)
	return strings.Join(result, "\n"), nil
}

func verifyShareDeleted(ctx context.Context, runner EditorRunner, name string) error {
	out, err := runner.Execute(ctx, "testparm -s", "")
	if err != nil {
		return fmt.Errorf("effektive Konfiguration konnte nicht gelesen werden: %s", remoteerr.Clean(err.Error()))
	}
	for _, share := range ParseTestparmOutput(out) {
		if strings.EqualFold(share.Name, name) {
			return fmt.Errorf("Freigabe %q ist noch in der effektiven Konfiguration vorhanden", name)
		}
	}
	return nil
}
