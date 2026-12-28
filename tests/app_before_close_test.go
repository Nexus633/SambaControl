package tests

import (
	"context"
	"reflect"
	"testing"

	"SambaClient/internal/appcore"
)

func TestBeforeCloseBlocksOnlyWithUnsavedChangesUntilConfirmQuit(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	var emitted []string
	quitCalled := 0
	appcore.SetBeforeCloseTestHooks(
		app,
		func() { quitCalled++ },
		func(_ context.Context, event string) { emitted = append(emitted, event) },
	)

	// Clean state -> allow close immediately.
	if appcore.BeforeClose(app, context.Background()) {
		t.Fatal("BeforeClose() = true when clean, want false")
	}
	if len(emitted) != 0 {
		t.Fatalf("emitted = %v, want empty", emitted)
	}

	// Unsaved changes -> block close and notify frontend.
	app.SetHasUnsavedChanges(true)
	if !appcore.BeforeClose(app, context.Background()) {
		t.Fatal("BeforeClose() = false with unsaved changes, want true")
	}
	if !reflect.DeepEqual(emitted, []string{"app:before-close"}) {
		t.Fatalf("emitted = %v, want [app:before-close]", emitted)
	}

	// ConfirmQuit -> invokes quit and allows subsequent BeforeClose.
	app.ConfirmQuit()
	if quitCalled != 1 {
		t.Fatalf("quitCalled = %d, want 1", quitCalled)
	}
	if appcore.BeforeClose(app, context.Background()) {
		t.Fatal("BeforeClose() = true after ConfirmQuit, want false")
	}
}
