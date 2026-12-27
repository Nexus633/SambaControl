package sambashares

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"SambaClient/internal/remoteerr"
)

var principalNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

// PrepareShareDirectory grants the configured Samba users/groups write access
// to the share directory via POSIX ACLs. It is intentionally explicit: a share
// that is writable must be writable by exactly the peers configured in it.
func PrepareShareDirectory(ctx context.Context, runner EditorRunner, path, validUsers string, readOnly, deactivated bool) error {
	if readOnly || deactivated {
		return nil
	}
	if strings.TrimSpace(validUsers) == "" {
		return fmt.Errorf("schreibbare Freigabe ohne Benutzer/Gruppen: bitte mindestens einen Benutzer oder eine Gruppe auswählen")
	}
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(path), ""); err != nil {
		return fmt.Errorf("Verzeichnis existiert nicht: %s", path)
	}
	if _, err := runner.Execute(ctx, "command -v setfacl", ""); err != nil {
		return fmt.Errorf("ACL-Unterstützung fehlt auf dem Server (Paket acl installieren)")
	}

	principals := parseAccessPrincipals(validUsers)
	if len(principals) == 0 {
		return fmt.Errorf("keine gültigen Benutzer/Gruppen in valid users")
	}
	for _, item := range principals {
		if !principalNamePattern.MatchString(item.name) {
			return fmt.Errorf("ungültiger Benutzer- oder Gruppenname: %s", item.name)
		}
		if item.kind == 'u' {
			if _, err := runner.Execute(ctx, "id -u "+shellQuote(item.name), ""); err != nil {
				return fmt.Errorf("Benutzer %s existiert nicht", item.name)
			}
			continue
		}
		if _, err := runner.Execute(ctx, "getent group "+shellQuote(item.name), ""); err != nil {
			return fmt.Errorf("Gruppe %s existiert nicht", item.name)
		}
	}

	entries := make([]string, 0, len(principals)+1)
	for _, item := range principals {
		if item.kind == 'u' {
			entries = append(entries, "u:"+item.name+":rwx")
		} else {
			entries = append(entries, "g:"+item.name+":rwx")
		}
	}
	entries = append(entries, "m:rwx")
	quotedACL := shellQuote(strings.Join(entries, ","))

	commands := []string{
		"setfacl -R -m " + quotedACL + " " + shellQuote(path),
		"find " + shellQuote(path) + " -type d -exec setfacl -d -m " + quotedACL + " {} +",
	}
	for _, command := range commands {
		if _, err := runner.Execute(ctx, command, ""); err != nil {
			return fmt.Errorf("Schreibrechte für %s konnten nicht gesetzt werden: %s", path, remoteerr.Clean(err.Error()))
		}
	}
	return nil
}
