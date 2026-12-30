package tests

import (
	"context"
	"reflect"
	"testing"
	"testing/fstest"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appsettings"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

func TestResolveWindowsThemeAndBackground(t *testing.T) {
	if got := appcore.ResolveWindowsTheme("dark"); got != windows.Dark {
		t.Fatalf("ResolveWindowsTheme(dark) = %v, want Dark", got)
	}
	if got := appcore.ResolveWindowsTheme("light"); got != windows.Light {
		t.Fatalf("ResolveWindowsTheme(light) = %v, want Light", got)
	}
	if got := appcore.ResolveWindowsTheme("system"); got != windows.SystemDefault {
		t.Fatalf("ResolveWindowsTheme(system) = %v, want SystemDefault", got)
	}

	wantDark := options.RGBA{R: 15, G: 20, B: 27, A: 255}
	if got := appcore.ResolveBackgroundColour("dark"); got == nil || *got != wantDark {
		t.Fatalf("ResolveBackgroundColour(dark) = %#v, want %#v", got, wantDark)
	}
	wantLight := options.RGBA{R: 244, G: 245, B: 247, A: 255}
	if got := appcore.ResolveBackgroundColour("light"); got == nil || *got != wantLight {
		t.Fatalf("ResolveBackgroundColour(light) = %#v, want %#v", got, wantLight)
	}
}

func TestAppThemeAppliesOnSaveAndStartupOptions(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	var applied []string
	appcore.SetThemeApplyTestHook(app, func(theme string) {
		applied = append(applied, theme)
	})

	if _, err := app.SaveAppSettings(appsettings.Settings{Theme: appsettings.ThemeDark}); err != nil {
		t.Fatalf("SaveAppSettings(dark) error = %v", err)
	}
	if _, err := app.SaveAppSettings(appsettings.Settings{Theme: appsettings.ThemeLight}); err != nil {
		t.Fatalf("SaveAppSettings(light) error = %v", err)
	}
	if _, err := app.SaveAppSettings(appsettings.Settings{Theme: appsettings.ThemeDark}); err != nil {
		t.Fatalf("SaveAppSettings(dark) error = %v", err)
	}
	if !reflect.DeepEqual(applied, []string{"dark", "light", "dark"}) {
		t.Fatalf("applied themes = %v, want [dark light dark]", applied)
	}

	opts := appcore.BuildAppOptions(fstest.MapFS{}, func(context.Context) {}, func(context.Context) {})
	appcore.ApplyDesktopOptions(opts, app, nil)
	if opts.Windows.Theme != windows.Dark {
		t.Fatalf("opts.Windows.Theme = %v, want Dark", opts.Windows.Theme)
	}
	wantDark := options.RGBA{R: 15, G: 20, B: 27, A: 255}
	if opts.BackgroundColour == nil || *opts.BackgroundColour != wantDark {
		t.Fatalf("opts.BackgroundColour = %#v, want %#v", opts.BackgroundColour, wantDark)
	}
}
