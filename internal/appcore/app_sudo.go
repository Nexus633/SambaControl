package appcore

import (
	"fmt"
	"strings"

	"SambaClient/internal/hostprobe"
)

// SetServerSudoPassword validates and stores a session-only sudo password in memory
// for an active non-root SSH session. The password is never written to disk.
func (a *App) SetServerSudoPassword(profileID, password string) error {
	profileID = strings.TrimSpace(profileID)
	client, err := a.activeSession(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := a.commandContext()
	defer cancel()

	raw := hostprobe.NewSSHRunner(client)
	if err := hostprobe.VerifySudoPassword(ctx, raw, password); err != nil {
		if a.logs != nil {
			a.logs.Error("log.sudoAuthFailed", profileID+": "+err.Error())
		}
		return err
	}

	a.setSessionSudoPassword(profileID, password)
	a.setSessionPrivilegeMode(profileID, hostprobe.PrivilegeSudoPassword)
	if a.logs != nil {
		a.logs.Info("log.sudoAuthenticated", profileID)
	}
	return nil
}

func (a *App) setSessionSudoPassword(profileID, password string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sudoPasswords == nil {
		a.sudoPasswords = make(map[string]string)
	}
	a.sudoPasswords[profileID] = password
}

func (a *App) getSessionSudoPassword(profileID string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sudoPasswords[profileID]
}

func (a *App) setSessionPrivilegeMode(profileID, mode string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sudoModes == nil {
		a.sudoModes = make(map[string]string)
	}
	if mode == "" {
		delete(a.sudoModes, profileID)
		return
	}
	a.sudoModes[profileID] = mode
}

func (a *App) getSessionPrivilegeMode(profileID string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sudoModes[profileID]
}

func (a *App) getSessionUser(profileID string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessionUsers[profileID]
}

func (a *App) clearSessionSudo(profileID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.sudoPasswords, profileID)
	delete(a.sudoModes, profileID)
}

func (a *App) remoteRunner(profileID string) (*hostprobe.SSHRunner, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return nil, err
	}
	mode := a.getSessionPrivilegeMode(profileID)
	if mode == "" {
		ctx, cancel := a.commandContext()
		mode = hostprobe.DetectPrivilege(ctx, hostprobe.NewSSHRunner(client), a.getSessionSudoPassword(profileID))
		cancel()
		a.setSessionPrivilegeMode(profileID, mode)
	}
	if mode == hostprobe.PrivilegeSudoPasswordRequired {
		return nil, fmt.Errorf(hostprobe.PrivilegeSudoPasswordRequired)
	}
	if mode == hostprobe.PrivilegeSudoUnavailable {
		return nil, fmt.Errorf(hostprobe.PrivilegeSudoUnavailable)
	}
	useSudo := mode == hostprobe.PrivilegeSudoNoPasswd || mode == hostprobe.PrivilegeSudoPassword
	return hostprobe.NewSudoSSHRunner(client, useSudo, func() string {
		return a.getSessionSudoPassword(profileID)
	}), nil
}
