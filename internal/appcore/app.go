package appcore

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"SambaClient/internal/applog"
	"SambaClient/internal/apppaths"
	"SambaClient/internal/appsettings"
	"SambaClient/internal/appversion"
	"SambaClient/internal/credential"
	"SambaClient/internal/hostprobe"
	"SambaClient/internal/networkdrive"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
	"SambaClient/internal/sshclient"
	"SambaClient/internal/updater"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
)

// App exposes Wails methods and owns active SSH sessions for the app lifetime.
type App struct {
	ctx                context.Context
	connector          *sshclient.Connector
	mu                 sync.Mutex
	sessions           map[string]*ssh.Client
	sessionUsers       map[string]string
	sudoPasswords      map[string]string
	sudoModes          map[string]string
	runners            map[string]*hostprobe.SSHRunner
	logs               *applog.Logger
	profiles           *serverprofile.Store
	settings           *serversettings.Store
	appSettings        *appsettings.Store
	credentials        *credential.Store
	network            *networkdrive.Manager
	updater            *updater.Manager
	quitFn             func()
	emitEventFn        func(ctx context.Context, event string)
	hasUnsavedChanges  bool
	allowQuit          bool
	notificationsReady bool
}

// NewApp creates the application service and its SSH connector.
func NewApp() *App {
	dataDir, err := apppaths.DefaultDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Samba Control: cannot determine data directory: %v\n", err)
		dataDir = os.TempDir()
	}
	return NewAppWithDataDir(dataDir)
}

// NewAppWithDataDir is the constructor used by tests and custom installs.
func NewAppWithDataDir(dataDir string) *App {
	knownHostsPath, _ := sshclient.DefaultKnownHostsPath()
	logger, err := applog.New(filepath.Join(dataDir, "logs"), 1024*1024, 20)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Samba Control: cannot initialize app log: %v\n", err)
	}
	profiles, err := serverprofile.NewStore(filepath.Join(dataDir, "profiles.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Samba Control: cannot initialize profile store: %v\n", err)
	}
	settings, err := serversettings.NewStore(filepath.Join(dataDir, "settings.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Samba Control: cannot initialize server settings: %v\n", err)
	}
	appSettings, err := appsettings.NewStore(filepath.Join(dataDir, "app-settings.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Samba Control: cannot initialize app settings: %v\n", err)
	}
	credentials, err := credential.New(filepath.Join(dataDir, "credentials.bin"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Samba Control: cannot initialize credential store: %v\n", err)
	}
	pruneOrphanedProfileData(profiles, settings, credentials, logger)
	return &App{
		connector:     sshclient.NewConnector(knownHostsPath),
		sessions:      make(map[string]*ssh.Client),
		sessionUsers:  make(map[string]string),
		sudoPasswords: make(map[string]string),
		sudoModes:     make(map[string]string),
		runners:       make(map[string]*hostprobe.SSHRunner),
		logs:          logger,
		profiles:    profiles,
		settings:    settings,
		appSettings: appSettings,
		credentials: credentials,
		network:     networkdrive.NewManager(),
		updater:     updater.NewManager(appversion.Version, filepath.Join(dataDir, "updates")),
	}
}

func pruneOrphanedProfileData(
	profiles *serverprofile.Store,
	settings *serversettings.Store,
	credentials *credential.Store,
	logs *applog.Logger,
) {
	if profiles == nil {
		return
	}
	items, err := profiles.List()
	if err != nil {
		return
	}
	validIDs := make(map[string]struct{}, len(items))
	for _, item := range items {
		validIDs[item.ID] = struct{}{}
	}
	if settings != nil {
		if err := settings.Prune(validIDs); err != nil {
			if logs != nil {
				logs.Error("log.serverSettingsDeleteFailed", err.Error())
			} else {
				fmt.Fprintf(os.Stderr, "Samba Control: cannot prune server settings: %v\n", err)
			}
		}
	}
	if credentials != nil {
		if err := credentials.Prune(validIDs); err != nil {
			if logs != nil {
				logs.Error("log.credentialDeleteFailed", err.Error())
			} else {
				fmt.Fprintf(os.Stderr, "Samba Control: cannot prune credentials: %v\n", err)
			}
		}
	}
}

// NewAppWithNetwork creates a minimal App with injected profile and network
// dependencies for unit tests.
func NewAppWithNetwork(profiles *serverprofile.Store, network *networkdrive.Manager) *App {
	return &App{profiles: profiles, network: network}
}

// SetConnector replaces the SSH connector on an App instance (used by tests).
func SetConnector(a *App, connector *sshclient.Connector) {
	a.connector = connector
}

// SetNetwork replaces the network drive manager on an App instance (used by tests).
func SetNetwork(a *App, network *networkdrive.Manager) {
	a.network = network
}

// SetUpdater replaces the updater manager on an App instance (used by tests).
func SetUpdater(a *App, manager *updater.Manager) {
	a.updater = manager
}

// SetQuitFunc replaces the application quit callback on an App instance (used by tests).
func SetQuitFunc(a *App, fn func()) {
	a.quitFn = fn
}

// Startup stores the Wails context used to cancel connection attempts and
// initializes native desktop notifications.
func Startup(a *App, ctx context.Context) {
	a.ctx = ctx
	if err := wailsruntime.InitializeNotifications(ctx); err != nil {
		if a.logs != nil {
			a.logs.Error("log.notificationsInitFailed", err.Error())
		}
		return
	}
	a.notificationsReady = true
}

func (a *App) profile(profileID string) (serverprofile.Profile, error) {
	if a.profiles == nil {
		return serverprofile.Profile{}, fmt.Errorf("Serverprofil ist nicht verfügbar")
	}
	profiles, err := a.profiles.List()
	if err != nil {
		return serverprofile.Profile{}, err
	}
	for _, profile := range profiles {
		if profile.ID == profileID {
			return profile, nil
		}
	}
	return serverprofile.Profile{}, fmt.Errorf("Serverprofil nicht gefunden")
}

func (a *App) activeSession(profileID string) (*ssh.Client, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return nil, fmt.Errorf("server profile ID is invalid")
	}
	a.mu.Lock()
	client := a.sessions[profileID]
	a.mu.Unlock()
	if client == nil {
		return nil, fmt.Errorf("no active SSH connection for this server profile")
	}
	return client, nil
}

func (a *App) commandContext() (context.Context, context.CancelFunc) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, 25*time.Second)
}

// Shutdown closes all active SSH sessions when the desktop application exits.
func Shutdown(a *App, ctx context.Context) {
	if a.notificationsReady && ctx != nil {
		wailsruntime.CleanupNotifications(ctx)
	}
	a.mu.Lock()
	clients := make([]*ssh.Client, 0, len(a.sessions))
	for _, client := range a.sessions {
		clients = append(clients, client)
	}
	runners := make([]*hostprobe.SSHRunner, 0, len(a.runners))
	for _, runner := range a.runners {
		runners = append(runners, runner)
	}
	a.sessions = make(map[string]*ssh.Client)
	a.sessionUsers = make(map[string]string)
	a.sudoPasswords = make(map[string]string)
	a.sudoModes = make(map[string]string)
	a.runners = make(map[string]*hostprobe.SSHRunner)
	a.mu.Unlock()
	for _, runner := range runners {
		_ = runner.Close()
	}
	for _, client := range clients {
		_ = client.Close()
	}
}

// SetHasUnsavedChanges records whether the UI currently holds unsaved changes
// so the native window close handler can prompt before exiting.
func (a *App) SetHasUnsavedChanges(dirty bool) {
	a.mu.Lock()
	a.hasUnsavedChanges = dirty
	a.mu.Unlock()
}

// ConfirmQuit approves closing the application window even when unsaved changes
// were previously flagged and initiates shutdown.
func (a *App) ConfirmQuit() {
	a.mu.Lock()
	a.allowQuit = true
	a.hasUnsavedChanges = false
	ctx := a.ctx
	quitFn := a.quitFn
	a.mu.Unlock()
	if quitFn != nil {
		quitFn()
		return
	}
	if ctx != nil {
		wailsruntime.Quit(ctx)
	}
}

// BeforeClose prevents the Wails window from closing immediately when unsaved
// changes are active and notifies the frontend to show the confirmation dialog.
func BeforeClose(a *App, ctx context.Context) bool {
	if a == nil {
		return false
	}
	a.mu.Lock()
	shouldBlock := a.hasUnsavedChanges && !a.allowQuit
	emit := a.emitEventFn
	a.mu.Unlock()
	if !shouldBlock {
		return false
	}
	if emit != nil {
		emit(ctx, "app:before-close")
	} else if ctx != nil {
		wailsruntime.EventsEmit(ctx, "app:before-close")
	}
	return true
}

// SetBeforeCloseTestHooks overrides quit and event emission callbacks for tests.
func SetBeforeCloseTestHooks(a *App, quitFn func(), emitFn func(ctx context.Context, event string)) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.quitFn = quitFn
	a.emitEventFn = emitFn
	a.mu.Unlock()
}
