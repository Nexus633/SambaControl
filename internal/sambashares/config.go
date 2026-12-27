package sambashares

import (
	"context"
	"fmt"
	"strings"
)

// ReadMainConfig returns the active smb.conf. Share drop-ins are included by
// the global include, but the editable main file stays the main file.
func ReadMainConfig(ctx context.Context, runner EditorRunner) (string, error) {
	path, err := ConfigPath(ctx, runner)
	if err != nil {
		return "", err
	}
	return readConfig(ctx, runner, path)
}

// ReadGlobalConfig returns the global settings drop-in. If it does not exist
// yet, the main configuration's [global] section is migrated into memory; the
// next save writes the drop-in and the main is only given the include line.
func ReadGlobalConfig(ctx context.Context, runner EditorRunner) (string, error) {
	mainContent, err := ReadMainConfig(ctx, runner)
	if err != nil {
		return "", err
	}
	content, _, err := readGlobalConfig(ctx, runner, mainContent)
	return content, err
}

// SaveGlobalConfigWithRetention writes the global drop-in and ensures the main
// configuration only contains the include lines. The global file is backed up,
// validated with testparm and reloaded; a failed write is rolled back.
func SaveGlobalConfigWithRetention(ctx context.Context, runner EditorRunner, content string, retentionDays int) error {
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("Samba-Konfiguration darf nicht leer sein")
	}
	if !hasGlobalSection(content) {
		return fmt.Errorf("Die globale Konfiguration muss eine [global]-Sektion enthalten")
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	setup, err := prepareShareSetup(ctx, runner)
	if err != nil {
		return err
	}
	changes := []fileChange{{path: GlobalConfigPath, content: content}}
	if setup.needsMain {
		changes = append(changes, fileChange{path: setup.mainPath, content: setup.mainContent})
	}
	manifest := managedIncludesFor(setup, "", "", "")
	if !setup.managedExists || manifest != setup.managedContent {
		changes = append(changes, fileChange{path: ManagedIncludesPath, content: manifest})
	}
	return applyFiles(ctx, runner, changes, setup.mainPath, nil, "", retentionDays)
}

func hasGlobalSection(content string) bool {
	for _, section := range parseSections(content) {
		if section.name == "global" {
			return true
		}
	}
	return false
}

// readGlobalConfig returns the global drop-in and whether it exists. A missing
// or empty file is migrated from the main configuration's [global] section.
func readGlobalConfig(ctx context.Context, runner EditorRunner, mainContent string) (string, bool, error) {
	out, err := runner.Execute(ctx, "cat "+shellQuote(GlobalConfigPath), "")
	if err == nil && strings.TrimSpace(out) != "" {
		return out, true, nil
	}
	return globalConfigFromMain(mainContent), false, nil
}

// globalConfigFromMain copies the key/value lines of the main [global] section
// into a new drop-in. Comments and include directives stay out of the managed
// file; comments remain in smb.conf and includes are handled by the main.
func globalConfigFromMain(mainContent string) string {
	var builder strings.Builder
	builder.WriteString("# Global settings managed by Samba Control\n")
	builder.WriteString("# Edit them in the configuration tab; smb.conf only includes this file.\n")
	builder.WriteString("[global]\n")

	globalSection, ok := findSection(parseSections(mainContent), "global")
	if !ok {
		return builder.String()
	}
	lines := strings.Split(mainContent, "\n")
	for index := globalSection.start + 1; index < globalSection.end; index++ {
		line := strings.TrimRight(lines[index], "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			continue
		}
		if !strings.Contains(trimmed, "=") {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(strings.SplitN(trimmed, "=", 2)[0]))
		if key == "include" || key == "include dir" || key == "include_dir" {
			continue
		}
		builder.WriteString(line)
		builder.WriteString("\n")
	}
	return builder.String()
}
