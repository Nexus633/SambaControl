package appcore

import (
	"fmt"
	"os"
	"sort"

	"SambaClient/internal/apppaths"
	"SambaClient/internal/autostart"
	"SambaClient/internal/mcpipc"
)

// NewHeadlessApp creates an App instance without desktop tray, autostart,
// or notification initialization, suitable for headless CLI / MCP execution.
func NewHeadlessApp() *App {
	dataDir, err := apppaths.DefaultDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Samba Control: cannot determine data directory: %v\n", err)
		dataDir = os.TempDir()
	}
	app := NewHeadlessAppWithDataDir(dataDir)
	app.autostart = autostart.NewManager()
	return app
}

// NewHeadlessAppWithDataDir creates a headless App using a specific dataDir.
func NewHeadlessAppWithDataDir(dataDir string) *App {
	return NewAppWithDataDir(dataDir)
}

// DataDir returns the resolved data directory used by this App instance.
func (a *App) DataDir() string {
	if a == nil {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.dataDir
}

// ReloadStores refreshes all local JSON/encrypted stores from disk so external
// MCP or GUI changes are visible without restarting the process.
func (a *App) ReloadStores() {
	if a == nil {
		return
	}
	if a.profiles != nil {
		if err := a.profiles.Reload(); err != nil && a.logs != nil {
			a.logs.Error("log.profilesLoadFailed", err.Error())
		}
	}
	if a.settings != nil {
		if err := a.settings.Reload(); err != nil && a.logs != nil {
			a.logs.Error("log.serverSettingsSaveFailed", err.Error())
		}
	}
	if a.appSettings != nil {
		if err := a.appSettings.Reload(); err != nil && a.logs != nil {
			a.logs.Error("log.appSettingsLoadFailed", err.Error())
		}
	}
	if a.quickMount != nil {
		if err := a.quickMount.Reload(); err != nil && a.logs != nil {
			a.logs.Error("log.quickMountReloadFailed", err.Error())
		}
	}
	if a.credentials != nil {
		if err := a.credentials.Reload(); err != nil && a.logs != nil {
			a.logs.Error("log.credentialLoadFailed", err.Error())
		}
	}
}

// ActiveConnectedProfileIDs returns the sorted IDs of currently open SSH sessions.
func (a *App) ActiveConnectedProfileIDs() []string {
	if a == nil {
		return []string{}
	}
	a.mu.Lock()
	ids := make([]string, 0, len(a.sessions))
	for id := range a.sessions {
		ids = append(ids, id)
	}
	a.mu.Unlock()
	sort.Strings(ids)
	return ids
}

// DisconnectAllServers closes all active SSH sessions, elevated sudo shells,
// and in-memory sudo passwords, returning the number of disconnected profiles.
func (a *App) DisconnectAllServers() int {
	ids := a.ActiveConnectedProfileIDs()
	for _, id := range ids {
		_ = a.DisconnectServer(id)
	}
	return len(ids)
}

// RegisterTestSession seeds a synthetic active session entry for unit tests.
func RegisterTestSession(a *App, profileID, username, sudoPassword string) {
	if a == nil || profileID == "" {
		return
	}
	a.mu.Lock()
	a.sessions[profileID] = nil
	if username != "" {
		a.sessionUsers[profileID] = username
	}
	if sudoPassword != "" {
		a.sudoPasswords[profileID] = sudoPassword
	}
	a.mu.Unlock()
}

// HasSavedPassword reports whether a DPAPI/keychain password is stored for profileID
// without exposing the secret itself.
func (a *App) HasSavedPassword(profileID string) bool {
	if a == nil {
		return false
	}
	return a.hasSavedPassword(profileID)
}

// IsMCPEnabled reloads app-settings.json and reports whether the user opted in to MCP access.
func (a *App) IsMCPEnabled() bool {
	if a == nil || a.appSettings == nil {
		return false
	}
	_ = a.appSettings.Reload()
	settings, err := a.appSettings.Get()
	return err == nil && settings.MCPEnabled
}

// ResolveLanguage reloads app-settings.json and returns the effective UI language ("de" or "en").
func (a *App) ResolveLanguage() string {
	if a == nil {
		return "en"
	}
	if a.appSettings != nil {
		_ = a.appSettings.Reload()
	}
	if a.resolveTrayLanguage() == "de" {
		return "de"
	}
	return "en"
}

// RecordMCPEvent writes a structured audit entry to the local application log.
func (a *App) RecordMCPEvent(level, message string, params map[string]string, detail string) {
	if a == nil || a.logs == nil {
		return
	}
	if level == "error" {
		a.logs.ErrorWithParams(message, params, detail)
		return
	}
	a.logs.InfoWithParams(message, params, detail)
}

func (a *App) startMCPListener() {
	if a == nil {
		return
	}
	a.mu.Lock()
	dataDir := a.dataDir
	existing := a.mcpListener
	a.mu.Unlock()
	if existing != nil || dataDir == "" {
		return
	}
	listener, err := mcpipc.StartListener(dataDir, func(ev mcpipc.Event) {
		a.mu.Lock()
		ctx := a.ctx
		a.mu.Unlock()
		if ev.Scope == "mcpSession" {
			a.emitEvent(ctx, "mcp:session", ev)
			return
		}
		a.ReloadStores()
		if ev.Scope == "appSettings" || ev.Scope == "all" {
			a.applyWindowTheme(a.CurrentTheme())
		}
		a.emitEvent(ctx, "mcp:data-changed", ev)
		if ev.Scope == "mounts" {
			a.emitEvent(ctx, "tray:network-drives-changed")
			a.notifyMCPMountEvent(ev)
		}
	})
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.mcpIPCStartFailed", err.Error())
		}
		return
	}
	a.mu.Lock()
	a.mcpListener = listener
	a.mu.Unlock()
}

func (a *App) notifyMCPMountEvent(ev mcpipc.Event) {
	if ev.Action == "" {
		return
	}
	de := a.resolveTrayLanguage() == "de"
	drive := ev.Drive
	share := ev.Share
	var title, body string
	switch ev.Action {
	case "mounted":
		if de {
			title = "Netzlaufwerk verbunden"
			body = fmt.Sprintf("Laufwerk %s ist jetzt mit \"%s\" verbunden.", drive, share)
		} else {
			title = "Network drive connected"
			body = fmt.Sprintf("Drive %s is now connected to \"%s\".", drive, share)
		}
	case "unmounted", "force_unmounted":
		if de {
			title = "Netzlaufwerk getrennt"
			body = fmt.Sprintf("Laufwerk %s wurde getrennt.", drive)
		} else {
			title = "Network drive disconnected"
			body = fmt.Sprintf("Drive %s has been disconnected.", drive)
		}
	default:
		return
	}
	a.sendTrayNotification("mcp-drive-"+ev.Action, title, body)
}

func (a *App) stopMCPListener() {
	if a == nil {
		return
	}
	a.mu.Lock()
	listener := a.mcpListener
	a.mcpListener = nil
	a.mu.Unlock()
	if listener != nil {
		_ = listener.Close()
	}
}
