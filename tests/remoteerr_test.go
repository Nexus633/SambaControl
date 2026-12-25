package tests

import (
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/remoteerr"
)

func TestCleanRemovesTerminalSequencesAndControlCharacters(t *testing.T) {
	got := remoteerr.Clean("\x1b[1AProcess exited with status 1\x1b[0m\n\rbad\x07")
	if got != "Process exited with status 1 bad" {
		t.Fatalf("Clean() = %q, want collapsed readable message", got)
	}
}

func TestWrapAddsContext(t *testing.T) {
	err := remoteerr.Wrap(errors.New("pdbedit failed"), "Samba-Benutzer konnten nicht gelesen werden")
	if err == nil || !strings.Contains(err.Error(), "Samba-Benutzer konnten nicht gelesen werden") || !strings.Contains(err.Error(), "pdbedit failed") {
		t.Fatalf("Wrap() = %v, want context and message", err)
	}
}
