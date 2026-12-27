package tests

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"SambaClient/internal/sambausers"
)

func TestCreateAndChangePasswordRejectControlChars(t *testing.T) {
	runner := &fakeUserRunner{}
	badPasswords := []string{"pass\nword", "pass\rword", "pass\x00word"}

	for _, pw := range badPasswords {
		if err := sambausers.Create(context.Background(), runner, "alice", pw); err == nil {
			t.Fatalf("Create accepted invalid password %q", pw)
		}
		if err := sambausers.ChangePassword(context.Background(), runner, "alice", pw); err == nil {
			t.Fatalf("ChangePassword accepted invalid password %q", pw)
		}
	}
	if len(runner.commands) != 0 {
		t.Fatalf("expected no remote commands on invalid password, got %v", runner.commands)
	}
}

func TestUserPasswordErrorsRedactSecret(t *testing.T) {
	secret := "SuperSecret!123"
	runner := &fakeUserRunner{
		outputs: map[string]string{
			"id -un":           "root",
			"id -u":            "0",
			"getent group alice": "alice:x:1001:",
			"id -u alice":      "1001",
			"usermod -aG alice alice": "",
			"smbstatus -j":     `{"sessions":{}}`,
		},
		errs: map[string]error{
			"pdbedit -a -u 'alice' -t": fmt.Errorf("failed for secret %s", secret),
			"smbpasswd -s 'alice'":     fmt.Errorf("failed for secret %s", secret),
		},
	}

	err := sambausers.Create(context.Background(), runner, "alice", secret)
	if err == nil {
		t.Fatal("expected Create error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("Create error leaked secret: %v", err)
	}

	err = sambausers.ChangePassword(context.Background(), runner, "alice", secret)
	if err == nil {
		t.Fatal("expected ChangePassword error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("ChangePassword error leaked secret: %v", err)
	}
}
