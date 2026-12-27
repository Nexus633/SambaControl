package tests

import (
	"os"
	"path/filepath"
	"testing"

	"SambaClient/internal/apppaths"
)

func TestDefaultDirUsesOverrideEnvAndCreatesDirectory(t *testing.T) {
	override := filepath.Join(t.TempDir(), "custom-home", "nested")
	t.Setenv("SAMBA_CONTROL_HOME", override)

	dir, err := apppaths.DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir() error = %v", err)
	}
	if dir != override {
		t.Fatalf("DefaultDir() = %q, want %q", dir, override)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("os.Stat(%q) error = %v", dir, err)
	}
	if !info.IsDir() {
		t.Fatalf("%q is not a directory", dir)
	}
}

func TestDefaultDirWithoutOverrideEndsWithAppName(t *testing.T) {
	t.Setenv("SAMBA_CONTROL_HOME", "")

	dir, err := apppaths.DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir() error = %v", err)
	}
	if dir == "" {
		t.Fatal("DefaultDir() returned empty path")
	}
	if filepath.Base(dir) != apppaths.AppName {
		t.Fatalf("filepath.Base(%q) = %q, want %q", dir, filepath.Base(dir), apppaths.AppName)
	}
}

func TestDefaultDirFailsWhenOverrideIsExistingFile(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("SAMBA_CONTROL_HOME", filePath)

	if _, err := apppaths.DefaultDir(); err == nil {
		t.Fatal("DefaultDir() error = nil, want error when override is an existing file")
	}
}
