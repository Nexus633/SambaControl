package sambashares

import (
	"context"
	"fmt"
	posixpath "path"
	"sort"
	"strings"

	"SambaClient/internal/remoteerr"
)

// DirectoryEntry is one subdirectory below a path.
type DirectoryEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// NormalizeSharePath validates and cleans an absolute Linux share path while
// preserving internal spaces (for example "/srv/Mein Ordner").
func NormalizeSharePath(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !strings.HasPrefix(trimmed, "/") {
		return "", fmt.Errorf("Pfad muss absolut sein und mit '/' beginnen")
	}
	if strings.ContainsAny(trimmed, "\r\n\x00") {
		return "", fmt.Errorf("Pfad enthält ungültige Zeichen")
	}
	if strings.ContainsRune(trimmed, '%') {
		return "", fmt.Errorf("Pfad darf kein '%%'-Zeichen enthalten")
	}
	for _, segment := range strings.Split(trimmed, "/") {
		if segment == "." || segment == ".." {
			return "", fmt.Errorf("Pfad darf keine '.'- oder '..'-Segmente enthalten")
		}
	}
	return posixpath.Clean(trimmed), nil
}

// ListDirectories returns the immediate subdirectories of path, sorted by name.
func ListDirectories(ctx context.Context, runner EditorRunner, path string) ([]DirectoryEntry, error) {
	cleanPath, err := NormalizeSharePath(path)
	if err != nil {
		return nil, err
	}
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(cleanPath), ""); err != nil {
		return nil, fmt.Errorf("Verzeichnis existiert nicht: %s", cleanPath)
	}
	out, err := runner.Execute(ctx, "find "+shellQuote(cleanPath)+" -mindepth 1 -maxdepth 1 -type d -printf '%f\\n%p\\n'", "")
	if err != nil {
		return nil, remoteerr.Wrap(err, "Unterordner konnten nicht gelesen werden")
	}
	parts := strings.Split(out, "\n")
	entries := make([]DirectoryEntry, 0, len(parts)/2)
	for i := 0; i+1 < len(parts); i += 2 {
		name := parts[i]
		entryPath := parts[i+1]
		if name == "" || entryPath == "" {
			continue
		}
		entries = append(entries, DirectoryEntry{Name: name, Path: entryPath})
	}
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries, nil
}

// CreateDirectory creates one directory below an existing parent. It requires
// root because share paths are normally managed by the administrator.
func CreateDirectory(ctx context.Context, runner EditorRunner, path string) error {
	cleanPath, err := NormalizeSharePath(path)
	if err != nil {
		return err
	}
	if cleanPath == "/" {
		return fmt.Errorf("Das Wurzelverzeichnis '/' kann nicht neu angelegt werden")
	}
	if strings.HasSuffix(posixpath.Base(cleanPath), ".") {
		return fmt.Errorf("Ordnernamen dürfen nicht mit einem Punkt enden")
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(cleanPath), ""); err == nil {
		return fmt.Errorf("Ordner existiert bereits: %s", cleanPath)
	}
	if _, err := runner.Execute(ctx, "mkdir "+shellQuote(cleanPath), ""); err != nil {
		return remoteerr.Wrap(err, "Ordner konnte nicht angelegt werden")
	}
	return nil
}
