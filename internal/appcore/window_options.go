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
