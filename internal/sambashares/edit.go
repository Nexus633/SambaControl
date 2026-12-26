package sambashares

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"SambaClient/internal/remoteerr"
)

// ShareInput describes the share settings used for creation and editing.
type ShareInput struct {
	Name             string
	Path             string
	Comment          string
	ReadOnly         bool
	ValidUsers       string
	GrantPermissions bool
	Deactivated      bool
}

// EditorRunner executes remote commands with optional stdin.
type EditorRunner interface {
	Execute(ctx context.Context, command, stdin string) (string, error)
}

var shareNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)

// Create validates the input, checks that the target directory exists, appends
// a new section and installs it with backup, validation, rollback and reload.
func Create(ctx context.Context, runner EditorRunner, input ShareInput) error {
	input.Name = strings.TrimSpace(input.Name)
	if err := validateShare(input, true); err != nil {
		return err
	}
	var err error
	input.Deactivated, err = resolveDeactivated(ctx, runner, input.ValidUsers)
	if err != nil {
		return err
	}
	input.GrantPermissions = !input.ReadOnly && !input.Deactivated && strings.TrimSpace(input.ValidUsers) != ""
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
	if sectionExists(content, input.Name) {
		return fmt.Errorf("Freigabe %q existiert bereits", input.Name)
	}
	if err := ensureDirectory(ctx, runner, input.Path); err != nil {
		return err
	}
	if err := PrepareShareDirectory(ctx, runner, input.Path, input.ValidUsers, input.ReadOnly, input.Deactivated); err != nil {
		return err
	}
	updated, err := renderCreate(content, input)
	if err != nil {
		return err
	}
	return applyConfig(ctx, runner, path, updated, input.Name, func() error {
		return verifyShare(ctx, runner, input.Name, input)
	}, true)
}

// Update changes an existing share section. The share name stays unchanged.
func Update(ctx context.Context, runner EditorRunner, name string, input ShareInput) error {
	name = strings.TrimSpace(name)
	input.Name = name
	if err := validateShare(input, false); err != nil {
		return err
	}
	var err error
	input.Deactivated, err = resolveDeactivated(ctx, runner, input.ValidUsers)
	if err != nil {
		return err
	}
	input.GrantPermissions = !input.ReadOnly && !input.Deactivated && strings.TrimSpace(input.ValidUsers) != ""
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
	if err := ensureDirectory(ctx, runner, input.Path); err != nil {
		return err
	}
	if err := PrepareShareDirectory(ctx, runner, input.Path, input.ValidUsers, input.ReadOnly, input.Deactivated); err != nil {
		return err
	}
	updated, err := renderUpdate(content, name, input)
	if err != nil {
		return err
	}
	return applyConfig(ctx, runner, path, updated, input.Name, func() error {
		return verifyShare(ctx, runner, input.Name, input)
	}, true)
}

func validateShare(input ShareInput, checkName bool) error {
	if checkName && !shareNamePattern.MatchString(input.Name) {
		return fmt.Errorf("Freigabename ist ungültig (Buchstaben, Ziffern, '.', '_' oder '-', max. 32 Zeichen, nicht mit '.' oder '-' beginnen)")
	}
	if strings.EqualFold(input.Name, "global") {
		return fmt.Errorf("global ist kein Freigabename")
	}
	if input.Path == "" || !strings.HasPrefix(input.Path, "/") {
		return fmt.Errorf("Pfad muss absolut sein und mit '/' beginnen")
	}
	if strings.ContainsAny(input.Path, "\r\n\x00") {
		return fmt.Errorf("Pfad enthält ungültige Zeichen")
	}
	if err := validateOptional(input.Comment); err != nil {
		return fmt.Errorf("Beschreibung: %w", err)
	}
	if err := validateOptional(input.ValidUsers); err != nil {
		return fmt.Errorf("Benutzer: %w", err)
	}
	return nil
}

func resolveDeactivated(ctx context.Context, runner EditorRunner, validUsers string) (bool, error) {
	principals := parseAccessPrincipals(validUsers)
	if len(principals) == 0 {
		return true, nil
	}
	hasUser := false
	for _, item := range principals {
		if item.kind == 'u' {
			hasUser = true
			continue
		}
		members, err := groupMembers(ctx, runner, item.name)
		if err != nil {
			return false, fmt.Errorf("Gruppe %s: %w", item.name, err)
		}
		if len(members) > 0 {
			hasUser = true
		}
	}
	return !hasUser, nil
}

func verifyShare(ctx context.Context, runner EditorRunner, name string, input ShareInput) error {
	out, err := runner.Execute(ctx, "testparm -s", "")
	if err != nil {
		return fmt.Errorf("effektive Konfiguration konnte nicht gelesen werden: %s", remoteerr.Clean(err.Error()))
	}
	for _, share := range ParseTestparmOutput(out) {
		if !strings.EqualFold(share.Name, name) {
			continue
		}
		if share.Path != input.Path {
			return fmt.Errorf("Pfad ist effektiv %q, erwartet %q", share.Path, input.Path)
		}
		if share.ReadOnly != input.ReadOnly {
			expected := "schreibbar"
			if input.ReadOnly {
				expected = "nur lesen"
			}
			return fmt.Errorf("Freigabe ist effektiv %s, erwartet wurde %s", accessState(share.ReadOnly), expected)
		}
		if input.Deactivated {
			if share.Available {
				return fmt.Errorf("Freigabe ist noch aktiv, erwartet wurde deaktiviert")
			}
			return nil
		}
		if !share.Available {
			return fmt.Errorf("Freigabe ist deaktiviert, erwartet wurde aktiv")
		}
		if strings.TrimSpace(share.ValidUsers) != strings.TrimSpace(input.ValidUsers) {
			return fmt.Errorf("Benutzer/Gruppen sind effektiv %q, erwartet %q", share.ValidUsers, input.ValidUsers)
		}
		return nil
	}
	return fmt.Errorf("Freigabe %q nicht in der effektiven Konfiguration gefunden", name)
}

func accessState(readOnly bool) string {
	if readOnly {
		return "nur lesen"
	}
	return "schreibbar"
}

func validateOptional(value string) error {
	if strings.ContainsAny(value, "\r\n\x00") {
		return fmt.Errorf("enthält ungültige Zeilen oder Steuerzeichen")
	}
	return nil
}

func requireRoot(ctx context.Context, runner EditorRunner) error {
	user, userErr := runner.Execute(ctx, "id -un", "")
	uid, uidErr := runner.Execute(ctx, "id -u", "")
	if userErr != nil {
		return fmt.Errorf("Freigabenverwaltung benötigt root: %s", remoteerr.Clean(userErr.Error()))
	}
	if uidErr != nil {
		return fmt.Errorf("Freigabenverwaltung benötigt root: %s", remoteerr.Clean(uidErr.Error()))
	}
	if strings.TrimSpace(uid) == "0" {
		return nil
	}
	name := strings.TrimSpace(user)
	if name == "" {
		name = "unbekannt"
	}
	return fmt.Errorf("Freigabenverwaltung benötigt root; aktuell angemeldet als %s (uid %s). Verbinde dich mit einem root-Konto.", name, strings.TrimSpace(uid))
}

type section struct {
	name  string
	start int
	end   int
}

func parseSections(content string) []section {
	lines := strings.Split(content, "\n")
	sections := make([]section, 0)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "[") || !strings.HasSuffix(trimmed, "]") || len(trimmed) < 3 {
			continue
		}
		if len(sections) > 0 {
			sections[len(sections)-1].end = i
		}
		sections = append(sections, section{
			name:  strings.ToLower(strings.TrimSpace(trimmed[1 : len(trimmed)-1])),
			start: i,
			end:   len(lines),
		})
	}
	return sections
}

func findSection(sections []section, name string) (section, bool) {
	for _, candidate := range sections {
		if candidate.name == strings.ToLower(name) {
			return candidate, true
		}
	}
	return section{}, false
}

func sectionExists(content string, name string) bool {
	_, ok := findSection(parseSections(content), name)
	return ok
}

func configKey(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
		return "", false
	}
	key, _, ok := strings.Cut(trimmed, "=")
	if !ok {
		return "", false
	}
	key = strings.ToLower(strings.TrimSpace(key))
	return key, key != ""
}

func hasKey(lines []string, sec section, keys ...string) bool {
	for i := sec.start + 1; i < sec.end; i++ {
		key, ok := configKey(lines[i])
		if !ok {
			continue
		}
		for _, wanted := range keys {
			if key == wanted {
				return true
			}
		}
	}
	return false
}

type keyUpdate struct {
	key   string
	value *string
}

func renderCreate(content string, input ShareInput) (string, error) {
	if sectionExists(content, input.Name) {
		return "", fmt.Errorf("Freigabe %q existiert bereits", input.Name)
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if !strings.HasSuffix(content, "\n\n") {
		content += "\n"
	}
	var builder strings.Builder
	builder.WriteString(content)
	fmt.Fprintf(&builder, "[%s]\n", input.Name)
	fmt.Fprintf(&builder, "	path = %s\n", input.Path)
	if input.Comment != "" {
		fmt.Fprintf(&builder, "	comment = %s\n", input.Comment)
	}
	fmt.Fprintf(&builder, "	read only = %s\n", yesNo(input.ReadOnly))
	if input.ValidUsers != "" {
		fmt.Fprintf(&builder, "	valid users = %s\n", input.ValidUsers)
	}
	if input.Deactivated {
		fmt.Fprintf(&builder, "	available = no\n")
	}
	if input.GrantPermissions {
		fmt.Fprintf(&builder, "	create mask = 0660\n	directory mask = 0770\n")
	}
	return builder.String(), nil
}

func renderUpdate(content string, name string, input ShareInput) (string, error) {
	section, ok := findSection(parseSections(content), name)
	if !ok {
		return "", fmt.Errorf("Freigabe %q wurde nicht gefunden", name)
	}
	lines := strings.Split(content, "\n")
	updates := []keyUpdate{{key: "path", value: stringPtr(input.Path)}}

	if input.Comment == "" {
		updates = append(updates, keyUpdate{key: "comment"})
	} else {
		updates = append(updates, keyUpdate{key: "comment", value: stringPtr(input.Comment)})
	}
	if input.ValidUsers == "" {
		updates = append(updates, keyUpdate{key: "valid users"})
	} else {
		updates = append(updates, keyUpdate{key: "valid users", value: stringPtr(input.ValidUsers)})
	}
	if input.GrantPermissions {
		updates = append(updates,
			keyUpdate{key: "create mask", value: stringPtr("0660")},
			keyUpdate{key: "directory mask", value: stringPtr("0770")},
		)
	}
	updates = append(updates, keyUpdate{key: "available", value: stringPtr(yesNo(!input.Deactivated))})

	if hasKey(lines, section, "writable") {
		updates = append(updates, keyUpdate{key: "writable", value: stringPtr(yesNo(!input.ReadOnly))})
		updates = append(updates, keyUpdate{key: "read only"})
	} else if hasKey(lines, section, "writeable") {
		updates = append(updates, keyUpdate{key: "writeable", value: stringPtr(yesNo(!input.ReadOnly))})
		updates = append(updates, keyUpdate{key: "read only"})
	} else {
		updates = append(updates, keyUpdate{key: "read only", value: stringPtr(yesNo(input.ReadOnly))})
	}

	return strings.Join(applySectionUpdates(lines, section, updates), "\n"), nil
}

func applySectionUpdates(lines []string, sec section, updates []keyUpdate) []string {
	sectionLines := make([]string, 0, sec.end-sec.start-1+len(updates))
	inserted := make(map[string]bool, len(updates))
	for i := sec.start + 1; i < sec.end; i++ {
		key, ok := configKey(lines[i])
		if ok {
			replaced := false
			for _, update := range updates {
				if update.key != key {
					continue
				}
				if update.value != nil {
					sectionLines = append(sectionLines, "\t"+update.key+" = "+*update.value)
				}
				inserted[update.key] = true
				replaced = true
				break
			}
			if replaced {
				continue
			}
		}
		sectionLines = append(sectionLines, lines[i])
	}
	for _, update := range updates {
		if !inserted[update.key] && update.value != nil {
			sectionLines = append(sectionLines, "\t"+update.key+" = "+*update.value)
		}
	}
	result := make([]string, 0, len(lines))
	result = append(result, lines[:sec.start+1]...)
	result = append(result, sectionLines...)
	result = append(result, lines[sec.end:]...)
	return result
}

func yesNo(readOnly bool) string {
	if readOnly {
		return "yes"
	}
	return "no"
}

func stringPtr(value string) *string {
	return &value
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
