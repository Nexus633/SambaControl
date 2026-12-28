package main

import (
	"context"
	"embed"

	"SambaClient/internal/appcore"
	"github.com/wailsapp/wails/v2"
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

func (a *App) beforeClose(ctx context.Context) bool {
	return appcore.BeforeClose(a.App, ctx)
}

func main() {
	// Create an instance of the app structure
	app := &App{App: appcore.NewApp()}

	// Create application with options
	opts := appcore.BuildAppOptions(assets, app.startup, app.shutdown, app)
	opts.OnBeforeClose = app.beforeClose
	err := wails.Run(opts)

	if err != nil {
		println("Error:", err.Error())
	}
}
