package sambagroups

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"SambaClient/internal/remoteerr"
)

// Group is a local group with its members from getent group.
type Group struct {
	Name        string   `json:"name"`
	GID         string   `json:"gid"`
	Members     []string `json:"members"`
	Description string   `json:"description,omitempty"`
}

// Runner exposes read and execute operations on the remote host.
type Runner interface {
	Output(ctx context.Context, command string) (string, error)
	Execute(ctx context.Context, command, stdin string) (string, error)
}

var groupNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)
var userNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

// List returns regular groups (GID >= 1000) with their members.
func List(ctx context.Context, runner Runner) ([]Group, error) {
	return ListForAdmin(ctx, runner, "")
}

// ListForAdmin returns regular groups (GID >= 1000) with their members, hiding
// the private primary group of a non-root SSH admin user when it has no other members.
func ListForAdmin(ctx context.Context, runner Runner, sshAdminUser string) ([]Group, error) {
	out, err := runner.Output(ctx, "getent group")
	if err != nil {
		return nil, remoteerr.Wrap(err, "Gruppen konnten nicht gelesen werden")
	}
	groups := parseGroups(out)
	if groups == nil {
		groups = []Group{}
	}
	passwdOut, passwdErr := runner.Output(ctx, "getent passwd")
	if passwdErr != nil {
		return nil, remoteerr.Wrap(passwdErr, "Mitglieder primärer Gruppen konnten nicht gelesen werden")
	}
	mergePrimaryMembers(groups, passwdOut)
	return filterAdminPrivateGroup(groups, sshAdminUser), nil
}

func filterAdminPrivateGroup(groups []Group, sshAdminUser string) []Group {
	admin := strings.TrimSpace(sshAdminUser)
	if admin == "" || strings.EqualFold(admin, "root") {
		return groups
	}
	filtered := make([]Group, 0, len(groups))
	for _, group := range groups {
		if isPrivateUserGroup(group, admin) {
			continue
		}
		filtered = append(filtered, group)
	}
	return filtered
}

func isPrivateUserGroup(group Group, username string) bool {
	if group.Name != username {
		return false
	}
	for _, member := range group.Members {
		if member != username {
			return false
		}
	}
	return true
}

// Create creates a local group. It does not add members.
func Create(ctx context.Context, runner Runner, name string) error {
	name = strings.TrimSpace(name)
	if !groupNamePattern.MatchString(name) {
		return fmt.Errorf("Gruppenname ist ungültig (Buchstaben, Ziffern, '.', '_' oder '-', max. 32 Zeichen)")
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if _, err := runner.Execute(ctx, "getent group "+shellQuote(name), ""); err == nil {
		return fmt.Errorf("Gruppe %s existiert bereits", name)
	}
	if _, err := runner.Execute(ctx, "groupadd "+shellQuote(name), ""); err != nil {
		return remoteerr.Wrap(err, "Gruppe konnte nicht angelegt werden")
	}
	return nil
}

// AddMember adds an existing Linux user to an existing group as a supplementary member.
func AddMember(ctx context.Context, runner Runner, group, user string) error {
	group, user = strings.TrimSpace(group), strings.TrimSpace(user)
	if !groupNamePattern.MatchString(group) {
		return fmt.Errorf("Gruppenname ist ungültig")
	}
	if !userNamePattern.MatchString(user) {
		return fmt.Errorf("Benutzername ist ungültig")
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if _, err := getGroup(ctx, runner, group); err != nil {
		return err
	}
	if _, err := runner.Execute(ctx, "id -u "+shellQuote(user), ""); err != nil {
		return fmt.Errorf("Linux-Benutzer %s existiert nicht", user)
	}
	if _, err := runner.Execute(ctx, "usermod -aG "+shellQuote(group)+" "+shellQuote(user), ""); err != nil {
		return remoteerr.Wrap(err, "Mitglied konnte nicht hinzugefügt werden")
	}
	return nil
}

// RemoveMember removes a supplementary membership. A primary group cannot be removed.
func RemoveMember(ctx context.Context, runner Runner, group, user string) error {
	group, user = strings.TrimSpace(group), strings.TrimSpace(user)
	if !groupNamePattern.MatchString(group) {
		return fmt.Errorf("Gruppenname ist ungültig")
	}
	if !userNamePattern.MatchString(user) {
		return fmt.Errorf("Benutzername ist ungültig")
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if _, err := getGroup(ctx, runner, group); err != nil {
		return err
	}
	if _, err := runner.Execute(ctx, "id -u "+shellQuote(user), ""); err != nil {
		return fmt.Errorf("Linux-Benutzer %s existiert nicht", user)
	}
	members, err := runner.Output(ctx, "id -nG "+shellQuote(user))
	if err != nil {
		return remoteerr.Wrap(err, "Gruppenzugehörigkeit konnte nicht gelesen werden")
	}
	if !contains(strings.Fields(members), group) {
		return fmt.Errorf("Benutzer %s ist nicht Mitglied von %s", user, group)
	}
	primary, err := runner.Output(ctx, "id -gn "+shellQuote(user))
	if err != nil {
		return remoteerr.Wrap(err, "Primärgruppe konnte nicht gelesen werden")
	}
	if strings.TrimSpace(primary) == group {
		return fmt.Errorf("%s ist die primäre Gruppe von %s und kann nicht entfernt werden", group, user)
	}
	if _, err := runner.Execute(ctx, "gpasswd -d "+shellQuote(user)+" "+shellQuote(group), ""); err != nil {
		return remoteerr.Wrap(err, "Mitglied konnte nicht entfernt werden")
	}
	return nil
}

// Delete removes an empty group that is not a primary group of any user.
func Delete(ctx context.Context, runner Runner, group string) error {
	group = strings.TrimSpace(group)
	if !groupNamePattern.MatchString(group) {
		return fmt.Errorf("Gruppenname ist ungültig")
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	existing, err := getGroup(ctx, runner, group)
	if err != nil {
		return err
	}
	if len(existing.Members) > 0 {
		return fmt.Errorf("Gruppe %s hat noch Mitglieder und kann nicht gelöscht werden", group)
	}
	passwd, err := runner.Output(ctx, "getent passwd")
	if err != nil {
		return remoteerr.Wrap(err, "Benutzerliste konnte nicht gelesen werden")
	}
	for _, rawLine := range strings.Split(passwd, "\n") {
		fields := strings.SplitN(rawLine, ":", 7)
		if len(fields) >= 4 && fields[3] == existing.GID {
			return fmt.Errorf("Gruppe %s ist primäre Gruppe eines Benutzers", group)
		}
	}
	if _, err := runner.Execute(ctx, "groupdel "+shellQuote(group), ""); err != nil {
		return remoteerr.Wrap(err, "Gruppe konnte nicht gelöscht werden")
	}
	return nil
}

func getGroup(ctx context.Context, runner Runner, name string) (Group, error) {
	out, err := runner.Output(ctx, "getent group "+shellQuote(name))
	if err != nil {
		return Group{}, fmt.Errorf("Gruppe %s existiert nicht", name)
	}
	for _, group := range parseGroups(out) {
		if group.Name == name {
			return group, nil
		}
	}
	return Group{}, fmt.Errorf("Gruppe %s existiert nicht", name)
}

func parseGroups(output string) []Group {
	groups := make([]Group, 0)
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 4)
		if len(parts) < 3 {
			continue
		}
		if parts[0] == "nogroup" || parts[0] == "nobody" || parts[0] == "nfsnobody" {
			continue
		}
		gid, err := strconv.Atoi(parts[2])
		if err != nil || gid < 1000 || gid == 65534 {
			continue
		}
		group := Group{Name: parts[0], GID: parts[2], Members: []string{}}
		if len(parts) == 4 && parts[3] != "" {
			for _, member := range strings.Split(parts[3], ",") {
				if member = strings.TrimSpace(member); member != "" {
					group.Members = append(group.Members, member)
				}
			}
		}
		groups = append(groups, group)
	}
	return groups
}

// mergePrimaryMembers adds users whose primary group matches the group GID.
// getent group does not list primary-group members, so they would otherwise
// be invisible in the UI.
func mergePrimaryMembers(groups []Group, passwdOutput string) {
	primaryByGID := make(map[string][]string)
	for _, rawLine := range strings.Split(passwdOutput, "\n") {
		fields := strings.SplitN(rawLine, ":", 7)
		if len(fields) < 4 {
			continue
		}
		username := strings.TrimSpace(fields[0])
		gid := strings.TrimSpace(fields[3])
		if username == "" || gid == "" {
			continue
		}
		primaryByGID[gid] = append(primaryByGID[gid], username)
	}
	for i := range groups {
		seen := make(map[string]bool, len(groups[i].Members))
		for _, member := range groups[i].Members {
			seen[member] = true
		}
		for _, member := range primaryByGID[groups[i].GID] {
			if !seen[member] {
				groups[i].Members = append(groups[i].Members, member)
				seen[member] = true
			}
		}
	}
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func requireRoot(ctx context.Context, runner Runner) error {
	user, userErr := runner.Execute(ctx, "id -un", "")
	uid, uidErr := runner.Execute(ctx, "id -u", "")
	if userErr != nil {
		return fmt.Errorf("Gruppenverwaltung benötigt root: %s", remoteerr.Clean(userErr.Error()))
	}
	if uidErr != nil {
		return fmt.Errorf("Gruppenverwaltung benötigt root: %s", remoteerr.Clean(uidErr.Error()))
	}
	if strings.TrimSpace(uid) == "0" {
		return nil
	}
	name := strings.TrimSpace(user)
	if name == "" {
		name = "unbekannt"
	}
	return fmt.Errorf("Gruppenverwaltung benötigt root; aktuell angemeldet als %s (uid %s). Verbinde dich mit einem root-Konto.", name, strings.TrimSpace(uid))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
