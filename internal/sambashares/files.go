package sambashares

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"SambaClient/internal/remoteerr"
)

// DirectoryEntry is one subdirectory below a path.
type DirectoryEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// ListDirectories returns the immediate subdirectories of path, sorted by name.
func ListDirectories(ctx context.Context, runner EditorRunner, path string) ([]DirectoryEntry, error) {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "\x00\n") {
		return nil, fmt.Errorf("Pfad muss absolut sein und darf keine Zeilenumbrüche enthalten")
	}
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(path), ""); err != nil {
		return nil, fmt.Errorf("Verzeichnis existiert nicht: %s", path)
	}
	out, err := runner.Execute(ctx, "find "+shellQuote(path)+" -mindepth 1 -maxdepth 1 -type d -printf '%f\\n%p\\n'", "")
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
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "\x00\n") {
		return fmt.Errorf("Pfad muss absolut sein und darf keine Zeilenumbrüche enthalten")
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(path), ""); err == nil {
		return fmt.Errorf("Ordner existiert bereits: %s", path)
	}
	if _, err := runner.Execute(ctx, "mkdir "+shellQuote(path), ""); err != nil {
		return remoteerr.Wrap(err, "Ordner konnte nicht angelegt werden")
	}
	return nil
}
