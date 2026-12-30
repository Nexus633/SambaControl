package appcore

import (
	"strings"

	"SambaClient/internal/appsettings"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// SetThemeApplyTestHook overrides native window theme application in tests.
func SetThemeApplyTestHook(a *App, fn func(theme string)) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.themeApplyFn = fn
	a.mu.Unlock()
}

// ResolveWindowsTheme maps an app theme preference to the Wails Windows titlebar theme.
func ResolveWindowsTheme(theme string) windows.Theme {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case appsettings.ThemeDark:
		return windows.Dark
	case appsettings.ThemeLight:
		return windows.Light
	default:
		return windows.SystemDefault
	}
}

// ResolveBackgroundColour returns the initial opaque window background color matching theme.
func ResolveBackgroundColour(theme string) *options.RGBA {
	if strings.EqualFold(strings.TrimSpace(theme), appsettings.ThemeDark) {
		return options.NewRGB(15, 20, 27)
	}
	return options.NewRGB(244, 245, 247)
}

// CurrentTheme returns the persisted theme preference, defaulting to "system".
func (a *App) CurrentTheme() string {
	if a == nil || a.appSettings == nil {
		return appsettings.ThemeSystem
	}
	settings, err := a.appSettings.Get()
	if err != nil || strings.TrimSpace(settings.Theme) == "" {
		return appsettings.ThemeSystem
	}
	return settings.Theme
}

func (a *App) applyWindowTheme(theme string) {
	if a == nil {
		return
	}
	a.mu.Lock()
	ctx := a.ctx
	fn := a.themeApplyFn
	a.mu.Unlock()

	if fn != nil {
		fn(theme)
		return
	}
	if ctx == nil {
		return
	}
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case appsettings.ThemeDark:
		wailsruntime.WindowSetDarkTheme(ctx)
	case appsettings.ThemeLight:
		wailsruntime.WindowSetLightTheme(ctx)
	default:
		wailsruntime.WindowSetSystemDefaultTheme(ctx)
	}
}
