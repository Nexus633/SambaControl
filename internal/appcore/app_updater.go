package appcore

import (
	"context"
	"fmt"
	"time"

	"SambaClient/internal/appversion"
	"SambaClient/internal/updater"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// GetAppVersion returns the application's compiled semantic version.
func (a *App) GetAppVersion() string {
	return appversion.Version
}

// CheckForUpdates checks GitHub Releases (or the configured mock installer) for a newer version.
func (a *App) CheckForUpdates() (updater.Status, error) {
	if a.updater == nil {
		return updater.Status{CurrentVersion: appversion.Version}, fmt.Errorf("updater is unavailable")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	status, err := a.updater.Check(ctx)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.updateCheckFailed", err.Error())
		}
		return status, err
	}
	if status.UpdateAvailable && a.logs != nil {
		a.logs.InfoWithParams("log.updateAvailable", map[string]string{"version": status.LatestVersion}, "")
	}
	return status, nil
}

// DownloadUpdate downloads and verifies the available update installer.
func (a *App) DownloadUpdate() (updater.Status, error) {
	if a.updater == nil {
		return updater.Status{CurrentVersion: appversion.Version}, fmt.Errorf("updater is unavailable")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	status, err := a.updater.Download(ctx)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.updateDownloadFailed", err.Error())
		}
		return status, err
	}
	if status.Downloaded && a.logs != nil {
		a.logs.InfoWithParams("log.updateDownloaded", map[string]string{"version": status.LatestVersion}, "")
	}
	return status, nil
}

// InstallUpdateAndRestart launches the verified update installer detached and quits the app.
func (a *App) InstallUpdateAndRestart() error {
	if a.updater == nil {
		return fmt.Errorf("updater is unavailable")
	}
	if err := a.updater.LaunchDownloadedInstaller(); err != nil {
		if a.logs != nil {
			a.logs.Error("log.updateInstallFailed", err.Error())
		}
		return err
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.updateInstallStarted", map[string]string{"version": appversion.Version}, "")
	}
	if a.quitFn != nil {
		a.quitFn()
		return nil
	}
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
	return nil
}
