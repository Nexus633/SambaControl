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
	"SambaClient/internal/credential"
	"SambaClient/internal/networkdrive"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
	"SambaClient/internal/sshclient"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
)

// App exposes Wails methods and owns active SSH sessions for the app lifetime.
type App struct {
	ctx                context.Context
	connector          *sshclient.Connector
	mu                 sync.Mutex
	sessions           map[string]*ssh.Client
	logs               *applog.Logger
	profiles           *serverprofile.Store
	settings           *serversettings.Store
	appSettings        *appsettings.Store
	credentials        *credential.Store
	network            *networkdrive.Manager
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
	return &App{
		connector:   sshclient.NewConnector(knownHostsPath),
		sessions:    make(map[string]*ssh.Client),
		logs:        logger,
		profiles:    profiles,
		settings:    settings,
		appSettings: appSettings,
		credentials: credentials,
		network:     networkdrive.NewManager(),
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
	a.sessions = make(map[string]*ssh.Client)
	a.mu.Unlock()
	for _, client := range clients {
		_ = client.Close()
	}
}
