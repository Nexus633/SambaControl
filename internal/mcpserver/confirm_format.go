package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatConfirmDialog renders localized title and body text for a native MCP confirmation prompt.
func FormatConfirmDialog(req ConfirmRequest) (title, body string) {
	if strings.EqualFold(strings.TrimSpace(req.Language), "de") {
		return "Samba Control — Sicherheitsabfrage (MCP)", fmt.Sprintf(
			"Ein KI-Agent möchte eine sicherheitskritische Aktion ausführen:\n\nAktion: %s\nZiel: %s\n\nDetails:\n%s\n\nMöchtest du diese Aktion erlauben?",
			req.ActionTitle,
			req.Target,
			req.Summary,
		)
	}
	return "Samba Control — MCP Confirmation", fmt.Sprintf(
		"An AI agent requested a security-critical action:\n\nAction: %s\nTarget: %s\n\nDetails:\n%s\n\nAllow this action?",
		req.ActionTitle,
		req.Target,
		req.Summary,
	)
}

func (s *Server) resolveProfileLabel(profileID string) string {
	id := strings.TrimSpace(profileID)
	if id == "" || s.app == nil {
		return id
	}
	s.app.ReloadStores()
	profiles, err := s.app.ListServerProfiles()
	if err != nil {
		return id
	}
	for _, p := range profiles {
		if p.ID != id {
			continue
		}
		name := strings.TrimSpace(p.Name)
		host := strings.TrimSpace(p.Host)
		switch {
		case name != "" && host != "":
			return fmt.Sprintf("%s (%s)", name, host)
		case name != "":
			return name
		case host != "":
			return host
		default:
			return id
		}
	}
	return id
}

func (s *Server) buildConfirmRequest(toolName, fallbackTitle string, raw json.RawMessage) ConfirmRequest {
	lang := "en"
	if s.app != nil {
		lang = s.app.ResolveLanguage()
	}
	de := lang == "de"

	var m map[string]any
	_ = json.Unmarshal(raw, &m)

	str := func(key string) string {
		v, _ := m[key].(string)
		return strings.TrimSpace(v)
	}
	profileID := str("profileId")
	serverLabel := s.resolveProfileLabel(profileID)
	name := str("name")
	path := str("path")
	username := str("username")
	group := str("group")
	drive := str("driveLetter")
	mountTarget := str("mountTarget")

	fileCount := 0
	if files, ok := m["fileNames"].([]any); ok {
		fileCount = len(files)
	}

	target := serverLabel
	if target == "" {
		target = drive
	}
	if target == "" {
		target = mountTarget
	}
	if target == "" {
		if de {
			target = "Lokal"
		} else {
			target = "Local"
		}
	}

	actionTitle := fallbackTitle
	summary := fmt.Sprintf("%s (%s)", actionTitle, target)

	switch toolName {
	case "delete_server_profile":
		actionTitle = pickText(de, "Serverprofil löschen", "Delete Server Profile")
		summary = pickSummary(de,
			fmt.Sprintf("Das Serverprofil „%s“ inklusive gespeicherter Zugangsdaten dauerhaft löschen.", target),
			fmt.Sprintf("Permanently delete server profile \"%s\" and its stored credentials.", target),
		)
	case "import_backup":
		actionTitle = pickText(de, "Backup importieren", "Import Backup")
		summary = pickSummary(de,
			fmt.Sprintf("Profile und Einstellungen aus „%s“ importieren.", path),
			fmt.Sprintf("Import profiles and settings from \"%s\".", path),
		)
	case "prepare_server":
		actionTitle = pickText(de, "Server einrichten", "Prepare Server")
		summary = pickSummary(de,
			fmt.Sprintf("Fehlende Samba-/ACL-/SELinux-Pakete auf „%s“ installieren und /etc/samba/smb.d initialisieren.", target),
			fmt.Sprintf("Install missing Samba/ACL/SELinux packages on \"%s\" and initialize /etc/samba/smb.d.", target),
		)
	case "allow_samba_firewall":
		actionTitle = pickText(de, "Samba in Firewall freigeben", "Allow Samba in Firewall")
		summary = pickSummary(de,
			fmt.Sprintf("Samba-Ports in der Firewall auf „%s“ öffnen.", target),
			fmt.Sprintf("Open Samba ports in the host firewall on \"%s\".", target),
		)
	case "remove_samba_firewall":
		actionTitle = pickText(de, "Samba-Firewallregeln entfernen", "Remove Samba Firewall Rules")
		summary = pickSummary(de,
			fmt.Sprintf("Samba-Firewallregeln auf „%s“ entfernen.", target),
			fmt.Sprintf("Remove Samba firewall rules on \"%s\".", target),
		)
	case "apply_share_selinux_context":
		actionTitle = pickText(de, "SELinux-Kontext setzen", "Apply SELinux Context")
		summary = pickSummary(de,
			fmt.Sprintf("SELinux-Kontext samba_share_t für „%s“ auf „%s“ anwenden.", path, target),
			fmt.Sprintf("Apply persistent samba_share_t context to \"%s\" on \"%s\".", path, target),
		)
	case "save_samba_config":
		actionTitle = pickText(de, "Globale Samba-Konfiguration speichern", "Save Global Samba Config")
		summary = pickSummary(de,
			fmt.Sprintf("Globale Samba-Konfiguration (00-global.conf) auf „%s“ prüfen, sichern und übernehmen.", target),
			fmt.Sprintf("Validate, back up, and apply global Samba configuration (00-global.conf) on \"%s\".", target),
		)
	case "create_share":
		actionTitle = pickText(de, "Samba-Freigabe anlegen", "Create Samba Share")
		summary = pickSummary(de,
			fmt.Sprintf("Neue Freigabe „%s“ (%s) auf „%s“ anlegen.", name, path, target),
			fmt.Sprintf("Create new Samba share \"%s\" (%s) on \"%s\".", name, path, target),
		)
	case "update_share":
		actionTitle = pickText(de, "Samba-Freigabe aktualisieren", "Update Samba Share")
		summary = pickSummary(de,
			fmt.Sprintf("Freigabe „%s“ (%s) auf „%s“ aktualisieren.", name, path, target),
			fmt.Sprintf("Update Samba share \"%s\" (%s) on \"%s\".", name, path, target),
		)
	case "delete_share":
		actionTitle = pickText(de, "Samba-Freigabe löschen", "Delete Samba Share")
		summary = pickSummary(de,
			fmt.Sprintf("Freigabe „%s“ auf „%s“ löschen (Verzeichnis bleibt erhalten).", name, target),
			fmt.Sprintf("Delete Samba share \"%s\" on \"%s\" (directory is preserved).", name, target),
		)
	case "create_samba_user":
		actionTitle = pickText(de, "Samba-Benutzer anlegen", "Create Samba User")
		summary = pickSummary(de,
			fmt.Sprintf("Samba-Benutzer „%s“ auf „%s“ mit Einmal-Passwort anlegen.", username, target),
			fmt.Sprintf("Create Samba user \"%s\" on \"%s\" with a generated one-time password.", username, target),
		)
	case "reset_samba_user_password":
		actionTitle = pickText(de, "Samba-Passwort zurücksetzen", "Reset Samba User Password")
		summary = pickSummary(de,
			fmt.Sprintf("Passwort für Samba-Benutzer „%s“ auf „%s“ zurücksetzen.", username, target),
			fmt.Sprintf("Reset password for Samba user \"%s\" on \"%s\".", username, target),
		)
	case "delete_samba_user":
		actionTitle = pickText(de, "Samba-Benutzer löschen", "Delete Samba User")
		summary = pickSummary(de,
			fmt.Sprintf("Samba-Benutzer „%s“ auf „%s“ entfernen.", username, target),
			fmt.Sprintf("Delete Samba user \"%s\" on \"%s\".", username, target),
		)
	case "delete_samba_group":
		actionTitle = pickText(de, "Samba-Gruppe löschen", "Delete Samba Group")
		summary = pickSummary(de,
			fmt.Sprintf("Leere Gruppe „%s“ auf „%s“ löschen.", group, target),
			fmt.Sprintf("Delete empty group \"%s\" on \"%s\".", group, target),
		)
	case "restore_samba_backup_snapshot":
		actionTitle = pickText(de, "Samba-Backup wiederherstellen", "Restore Samba Backup Snapshot")
		summary = pickSummary(de,
			fmt.Sprintf("Backup-Snapshot (%d Datei(en)) auf „%s“ atomar wiederherstellen.", fileCount, target),
			fmt.Sprintf("Atomically restore backup snapshot (%d file(s)) on \"%s\".", fileCount, target),
		)
	case "delete_samba_backups":
		actionTitle = pickText(de, "Samba-Backups löschen", "Delete Samba Backups")
		summary = pickSummary(de,
			fmt.Sprintf("%d ausgewählte Backup-Datei(en) auf „%s“ löschen.", fileCount, target),
			fmt.Sprintf("Delete %d selected backup file(s) on \"%s\".", fileCount, target),
		)
	case "force_unmount_share":
		actionTitle = pickText(de, "Netzlaufwerk zwangstrennen", "Force Unmount SMB Share")
		summary = pickSummary(de,
			fmt.Sprintf("Netzlaufwerk „%s“ auch bei offenen Dateien zwangsweise trennen.", target),
			fmt.Sprintf("Force disconnect SMB mount \"%s\" even with open files.", target),
		)
	case "cleanup_server_sessions":
		actionTitle = pickText(de, "SMB-Sitzungen bereinigen", "Cleanup Server SMB Sessions")
		summary = pickSummary(de,
			fmt.Sprintf("Alle lokalen Windows-SMB-/IPC$-Sitzungen für „%s“ trennen.", target),
			fmt.Sprintf("Disconnect all local Windows SMB / IPC$ sessions for \"%s\".", target),
		)
	}

	return ConfirmRequest{
		Language:    lang,
		Tool:        toolName,
		ActionTitle: actionTitle,
		Target:      target,
		Summary:     summary,
	}
}

func pickText(de bool, deVal, enVal string) string {
	if de {
		return deVal
	}
	return enVal
}

func pickSummary(de bool, deVal, enVal string) string {
	if de {
		return deVal
	}
	return enVal
}
