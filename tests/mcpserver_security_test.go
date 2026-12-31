package tests

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"SambaClient/internal/mcpserver"
)

func TestMCPParseArgs(t *testing.T) {
	cfg, err := mcpserver.ParseArgs([]string{"--allow-write", "--confirm=chat", "--data-dir", `C:\temp\sc`})
	if err != nil {
		t.Fatalf("ParseArgs failed: %v", err)
	}
	if !cfg.AllowWrite || cfg.ConfirmMode != mcpserver.ConfirmChat || cfg.DataDir != `C:\temp\sc` {
		t.Fatalf("unexpected parsed config: %+v", cfg)
	}

	if _, err := mcpserver.ParseArgs([]string{"--confirm=invalid"}); err == nil {
		t.Fatal("expected error for invalid --confirm mode")
	}
	if _, err := mcpserver.ParseArgs([]string{"--unknown-flag"}); err == nil {
		t.Fatal("expected error for unknown flag")
	}
	if _, err := mcpserver.ParseArgs([]string{"--data-dir="}); err == nil {
		t.Fatal("expected error for empty --data-dir=")
	}
}

func TestMCPReadSecretEnvAllowlist(t *testing.T) {
	env := map[string]string{
		"SAMBACONTROL_SSH_PASSWORD": "super-secret-value",
		"PATH":                      `C:\Windows`,
		"HOME":                      "/root",
		"AWS_SECRET_ACCESS_KEY":     "nope",
		"sambacontrol_lower":        "nope",
	}
	lookup := func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}

	got, err := mcpserver.ReadSecretEnv("SAMBACONTROL_SSH_PASSWORD", lookup)
	if err != nil || got != "super-secret-value" {
		t.Fatalf("expected SAMBACONTROL_SSH_PASSWORD to succeed, got %q, err=%v", got, err)
	}

	for _, forbidden := range []string{"PATH", "HOME", "AWS_SECRET_ACCESS_KEY", "sambacontrol_lower", "SAMBACONTROL_", "SAMBACONTROL_BAD-NAME"} {
		if _, err := mcpserver.ReadSecretEnv(forbidden, lookup); err == nil {
			t.Fatalf("expected %q to be rejected by allowlist", forbidden)
		}
	}
}

func TestMCPGenerateOneTimePassword(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 10; i++ {
		pw, err := mcpserver.GenerateOneTimePassword(24)
		if err != nil {
			t.Fatalf("GenerateOneTimePassword failed: %v", err)
		}
		if len(pw) != 24 {
			t.Fatalf("expected length 24, got %d", len(pw))
		}
		if seen[pw] {
			t.Fatalf("duplicate password generated")
		}
		seen[pw] = true

		var hasUpper, hasLower, hasDigit, hasSpecial bool
		for _, r := range pw {
			switch {
			case unicode.IsUpper(r):
				hasUpper = true
			case unicode.IsLower(r):
				hasLower = true
			case unicode.IsDigit(r):
				hasDigit = true
			case strings.ContainsRune("!@#%^&*-_=+", r):
				hasSpecial = true
			}
		}
		if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
			t.Fatalf("generated password missing required character class: %q", pw)
		}
	}
}

func TestMCPConfirmationStore(t *testing.T) {
	store := mcpserver.NewConfirmationStore()
	argsA := json.RawMessage(`{"profileId":"p1","name":"media"}`)
	argsAWithToken := json.RawMessage(`{"profileId":"p1","name":"media","confirmToken":"ignored"}`)
	argsB := json.RawMessage(`{"profileId":"p1","name":"other"}`)

	hashA := mcpserver.CanonicalArgsHash(argsA)
	if hashA != mcpserver.CanonicalArgsHash(argsAWithToken) {
		t.Fatal("confirmToken should be stripped before hashing canonical args")
	}
	hashB := mcpserver.CanonicalArgsHash(argsB)
	if hashA == hashB {
		t.Fatal("different args must yield different hashes")
	}

	token, _, err := store.Issue("delete_share", hashA)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if err := store.Consume(token, "delete_share", hashB); err == nil {
		t.Fatal("expected mismatch error when args changed")
	}

	token2, _, err := store.Issue("delete_share", hashA)
	if err != nil {
		t.Fatalf("Issue 2 failed: %v", err)
	}
	if err := store.Consume(token2, "delete_share", hashA); err != nil {
		t.Fatalf("expected valid token consume to succeed, got: %v", err)
	}
	if err := store.Consume(token2, "delete_share", hashA); err == nil {
		t.Fatal("expected replay of consumed token to fail")
	}
}
