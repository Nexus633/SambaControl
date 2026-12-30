// Package tray implements a lightweight native Windows system tray icon and
// quick-mount context menu without external UI dependencies.
package tray

import (
	"fmt"
	"strings"

	"SambaClient/internal/networkdrive"
	"SambaClient/internal/quickmount"
)

// ActionKind identifies which tray menu command the user selected.
type ActionKind string

const (
	ActionOpenApp           ActionKind = "open-app"
	ActionQuit              ActionKind = "quit"
	ActionOpenExplorer      ActionKind = "open-explorer"
	ActionDisconnectDrive   ActionKind = "disconnect-drive"
	ActionQuickMount        ActionKind = "quick-mount"
	ActionOpenConnectDialog ActionKind = "open-connect-dialog"
)

// ShutdownMessageName is the Win32 window message registered on the tray
// message window so the installer/updater can request a clean exit even when
// minimize-to-tray is active.
const ShutdownMessageName = "SambaControl_RequestShutdown"

// PopupMenuFlags returns the Win32 TrackPopupMenuEx flags so the tray context
// menu opens upward above the Windows taskbar and returns the chosen command ID.
func PopupMenuFlags() uint32 {
	const (
		tpmRightButton uint32 = 0x0002
		tpmBottomAlign uint32 = 0x0020
		tpmNoNotify    uint32 = 0x0080
		tpmReturnCmd   uint32 = 0x0100
	)
	return tpmReturnCmd | tpmNoNotify | tpmRightButton | tpmBottomAlign
}

// Labels holds localized strings for the tray tooltip and context menu.
type Labels struct {
	Tooltip               string
	MenuTitle             string
	ConnectedDrivesHeader string
	NoConnectedDrives     string
	OpenInExplorer        string
	Disconnect            string
	QuickMountHeader      string
	NoQuickMountItems     string
	ConnectNewDrive       string
	OpenApp               string
	Quit                  string
}

// LabelsForLanguage returns localized tray menu labels for "de" or "en".
func LabelsForLanguage(lang string) Labels {
	if strings.EqualFold(strings.TrimSpace(lang), "de") {
		return Labels{
			Tooltip:               "Samba Control",
			MenuTitle:             "Samba Control",
			ConnectedDrivesHeader: "Verbundene Laufwerke (%d)",
			NoConnectedDrives:     "Keine Netzlaufwerke verbunden",
			OpenInExplorer:        "Im Explorer öffnen",
			Disconnect:            "Trennen",
			QuickMountHeader:      "Schnell verbinden",
			NoQuickMountItems:     "Keine bekannten Freigaben",
			ConnectNewDrive:       "Netzlaufwerk verbinden…",
			OpenApp:               "Samba Control öffnen",
			Quit:                  "Beenden",
		}
	}
	return Labels{
		Tooltip:               "Samba Control",
		MenuTitle:             "Samba Control",
		ConnectedDrivesHeader: "Connected drives (%d)",
		NoConnectedDrives:     "No network drives connected",
		OpenInExplorer:        "Open in Explorer",
		Disconnect:            "Disconnect",
		QuickMountHeader:      "Quick mount",
		NoQuickMountItems:     "No known shares yet",
		ConnectNewDrive:       "Connect network drive…",
		OpenApp:               "Open Samba Control",
		Quit:                  "Quit",
	}
}

// Action describes the target of a selected tray menu command.
type Action struct {
	Kind       ActionKind
	Drive      string
	RemotePath string
	QuickItem  *quickmount.TrayQuickMountItem
}

// MenuSnapshot captures the current drives and quick-mount items for menu rendering.
type MenuSnapshot struct {
	Labels     Labels
	Mappings   []networkdrive.Mapping
	QuickItems []quickmount.TrayQuickMountItem
}

// MenuItem is a platform-independent description of a tray menu entry.
type MenuItem struct {
	ID        uint32
	Text      string
	Disabled  bool
	Separator bool
	Submenu   []MenuItem
}

// Callbacks connects the tray controller with the application core.
type Callbacks struct {
	Tooltip        string
	BuildSnapshot  func() MenuSnapshot
	OnAction       func(Action)
	OnPrimaryClick func()
	OnForceQuit    func()
	OnError        func(error)
}

// BuildMenuSpec constructs the tray menu tree and command-ID lookup map.
func BuildMenuSpec(snapshot MenuSnapshot) ([]MenuItem, map[uint32]Action) {
	labels := snapshot.Labels
	if labels.MenuTitle == "" {
		labels = LabelsForLanguage("en")
	}
	actions := make(map[uint32]Action)
	nextID := uint32(1001)
	alloc := func(action Action) uint32 {
		id := nextID
		nextID++
		actions[id] = action
		return id
	}

	items := []MenuItem{
		{Text: labels.MenuTitle, Disabled: true},
		{Separator: true},
	}

	if len(snapshot.Mappings) == 0 {
		items = append(items, MenuItem{Text: labels.NoConnectedDrives, Disabled: true})
	} else {
		items = append(items, MenuItem{
			Text:     fmt.Sprintf(labels.ConnectedDrivesHeader, len(snapshot.Mappings)),
			Disabled: true,
		})
		for _, mapping := range snapshot.Mappings {
			driveLabel := fmt.Sprintf("%s %s", mapping.Drive, mapping.RemotePath)
			sub := []MenuItem{
				{
					ID: alloc(Action{
						Kind:       ActionOpenExplorer,
						Drive:      mapping.Drive,
						RemotePath: mapping.RemotePath,
					}),
					Text: labels.OpenInExplorer,
				},
				{
					ID: alloc(Action{
						Kind:       ActionDisconnectDrive,
						Drive:      mapping.Drive,
						RemotePath: mapping.RemotePath,
					}),
					Text: labels.Disconnect,
				},
			}
			items = append(items, MenuItem{
				Text:    driveLabel,
				Submenu: sub,
			})
		}
	}

	items = append(items, MenuItem{Separator: true})

	quickSub := make([]MenuItem, 0, len(snapshot.QuickItems)+3)
	if len(snapshot.QuickItems) == 0 {
		quickSub = append(quickSub, MenuItem{Text: labels.NoQuickMountItems, Disabled: true})
	} else {
		for i := range snapshot.QuickItems {
			itemCopy := snapshot.QuickItems[i]
			quickSub = append(quickSub, MenuItem{
				ID: alloc(Action{
					Kind:      ActionQuickMount,
					QuickItem: &itemCopy,
				}),
				Text: itemCopy.Label,
			})
		}
	}
	quickSub = append(quickSub,
		MenuItem{Separator: true},
		MenuItem{
			ID:   alloc(Action{Kind: ActionOpenConnectDialog}),
			Text: labels.ConnectNewDrive,
		},
	)

	items = append(items,
		MenuItem{Text: labels.QuickMountHeader, Submenu: quickSub},
		MenuItem{Separator: true},
		MenuItem{ID: alloc(Action{Kind: ActionOpenApp}), Text: labels.OpenApp},
		MenuItem{ID: alloc(Action{Kind: ActionQuit}), Text: labels.Quit},
	)

	return items, actions
}
