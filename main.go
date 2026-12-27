package main

import (
	"context"
	"embed"

	"SambaClient/internal/appcore"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

// App embeds the core application service for Wails bindings.
type App struct {
	*appcore.App
}

func (a *App) startup(ctx context.Context) {
	appcore.Startup(a.App, ctx)
}

func (a *App) shutdown(ctx context.Context) {
	appcore.Shutdown(a.App, ctx)
}

func main() {
	// Create an instance of the app structure
	app := &App{App: appcore.NewApp()}

	// Create application with options
	err := wails.Run(&options.App{
		Title:     "Samba Control",
		Width:     1360,
		Height:    880,
		MinWidth:  900,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 244, G: 245, B: 247, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
