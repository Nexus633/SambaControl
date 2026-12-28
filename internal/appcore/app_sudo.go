package appcore

import (
	"fmt"
	"strings"

	"SambaClient/internal/hostprobe"
	"golang.org/x/crypto/ssh"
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

	runner := hostprobe.NewPrivilegeSSHRunner(client, hostprobe.PrivilegeSudoPassword, func() string {
		return a.getSessionSudoPassword(profileID)
	})
	if err := runner.WarmupWithPassword(ctx, password); err != nil {
		_ = runner.Close()
		if a.logs != nil {
			a.logs.Error("log.sudoAuthFailed", profileID+": "+err.Error())
		}
		return err
	}

	a.setSessionSudoPassword(profileID, password)
	a.setSessionPrivilegeMode(profileID, hostprobe.PrivilegeSudoPassword)
	a.setSessionRunner(profileID, client, runner)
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
	delete(a.sudoPasswords, profileID)
	delete(a.sudoModes, profileID)
	runner := a.runners[profileID]
	delete(a.runners, profileID)
	a.mu.Unlock()
	if runner != nil {
		_ = runner.Close()
	}
}

func (a *App) setSessionRunner(profileID string, client *ssh.Client, runner *hostprobe.SSHRunner) bool {
	a.mu.Lock()
	if a.sessions[profileID] != client {
		a.mu.Unlock()
		if runner != nil {
			_ = runner.Close()
		}
		return false
	}
	if a.runners == nil {
		a.runners = make(map[string]*hostprobe.SSHRunner)
	}
	prev := a.runners[profileID]
	a.runners[profileID] = runner
	a.mu.Unlock()
	if prev != nil && prev != runner {
		_ = prev.Close()
	}
	return true
}

func (a *App) getOrCreateRunner(profileID string, client *ssh.Client, mode string) *hostprobe.SSHRunner {
	a.mu.Lock()
	if a.sessions[profileID] == client && a.runners != nil {
		if existing := a.runners[profileID]; existing != nil {
			a.mu.Unlock()
			return existing
		}
	}
	a.mu.Unlock()

	runner := hostprobe.NewPrivilegeSSHRunner(client, mode, func() string {
		return a.getSessionSudoPassword(profileID)
	})
	a.setSessionRunner(profileID, client, runner)
	return runner
}

func (a *App) remoteRunner(profileID string) (*hostprobe.SSHRunner, error) {
	client, err := a.activeSession(profileID)
	if err != nil {
		return nil, err
	}
	mode := a.getSessionPrivilegeMode(profileID)
	if mode == "" {
		ctx, cancel := a.commandContext()
		mode = hostprobe.DetectPrivilegeSSH(ctx, client, a.getSessionSudoPassword(profileID))
		cancel()
		a.setSessionPrivilegeMode(profileID, mode)
	}
	if mode == hostprobe.PrivilegeSudoPasswordRequired {
		return nil, fmt.Errorf(hostprobe.PrivilegeSudoPasswordRequired)
	}
	if mode == hostprobe.PrivilegeSudoUnavailable {
		return nil, fmt.Errorf(hostprobe.PrivilegeSudoUnavailable)
	}
	return a.getOrCreateRunner(profileID, client, mode), nil
}
