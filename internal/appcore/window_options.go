package appcore

import (
	"context"
	"io/fs"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// BuildAppOptions creates the Wails desktop configuration.
// Windows options must be non-nil so Wails v2 applies WS_EX_APPWINDOW and
// WS_EX_CONTROLPARENT on the top-level HWND, allowing Windows capture tools
// such as Snipping Tool Window Mode to recognize the application window.
func BuildAppOptions(
	assets fs.FS,
	onStartup func(ctx context.Context),
	onShutdown func(ctx context.Context),
	bind ...interface{},
) *options.App {
	return &options.App{
		Title:     "Samba Control",
		Width:     1360,
		Height:    940,
		MinWidth:  1360,
		MinHeight: 940,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: options.NewRGB(244, 245, 247),
		OnStartup:        onStartup,
		OnShutdown:       onShutdown,
		Bind:             bind,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			ContentProtection:    false,
			DisableWindowIcon:    false,
			Theme:                windows.SystemDefault,
		},
	}
}

// ApplyDesktopOptions configures startup visibility, theme, and single-instance locking
// for the desktop application without altering BuildAppOptions defaults.
func ApplyDesktopOptions(opts *options.App, app *App, args []string) {
	if opts == nil || app == nil {
		return
	}
	theme := app.CurrentTheme()
	opts.BackgroundColour = ResolveBackgroundColour(theme)
	if opts.Windows != nil {
		opts.Windows.Theme = ResolveWindowsTheme(theme)
	}
	opts.StartHidden = app.ShouldStartHidden(args)
	opts.SingleInstanceLock = &options.SingleInstanceLock{
		UniqueId:               "8D3B7C2A-6F4E-4A1B-9C5D-2E7A9F0B4C61",
		OnSecondInstanceLaunch: app.OnSecondInstance,
	}
}
