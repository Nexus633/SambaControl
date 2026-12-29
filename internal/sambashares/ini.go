package sambashares

import (
	"fmt"
	"strings"
)

type section struct {
	name  string
	title string
	start int
	end   int
}

func parseSections(content string) []section {
	lines := strings.Split(content, "\n")
	sections := make([]section, 0)
	includeIndex := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isIncludeDirective(trimmed) {
			if len(sections) > 0 {
				sections[len(sections)-1].end = i
				includeIndex = i
			}
			continue
		}
		if !strings.HasPrefix(trimmed, "[") || !strings.HasSuffix(trimmed, "]") || len(trimmed) < 3 {
			continue
		}
		if len(sections) > 0 {
			end := i
			if includeIndex >= 0 && includeIndex < end {
				end = includeIndex
			}
			sections[len(sections)-1].end = end
		}
		sections = append(sections, section{
			name:  strings.ToLower(strings.TrimSpace(trimmed[1 : len(trimmed)-1])),
			title: strings.TrimSpace(trimmed[1 : len(trimmed)-1]),
			start: i,
			end:   len(lines),
		})
	}
	if len(sections) > 0 && includeIndex >= 0 && includeIndex < sections[len(sections)-1].end {
		sections[len(sections)-1].end = includeIndex
	}
	return sections
}

func isIncludeDirective(line string) bool {
	if !strings.HasPrefix(strings.ToLower(line), "include") {
		return false
	}
	rest := line[len("include"):]
	return rest == "" || rest[0] == ' ' || rest[0] == '\t'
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

func sectionValue(lines []string, sec section, keys ...string) string {
	for i := sec.start + 1; i < sec.end; i++ {
		key, ok := configKey(lines[i])
		if !ok {
			continue
		}
		for _, wanted := range keys {
			if key == wanted {
				_, val, _ := strings.Cut(strings.TrimSpace(lines[i]), "=")
				return strings.TrimSpace(val)
			}
		}
	}
	return ""
}

type keyUpdate struct {
	key   string
	value *string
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
	existingVFS := sectionValue(lines, section, "vfs objects", "vfs object")
	existingVeto := sectionValue(lines, section, "veto files")
	existingHide := sectionValue(lines, section, "hide files")
	existingRecycleDir := sectionValue(lines, section, "recycle:repository")
	updates = append(updates, optionKeyUpdates(existingVFS, existingVeto, existingHide, existingRecycleDir, input.Options)...)

	return strings.TrimRight(strings.Join(applySectionUpdates(lines, section, updates), "\n"), "\n") + "\n", nil
}

func applySectionUpdates(lines []string, sec section, updates []keyUpdate) []string {
	sectionLines := make([]string, 0, sec.end-sec.start-1+len(updates))
	inserted := make(map[string]bool, len(updates))
	for i := sec.start + 1; i < sec.end; i++ {
		key, ok := configKey(lines[i])
		if ok {
			replaced := false
			for len(sectionLines) > 0 && strings.TrimSpace(sectionLines[len(sectionLines)-1]) == "" {
		sectionLines = sectionLines[:len(sectionLines)-1]
	}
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
	for len(sectionLines) > 0 && strings.TrimSpace(sectionLines[len(sectionLines)-1]) == "" {
		sectionLines = sectionLines[:len(sectionLines)-1]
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
