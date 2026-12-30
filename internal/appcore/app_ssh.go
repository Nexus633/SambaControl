package appcore

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"SambaClient/internal/hostprobe"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/sshclient"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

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
	if err != nil {
		if errors.Is(err, sshclient.ErrPassphraseRequired) {
			if a.logs != nil {
				a.logs.Info("log.sshPassphraseRequired", profileID)
			}
			return sshclient.ConnectResult{RequiresPassphrase: true}, nil
		}
		if errors.Is(err, sshclient.ErrHostKeyChanged) {
			if a.logs != nil {
				a.logs.Error("log.sshHostKeyChanged", profileID)
			}
			return result, nil
		}
		if a.logs != nil {
			a.logs.Error("log.sshConnectionFailed", profileID+": "+err.Error())
		}
		return result, err
	}
	if result.RequiresTrust {
		if a.logs != nil {
			a.logs.Info("log.sshHostKeyPending", profileID)
		}
		return result, nil
	}
	if client == nil {
		if a.logs != nil {
			a.logs.Error("log.sshConnectionFailed", profileID+": SSH client unavailable")
		}
		return result, fmt.Errorf("SSH connection failed")
	}

	a.mu.Lock()
	if previous := a.sessions[profileID]; previous != nil {
		_ = previous.Close()
	}
	prevRunner := a.runners[profileID]
	delete(a.runners, profileID)
	a.sessions[profileID] = client
	if a.sessionUsers == nil {
		a.sessionUsers = make(map[string]string)
	}
	a.sessionUsers[profileID] = strings.TrimSpace(profile.Username)
	a.mu.Unlock()
	if prevRunner != nil {
		_ = prevRunner.Close()
	}
	if auth.Method == sshclient.PasswordAuth && auth.Password != "" && !strings.EqualFold(strings.TrimSpace(profile.Username), "root") {
		a.setSessionSudoPassword(profileID, auth.Password)
	} else {
		a.clearSessionSudo(profileID)
	}
	a.setSessionPrivilegeMode(profileID, "")
	if a.logs != nil {
		a.logs.Info("log.sshConnected", profileID)
	}
	return result, nil
}

// GetSSHAgentStatus reports the SSH agent keys the desktop can use for quick connects.
func (a *App) GetSSHAgentStatus() sshclient.AgentStatus {
	if a.connector == nil {
		return sshclient.AgentStatus{Available: false, Keys: []sshclient.AgentKey{}}
	}
	return a.connector.AgentStatus()
}

// TrustServerHostKey stores the fingerprint selected by the user for this host and port.
func (a *App) TrustServerHostKey(profile serverprofile.Profile, publicKey string) error {
	if a.connector == nil {
		return fmt.Errorf("SSH connector is unavailable")
	}
	return a.connector.TrustHostKey(profile, publicKey)
}

// ReplaceServerHostKey replaces an existing known_hosts entry for this host and port
// after the user explicitly verified the changed server identity.
func (a *App) ReplaceServerHostKey(profile serverprofile.Profile, publicKey string) error {
	if a.connector == nil {
		return fmt.Errorf("SSH connector is unavailable")
	}
	if err := a.connector.ReplaceHostKey(profile, publicKey); err != nil {
		if a.logs != nil {
			a.logs.Error("log.sshHostKeyReplaceFailed", profile.Host+": "+err.Error())
		}
		return err
	}
	if a.logs != nil {
		a.logs.Info("log.sshHostKeyReplaced", profile.Host)
	}
	return nil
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

	mode := a.getSessionPrivilegeMode(profileID)
	if mode == "" || mode == hostprobe.PrivilegeSudoPasswordRequired || mode == hostprobe.PrivilegeSudoUnavailable {
		baseMode := hostprobe.DetectPrivilegeBase(ctx, hostprobe.NewSSHRunner(client))
		if baseMode == hostprobe.PrivilegeSudoPasswordRequired {
			if pw := a.getSessionSudoPassword(profileID); pw != "" {
				runner := hostprobe.NewPrivilegeSSHRunner(client, hostprobe.PrivilegeSudoPassword, func() string {
					return a.getSessionSudoPassword(profileID)
				})
				if warmupErr := runner.WarmupWithPassword(ctx, pw); warmupErr == nil {
					mode = hostprobe.PrivilegeSudoPassword
					a.setSessionRunner(profileID, client, runner)
				} else {
					_ = runner.Close()
					if warmupErr.Error() == hostprobe.PrivilegeSudoUnavailable {
						mode = hostprobe.PrivilegeSudoUnavailable
					} else {
						mode = hostprobe.PrivilegeSudoPasswordRequired
					}
					a.setSessionSudoPassword(profileID, "")
				}
			} else {
				mode = hostprobe.PrivilegeSudoPasswordRequired
			}
		} else {
			mode = baseMode
			if mode != hostprobe.PrivilegeSudoPassword {
				a.setSessionSudoPassword(profileID, "")
			}
		}
		a.setSessionPrivilegeMode(profileID, mode)
	}

	var probeRunner hostprobe.Runner
	if mode == hostprobe.PrivilegeRoot || mode == hostprobe.PrivilegeSudoNoPasswd || mode == hostprobe.PrivilegeSudoPassword {
		probeRunner = a.getOrCreateRunner(profileID, client, mode)
	} else {
		probeRunner = hostprobe.NewSSHRunner(client)
	}
	facts, err := hostprobe.Probe(ctx, probeRunner)
	if err != nil {
		return facts, err
	}
	hostprobe.ApplyPrivilegeMode(&facts, mode)
	return facts, nil
}

// SelectPrivateKeyFile opens the native file picker without storing key contents.
func (a *App) SelectPrivateKeyFile(dialogTitle, keyFilterLabel, allFilesLabel string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("desktop file picker is not ready")
	}
	if strings.TrimSpace(dialogTitle) == "" {
		dialogTitle = "Select SSH private key"
	}
	if strings.TrimSpace(keyFilterLabel) == "" {
		keyFilterLabel = "OpenSSH / PEM keys"
	}
	if strings.TrimSpace(allFilesLabel) == "" {
		allFilesLabel = "All files"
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
		Title:            dialogTitle,
		DefaultDirectory: defaultDirectory,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: keyFilterLabel, Pattern: "id_*;*.pem;*.key"},
			{DisplayName: allFilesLabel, Pattern: "*"},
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

// DisconnectServer closes the active session for a saved profile.
func (a *App) DisconnectServer(profileID string) error {
	a.mu.Lock()
	client := a.sessions[profileID]
	runner := a.runners[profileID]
	delete(a.sessions, profileID)
	delete(a.sessionUsers, profileID)
	delete(a.sudoPasswords, profileID)
	delete(a.sudoModes, profileID)
	delete(a.runners, profileID)
	a.mu.Unlock()
	if runner != nil {
		_ = runner.Close()
	}
	if client == nil {
		if a.logs != nil {
			a.logs.Info("log.sshAlreadyClosed", profileID)
		}
		return nil
	}
	if err := client.Close(); err != nil {
		if a.logs != nil {
			a.logs.Error("log.sshCloseFailed", profileID+": "+err.Error())
		}
		return fmt.Errorf("close SSH connection: %w", err)
	}
	if a.logs != nil {
		a.logs.Info("log.sshDisconnected", profileID)
	}
	return nil
}
