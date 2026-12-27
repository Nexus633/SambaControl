//go:build windows

package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"SambaClient/internal/credential"
)

func TestCredentialStoreSetGetReloadOverwriteAndDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.bin")
	store, err := credential.New(path)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got, err := store.Get("missing")
	if err != nil {
		t.Fatalf("Get(missing) error = %v", err)
	}
	if got != "" {
		t.Fatalf("Get(missing) = %q, want empty", got)
	}

	const secret = "S3cret!Passwort#2026"
	if err := store.Set("profile-1", secret); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if strings.Contains(string(raw), secret) {
		t.Fatal("credentials file contains plaintext secret")
	}

	got, err = store.Get("profile-1")
	if err != nil {
		t.Fatalf("Get(profile-1) error = %v", err)
	}
	if got != secret {
		t.Fatalf("Get(profile-1) = %q, want %q", got, secret)
	}

	reloaded, err := credential.New(path)
	if err != nil {
		t.Fatalf("New(reload) error = %v", err)
	}
	got, err = reloaded.Get("profile-1")
	if err != nil {
		t.Fatalf("reloaded.Get(profile-1) error = %v", err)
	}
	if got != secret {
		t.Fatalf("reloaded.Get(profile-1) = %q, want %q", got, secret)
	}

	const updatedSecret = "NeuesPasswort!99"
	if err := reloaded.Set("profile-1", updatedSecret); err != nil {
		t.Fatalf("Set(overwrite) error = %v", err)
	}
	reloadedAgain, err := credential.New(path)
	if err != nil {
		t.Fatalf("New(reloadAfterOverwrite) error = %v", err)
	}
	got, err = reloadedAgain.Get("profile-1")
	if err != nil {
		t.Fatalf("Get(afterOverwrite) error = %v", err)
	}
	if got != updatedSecret {
		t.Fatalf("Get(afterOverwrite) = %q, want %q", got, updatedSecret)
	}

	if err := reloadedAgain.Delete("profile-1"); err != nil {
		t.Fatalf("Delete(profile-1) error = %v", err)
	}
	got, err = reloadedAgain.Get("profile-1")
	if err != nil {
		t.Fatalf("Get(afterDelete) error = %v", err)
	}
	if got != "" {
		t.Fatalf("Get(afterDelete) = %q, want empty", got)
	}

	afterDeleteReload, err := credential.New(path)
	if err != nil {
		t.Fatalf("New(afterDelete) error = %v", err)
	}
	got, err = afterDeleteReload.Get("profile-1")
	if err != nil {
		t.Fatalf("afterDeleteReload.Get(profile-1) error = %v", err)
	}
	if got != "" {
		t.Fatalf("afterDeleteReload.Get(profile-1) = %q, want empty", got)
	}

	if err := afterDeleteReload.Delete("does-not-exist"); err != nil {
		t.Fatalf("Delete(missing) error = %v", err)
	}
}

func TestCredentialStoreValidationAndEdgeCases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.bin")
	store, err := credential.New(path)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if err := store.Set("profile-1", ""); err == nil {
		t.Fatal("Set(empty) error = nil, want error")
	}

	if err := os.WriteFile(path, []byte("  \n"), 0o600); err != nil {
		t.Fatalf("WriteFile(whitespace) error = %v", err)
	}
	if _, err := credential.New(path); err != nil {
		t.Fatalf("New(whitespace) error = %v", err)
	}

	if err := os.WriteFile(path, []byte("{invalid-json"), 0o600); err != nil {
		t.Fatalf("WriteFile(invalid-json) error = %v", err)
	}
	if _, err := credential.New(path); err == nil {
		t.Fatal("New(invalid-json) error = nil, want error")
	}

	if err := os.WriteFile(path, []byte(`{"p1":"%%%not-base64%%%"}`), 0o600); err != nil {
		t.Fatalf("WriteFile(bad-base64) error = %v", err)
	}
	badStore, err := credential.New(path)
	if err != nil {
		t.Fatalf("New(bad-base64) error = %v", err)
	}
	if _, err := badStore.Get("p1"); err == nil {
		t.Fatal("Get(bad-base64) error = nil, want error")
	}

	inMem, err := credential.New("")
	if err != nil {
		t.Fatalf("New(in-memory) error = %v", err)
	}
	if err := inMem.Set("mem-1", "secret-mem"); err != nil {
		t.Fatalf("inMem.Set() error = %v", err)
	}
	if got, err := inMem.Get("mem-1"); err != nil || got != "secret-mem" {
		t.Fatalf("inMem.Get() = (%q, %v), want (%q, nil)", got, err, "secret-mem")
	}
	if err := inMem.Delete("mem-1"); err != nil {
		t.Fatalf("inMem.Delete() error = %v", err)
	}
}

func TestCredentialStorePruneRemovesOnlyOrphans(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.bin")
	store, err := credential.New(path)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if err := store.Set("keep-1", "pw-keep"); err != nil {
		t.Fatalf("Set(keep-1) error = %v", err)
	}
	if err := store.Set("orphan-1", "pw-orphan"); err != nil {
		t.Fatalf("Set(orphan-1) error = %v", err)
	}

	if err := store.Prune(map[string]struct{}{"keep-1": {}}); err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	reloaded, err := credential.New(path)
	if err != nil {
		t.Fatalf("reload New() error = %v", err)
	}
	if got, err := reloaded.Get("keep-1"); err != nil || got != "pw-keep" {
		t.Fatalf("Get(keep-1) = (%q, %v), want %q", got, err, "pw-keep")
	}
	if got, err := reloaded.Get("orphan-1"); err != nil || got != "" {
		t.Fatalf("Get(orphan-1) = (%q, %v), want empty", got, err)
	}

	if err := reloaded.Prune(map[string]struct{}{}); err != nil {
		t.Fatalf("Prune(empty) error = %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if strings.TrimSpace(string(raw)) != "{}" {
		t.Fatalf("credentials.bin after pruning all = %q, want \"{}\"", string(raw))
	}
}
