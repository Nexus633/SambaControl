package tests

import (
	"context"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestNormalizeSharePath(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "preserves internal spaces", raw: "  /srv/Mein Ordner/Sub  ", want: "/srv/Mein Ordner/Sub"},
		{name: "cleans trailing slash", raw: "/srv/Mein Ordner/", want: "/srv/Mein Ordner"},
		{name: "keeps root", raw: "/", want: "/"},
		{name: "rejects dot segment", raw: "/srv/./share", wantErr: true},
		{name: "rejects parent traversal", raw: "/srv/share/../other", wantErr: true},
		{name: "rejects percent expansion", raw: "/srv/100% Backup", wantErr: true},
		{name: "rejects relative path", raw: "srv/share", wantErr: true},
		{name: "rejects newline", raw: "/srv/bad\npath", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sambashares.NormalizeSharePath(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("NormalizeSharePath(%q) = %q, want error", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeSharePath(%q) unexpected error: %v", tc.raw, err)
			}
			if got != tc.want {
				t.Fatalf("NormalizeSharePath(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestCreateDirectoryRejectsTrailingDotAndRoot(t *testing.T) {
	runner := &fileRunner{
		errs: map[string]error{
			"test -d '/srv/Mein Ordner'": context.DeadlineExceeded,
		},
	}

	if err := sambashares.CreateDirectory(context.Background(), runner, "/"); err == nil {
		t.Fatalf("CreateDirectory('/') succeeded, want error")
	}
	if err := sambashares.CreateDirectory(context.Background(), runner, "/srv/ordner."); err == nil {
		t.Fatalf("CreateDirectory('/srv/ordner.') succeeded, want error")
	}
	if len(runner.commands) != 0 {
		t.Fatalf("expected no remote commands for invalid paths, got %v", runner.commands)
	}

	if err := sambashares.CreateDirectory(context.Background(), runner, "/srv/Mein Ordner/"); err != nil {
		t.Fatalf("CreateDirectory with spaces failed: %v", err)
	}
	last := runner.commands[len(runner.commands)-1]
	if !strings.Contains(last, "mkdir '/srv/Mein Ordner'") {
		t.Fatalf("unexpected mkdir command %q", last)
	}
}
