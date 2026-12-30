package appcore

import (
	"fmt"
	"strconv"
	"strings"

	"SambaClient/internal/networkdrive"
	"SambaClient/internal/quickmount"
	"SambaClient/internal/serverprofile"
)

// QuickMountRequest pre-populates the quick-mount dialog from a tray selection.
type QuickMountRequest struct {
	ProfileID   string `json:"profileId,omitempty"`
	Host        string `json:"host,omitempty"`
	ShareName   string `json:"shareName,omitempty"`
	DriveLetter string `json:"driveLetter,omitempty"`
	Username    string `json:"username,omitempty"`
	Guest       bool   `json:"guest,omitempty"`
	Compact     bool   `json:"compact,omitempty"`
}

// TrayForceDetachRequest prompts the user to confirm force-disconnecting a busy drive.
type TrayForceDetachRequest struct {
	Drive      string `json:"drive"`
	RemotePath string `json:"remotePath,omitempty"`
	Compact    bool   `json:"compact,omitempty"`
}

// QuickMountData provides all non-secret metadata needed by the quick-mount UI.
type QuickMountData struct {
	Profiles        []serverprofile.Profile         `json:"profiles"`
	SharesByProfile map[string][]quickmount.CachedShare `json:"sharesByProfile"`
	RecentMounts    []quickmount.RecentMount        `json:"recentMounts"`
	ActiveMappings  []networkdrive.Mapping          `json:"activeMappings"`
	FreeDrives      []string                        `json:"freeDrives"`
}

// QuickConnectDriveRequest contains the parameters for mounting a drive from QuickMountDialog.
type QuickConnectDriveRequest struct {
	ProfileID    string `json:"profileId,omitempty"`
	Host         string `json:"host,omitempty"`
	ShareName    string `json:"shareName"`
	DriveLetter  string `json:"driveLetter"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	SavePassword bool   `json:"savePassword"`
	Guest        bool   `json:"guest"`
}

// GetQuickMountData returns saved profiles, cached shares, recent mounts, active
// mappings, and free drive letters for the quick-mount dialog.
func (a *App) GetQuickMountData() (QuickMountData, error) {
	result := QuickMountData{
		Profiles:        []serverprofile.Profile{},
		SharesByProfile: map[string][]quickmount.CachedShare{},
		RecentMounts:    []quickmount.RecentMount{},
		ActiveMappings:  []networkdrive.Mapping{},
		FreeDrives:      []string{},
	}
	if a.profiles != nil {
		if profiles, err := a.profiles.List(); err == nil {
			result.Profiles = profiles
		}
	}
	if a.quickMount != nil {
		snap := a.quickMount.Snapshot()
		result.SharesByProfile = snap.SharesByProfile
		result.RecentMounts = snap.RecentMounts
	}
	if a.network != nil {
		if mappings, err := a.network.ListActiveMappingsFast(); err == nil {
			result.ActiveMappings = mappings
		}
		if drives, err := a.network.ListDrives(); err == nil {
			result.FreeDrives = drives
		}
	}
	return result, nil
}

// QuickConnectNetworkDrive mounts a Windows network drive from the tray dialog
// and records non-secret mount metadata for future quick-mount suggestions.
func (a *App) QuickConnectNetworkDrive(req QuickConnectDriveRequest) error {
	if a.network == nil {
		return fmt.Errorf("Netzwerklaufwerk wird nicht unterstützt")
	}
	host := strings.TrimSpace(req.Host)
	profileName := ""
	profileID := strings.TrimSpace(req.ProfileID)
	if profileID != "" {
		profile, err := a.profile(profileID)
		if err != nil {
			return err
		}
		host = profile.Host
		profileName = profile.Name
	}
	cleanHost, err := networkdrive.ValidateServerHost(host)
	if err != nil {
		return err
	}
	shareName := strings.TrimSpace(req.ShareName)
	if shareName == "" || strings.ContainsAny(shareName, `/\"`+"\r\n\x00") {
		return fmt.Errorf("Ungültiger Freigabename")
	}

	username := strings.TrimSpace(req.Username)
	password := req.Password
	if req.Guest {
		username = ""
		password = ""
	}

	unc := `\\` + cleanHost + `\` + shareName
	if err := a.network.MapDrive(req.DriveLetter, unc, username, password, req.SavePassword); err != nil {
		a.logNetworkDriveError("log.networkDriveConnectFailed", err)
		if networkdrive.IsError1219(err) {
			return fmt.Errorf("network-drive-error-1219: %s", normalizeDriveLabel(req.DriveLetter))
		}
		return err
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.networkDriveConnected", map[string]string{
			"drive": normalizeDriveLabel(req.DriveLetter),
		}, unc)
	}
	if a.quickMount != nil {
		_ = a.quickMount.RecordMount(quickmount.RecentMount{
			ProfileID:   profileID,
			ProfileName: profileName,
			Host:        cleanHost,
			ShareName:   shareName,
			DriveLetter: normalizeDriveLabel(req.DriveLetter),
			Username:    username,
			Guest:       req.Guest,
		})
	}
	a.emitEvent(a.ctx, "tray:network-drives-changed")
	return nil
}

// CleanupHostNetworkSessions disconnects stale SMB/IPC$ sessions for host.
func (a *App) CleanupHostNetworkSessions(host string) (int, error) {
	if a.network == nil {
		return 0, fmt.Errorf("Netzwerklaufwerke werden nicht unterstützt")
	}
	cleanHost, err := networkdrive.ValidateServerHost(host)
	if err != nil {
		return 0, err
	}
	cleaned, err := a.network.CleanupServerSessions(cleanHost, true, true)
	if err != nil {
		a.logNetworkDriveError("log.networkDriveSessionsCleanFailed", err)
		return cleaned, fmt.Errorf("network-drive-cleanup-failed")
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.networkDriveSessionsCleaned", map[string]string{
			"host":  cleanHost,
			"count": strconv.Itoa(cleaned),
		}, "")
	}
	return cleaned, nil
}

// RemoveQuickMountEntry removes a saved entry from the recent quick-mount list.
func (a *App) RemoveQuickMountEntry(host, shareName string) error {
	if a.quickMount == nil {
		return nil
	}
	return a.quickMount.RemoveRecentMount(host, shareName)
}
