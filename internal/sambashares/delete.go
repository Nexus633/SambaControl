package sambashares

import (
	"context"
	"fmt"
	"strings"

	"SambaClient/internal/remoteerr"
)

// Delete removes a share from its own drop-in (or migrates a main-config
// section out of the main file). The share directory is deliberately not
// touched: deleting a share must never delete user data. Backups are retained
// for the configured number of days.
func Delete(ctx context.Context, runner EditorRunner, name string) error {
	return DeleteWithRetention(ctx, runner, name, DefaultBackupRetentionDays)
}

// DeleteWithRetention removes a share and prunes old backups.
func DeleteWithRetention(ctx context.Context, runner EditorRunner, name string, retentionDays int) error {
	name = strings.TrimSpace(name)
	if !shareNamePattern.MatchString(name) || strings.EqualFold(name, "global") {
		return fmt.Errorf("Freigabename ist ungültig")
	}
	if isSpecialShare(name) {
		return fmt.Errorf("Sonderfreigabe %q kann nicht gelöscht werden", name)
	}
	setup, err := prepareShareSetup(ctx, runner)
	if err != nil {
		return err
	}
	source, ok := setup.sources[strings.ToLower(name)]
	if !ok {
		return fmt.Errorf("Freigabe %q wurde nicht gefunden", name)
	}
	removePath := ""
	if !source.isMain {
		removePath = source.path
	}
	changes := make([]fileChange, 0, 2)
	if source.isMain {
		updatedMain, err := renderDelete(setup.mainContent, name)
		if err != nil {
			return err
		}
		changes = append(changes, fileChange{path: setup.mainPath, content: updatedMain})
	} else {
		updatedFile, err := renderDelete(source.dropInContent, name)
		if err != nil {
			return err
		}
		if strings.TrimSpace(updatedFile) == "" {
			changes = append(changes, fileChange{path: source.path, remove: true})
		} else {
			changes = append(changes, fileChange{path: source.path, content: updatedFile})
		}
		if source.alsoMain {
			updatedMain, err := renderDelete(setup.mainContent, name)
			if err != nil {
				return err
			}
			changes = append(changes, fileChange{path: setup.mainPath, content: updatedMain})
		}
	}
	manifest := managedIncludesFor(setup, "", "", removePath)
	if !setup.managedExists || manifest != setup.managedContent {
		changes = append(changes, fileChange{path: ManagedIncludesPath, content: manifest})
	}
	if !setup.globalExists {
		changes = append(changes, fileChange{path: GlobalConfigPath, content: setup.globalContent})
	}
	if err := applyFiles(ctx, runner, changes, setup.mainPath, func() error {
		return verifyShareDeleted(ctx, runner, setup.mainPath, name)
	}, "", retentionDays); err != nil {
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
		if isIncludeDirective(line) {
			end = i
			break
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

func verifyShareDeleted(ctx context.Context, runner EditorRunner, mainPath, name string) error {
	out, err := runner.Execute(ctx, "testparm -s "+shellQuote(mainPath), "")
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
