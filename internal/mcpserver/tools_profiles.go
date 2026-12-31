package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"

	"SambaClient/internal/appcore"
	"SambaClient/internal/appversion"
	"SambaClient/internal/mcpipc"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
	"SambaClient/internal/sshclient"
)

const directRootSecurityWarning = "SECURITY WARNING: Direct SSH root login is configured/active. Disable direct root SSH login on the server and use a dedicated non-root user with sudo."

type profileSummary struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Host             string `json:"host"`
	Port             int    `json:"port"`
	Username         string `json:"username"`
	KeyPath          string `json:"keyPath,omitempty"`
	UseSSHAgent      bool   `json:"useSshAgent,omitempty"`
	HasSavedPassword bool   `json:"hasSavedPassword"`
	Connected        bool   `json:"connected"`
	DirectRootLogin  bool   `json:"directRootLogin,omitempty"`
	SecurityWarning  string `json:"securityWarning,omitempty"`
}

func (s *Server) toolListServerProfiles(_ context.Context, _ json.RawMessage) (any, string, error) {
	s.app.ReloadStores()
	profiles, err := s.app.ListServerProfiles()
	if err != nil {
		return nil, "", err
	}
	connected := make(map[string]bool)
	for _, id := range s.app.ActiveConnectedProfileIDs() {
		connected[id] = true
	}
	out := make([]profileSummary, 0, len(profiles))
	for _, p := range profiles {
		summary := profileSummary{
			ID:               p.ID,
			Name:             p.Name,
			Host:             p.Host,
			Port:             p.Port,
			Username:         p.Username,
			KeyPath:          p.KeyPath,
			UseSSHAgent:      p.UseSSHAgent,
			HasSavedPassword: s.app.HasSavedPassword(p.ID),
			Connected:        connected[p.ID],
		}
		if strings.EqualFold(strings.TrimSpace(p.Username), "root") {
			summary.DirectRootLogin = true
			summary.SecurityWarning = directRootSecurityWarning
		}
		out = append(out, summary)
	}
	return map[string]any{"os": runtime.GOOS, "profiles": out}, "", nil
}

func (s *Server) toolGetConnectionStatus(_ context.Context, _ json.RawMessage) (any, string, error) {
	mode := "read-only"
	if s.cfg.AllowWrite {
		mode = "read-write"
	}
	return map[string]any{
		"version":             appversion.Version,
		"os":                  runtime.GOOS,
		"arch":                runtime.GOARCH,
		"mode":                mode,
		"confirmMode":         s.cfg.ConfirmMode,
		"idleTimeoutMinutes":  int(s.effectiveIdleTimeout().Minutes()),
		"connectedProfileIds": s.app.ActiveConnectedProfileIDs(),
	}, "", nil
}

func (s *Server) toolGetSSHAgentStatus(_ context.Context, _ json.RawMessage) (any, string, error) {
	return s.app.GetSSHAgentStatus(), "", nil
}

func (s *Server) toolGetServerSettings(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	s.app.ReloadStores()
	res, err := s.app.GetServerSettings(strings.TrimSpace(args.ProfileID))
	return res, args.ProfileID, err
}

func (s *Server) toolGetAppLogs(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		Limit int `json:"limit"`
	}
	_ = json.Unmarshal(raw, &args)
	if args.Limit <= 0 {
		args.Limit = 50
	}
	if args.Limit > 200 {
		args.Limit = 200
	}
	entries, err := s.app.GetAppLogs(args.Limit)
	return map[string]any{"entries": entries}, "", err
}

func (s *Server) toolExportBackup(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	if err := appcore.ExportBackupToPath(s.app, args.Path, appversion.Version); err != nil {
		return nil, "", err
	}
	return map[string]any{"exported": true, "path": strings.TrimSpace(args.Path)}, "", nil
}

func (s *Server) toolConnectServer(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID       string `json:"profileId"`
		AuthMethod      string `json:"authMethod"`
		PasswordEnv     string `json:"passwordEnv"`
		PassphraseEnv   string `json:"passphraseEnv"`
		SudoPasswordEnv string `json:"sudoPasswordEnv"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	profileID := strings.TrimSpace(args.ProfileID)
	s.app.ReloadStores()
	profiles, err := s.app.ListServerProfiles()
	if err != nil {
		return nil, profileID, err
	}
	var target *serverprofile.Profile
	for i := range profiles {
		if profiles[i].ID == profileID {
			target = &profiles[i]
			break
		}
	}
	if target == nil {
		return nil, profileID, fmt.Errorf("server profile %q not found", profileID)
	}

	auth, useSaved, err := s.resolveSSHAuth(*target, args.AuthMethod, args.PasswordEnv, args.PassphraseEnv)
	if err != nil {
		return nil, profileID, err
	}

	var res sshclient.ConnectResult
	if useSaved {
		res, err = s.app.ConnectServerWithSavedPassword(profileID, *target, auth)
	} else {
		res, err = s.app.ConnectServer(profileID, *target, auth)
	}
	if err != nil {
		return nil, profileID, err
	}
	if res.RequiresTrust || res.HostKeyChanged {
		return nil, profileID, fmt.Errorf(
			"SSH host key for %s:%d is untrusted or changed (%s); automatic trust is disabled in MCP mode—please verify and accept the fingerprint in the Samba Control desktop app",
			target.Host, target.Port, res.Fingerprint,
		)
	}
	if res.RequiresPassphrase {
		return nil, profileID, fmt.Errorf("SSH private key requires a passphrase; set SAMBACONTROL_SSH_KEY_PASSPHRASE (or passphraseEnv) and retry")
	}

	sudoEnv := strings.TrimSpace(args.SudoPasswordEnv)
	if sudoEnv != "" {
		sudoPw, sudoErr := ReadSecretEnv(sudoEnv, s.getenv)
		if sudoErr != nil {
			return nil, profileID, sudoErr
		}
		if setErr := s.app.SetServerSudoPassword(profileID, sudoPw); setErr != nil {
			return nil, profileID, setErr
		}
	} else if sudoPw, ok := s.getenv("SAMBACONTROL_SUDO_PASSWORD"); ok && sudoPw != "" {
		_ = s.app.SetServerSudoPassword(profileID, sudoPw)
	}

	resp := map[string]any{
		"connected": true,
		"profileId": profileID,
		"host":      target.Host,
		"port":      target.Port,
		"username":  target.Username,
	}
	if strings.EqualFold(strings.TrimSpace(target.Username), "root") {
		resp["directRootLogin"] = true
		resp["securityWarning"] = directRootSecurityWarning
	}
	s.notifySessionState("connected", profileID)
	return resp, profileID, nil
}

func (s *Server) resolveSSHAuth(profile serverprofile.Profile, method, passwordEnv, passphraseEnv string) (sshclient.Auth, bool, error) {
	m := strings.ToLower(strings.TrimSpace(method))
	if m == "" || m == "auto" {
		switch {
		case profile.UseSSHAgent:
			m = "ssh_agent"
		case strings.TrimSpace(profile.KeyPath) != "":
			m = "private_key"
		case s.app.HasSavedPassword(profile.ID):
			m = "saved_password"
		default:
			m = "password_env"
		}
	}
	switch m {
	case "ssh_agent":
		return sshclient.Auth{Method: sshclient.AgentAuth}, false, nil
	case "saved_password":
		return sshclient.Auth{Method: sshclient.PasswordAuth}, true, nil
	case "private_key":
		auth := sshclient.Auth{Method: sshclient.PrivateKeyAuth, PrivateKeyPath: profile.KeyPath}
		envName := strings.TrimSpace(passphraseEnv)
		if envName != "" {
			pp, err := ReadSecretEnv(envName, s.getenv)
			if err != nil {
				return auth, false, err
			}
			auth.PrivateKeyPassphrase = pp
		} else if pp, ok := s.getenv("SAMBACONTROL_SSH_KEY_PASSPHRASE"); ok && pp != "" {
			auth.PrivateKeyPassphrase = pp
		}
		return auth, false, nil
	case "password_env":
		envName := strings.TrimSpace(passwordEnv)
		if envName == "" {
			envName = "SAMBACONTROL_SSH_PASSWORD"
		}
		pw, err := ReadSecretEnv(envName, s.getenv)
		if err != nil {
			return sshclient.Auth{}, false, err
		}
		return sshclient.Auth{Method: sshclient.PasswordAuth, Password: pw}, false, nil
	default:
		return sshclient.Auth{}, false, fmt.Errorf("unsupported authMethod %q", method)
	}
}

func (s *Server) toolDisconnectServer(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	if err := s.app.DisconnectServer(id); err != nil {
		return nil, id, err
	}
	s.notifySessionState("disconnected", id)
	return map[string]any{"disconnected": true, "profileId": id}, id, nil
}

func (s *Server) notifySessionState(action, profileID string) {
	if s.notifier == nil {
		return
	}
	_ = s.notifier.Notify(mcpipc.Event{
		Scope:               "mcpSession",
		Action:              action,
		ProfileID:           profileID,
		ConnectedProfileIDs: s.app.ActiveConnectedProfileIDs(),
		Timestamp:           time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) toolUpsertServerProfile(_ context.Context, raw json.RawMessage) (any, string, error) {
	var profile serverprofile.Profile
	if err := json.Unmarshal(raw, &profile); err != nil {
		return nil, "", err
	}
	saved, err := s.app.CreateServerProfile(profile)
	if err != nil {
		return nil, "", err
	}
	return saved, saved.ID, nil
}

func (s *Server) toolDeleteServerProfile(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	if err := s.app.DeleteServerProfile(id); err != nil {
		return nil, id, err
	}
	return map[string]any{"deleted": true, "profileId": id}, id, nil
}

func (s *Server) toolImportBackup(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	if err := appcore.ImportBackupFromPath(s.app, args.Path); err != nil {
		return nil, "", err
	}
	return map[string]any{"imported": true, "path": strings.TrimSpace(args.Path)}, "", nil
}

func (s *Server) toolSaveServerSettings(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID           string                        `json:"profileId"`
		LogLines            *int                          `json:"logLines"`
		BackupRetentionDays *int                          `json:"backupRetentionDays"`
		ShareDefaults       *serversettings.ShareDefaults `json:"shareDefaults"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	s.app.ReloadStores()
	current, err := s.app.GetServerSettings(id)
	if err != nil {
		return nil, id, err
	}
	if args.LogLines != nil {
		current.LogLines = *args.LogLines
	}
	if args.BackupRetentionDays != nil {
		current.BackupRetentionDays = *args.BackupRetentionDays
	}
	if args.ShareDefaults != nil {
		current.ShareDefaults = *args.ShareDefaults
	}
	saved, err := s.app.SaveServerSettings(id, current)
	return saved, id, err
}

func (s *Server) toolSetSudoPassword(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID       string `json:"profileId"`
		SudoPasswordEnv string `json:"sudoPasswordEnv"`
		Password        string `json:"password"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(args.Password) != "" {
		return nil, "", fmt.Errorf("plaintext password parameter is forbidden; use sudoPasswordEnv with a SAMBACONTROL_* environment variable")
	}
	id := strings.TrimSpace(args.ProfileID)
	envName := strings.TrimSpace(args.SudoPasswordEnv)
	if envName == "" {
		envName = "SAMBACONTROL_SUDO_PASSWORD"
	}
	pw, err := ReadSecretEnv(envName, s.getenv)
	if err != nil {
		return nil, id, err
	}
	if err := s.app.SetServerSudoPassword(id, pw); err != nil {
		return nil, id, err
	}
	return map[string]any{"verified": true, "profileId": id}, id, nil
}
