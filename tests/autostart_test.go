package tests

import (
	"testing"

	"SambaClient/internal/autostart"
)

func TestAutostartBuildCommandAndFlags(t *testing.T) {
	cmd, err := autostart.BuildCommand(` C:\Program Files\Samba Control\SambaControl.exe `)
	if err != nil {
		t.Fatalf("BuildCommand() error = %v", err)
	}
	want := `"C:\Program Files\Samba Control\SambaControl.exe" --autostart`
	if cmd != want {
		t.Fatalf("BuildCommand() = %q, want %q", cmd, want)
	}

	for _, invalid := range []string{"", "   ", "C:\\app\n.exe", `C:\app"evil.exe`} {
		if _, err := autostart.BuildCommand(invalid); err == nil {
			t.Fatalf("BuildCommand(%q) error = nil, want validation error", invalid)
		}
	}

	if !autostart.HasFlag([]string{"--AUTOSTART", "--minimized"}, autostart.AutostartArg) {
		t.Fatal("HasFlag() = false, want true for case-insensitive match")
	}
	if autostart.HasFlag([]string{"--other"}, autostart.MinimizedArg) {
		t.Fatal("HasFlag() = true for missing flag, want false")
	}

	if !autostart.ShouldStartHidden([]string{"--AUTOSTART"}) {
		t.Fatal("ShouldStartHidden([--AUTOSTART]) = false, want true")
	}
	if !autostart.ShouldStartHidden([]string{"--MINIMIZED"}) {
		t.Fatal("ShouldStartHidden([--MINIMIZED]) = false, want true")
	}
	if autostart.ShouldStartHidden(nil) {
		t.Fatal("ShouldStartHidden(nil) = true, want false")
	}
	if autostart.ShouldStartHidden([]string{"--other"}) {
		t.Fatal("ShouldStartHidden([--other]) = true, want false")
	}
}
