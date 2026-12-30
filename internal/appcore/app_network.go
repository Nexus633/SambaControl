package appcore

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"SambaClient/internal/networkdrive"
	"SambaClient/internal/quickmount"
)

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
		a.logNetworkDriveError("log.networkDriveMappingsFailed", err)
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

func normalizeDriveLabel(drive string) string {
	cleaned := strings.ToUpper(strings.TrimSpace(drive))
	if len(cleaned) == 1 && cleaned[0] >= 'A' && cleaned[0] <= 'Z' {
		return cleaned + ":"
	}
	return cleaned
}

func (a *App) targetHostForDrive(driveLabel string) string {
	if a.network == nil {
		return ""
	}
	mappings, err := a.network.ListMappings()
	if err != nil {
		return ""
	}
	return networkdrive.HostForMappedDrive(mappings, driveLabel)
}

func (a *App) cleanupTrailingServerSessions(host string) {
	if host == "" || a.network == nil {
		return
	}
	remaining, err := a.network.ListMappings()
	if err != nil || networkdrive.HasMappedDriveForHost(remaining, host) {
		return
	}
	cleaned, err := a.network.CleanupServerSessions(host, false, false)
	if err != nil {
		a.logNetworkDriveError("log.networkDriveSessionsCleanFailed", err)
		return
	}
	if cleaned > 0 && a.logs != nil {
		a.logs.InfoWithParams("log.networkDriveSessionsCleaned", map[string]string{
			"host":  host,
			"count": strconv.Itoa(cleaned),
		}, "")
	}
}

// RemoveNetworkDrive disconnects a mapped drive. The Wails boundary returns a
// stable code so the frontend can translate the reason instead of rendering
// backend prose; the raw command output remains in the application log.
func (a *App) RemoveNetworkDrive(drive string) error {
	if a.network == nil {
		return fmt.Errorf("Netzwerklaufwerk wird nicht unterstützt")
	}
	driveLabel := normalizeDriveLabel(drive)
	targetHost := a.targetHostForDrive(driveLabel)
	if err := a.network.RemoveDrive(drive, false); err != nil {
		var commandError *networkdrive.CommandError
		if errors.As(err, &commandError) && commandError.InUse {
			if a.logs != nil {
				a.logs.ErrorWithParams("log.networkDriveDetachInUse", map[string]string{"drive": driveLabel}, "")
			}
			return fmt.Errorf("network-drive-detach-in-use: %s", drive)
		}
		a.logNetworkDriveError("log.networkDriveDetachFailed", fmt.Errorf("%s: %w", drive, err))
		return fmt.Errorf("network-drive-detach-failed: %s", drive)
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.networkDriveDetached", map[string]string{"drive": driveLabel}, "")
	}
	a.cleanupTrailingServerSessions(targetHost)
	return nil
}

// ForceRemoveNetworkDrive disconnects a mapped drive after the user confirmed
// that open files or connections may be disconnected.
func (a *App) ForceRemoveNetworkDrive(drive string) error {
	if a.network == nil {
		return fmt.Errorf("Netzwerklaufwerk wird nicht unterstützt")
	}
	driveLabel := normalizeDriveLabel(drive)
	targetHost := a.targetHostForDrive(driveLabel)
	if err := a.network.RemoveDrive(drive, true); err != nil {
		a.logNetworkDriveError("log.networkDriveForceDetachFailed", fmt.Errorf("%s: %w", drive, err))
		return fmt.Errorf("network-drive-force-remove-failed: %s", drive)
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.networkDriveForceDetached", map[string]string{"drive": driveLabel}, "")
	}
	a.cleanupTrailingServerSessions(targetHost)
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
		a.logNetworkDriveError("log.networkDriveConnectFailed", err)
		if networkdrive.IsError1219(err) {
			return fmt.Errorf("network-drive-error-1219: %s", normalizeDriveLabel(driveLetter))
		}
		return err
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.networkDriveConnected", map[string]string{"drive": normalizeDriveLabel(driveLetter)}, unc)
	}
	if a.quickMount != nil {
		_ = a.quickMount.RecordMount(quickmount.RecentMount{
			ProfileID:   profileID,
			ProfileName: profile.Name,
			Host:        profile.Host,
			ShareName:   shareName,
			DriveLetter: normalizeDriveLabel(driveLetter),
			Username:    strings.TrimSpace(username),
			Guest:       strings.TrimSpace(username) == "" && password == "",
		})
	}
	return nil
}

// CleanupServerNetworkSessions disconnects stale Windows SMB and IPC$ sessions
// strictly for the target server profile, leaving other servers untouched.
func (a *App) CleanupServerNetworkSessions(profileID string) (int, error) {
	if a.network == nil {
		return 0, fmt.Errorf("Netzwerklaufwerke werden nicht unterstützt")
	}
	profile, err := a.profile(profileID)
	if err != nil {
		return 0, err
	}
	cleaned, err := a.network.CleanupServerSessions(profile.Host, true, true)
	if err != nil {
		a.logNetworkDriveError("log.networkDriveSessionsCleanFailed", err)
		return cleaned, fmt.Errorf("network-drive-cleanup-failed")
	}
	if a.logs != nil {
		a.logs.InfoWithParams("log.networkDriveSessionsCleaned", map[string]string{
			"host":  profile.Host,
			"count": strconv.Itoa(cleaned),
		}, "")
	}
	return cleaned, nil
}
