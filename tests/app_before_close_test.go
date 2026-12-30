package tests

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appsettings"
)

type fakeAutostartManager struct {
	enabled bool
	calls   []bool
	exePath string
	err     error
}

func (f *fakeAutostartManager) IsEnabled() (bool, error) {
	return f.enabled, nil
}

func (f *fakeAutostartManager) SetEnabled(enabled bool, exePath string) error {
	f.calls = append(f.calls, enabled)
	f.exePath = exePath
	if f.err == nil {
		f.enabled = enabled
	}
	return f.err
}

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

func TestBeforeCloseMinimizeToTrayAndUnsavedChanges(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	appcore.SetAutostartManager(app, &fakeAutostartManager{})
	if _, err := app.SaveAppSettings(appsettings.Settings{
		MinimizeToTrayOnClose: true,
	}); err != nil {
		t.Fatalf("SaveAppSettings() error = %v", err)
	}

	var emitted []string
	hideCount := 0
	showCount := 0
	quitCount := 0
	appcore.SetBeforeCloseTestHooks(
		app,
		func() { quitCount++ },
		func(_ context.Context, event string) { emitted = append(emitted, event) },
	)
	appcore.SetTrayWindowTestHooks(
		app,
		func() { hideCount++ },
		func() { showCount++ },
		func(_ context.Context, event string, _ ...any) { emitted = append(emitted, event) },
	)

	// 1. Clean + minimizeToTrayOnClose -> hides immediately without quitting.
	if !appcore.BeforeClose(app, context.Background()) {
		t.Fatal("BeforeClose() = false with minimizeToTrayOnClose, want true")
	}
	if hideCount != 1 || quitCount != 0 || len(emitted) != 0 {
		t.Fatalf("clean minimize: hide=%d quit=%d emitted=%v", hideCount, quitCount, emitted)
	}

	// 2. Dirty + minimizeToTrayOnClose -> emits app:before-minimize-to-tray and stays open.
	app.ShowMainWindow()
	app.SetHasUnsavedChanges(true)
	if !appcore.BeforeClose(app, context.Background()) {
		t.Fatal("BeforeClose() = false when dirty, want true")
	}
	if hideCount != 1 || !reflect.DeepEqual(emitted, []string{"tray:mode-normal", "app:before-minimize-to-tray"}) {
		t.Fatalf("dirty minimize: hide=%d emitted=%v", hideCount, emitted)
	}

	// 3. ConfirmMinimizeToTray clears dirty state and hides to tray.
	app.ConfirmMinimizeToTray()
	if hideCount != 2 {
		t.Fatalf("hideCount = %d, want 2 after ConfirmMinimizeToTray", hideCount)
	}

	// 4. RequestQuitFromTray with dirty state shows window and emits app:before-close.
	emitted = nil
	app.SetHasUnsavedChanges(true)
	app.RequestQuitFromTray()
	if showCount < 2 || !reflect.DeepEqual(emitted, []string{"tray:mode-normal", "app:before-close"}) {
		t.Fatalf("RequestQuitFromTray(dirty): show=%d emitted=%v", showCount, emitted)
	}

	// 5. Quick-mount mode closes back to tray on BeforeClose.
	app.HideToTray()
	app.OpenQuickMountWindow(appcore.QuickMountRequest{Host: "192.168.1.20", ShareName: "media"})
	if !appcore.BeforeClose(app, context.Background()) {
		t.Fatal("BeforeClose() in quickMountMode = false, want true")
	}
	if hideCount < 4 {
		t.Fatalf("hideCount = %d, want >= 4 after quick-mount close", hideCount)
	}
}

func TestSaveAppSettingsAutostartRollbackOnError(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	fake := &fakeAutostartManager{err: fmt.Errorf("registry denied")}
	appcore.SetAutostartManager(app, fake)

	if _, err := app.SaveAppSettings(appsettings.Settings{StartWithWindows: true}); err == nil {
		t.Fatal("SaveAppSettings(StartWithWindows=true) error = nil, want autostart error")
	}
	if len(fake.calls) != 1 || !fake.calls[0] || fake.exePath == "" {
		t.Fatalf("autostart calls = %+v, exe=%q", fake.calls, fake.exePath)
	}
	got, err := app.GetAppSettings()
	if err != nil {
		t.Fatalf("GetAppSettings() error = %v", err)
	}
	if got.StartWithWindows {
		t.Fatal("StartWithWindows persisted despite autostart error")
	}
}

func TestAppSettingsSyncsWithInstallerAutostart(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	fake := &fakeAutostartManager{enabled: true}
	appcore.SetAutostartManager(app, fake)

	got, err := app.GetAppSettings()
	if err != nil {
		t.Fatalf("GetAppSettings() error = %v", err)
	}
	if !got.StartWithWindows {
		t.Fatal("GetAppSettings().StartWithWindows = false, want true from registry")
	}

	if _, err := app.SaveAppSettings(appsettings.Settings{StartWithWindows: false}); err != nil {
		t.Fatalf("SaveAppSettings(false) error = %v", err)
	}
	if len(fake.calls) != 1 || fake.calls[0] {
		t.Fatalf("SetEnabled calls = %v, want [false]", fake.calls)
	}

	got, err = app.GetAppSettings()
	if err != nil {
		t.Fatalf("GetAppSettings() after disable error = %v", err)
	}
	if got.StartWithWindows {
		t.Fatal("GetAppSettings().StartWithWindows = true after disable, want false")
	}
}

func TestForceQuitBypassesMinimizeToTrayDirtyAndQuickMount(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	appcore.SetAutostartManager(app, &fakeAutostartManager{})
	if _, err := app.SaveAppSettings(appsettings.Settings{
		MinimizeToTrayOnClose: true,
	}); err != nil {
		t.Fatalf("SaveAppSettings() error = %v", err)
	}

	quitCount := 0
	appcore.SetBeforeCloseTestHooks(app, func() { quitCount++ }, nil)
	appcore.SetTrayWindowTestHooks(app, func() {}, func() {}, nil)

	app.SetHasUnsavedChanges(true)
	app.HideToTray()
	app.OpenQuickMountWindow(appcore.QuickMountRequest{Host: "192.168.1.20", ShareName: "media"})

	app.ForceQuit()
	if quitCount != 1 {
		t.Fatalf("quitCount = %d, want 1", quitCount)
	}
	if appcore.BeforeClose(app, context.Background()) {
		t.Fatal("BeforeClose() = true after ForceQuit, want false")
	}
}
