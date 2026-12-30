package appcore

import (
	"context"
	"errors"
	"strings"

	"SambaClient/internal/networkdrive"
	"SambaClient/internal/quickmount"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/tray"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) startTray() {
	if a == nil {
		return
	}
	a.mu.Lock()
	icon := a.trayIcon
	existing := a.tray
	a.mu.Unlock()
	if existing != nil {
		return
	}
	controller, err := tray.Start(icon, tray.Callbacks{
		Tooltip:        "Samba Control",
		BuildSnapshot:  a.buildTraySnapshot,
		OnAction:       a.handleTrayAction,
		OnPrimaryClick: a.ShowMainWindow,
		OnForceQuit:    a.ForceQuit,
		OnError: func(err error) {
			if a.logs != nil && err != nil {
				a.logs.Error("log.trayActionFailed", err.Error())
			}
		},
	})
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.trayStartFailed", err.Error())
		}
		return
	}
	a.mu.Lock()
	a.tray = controller
	a.mu.Unlock()
}

func (a *App) stopTray() {
	if a == nil {
		return
	}
	a.mu.Lock()
	controller := a.tray
	a.tray = nil
	a.mu.Unlock()
	if controller != nil {
		controller.Stop()
	}
}

func (a *App) buildTraySnapshot() tray.MenuSnapshot {
	lang := a.resolveTrayLanguage()
	labels := tray.LabelsForLanguage(lang)

	var mappings []networkdrive.Mapping
	if a.network != nil {
		if active, err := a.network.ListActiveMappingsFast(); err == nil {
			mappings = active
		}
	}

	var profiles []serverprofile.Profile
	if a.profiles != nil {
		if loaded, err := a.profiles.List(); err == nil {
			profiles = loaded
		}
	}

	var quickItems []quickmount.TrayQuickMountItem
	if a.quickMount != nil {
		quickItems = quickmount.BuildTrayQuickMountItems(a.quickMount.Snapshot(), profiles, mappings, 15)
	}

	return tray.MenuSnapshot{
		Labels:     labels,
		Mappings:   mappings,
		QuickItems: quickItems,
	}
}

func (a *App) resolveTrayLanguage() string {
	if a.appSettings != nil {
		if settings, err := a.appSettings.Get(); err == nil && settings.Language != "" {
			return settings.Language
		}
	}
	return tray.SystemLanguage()
}

func (a *App) handleTrayAction(action tray.Action) {
	switch action.Kind {
	case tray.ActionOpenApp:
		a.ShowMainWindow()
	case tray.ActionQuit:
		a.RequestQuitFromTray()
	case tray.ActionOpenExplorer:
		if a.network == nil {
			return
		}
		if err := a.network.OpenDriveInExplorer(action.Drive); err != nil {
			if a.logs != nil {
				a.logs.Error("log.trayActionFailed", err.Error())
			}
			a.sendTrayNotification("tray-explorer-err", "Samba Control", err.Error())
		}
	case tray.ActionDisconnectDrive:
		a.handleTrayDisconnect(action.Drive, action.RemotePath)
	case tray.ActionQuickMount:
		if action.QuickItem == nil {
			a.OpenQuickMountWindow(QuickMountRequest{})
			return
		}
		a.OpenQuickMountWindow(QuickMountRequest{
			ProfileID:   action.QuickItem.ProfileID,
			Host:        action.QuickItem.Host,
			ShareName:   action.QuickItem.ShareName,
			DriveLetter: action.QuickItem.DriveLetter,
			Username:    action.QuickItem.Username,
			Guest:       action.QuickItem.Guest,
		})
	case tray.ActionOpenConnectDialog:
		a.OpenQuickMountWindow(QuickMountRequest{})
	}
}

func (a *App) handleTrayDisconnect(drive, remotePath string) {
	err := a.RemoveNetworkDrive(drive)
	if err == nil {
		a.emitEvent(a.ctx, "tray:network-drives-changed")
		msg := drive + " disconnected"
		if a.resolveTrayLanguage() == "de" {
			msg = drive + " getrennt"
		}
		a.sendTrayNotification("tray-drive-detached", "Samba Control", msg)
		return
	}
	if strings.Contains(err.Error(), "network-drive-detach-in-use") {
		a.openTrayForceDetach(drive, remotePath)
		return
	}
	a.sendTrayNotification("tray-drive-detach-err", "Samba Control", err.Error())
}

func (a *App) openTrayForceDetach(drive, remotePath string) {
	a.mu.Lock()
	ctx := a.ctx
	wasHidden := a.windowHidden
	if wasHidden {
		a.quickMountMode = true
		a.windowHidden = false
	}
	showFn := a.showWindowFn
	a.mu.Unlock()

	if wasHidden && showFn == nil && ctx != nil {
		enterCompactWindow(ctx)
	}
	a.emitEvent(ctx, "tray:confirm-force-detach", TrayForceDetachRequest{
		Drive:      drive,
		RemotePath: remotePath,
		Compact:    wasHidden,
	})
	if showFn != nil {
		showFn()
		return
	}
	if ctx != nil {
		wailsruntime.WindowUnminimise(ctx)
		wailsruntime.WindowShow(ctx)
	}
}

func (a *App) sendTrayNotification(id, title, body string) {
	a.mu.Lock()
	ctx := a.ctx
	ready := a.notificationsReady
	a.mu.Unlock()
	if !ready || ctx == nil {
		return
	}
	if err := wailsruntime.SendNotification(ctx, wailsruntime.NotificationOptions{
		ID:    id,
		Title: title,
		Body:  body,
	}); err != nil && !errors.Is(err, context.Canceled) && a.logs != nil {
		a.logs.Error("log.nativeNotificationFailed", err.Error())
	}
}
