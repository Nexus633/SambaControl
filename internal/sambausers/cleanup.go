package sambausers

import (
	"context"
	"strconv"
	"strings"
)

// PasswdEntry represents a parsed /etc/passwd line.
type PasswdEntry struct {
	Name  string
	UID   int
	GID   int
	Shell string
}

// ParsePasswdEntry parses one colon-delimited /etc/passwd record.
func ParsePasswdEntry(raw string) (PasswdEntry, bool) {
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.SplitN(trimmed, ":", 7)
		if len(fields) < 7 {
			continue
		}
		uid, uidErr := strconv.Atoi(strings.TrimSpace(fields[2]))
		gid, gidErr := strconv.Atoi(strings.TrimSpace(fields[3]))
		if uidErr != nil || gidErr != nil {
			continue
		}
		return PasswdEntry{
			Name:  strings.TrimSpace(fields[0]),
			UID:   uid,
			GID:   gid,
			Shell: strings.TrimSpace(fields[6]),
		}, true
	}
	return PasswdEntry{}, false
}

// IsManagedNologinAccount reports whether entry is a regular non-interactive
// nologin/false Linux account created/managed for Samba access.
func IsManagedNologinAccount(entry PasswdEntry, username string) bool {
	if entry.Name != username || strings.EqualFold(username, "root") {
		return false
	}
	if entry.UID < 1000 || entry.UID == 65534 {
		return false
	}
	switch entry.Shell {
	case "/usr/sbin/nologin", "/sbin/nologin", "/bin/false", "/usr/bin/false":
		return true
	default:
		return false
	}
}

// HasOtherGroupMembers reports whether groupLine or passwdOutput references
// any user other than username belonging to targetGID.
func HasOtherGroupMembers(groupLine, passwdOutput, username, targetGID string) bool {
	for _, rawLine := range strings.Split(groupLine, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		parts := strings.SplitN(trimmed, ":", 4)
		if len(parts) == 4 && parts[3] != "" {
			for _, member := range strings.Split(parts[3], ",") {
				member = strings.TrimSpace(member)
				if member != "" && member != username {
					return true
				}
			}
		}
	}
	if targetGID != "" {
		for _, rawLine := range strings.Split(passwdOutput, "\n") {
			entry, ok := ParsePasswdEntry(rawLine)
			if !ok {
				continue
			}
			if strconv.Itoa(entry.GID) == targetGID && entry.Name != username {
				return true
			}
		}
	}
	return false
}

func parseGroupGID(groupLine string) string {
	for _, rawLine := range strings.Split(groupLine, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		parts := strings.SplitN(trimmed, ":", 4)
		if len(parts) >= 3 {
			return strings.TrimSpace(parts[2])
		}
	}
	return ""
}

func cleanupManagedLinuxAccount(ctx context.Context, runner Runner, username string) {
	out, err := runner.Execute(ctx, "getent passwd "+shellQuote(username), "")
	if err != nil || strings.TrimSpace(out) == "" {
		return
	}
	entry, ok := ParsePasswdEntry(out)
	if !ok {
		return
	}

	if IsManagedNologinAccount(entry, username) {
		if _, err := runner.Execute(ctx, "userdel "+shellQuote(username), ""); err != nil {
			return
		}
		groupOut, err := runner.Execute(ctx, "getent group "+shellQuote(username), "")
		if err != nil || strings.TrimSpace(groupOut) == "" {
			return
		}
		groupGID := parseGroupGID(groupOut)
		passwdAll, err := runner.Execute(ctx, "getent passwd", "")
		if err != nil {
			return
		}
		if !HasOtherGroupMembers(groupOut, passwdAll, username, groupGID) {
			_, _ = runner.Execute(ctx, "groupdel "+shellQuote(username), "")
		}
		return
	}

	// Interactive Linux user: preserve the user, but clean up any empty
	// supplementary Samba-created group named <username> (GID != primary GID).
	if entry.UID < 1000 || entry.UID == 65534 || strings.EqualFold(username, "root") {
		return
	}
	groupOut, err := runner.Execute(ctx, "getent group "+shellQuote(username), "")
	if err != nil || strings.TrimSpace(groupOut) == "" {
		return
	}
	groupGID := parseGroupGID(groupOut)
	if groupGID == "" || groupGID == strconv.Itoa(entry.GID) {
		return
	}
	passwdAll, err := runner.Execute(ctx, "getent passwd", "")
	if err != nil {
		return
	}
	if !HasOtherGroupMembers(groupOut, passwdAll, username, groupGID) {
		_, _ = runner.Execute(ctx, "gpasswd -d "+shellQuote(username)+" "+shellQuote(username), "")
		_, _ = runner.Execute(ctx, "groupdel "+shellQuote(username), "")
	}
}
