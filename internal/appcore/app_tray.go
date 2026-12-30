package appcore

import (
	"context"

	"SambaClient/internal/autostart"
	"github.com/wailsapp/wails/v2/pkg/options"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	normalWindowWidth   = 1360
	normalWindowHeight  = 940
	compactWindowWidth  = 580
	compactWindowHeight = 760
)

// SetTrayIcon configures the Windows .ico bytes used for the system tray icon.
func SetTrayIcon(a *App, ico []byte) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.trayIcon = ico
	a.mu.Unlock()
}

// SetAutostartManager overrides the autostart manager (used by tests).
func SetAutostartManager(a *App, manager autostart.Manager) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.autostart = manager
	a.mu.Unlock()
}

// SetTrayWindowTestHooks overrides window hide/show and event emission for tests.
func SetTrayWindowTestHooks(
	a *App,
	hideFn func(),
	showFn func(),
	emitWithDataFn func(ctx context.Context, event string, data ...any),
) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.hideWindowFn = hideFn
	a.showWindowFn = showFn
	a.emitEventWithData = emitWithDataFn
	a.mu.Unlock()
}

// ShouldStartHidden reports whether the window should launch hidden in the tray.
func (a *App) ShouldStartHidden(args []string) bool {
	if a == nil {
		return false
	}
	hidden := autostart.ShouldStartHidden(args)
	a.mu.Lock()
	a.startHidden = hidden
	a.windowHidden = hidden
	a.mu.Unlock()
	return hidden
}

// OnSecondInstance brings the existing application window to the foreground.
func (a *App) OnSecondInstance(_ options.SecondInstanceData) {
	a.ShowMainWindow()
}

func (a *App) shouldMinimizeToTrayOnClose() bool {
	if a == nil || a.appSettings == nil {
		return false
	}
	settings, err := a.appSettings.Get()
	if err != nil {
		return false
	}
	return settings.MinimizeToTrayOnClose
}

func (a *App) emitEvent(ctx context.Context, event string, data ...any) {
	a.mu.Lock()
	emitSimple := a.emitEventFn
	emitData := a.emitEventWithData
	a.mu.Unlock()

	if len(data) == 0 && emitSimple != nil {
		emitSimple(ctx, event)
		return
	}
	if emitData != nil {
		emitData(ctx, event, data...)
		return
	}
	if ctx != nil {
		wailsruntime.EventsEmit(ctx, event, data...)
	}
}

func enterCompactWindow(ctx context.Context) {
	if ctx == nil {
		return
	}
	wailsruntime.WindowUnmaximise(ctx)
	setMainWindowResizable(false)
	wailsruntime.WindowSetMinSize(ctx, compactWindowWidth, compactWindowHeight)
	wailsruntime.WindowSetMaxSize(ctx, compactWindowWidth, compactWindowHeight)
	wailsruntime.WindowSetSize(ctx, compactWindowWidth, compactWindowHeight)
	wailsruntime.WindowCenter(ctx)
}

func exitCompactWindow(ctx context.Context) {
	if ctx == nil {
		return
	}
	setMainWindowResizable(true)
	wailsruntime.WindowSetMaxSize(ctx, 0, 0)
	wailsruntime.WindowSetMinSize(ctx, normalWindowWidth, normalWindowHeight)
	wailsruntime.WindowSetSize(ctx, normalWindowWidth, normalWindowHeight)
}

// ShowMainWindow restores the normal application window from the tray or compact mode.
func (a *App) ShowMainWindow() {
	if a == nil {
		return
	}
	a.mu.Lock()
	ctx := a.ctx
	wasCompact := a.quickMountMode
	a.quickMountMode = false
	a.windowHidden = false
	showFn := a.showWindowFn
	a.mu.Unlock()

	a.emitEvent(ctx, "tray:mode-normal")
	if showFn != nil {
		showFn()
		return
	}
	if ctx == nil {
		return
	}
	if wasCompact {
		exitCompactWindow(ctx)
		wailsruntime.WindowCenter(ctx)
	}
	wailsruntime.WindowUnminimise(ctx)
	wailsruntime.WindowShow(ctx)
}

// HideToTray hides the main window into the Windows system tray.
func (a *App) HideToTray() {
	if a == nil {
		return
	}
	a.mu.Lock()
	ctx := a.ctx
	a.quickMountMode = false
	a.windowHidden = true
	hideFn := a.hideWindowFn
	a.mu.Unlock()

	if hideFn != nil {
		hideFn()
		return
	}
	if ctx != nil {
		wailsruntime.WindowHide(ctx)
	}
}

// ConfirmMinimizeToTray clears dirty state after user confirmation and hides the window.
func (a *App) ConfirmMinimizeToTray() {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.hasUnsavedChanges = false
	a.mu.Unlock()
	a.HideToTray()
}

// OpenQuickMountWindow opens the quick-mount dialog in compact mode when hidden
// or as a modal overlay when the main window is already visible.
func (a *App) OpenQuickMountWindow(req QuickMountRequest) {
	if a == nil {
		return
	}
	a.mu.Lock()
	ctx := a.ctx
	wasHidden := a.windowHidden
	if wasHidden {
		a.quickMountMode = true
		a.windowHidden = false
	}
	showFn := a.showWindowFn
	a.mu.Unlock()

	req.Compact = wasHidden
	if wasHidden && showFn == nil && ctx != nil {
		enterCompactWindow(ctx)
	}
	a.emitEvent(ctx, "tray:open-quick-mount", req)
	if showFn != nil {
		showFn()
		return
	}
	if ctx != nil {
		wailsruntime.WindowUnminimise(ctx)
		wailsruntime.WindowShow(ctx)
	}
}

// CloseQuickMountWindow dismisses a compact quick-mount/confirm window back to the tray.
func (a *App) CloseQuickMountWindow() {
	if a == nil {
		return
	}
	a.mu.Lock()
	ctx := a.ctx
	wasCompact := a.quickMountMode
	a.quickMountMode = false
	if wasCompact {
		a.windowHidden = true
	}
	hideFn := a.hideWindowFn
	a.mu.Unlock()

	if !wasCompact {
		return
	}
	a.emitEvent(ctx, "tray:mode-normal")
	if hideFn != nil {
		hideFn()
		return
	}
	if ctx != nil {
		wailsruntime.WindowHide(ctx)
		exitCompactWindow(ctx)
	}
}

// RequestQuitFromTray exits the application or brings the window forward when
// unsaved changes require confirmation.
func (a *App) RequestQuitFromTray() {
	if a == nil {
		return
	}
	a.mu.Lock()
	dirty := a.hasUnsavedChanges && !a.allowQuit
	ctx := a.ctx
	a.mu.Unlock()

	if dirty {
		a.ShowMainWindow()
		a.emitEvent(ctx, "app:before-close")
		return
	}
	a.ConfirmQuit()
}

// ForceQuit exits the application immediately, bypassing minimize-to-tray,
// quick-mount mode, and unsaved-changes prompts (used by installer/OS shutdown).
func (a *App) ForceQuit() {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.allowQuit = true
	a.hasUnsavedChanges = false
	a.quickMountMode = false
	ctx := a.ctx
	quitFn := a.quitFn
	a.mu.Unlock()
	if quitFn != nil {
		quitFn()
		return
	}
	if ctx != nil {
		wailsruntime.Quit(ctx)
	}
}
