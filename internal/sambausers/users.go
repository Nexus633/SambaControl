package sambausers

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"sort"
	"strings"
	"time"

	"SambaClient/internal/remoteerr"
)

// User is a Samba SAM account. The UID and optional description come from pdbedit -L.
type User struct {
	Name        string `json:"name"`
	UID         string `json:"uid"`
	Description string `json:"description,omitempty"`
}

// Runner executes remote commands. Execute receives stdin so passwords never
// appear in the command line or in process listings.
type Runner interface {
	Execute(ctx context.Context, command, stdin string) (string, error)
}

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

// List reads the Samba SAM database with pdbedit -L. It requires root and does
// not modify the server.
func List(ctx context.Context, runner Runner) ([]User, error) {
	if err := requireRoot(ctx, runner); err != nil {
		return []User{}, err
	}
	output, err := runner.Execute(ctx, "pdbedit -L", "")
	if err != nil {
		return []User{}, remoteerr.Wrap(err, "Samba-Benutzer konnten nicht gelesen werden")
	}
	users := parseUsers(output)
	if users == nil {
		users = []User{}
	}
	return users, nil
}

// Create adds an existing Linux account to the Samba database and sets its password.
// The password is passed twice on stdin and never written to the command line.
func Create(ctx context.Context, runner Runner, username, password string) error {
	return CreateWithDescription(ctx, runner, username, password, "")
}

// CreateWithDescription adds a Samba user with an optional description/note stored
// in the Samba full name field (-f) and Linux GECOS comment (-c) when creating the user.
func CreateWithDescription(ctx context.Context, runner Runner, username, password, description string) error {
	username, err := validateUsername(username)
	if err != nil {
		return err
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	description, err = validateDescription(description)
	if err != nil {
		return err
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	group := username
	if _, err := runner.Execute(ctx, "getent group "+shellQuote(group), ""); err != nil {
		if _, err := runner.Execute(ctx, "groupadd "+shellQuote(group), ""); err != nil {
			return fmt.Errorf("Gruppe %s konnte nicht angelegt werden", group)
		}
	}

	if _, err := runner.Execute(ctx, "id -u "+shellQuote(username), ""); err != nil {
		useraddCmd := "useradd -m -s /usr/sbin/nologin"
		if description != "" {
			useraddCmd += " -c " + shellQuote(description)
		}
		useraddCmd += " -g " + shellQuote(group) + " " + shellQuote(username)
		if _, err := runner.Execute(ctx, useraddCmd, ""); err != nil {
			return fmt.Errorf("Linux-Benutzer %s existiert nicht und konnte nicht angelegt werden", username)
		}
	} else if _, err := runner.Execute(ctx, "usermod -aG "+shellQuote(group)+" "+shellQuote(username), ""); err != nil {
		return fmt.Errorf("Benutzer %s konnte nicht der Gruppe %s zugeordnet werden", username, group)
	}

	stdin := password + "\n" + password + "\n"
	pdbeditCmd := "pdbedit -a -u " + shellQuote(username)
	if description != "" {
		pdbeditCmd += " -f " + shellQuote(description)
	}
	pdbeditCmd += " -t"
	if _, err := runner.Execute(ctx, pdbeditCmd, stdin); err != nil {
		return redactSecretWrap(err, password, "Samba-Benutzer konnte nicht angelegt werden")
	}
	return nil
}

// UpdateDescription updates the Samba full name (-f) and Linux GECOS comment (-c)
// for an existing Samba account without changing its password.
func UpdateDescription(ctx context.Context, runner Runner, username, description string) error {
	username, err := validateUsername(username)
	if err != nil {
		return err
	}
	description, err = validateDescription(description)
	if err != nil {
		return err
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if _, err := runner.Execute(ctx, "pdbedit -r -u "+shellQuote(username)+" -f "+shellQuote(description), ""); err != nil {
		return remoteerr.Wrap(err, "Benutzerbeschreibung konnte nicht aktualisiert werden")
	}
	if _, err := runner.Execute(ctx, "id -u "+shellQuote(username), ""); err == nil {
		_, _ = runner.Execute(ctx, "usermod -c "+shellQuote(description)+" "+shellQuote(username), "")
	}
	return nil
}

// ChangePassword sets a new Samba password for an existing account.
func ChangePassword(ctx context.Context, runner Runner, username, newPassword string) error {
	username, err := validateUsername(username)
	if err != nil {
		return err
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}

	stdin := newPassword + "\n" + newPassword + "\n"
	ips, err := userSessionIPs(ctx, runner, username)
	if err != nil {
		return fmt.Errorf("Passwortänderung abgebrochen, weil bestehende SMB-Sessions nicht geprüft werden konnten: %w", err)
	}
	if err := killAndVerifySessions(ctx, runner, username, ips); err != nil {
		return fmt.Errorf("Passwortänderung abgebrochen, weil bestehende SMB-Sessions nicht geschlossen werden konnten: %w", err)
	}
	if _, err := runner.Execute(ctx, "smbpasswd -s "+shellQuote(username), stdin); err != nil {
		return redactSecretWrap(err, newPassword, "Samba-Passwort konnte nicht geändert werden")
	}
	remaining, err := userSessionIPs(ctx, runner, username)
	if err != nil {
		return fmt.Errorf("Samba-Passwort geändert, aber bestehende SMB-Sessions konnten nicht geprüft werden: %w", err)
	}
	if len(remaining) > 0 {
		if err := killAndVerifySessions(ctx, runner, username, remaining); err != nil {
			return fmt.Errorf("Samba-Passwort geändert, aber bestehende SMB-Sessions konnten nicht geschlossen werden: %w", err)
		}
	}
	return nil
}

// Delete removes the Samba account and safely cleans up Samba-managed
// nologin Linux accounts (UID >= 1000) and their empty private group.
func Delete(ctx context.Context, runner Runner, username string) error {
	username, err := validateUsername(username)
	if err != nil {
		return err
	}
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	ips, err := userSessionIPs(ctx, runner, username)
	if err != nil {
		return fmt.Errorf("Samba-Benutzer konnte nicht gelöscht werden, weil bestehende SMB-Sessions nicht geprüft werden konnten: %w", err)
	}
	if err := killAndVerifySessions(ctx, runner, username, ips); err != nil {
		return fmt.Errorf("Samba-Benutzer konnte nicht gelöscht werden, weil bestehende SMB-Sessions nicht geschlossen werden konnten: %w", err)
	}
	if _, err := runner.Execute(ctx, "pdbedit -x -u "+shellQuote(username), ""); err != nil {
		return remoteerr.Wrap(err, "Samba-Benutzer konnte nicht gelöscht werden")
	}
	remaining, err := userSessionIPs(ctx, runner, username)
	if err != nil {
		return fmt.Errorf("Samba-Benutzer gelöscht, aber bestehende SMB-Sessions konnten nicht geprüft werden: %w", err)
	}
	if len(remaining) > 0 {
		if err := killAndVerifySessions(ctx, runner, username, remaining); err != nil {
			return fmt.Errorf("Samba-Benutzer gelöscht, aber bestehende SMB-Sessions konnten nicht geschlossen werden: %w", err)
		}
	}
	cleanupManagedLinuxAccount(ctx, runner, username)
	return nil
}

type smbStatus struct {
	Sessions map[string]struct {
		Username      string `json:"username"`
		RemoteMachine string `json:"remote_machine"`
		Hostname      string `json:"hostname"`
	} `json:"sessions"`
}

func userSessionIPs(ctx context.Context, runner Runner, username string) ([]string, error) {
	jsonOutput, jsonErr := runner.Execute(ctx, "smbstatus -j", "")
	if jsonErr == nil {
		var status smbStatus
		if err := json.Unmarshal([]byte(jsonOutput), &status); err == nil {
			return ipsForUser(status, username), nil
		}
	}
	output, err := runner.Execute(ctx, "smbstatus -u "+shellQuote(username), "")
	if err != nil {
		if jsonErr != nil {
			return nil, fmt.Errorf("SMB-Sessions konnten nicht gelesen werden: %s", remoteerr.Clean(jsonErr.Error()))
		}
		return nil, fmt.Errorf("SMB-Sessions konnten nicht gelesen werden: %s", remoteerr.Clean(err.Error()))
	}
	return ipsFromSessionText(output), nil
}

func ipsForUser(status smbStatus, username string) []string {
	ips := make([]string, 0)
	seen := make(map[string]bool)
	for _, session := range status.Sessions {
		if !strings.EqualFold(session.Username, username) {
			continue
		}
		ip := strings.TrimSpace(session.RemoteMachine)
		if net.ParseIP(ip) == nil {
			ip = endpointHost(session.Hostname)
		}
		if net.ParseIP(ip) == nil || seen[ip] {
			continue
		}
		seen[ip] = true
		ips = append(ips, ip)
	}
	return ips
}

var machineEndpointPattern = regexp.MustCompile(`\((?:ipv4|ipv6):([^)]+)\)`)

func ipsFromSessionText(output string) []string {
	ips := make([]string, 0)
	seen := make(map[string]bool)
	for _, match := range machineEndpointPattern.FindAllStringSubmatch(output, -1) {
		ip := endpointHost(match[1])
		if net.ParseIP(ip) != nil && !seen[ip] {
			seen[ip] = true
			ips = append(ips, ip)
		}
	}
	return ips
}

func endpointHost(value string) string {
	value = strings.TrimSpace(value)
	lower := strings.ToLower(value)
	for _, prefix := range []string{"ipv4:", "ipv6:"} {
		if strings.HasPrefix(lower, prefix) {
			value = value[len(prefix):]
			break
		}
	}
	if strings.HasPrefix(value, "[") {
		if end := strings.Index(value, "]"); end > 0 {
			return value[1:end]
		}
	}
	if strings.Count(value, ":") == 1 {
		return strings.SplitN(value, ":", 2)[0]
	}
	if strings.Count(value, ":") > 1 {
		if last := strings.LastIndex(value, ":"); last > 0 {
			port := value[last+1:]
			if port != "" && strings.Trim(port, "0123456789") == "" {
				return value[:last]
			}
		}
	}
	return value
}

func killAndVerifySessions(ctx context.Context, runner Runner, username string, ips []string) error {
	if len(ips) == 0 {
		return nil
	}
	ordered := append([]string(nil), ips...)
	sort.Strings(ordered)
	var failures []string
	for _, ip := range ordered {
		if _, err := runner.Execute(ctx, "smbcontrol smbd kill-client-ip "+shellQuote(ip), ""); err != nil {
			failures = append(failures, ip+": "+remoteerr.Clean(err.Error()))
		}
	}
	if err := waitSessionsGone(ctx, runner, username); err != nil {
		if len(failures) > 0 {
			return fmt.Errorf("%s (%w)", strings.Join(failures, "; "), err)
		}
		return err
	}
	return nil
}

func waitSessionsGone(ctx context.Context, runner Runner, username string) error {
	deadline := time.Now().Add(3 * time.Second)
	var lastErr error
	for {
		ips, err := userSessionIPs(ctx, runner, username)
		if err == nil && len(ips) == 0 {
			return nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("noch offene SMB-Sitzungen: %s", strings.Join(ips, ", "))
		}
		if time.Now().After(deadline) {
			if lastErr == nil {
				lastErr = fmt.Errorf("SMB-Sitzungen konnten nicht geschlossen werden")
			}
			return lastErr
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func validateUsername(value string) (string, error) {
	username := strings.TrimSpace(value)
	if !usernamePattern.MatchString(username) {
		return "", fmt.Errorf("Benutzername darf nur Buchstaben, Ziffern, '.', '_' oder '-' enthalten (max. 32 Zeichen)")
	}
	return username, nil
}

func validateDescription(value string) (string, error) {
	description := strings.TrimSpace(value)
	if description == "" {
		return "", nil
	}
	if len(description) > 120 {
		return "", fmt.Errorf("Beschreibung darf maximal 120 Zeichen lang sein")
	}
	if strings.ContainsAny(description, ":\r\n\x00") {
		return "", fmt.Errorf("Beschreibung darf keinen Doppelpunkt, Zeilenumbruch oder Nullbyte enthalten")
	}
	return description, nil
}

func validatePassword(password string) error {
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("Passwort darf nicht leer sein")
	}
	if len(password) > 128 {
		return fmt.Errorf("Passwort ist zu lang (max. 128 Zeichen)")
	}
	if strings.ContainsAny(password, "\r\n\x00") {
		return fmt.Errorf("Passwort darf keine Zeilenumbrüche oder Nullbytes enthalten")
	}
	return nil
}

func redactSecretWrap(err error, secret, context string) error {
	if err == nil {
		return nil
	}
	if secret == "" {
		return remoteerr.Wrap(err, context)
	}
	scrubbed := strings.ReplaceAll(err.Error(), secret, "***")
	return remoteerr.Wrap(fmt.Errorf("%s", scrubbed), context)
}

func requireRoot(ctx context.Context, runner Runner) error {
	user, userErr := runner.Execute(ctx, "id -un", "")
	uid, uidErr := runner.Execute(ctx, "id -u", "")
	if userErr != nil {
		return fmt.Errorf("Benutzerverwaltung benötigt eine SSH-Sitzung als root: %s", remoteerr.Clean(userErr.Error()))
	}
	if uidErr != nil {
		return fmt.Errorf("Benutzerverwaltung benötigt eine SSH-Sitzung als root: %s", remoteerr.Clean(uidErr.Error()))
	}
	if strings.TrimSpace(uid) == "0" {
		return nil
	}
	name := strings.TrimSpace(user)
	if name == "" {
		name = "unbekannt"
	}
	return fmt.Errorf("Benutzerverwaltung benötigt root; aktuell angemeldet als %s (uid %s). Verbinde dich mit einem root-Konto.", name, strings.TrimSpace(uid))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func parseUsers(output string) []User {
	users := make([]User, 0)
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.SplitN(line, ":", 3)
		name := strings.TrimSpace(fields[0])
		if name == "" || strings.EqualFold(name, "name") {
			continue
		}
		user := User{Name: name}
		if len(fields) > 1 {
			user.UID = strings.TrimSpace(fields[1])
		}
		if len(fields) > 2 {
			user.Description = strings.TrimRight(strings.TrimSpace(fields[2]), ",")
		}
		users = append(users, user)
	}
	return users
}
