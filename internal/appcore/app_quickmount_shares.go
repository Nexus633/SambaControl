package appcore

import (
	"fmt"
	"strings"

	"SambaClient/internal/hostprobe"
	"SambaClient/internal/quickmount"
	"SambaClient/internal/sambagroups"
	"SambaClient/internal/sambausers"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/sshclient"
	"golang.org/x/crypto/ssh"
)

// SetQuickMountTestSession injects a session and privilege mode for tests.
func SetQuickMountTestSession(a *App, profileID string, client *ssh.Client, privilegeMode string) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.sessions[profileID] = client
	a.sudoModes[profileID] = privilegeMode
	a.mu.Unlock()
}

// QuickMountConnectRequest carries optional inline SSH/sudo credentials for
// loading live shares and Samba users inside QuickMountDialog.
type QuickMountConnectRequest struct {
	ProfileID    string `json:"profileId"`
	Password     string `json:"password,omitempty"`
	Passphrase   string `json:"passphrase,omitempty"`
	SudoPassword string `json:"sudoPassword,omitempty"`
}

// QuickMountSharesResult reports either the loaded shares/users or which
// interactive authentication step is required before shares can be listed.
type QuickMountSharesResult struct {
	Connected          bool                     `json:"connected"`
	Shares             []quickmount.CachedShare `json:"shares"`
	Users              []sambausers.User        `json:"users"`
	Groups             []sambagroups.Group      `json:"groups"`
	RequiresPassword   bool                     `json:"requiresPassword,omitempty"`
	RequiresPassphrase bool                     `json:"requiresPassphrase,omitempty"`
	RequiresTrust      bool                     `json:"requiresTrust,omitempty"`
	HostKeyChanged     bool                     `json:"hostKeyChanged,omitempty"`
	RequiresSudo       bool                     `json:"requiresSudo,omitempty"`
}

// LoadQuickMountServerShares ensures an SSH session is open for req.ProfileID
// (using an existing session, saved DPAPI password, key, or inline credentials)
// and returns non-special Samba shares along with Samba users and groups.
func (a *App) LoadQuickMountServerShares(req QuickMountConnectRequest) (QuickMountSharesResult, error) {
	profile, err := a.profile(strings.TrimSpace(req.ProfileID))
	if err != nil {
		return QuickMountSharesResult{}, err
	}

	if _, sessionErr := a.activeSession(profile.ID); sessionErr != nil {
		res, authStep, err := a.connectForQuickMount(profile, req)
		if err != nil {
			return QuickMountSharesResult{}, err
		}
		if authStep {
			return res, nil
		}
	}

	if req.SudoPassword != "" {
		if err := a.SetServerSudoPassword(profile.ID, req.SudoPassword); err != nil {
			return QuickMountSharesResult{}, err
		}
	}

	if !strings.EqualFold(strings.TrimSpace(profile.Username), "root") {
		mode := a.getSessionPrivilegeMode(profile.ID)
		if mode == "" {
			if facts, probeErr := a.ProbeServer(profile.ID); probeErr == nil {
				mode = facts.PrivilegeMode
			}
		}
		if mode == hostprobe.PrivilegeSudoPasswordRequired && a.getSessionSudoPassword(profile.ID) == "" {
			return QuickMountSharesResult{
				Connected:    true,
				RequiresSudo: true,
				Shares:       []quickmount.CachedShare{},
				Users:        []sambausers.User{},
				Groups:       []sambagroups.Group{},
			}, nil
		}
	}

	shares, err := a.ListShares(profile.ID)
	if err != nil {
		if strings.Contains(err.Error(), "Sudo-Passwort benötigt") {
			return QuickMountSharesResult{
				Connected:    true,
				RequiresSudo: true,
				Shares:       []quickmount.CachedShare{},
				Users:        []sambausers.User{},
				Groups:       []sambagroups.Group{},
			}, nil
		}
		return QuickMountSharesResult{}, err
	}
	nonSpecial := make([]quickmount.CachedShare, 0, len(shares))
	for _, share := range shares {
		if share.Special || strings.TrimSpace(share.Name) == "" {
			continue
		}
		nonSpecial = append(nonSpecial, quickmount.CachedShare{
			Name:       share.Name,
			Comment:    share.Comment,
			GuestOK:    share.GuestOK,
			ValidUsers: share.ValidUsers,
			Special:    false,
		})
	}

	users, err := a.ListSambaUsers(profile.ID)
	if err != nil || users == nil {
		users = []sambausers.User{}
	}
	groups, err := a.ListSambaGroups(profile.ID)
	if err != nil || groups == nil {
		groups = []sambagroups.Group{}
	}

	return QuickMountSharesResult{
		Connected: true,
		Shares:    nonSpecial,
		Users:     users,
		Groups:    groups,
	}, nil
}

func (a *App) connectForQuickMount(profile serverprofile.Profile, req QuickMountConnectRequest) (QuickMountSharesResult, bool, error) {
	var (
		res sshclient.ConnectResult
		err error
	)
	switch {
	case profile.UseSSHAgent:
		res, err = a.ConnectServer(profile.ID, profile, sshclient.Auth{
			Method: sshclient.AgentAuth,
		})
	case strings.TrimSpace(profile.KeyPath) != "":
		res, err = a.ConnectServer(profile.ID, profile, sshclient.Auth{
			Method:               sshclient.PrivateKeyAuth,
			PrivateKeyPath:       profile.KeyPath,
			PrivateKeyPassphrase: req.Passphrase,
		})
	case req.Password != "":
		res, err = a.ConnectServer(profile.ID, profile, sshclient.Auth{
			Method:   sshclient.PasswordAuth,
			Password: req.Password,
		})
	case a.hasSavedPassword(profile.ID):
		res, err = a.ConnectServerWithSavedPassword(profile.ID, profile, sshclient.Auth{
			Method: sshclient.PasswordAuth,
		})
	default:
		return QuickMountSharesResult{
			RequiresPassword: true,
			Shares:           []quickmount.CachedShare{},
			Users:            []sambausers.User{},
			Groups:           []sambagroups.Group{},
		}, true, nil
	}

	if err != nil {
		return QuickMountSharesResult{}, false, err
	}
	if res.RequiresPassphrase {
		return QuickMountSharesResult{
			RequiresPassphrase: true,
			Shares:             []quickmount.CachedShare{},
			Users:              []sambausers.User{},
			Groups:             []sambagroups.Group{},
		}, true, nil
	}
	if res.RequiresTrust || res.HostKeyChanged {
		return QuickMountSharesResult{
			RequiresTrust:  true,
			HostKeyChanged: res.HostKeyChanged,
			Shares:         []quickmount.CachedShare{},
			Users:          []sambausers.User{},
			Groups:         []sambagroups.Group{},
		}, true, nil
	}
	if !res.Connected {
		return QuickMountSharesResult{}, false, fmt.Errorf("SSH connection failed")
	}
	return QuickMountSharesResult{}, false, nil
}

func (a *App) hasSavedPassword(profileID string) bool {
	if a.credentials == nil {
		return false
	}
	pw, err := a.credentials.Get(profileID)
	return err == nil && pw != ""
}
