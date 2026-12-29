package sambashares

import (
	"context"
	"fmt"
	"strings"

	"SambaClient/internal/remoteerr"
)

// DirectoryAccessIssue describes one principal that cannot write to the share
// path with the current Unix permissions. The check is read-only.
type DirectoryAccessIssue struct {
	Principal string `json:"principal"`
	Reason    string `json:"reason"`
}

type principal struct {
	kind rune // 'u' for a user, 'g' for a group
	name string
}

// CheckDirectoryAccess verifies via runuser whether each user or group in
// validUsers has write access to path without modifying permissions.
func CheckDirectoryAccess(ctx context.Context, runner EditorRunner, path, validUsers string) ([]DirectoryAccessIssue, error) {
	if err := requireRoot(ctx, runner); err != nil {
		return nil, err
	}
	cleanPath, err := NormalizeSharePath(path)
	if err != nil {
		return nil, err
	}
	if _, err := runner.Execute(ctx, "test -d "+shellQuote(cleanPath), ""); err != nil {
		return nil, fmt.Errorf("Verzeichnis existiert nicht: %s", cleanPath)
	}

	issues := make([]DirectoryAccessIssue, 0)
	for _, item := range parseAccessPrincipals(validUsers) {
		if item.kind == 'g' {
			members, err := groupMembers(ctx, runner, item.name)
			if err != nil {
				issues = append(issues, DirectoryAccessIssue{Principal: "@" + item.name, Reason: err.Error()})
				continue
			}
			if len(members) == 0 {
				issues = append(issues, DirectoryAccessIssue{Principal: "@" + item.name, Reason: "Gruppe hat keine Mitglieder, Schreibrecht nicht geprüft"})
				continue
			}
			writable := false
			for _, member := range members {
				ok, reason := userCanWrite(ctx, runner, member, cleanPath)
				if ok {
					writable = true
					break
				}
				_ = reason
			}
			if !writable {
				issues = append(issues, DirectoryAccessIssue{Principal: "@" + item.name, Reason: "kein Mitglied kann in das Verzeichnis schreiben"})
			}
			continue
		}

		ok, reason := userCanWrite(ctx, runner, item.name, cleanPath)
		if !ok {
			issues = append(issues, DirectoryAccessIssue{Principal: item.name, Reason: reason})
		}
	}
	issues = append(issues, CheckSELinuxShareContext(ctx, runner, cleanPath)...)
	return issues, nil
}

func parseAccessPrincipals(value string) []principal {
	principals := make([]principal, 0)
	for _, raw := range strings.Fields(value) {
		switch {
		case strings.HasPrefix(raw, "@"):
			principals = append(principals, principal{kind: 'g', name: strings.TrimPrefix(raw, "@")})
		case strings.HasPrefix(raw, "%"):
			principals = append(principals, principal{kind: 'g', name: strings.TrimPrefix(raw, "%")})
		case raw != "":
			principals = append(principals, principal{kind: 'u', name: raw})
		}
	}
	return principals
}

func groupMembers(ctx context.Context, runner EditorRunner, group string) ([]string, error) {
	out, err := runner.Execute(ctx, "getent group "+shellQuote(group), "")
	if err != nil {
		return nil, fmt.Errorf("Gruppe %s existiert nicht", group)
	}
	lines := strings.Split(out, "\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("Gruppe %s existiert nicht", group)
	}
	fields := strings.Split(lines[0], ":")
	if len(fields) < 4 {
		return nil, fmt.Errorf("Gruppe %s hat keine Mitgliederauflistung", group)
	}
	gid := strings.TrimSpace(fields[2])
	members := strings.Split(fields[3], ",")
	result := make([]string, 0, len(members))
	seen := make(map[string]bool, len(members))
	for _, member := range members {
		member = strings.TrimSpace(member)
		if member != "" && !seen[member] {
			seen[member] = true
			result = append(result, member)
		}
	}
	if gid != "" {
		passwdOut, passwdErr := runner.Execute(ctx, "getent passwd", "")
		if passwdErr == nil {
			for _, rawLine := range strings.Split(passwdOut, "\n") {
				p := strings.SplitN(rawLine, ":", 7)
				if len(p) < 4 || strings.TrimSpace(p[3]) != gid {
					continue
				}
				user := strings.TrimSpace(p[0])
				if user != "" && !seen[user] {
					seen[user] = true
					result = append(result, user)
				}
			}
		}
	}
	return result, nil
}

func userCanWrite(ctx context.Context, runner EditorRunner, user, path string) (bool, string) {
	if _, err := runner.Execute(ctx, "id -u "+shellQuote(user), ""); err != nil {
		return false, "Benutzer existiert nicht"
	}
	if _, err := runner.Execute(ctx, "runuser -u "+shellQuote(user)+" -- test -w "+shellQuote(path), ""); err != nil {
		return false, "kein Schreibrecht: " + remoteerr.Clean(err.Error())
	}
	return true, ""
}
