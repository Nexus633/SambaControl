package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"SambaClient/internal/applog"
	"SambaClient/internal/apppaths"
	"SambaClient/internal/credential"
	"SambaClient/internal/hostprobe"
	"SambaClient/internal/networkdrive"
	"SambaClient/internal/sambaconnections"
	"SambaClient/internal/sambagroups"
	"SambaClient/internal/sambalogs"
	"SambaClient/internal/sambashares"
	"SambaClient/internal/sambausers"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
	"SambaClient/internal/sshclient"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
)

// App exposes Wails methods and owns active SSH sessions for the app lifetime.
type App struct {
	ctx         context.Context
	connector   *sshclient.Connector
	mu          sync.Mutex
	sessions    map[string]*ssh.Client
	logs        *applog.Logger
	profiles    *serverprofile.Store
	settings    *serversettings.Store
	credentials *credential.Store
	network     *networkdrive.Manager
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
		credentials: credentials,
		network:     networkdrive.NewManager(),
	}
}

// startup stores the Wails context used to cancel connection attempts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// ConnectServer opens an SSH session after strict host-key verification.
// Unknown host keys are returned for explicit confirmation and must be retried.
func (a *App) ConnectServer(profileID string, profile serverprofile.Profile, auth sshclient.Auth) (sshclient.ConnectResult, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return sshclient.ConnectResult{}, fmt.Errorf("server profile ID is invalid")
	}
	if err := profile.Validate(); err != nil {
		return sshclient.ConnectResult{}, err
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	result, client, err := a.connector.Connect(ctx, profile, auth)
	if err != nil || client == nil {
		if errors.Is(err, sshclient.ErrPassphraseRequired) {
			if a.logs != nil {
				a.logs.Info("SSH key passphrase required", profileID)
			}
			return sshclient.ConnectResult{RequiresPassphrase: true}, nil
		}
		if a.logs != nil {
			a.logs.Error("SSH connection failed", profileID+": "+err.Error())
		}
		return result, err
	}

	a.mu.Lock()
	if previous := a.sessions[profileID]; previous != nil {
		_ = previous.Close()
	}
	a.sessions[profileID] = client
	a.mu.Unlock()
	if a.logs != nil {
		a.logs.Info("SSH connection established", profileID)
	}
	return result, nil
}

// ListServerProfiles returns profiles stored in the JSON profile file.
func (a *App) ListServerProfiles() ([]serverprofile.Profile, error) {
	if a.profiles == nil {
		return []serverprofile.Profile{}, fmt.Errorf("profile store is unavailable")
	}
	return a.profiles.List()
}

// CreateServerProfile stores a new non-secret profile and returns it with its ID.
func (a *App) CreateServerProfile(profile serverprofile.Profile) (serverprofile.Profile, error) {
	saved, err := a.profiles.Upsert(profile)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("Server profile could not be saved", err.Error())
		}
		return serverprofile.Profile{}, err
	}
	if a.logs != nil {
		a.logs.Info("Server profile saved", saved.ID)
	}
	return saved, nil
}

// DeleteServerProfile removes a profile from the JSON store.
func (a *App) DeleteServerProfile(profileID string) error {
	if err := a.profiles.Delete(profileID); err != nil {
		if a.logs != nil {
			a.logs.Error("Server profile could not be deleted", profileID+": "+err.Error())
		}
		return err
	}
	if a.logs != nil {
		a.logs.Info("Server profile deleted", profileID)
	}
	return nil
}

// GetServerSettings returns per-server preferences, creating defaults if needed.
func (a *App) GetServerSettings(profileID string) (serversettings.Settings, error) {
	if a.settings == nil {
		return serversettings.Default(profileID), fmt.Errorf("server settings store is unavailable")
	}
	return a.settings.Get(profileID)
}

// SaveServerSettings persists per-server preferences and prunes backups when
// the retention period changes.
func (a *App) SaveServerSettings(profileID string, settings serversettings.Settings) (serversettings.Settings, error) {
	settings.ProfileID = profileID
	old, err := a.settings.Get(profileID)
	if err != nil {
		return serversettings.Settings{}, err
	}
	saved, err := a.settings.Save(settings)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("Server settings could not be saved", profileID+": "+err.Error())
		}
		return serversettings.Settings{}, err
	}
	if old.BackupRetentionDays != saved.BackupRetentionDays {
		if client, sessionErr := a.activeSession(profileID); sessionErr == nil {
			ctx, cancel := a.commandContext()
			cleanupErr := sambashares.CleanupBackups(ctx, hostprobe.NewSSHRunner(client), saved.BackupRetentionDays)
			cancel()
			if cleanupErr != nil && a.logs != nil {
				a.logs.Error("Samba-Backups konnten nicht bereinigt werden", profileID+": "+cleanupErr.Error())
			}
		}
	}
	if a.logs != nil {
		a.logs.Info("Server settings saved", profileID)
	}
	return saved, nil
}

// GetSambaLogs reads recent Samba service logs through the active SSH session.
func (a *App) GetSambaLogs(profileID string, lines int) (sambalogs.Result, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return sambalogs.Result{}, err
	}
	if lines < 1 {
		lines = 200
	}
	if lines > 2000 {
		lines = 2000
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	runner := hostprobe.NewSSHRunner(client)
	logFile, _ := sambashares.EffectiveParameter(ctx, runner, "log file")
	result, err := sambalogs.FetchWithLogFile(ctx, runner, lines, logFile)
	if err != nil {
		if a.logs != nil {
			a.logs.Error("Samba logs could not be read", profileID+": "+err.Error())
		}
		return result, err
	}
	if result.Warning != "" && a.logs != nil {
		a.logs.Info("Samba logs unavailable", profileID+": "+result.Warning)
	}
	return result, nil
}

// GetSambaConnections returns active SMB sessions from smbstatus -j.
func (a *App) GetSambaConnections(profileID string) ([]sambaconnections.Connection, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	connections, err := sambaconnections.List(ctx, hostprobe.NewSSHRunner(client))
	if err != nil && a.logs != nil {
		a.logs.Error("Samba connections could not be read", profileID+": "+err.Error())
	}
	return connections, err
}

// ListNetworkDriveLetters returns free local Windows drive letters.
func (a *App) ListNetworkDriveLetters() ([]string, error) {
	if a.network == nil {
		return nil, fmt.Errorf("Laufwerkstaster werden nicht unterstützt")
	}
	return a.network.ListDrives()
}

// ListNetworkDriveMappings returns currently connected network drives.
func (a *App) ListNetworkDriveMappings() ([]networkdrive.Mapping, error) {
	if a.network == nil {
		return nil, fmt.Errorf("Netzwerklaufwerke werden nicht unterstützt")
	}
	mappings, err := a.network.ListMappings()
	if err != nil {
		a.logNetworkDriveError("Laufwerksmapping konnte nicht gelesen werden", err)
		return nil, fmt.Errorf("Laufwerksmapping konnte nicht gelesen werden")
	}
	return mappings, nil
}

func (a *App) logNetworkDriveError(message string, err error) {
	if a.logs == nil {
		return
	}
	var detailed *networkdrive.MappingListError
	if errors.As(err, &detailed) {
		a.logs.Error(message, detailed.Detail)
		return
	}
	var commandError *networkdrive.CommandError
	if errors.As(err, &commandError) {
		a.logs.Error(message, commandError.Detail)
		return
	}
	a.logs.Error(message, err.Error())
}

// RemoveNetworkDrive disconnects a mapped drive. The Wails boundary returns a
// stable code so the frontend can translate the reason instead of rendering
// backend prose; the raw command output remains in the application log.
func (a *App) RemoveNetworkDrive(drive string) error {
	if a.network == nil {
		return fmt.Errorf("Netzwerklaufwerk wird nicht unterstützt")
	}
	if err := a.network.RemoveDrive(drive, false); err != nil {
		a.logNetworkDriveError("Netzlaufwerk konnte nicht getrennt werden", fmt.Errorf("%s: %w", drive, err))
		code := "network-drive-detach-failed"
		var commandError *networkdrive.CommandError
		if errors.As(err, &commandError) && commandError.InUse {
			code = "network-drive-detach-in-use"
		}
		return fmt.Errorf("%s: %s", code, drive)
	}
	return nil
}

// ForceRemoveNetworkDrive disconnects a mapped drive after the user confirmed
// that open files or connections may be disconnected.
func (a *App) ForceRemoveNetworkDrive(drive string) error {
	if a.network == nil {
		return fmt.Errorf("Netzwerklaufwerk wird nicht unterstützt")
	}
	if err := a.network.RemoveDrive(drive, true); err != nil {
		a.logNetworkDriveError("Netzlaufwerk konnte nicht erzwungen getrennt werden", fmt.Errorf("%s: %w", drive, err))
		return fmt.Errorf("network-drive-force-remove-failed: %s", drive)
	}
	return nil
}

// AddNetworkDrive maps a share on the connected server to a local Windows
// drive. The share name is validated and the UNC is built from the profile
// host; credentials are passed to the local net command and never logged.
func (a *App) AddNetworkDrive(profileID, shareName, driveLetter, username, password string, savePassword bool) error {
	if a.network == nil {
		return fmt.Errorf("Netzwerklaufwerk wird nicht unterstützt")
	}
	profile, err := a.profile(profileID)
	if err != nil {
		return err
	}
	shareName = strings.TrimSpace(shareName)
	if shareName == "" || strings.ContainsAny(shareName, `/\"`) {
		return fmt.Errorf("Ungültiger Freigabename")
	}
	unc := `\\` + profile.Host + `\` + shareName
	if err := a.network.MapDrive(driveLetter, unc, username, password, savePassword); err != nil {
		a.logNetworkDriveError("Netzlaufwerk konnte nicht verbunden werden", err)
		return err
	}
	return nil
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

// GetSambaConfig returns the active global settings drop-in. Share drop-ins
// are included by the manifest and are managed by the share views.
func (a *App) GetSambaConfig(profileID string) (string, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return "", err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	content, err := sambashares.ReadGlobalConfig(ctx, hostprobe.NewSSHRunner(client))
	if err != nil && a.logs != nil {
		a.logs.Error("Global Samba configuration could not be read", profileID+": "+err.Error())
	}
	return content, err
}

// SaveSambaConfig validates and reloads the global drop-in. The main smb.conf
// is only updated with the include lines, backed up in /etc/samba/backups for
// the configured retention and a failed write is rolled back.
func (a *App) SaveSambaConfig(profileID, content string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	if err := sambashares.SaveGlobalConfigWithRetention(ctx, hostprobe.NewSSHRunner(client), content, settings.BackupRetentionDays); err != nil {
		if a.logs != nil {
			a.logs.Error("Global Samba configuration could not be saved", profileID+": "+err.Error())
		}
		return err
	}
	if a.logs != nil {
		a.logs.Info("Global Samba configuration saved", profileID)
	}
	return nil
}

// RecordAppEvent writes a frontend action to the persistent JSONL app log.
func (a *App) RecordAppEvent(level, message, detail string) error {
	if a.logs == nil {
		return fmt.Errorf("app log is unavailable")
	}
	switch level {
	case "error":
		a.logs.Error(message, detail)
	case "info":
		a.logs.Info(message, detail)
	default:
		a.logs.Info(message, detail)
	}
	return nil
}

// GetAppLogs returns the newest persistent app log entries.
func (a *App) GetAppLogs(limit int) ([]applog.Entry, error) {
	if a.logs == nil {
		return []applog.Entry{}, fmt.Errorf("app log is unavailable")
	}
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	return a.logs.Read(limit)
}

// ClearAppLogs removes all persistent app log files.
func (a *App) ClearAppLogs() error {
	if a.logs == nil {
		return fmt.Errorf("app log is unavailable")
	}
	return a.logs.Clear()
}

// TrustServerHostKey stores the fingerprint selected by the user for this host and port.
func (a *App) TrustServerHostKey(profile serverprofile.Profile, publicKey string) error {
	if a.connector == nil {
		return fmt.Errorf("SSH connector is unavailable")
	}
	return a.connector.TrustHostKey(profile, publicKey)
}

// ProbeServer runs read-only OS and Samba checks through an active SSH session.
func (a *App) ProbeServer(profileID string) (hostprobe.Facts, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return hostprobe.Facts{}, fmt.Errorf("server profile ID is invalid")
	}
	a.mu.Lock()
	client := a.sessions[profileID]
	a.mu.Unlock()
	if client == nil {
		return hostprobe.Facts{}, fmt.Errorf("no active SSH connection for this server profile")
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	return hostprobe.Probe(ctx, hostprobe.NewSSHRunner(client))
}

// ListShares returns read-only summaries of the shares configured on the server.
// It runs `testparm -s` over the active SSH session; the server is not modified.
func (a *App) ListShares(profileID string) ([]sambashares.Share, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return []sambashares.Share{}, fmt.Errorf("server profile ID is invalid")
	}
	a.mu.Lock()
	client := a.sessions[profileID]
	a.mu.Unlock()
	if client == nil {
		return []sambashares.Share{}, fmt.Errorf("no active SSH connection for this server profile")
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	return sambashares.List(ctx, hostprobe.NewSSHRunner(client))
}

// ListSambaUsers returns the accounts from the Samba SAM database.
func (a *App) ListSambaUsers(profileID string) ([]sambausers.User, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return []sambausers.User{}, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.List(ctx, hostprobe.NewSSHRunner(client))
}

// CreateSambaUser adds an existing Linux account to the Samba database and sets its password.
// The password is only written to the command's stdin, never to the command line.
func (a *App) CreateSambaUser(profileID, username, password string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.Create(ctx, hostprobe.NewSSHRunner(client), username, password)
}

// ChangeSambaUserPassword sets a new password for an existing Samba account.
func (a *App) ChangeSambaUserPassword(profileID, username, newPassword string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.ChangePassword(ctx, hostprobe.NewSSHRunner(client), username, newPassword)
}

// DeleteSambaUser removes the Samba account, leaving the Linux account untouched.
func (a *App) DeleteSambaUser(profileID, username string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambausers.Delete(ctx, hostprobe.NewSSHRunner(client), username)
}

// ListSambaGroups returns regular local groups with their members.
func (a *App) ListSambaGroups(profileID string) ([]sambagroups.Group, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambagroups.List(ctx, hostprobe.NewSSHRunner(client))
}

// CreateSambaGroup creates an empty local group.
func (a *App) CreateSambaGroup(profileID, name string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambagroups.Create(ctx, hostprobe.NewSSHRunner(client), name)
}

// AddSambaGroupMember adds an existing Linux user to a group.
func (a *App) AddSambaGroupMember(profileID, group, user string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambagroups.AddMember(ctx, hostprobe.NewSSHRunner(client), group, user)
}

// RemoveSambaGroupMember removes a supplementary group membership.
func (a *App) RemoveSambaGroupMember(profileID, group, user string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambagroups.RemoveMember(ctx, hostprobe.NewSSHRunner(client), group, user)
}

// DeleteSambaGroup removes an empty group that is not a primary group.
func (a *App) DeleteSambaGroup(profileID, group string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambagroups.Delete(ctx, hostprobe.NewSSHRunner(client), group)
}

// ListSambaDirectories lists subdirectories below a path.
func (a *App) ListSambaDirectories(profileID, path string) ([]sambashares.DirectoryEntry, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.ListDirectories(ctx, hostprobe.NewSSHRunner(client), path)
}

// CreateSambaDirectory creates one directory below an existing parent.
func (a *App) CreateSambaDirectory(profileID, path string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.CreateDirectory(ctx, hostprobe.NewSSHRunner(client), path)
}

// CreateSambaShare appends a share section after backing up, validating and
// reloading the Samba configuration.
func (a *App) CreateSambaShare(profileID, name, path, comment string, readOnly bool, validUsers string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.CreateWithRetention(ctx, hostprobe.NewSSHRunner(client), sambashares.ShareInput{
		Name: name, Path: path, Comment: comment, ReadOnly: readOnly, ValidUsers: validUsers,
	}, settings.BackupRetentionDays)
}

// UpdateSambaShare changes an existing share section with backup, validation
// and rollback.
func (a *App) UpdateSambaShare(profileID, name, path, comment string, readOnly bool, validUsers string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.UpdateWithRetention(ctx, hostprobe.NewSSHRunner(client), name, sambashares.ShareInput{
		Name: name, Path: path, Comment: comment, ReadOnly: readOnly, ValidUsers: validUsers,
	}, settings.BackupRetentionDays)
}

// DeleteSambaShare removes a share section. The share directory is kept,
// so deleting a share never deletes user data.
func (a *App) DeleteSambaShare(profileID, name string) error {
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	settings, err := a.GetServerSettings(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.DeleteWithRetention(ctx, hostprobe.NewSSHRunner(client), name, settings.BackupRetentionDays)
}

// CheckDirectoryAccess reports Unix write-access problems for the configured
// users/groups without changing anything.
func (a *App) CheckDirectoryAccess(profileID, path, validUsers string) ([]sambashares.DirectoryAccessIssue, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	return sambashares.CheckDirectoryAccess(ctx, hostprobe.NewSSHRunner(client), path, validUsers)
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

// SelectPrivateKeyFile opens the native file picker without storing key contents.
func (a *App) SelectPrivateKeyFile() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("desktop file picker is not ready")
	}
	defaultDirectory, err := os.UserHomeDir()
	if err != nil {
		defaultDirectory = ""
	}
	if defaultDirectory != "" {
		sshDirectory := filepath.Join(defaultDirectory, ".ssh")
		if info, statErr := os.Stat(sshDirectory); statErr == nil && info.IsDir() {
			defaultDirectory = sshDirectory
		}
	}
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:            "Privaten SSH-Schlüssel auswählen",
		DefaultDirectory: defaultDirectory,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "OpenSSH-/PEM-Schlüssel", Pattern: "id_*;*.pem;*.key"},
			{DisplayName: "Alle Dateien", Pattern: "*"},
		},
	})
}

// ConnectServerWithSavedPassword opens a password connection using the DPAPI-protected
// password stored for the profile. It is used by quick connect and never writes the
// plaintext to disk.
func (a *App) ConnectServerWithSavedPassword(profileID string, profile serverprofile.Profile, auth sshclient.Auth) (sshclient.ConnectResult, error) {
	profileID = strings.TrimSpace(profileID)
	if auth.Method != sshclient.PasswordAuth {
		return sshclient.ConnectResult{}, fmt.Errorf("quick connect requires password authentication")
	}
	if strings.TrimSpace(auth.Password) != "" {
		return a.ConnectServer(profileID, profile, auth)
	}
	if a.credentials == nil {
		return sshclient.ConnectResult{}, fmt.Errorf("credential store is unavailable")
	}
	saved, err := a.credentials.Get(profileID)
	if err != nil {
		return sshclient.ConnectResult{}, err
	}
	if saved == "" {
		return sshclient.ConnectResult{}, fmt.Errorf("no stored password for this server")
	}
	auth.Password = saved
	return a.ConnectServer(profileID, profile, auth)
}

// SaveServerPassword stores a password in the OS-protected credential store.
// The profile file and server settings never contain the plaintext.
func (a *App) SaveServerPassword(profileID, password string) error {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" || len(profileID) > 128 {
		return fmt.Errorf("server profile ID is invalid")
	}
	if password == "" {
		return fmt.Errorf("password is required")
	}
	if a.credentials == nil {
		return fmt.Errorf("credential store is unavailable")
	}
	return a.credentials.Set(profileID, password)
}

// GetServerPassword returns a stored password. A missing entry is not an error;
// the caller uses the empty string to show that quick connect is unavailable.
func (a *App) GetServerPassword(profileID string) (string, error) {
	profileID = strings.TrimSpace(profileID)
	if a.credentials == nil {
		return "", fmt.Errorf("credential store is unavailable")
	}
	return a.credentials.Get(profileID)
}

// DeleteServerPassword removes the stored password for a profile.
func (a *App) DeleteServerPassword(profileID string) error {
	profileID = strings.TrimSpace(profileID)
	if a.credentials == nil {
		return fmt.Errorf("credential store is unavailable")
	}
	return a.credentials.Delete(profileID)
}

// DisconnectServer closes the active session for a saved profile.
func (a *App) DisconnectServer(profileID string) error {
	a.mu.Lock()
	client := a.sessions[profileID]
	delete(a.sessions, profileID)
	a.mu.Unlock()
	if client == nil {
		if a.logs != nil {
			a.logs.Info("SSH connection already closed", profileID)
		}
		return nil
	}
	if err := client.Close(); err != nil {
		if a.logs != nil {
			a.logs.Error("SSH connection could not be closed", profileID+": "+err.Error())
		}
		return fmt.Errorf("close SSH connection: %w", err)
	}
	if a.logs != nil {
		a.logs.Info("SSH connection closed", profileID)
	}
	return nil
}

// shutdown closes all active SSH sessions when the desktop application exits.
func (a *App) shutdown(context.Context) {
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
