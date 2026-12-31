package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"

	"SambaClient/internal/mcpipc"
	"SambaClient/internal/tray"
)

func (s *Server) toolListLocalMounts(_ context.Context, _ json.RawMessage) (any, string, error) {
	mappings, err := s.app.ListNetworkDriveMappings()
	if err != nil {
		return nil, "", err
	}
	drives, _ := s.app.ListNetworkDriveLetters()
	return map[string]any{
		"os":                    runtime.GOOS,
		"mappings":              mappings,
		"availableDriveLetters": drives,
	}, "", nil
}

func (s *Server) toolMountShare(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID    string `json:"profileId"`
		ShareName    string `json:"shareName"`
		DriveLetter  string `json:"driveLetter"`
		Guest        bool   `json:"guest"`
		Username     string `json:"username"`
		Password     string `json:"password"`
		PasswordEnv  string `json:"passwordEnv"`
		SavePassword bool   `json:"savePassword"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(args.Password) != "" {
		return nil, "", fmt.Errorf("plaintext password parameter is forbidden; use passwordEnv with a SAMBACONTROL_* environment variable or guest=true")
	}
	profileID := strings.TrimSpace(args.ProfileID)
	username := strings.TrimSpace(args.Username)
	password := ""
	if !args.Guest && username != "" {
		if strings.TrimSpace(args.PasswordEnv) == "" {
			return nil, profileID, fmt.Errorf("passwordEnv (SAMBACONTROL_*) is required when username is specified and guest is false")
		}
		pw, err := ReadSecretEnv(args.PasswordEnv, s.getenv)
		if err != nil {
			return nil, profileID, err
		}
		password = pw
	}
	if err := s.app.AddNetworkDrive(profileID, args.ShareName, args.DriveLetter, username, password, args.SavePassword); err != nil {
		return nil, profileID, err
	}
	shareName := strings.TrimSpace(args.ShareName)
	driveLetter := strings.ToUpper(strings.TrimSpace(args.DriveLetter))
	if len(driveLetter) == 1 && driveLetter[0] >= 'A' && driveLetter[0] <= 'Z' {
		driveLetter += ":"
	}
	s.notifyMountChange("mounted", profileID, driveLetter, shareName)
	return map[string]any{
		"mounted":     true,
		"profileId":   profileID,
		"shareName":   shareName,
		"driveLetter": driveLetter,
	}, profileID, nil
}

func (s *Server) toolUnmountShare(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		DriveLetter string `json:"driveLetter"`
		MountTarget string `json:"mountTarget"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	target := strings.TrimSpace(args.DriveLetter)
	if target == "" {
		target = strings.TrimSpace(args.MountTarget)
	}
	if err := s.app.RemoveNetworkDrive(target); err != nil {
		return nil, "", err
	}
	s.notifyMountChange("unmounted", "", target, "")
	return map[string]any{"unmounted": true, "target": target}, "", nil
}

func (s *Server) toolForceUnmountShare(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		DriveLetter string `json:"driveLetter"`
		MountTarget string `json:"mountTarget"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	target := strings.TrimSpace(args.DriveLetter)
	if target == "" {
		target = strings.TrimSpace(args.MountTarget)
	}
	if err := s.app.ForceRemoveNetworkDrive(target); err != nil {
		return nil, "", err
	}
	s.notifyMountChange("force_unmounted", "", target, "")
	return map[string]any{"unmounted": true, "forced": true, "target": target}, "", nil
}

func (s *Server) toolCleanupServerSessions(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	count, err := s.app.CleanupServerNetworkSessions(id)
	return map[string]any{"cleaned": count, "profileId": id}, id, err
}

func (s *Server) notifyMountChange(action, profileID, drive, share string) {
	ev := mcpipc.Event{
		Scope:     "mounts",
		ProfileID: profileID,
		Action:    action,
		Drive:     drive,
		Share:     share,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	delivered, _ := mcpipc.NotifyWithDelivery(s.notifier, ev)
	if delivered || s.sendToast == nil {
		return
	}
	lang := tray.SystemLanguage()
	if s.app != nil {
		if settings, err := s.app.GetAppSettings(); err == nil && settings.Language != "" {
			lang = settings.Language
		}
	}
	title, body := formatMountNotification(lang, action, drive, share)
	if title != "" {
		s.sendToast(title, body)
	}
}

func formatMountNotification(lang, action, drive, share string) (string, string) {
	de := strings.EqualFold(strings.TrimSpace(lang), "de")
	switch action {
	case "mounted":
		if de {
			return "Netzlaufwerk verbunden", fmt.Sprintf("Laufwerk %s ist jetzt mit \"%s\" verbunden.", drive, share)
		}
		return "Network drive connected", fmt.Sprintf("Drive %s is now connected to \"%s\".", drive, share)
	case "unmounted", "force_unmounted":
		if de {
			return "Netzlaufwerk getrennt", fmt.Sprintf("Laufwerk %s wurde getrennt.", drive)
		}
		return "Network drive disconnected", fmt.Sprintf("Drive %s has been disconnected.", drive)
	default:
		return "", ""
	}
}
