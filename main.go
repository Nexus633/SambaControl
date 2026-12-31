package main

import (
	"context"
	"embed"
	"os"

	"SambaClient/internal/appcore"
	"SambaClient/internal/mcpserver"
	"github.com/wailsapp/wails/v2"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var trayIcon []byte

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
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		os.Exit(mcpserver.RunCLI(os.Args[2:]))
	}

	// Create an instance of the app structure
	app := &App{App: appcore.NewApp()}
	appcore.SetTrayIcon(app.App, trayIcon)

	// Create application with options
	opts := appcore.BuildAppOptions(assets, app.startup, app.shutdown, app)
	opts.OnBeforeClose = app.beforeClose
	appcore.ApplyDesktopOptions(opts, app.App, os.Args[1:])
	err := wails.Run(opts)

	if err != nil {
		println("Error:", err.Error())
	}
}
