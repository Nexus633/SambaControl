package sshclient

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"SambaClient/internal/serverprofile"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// TrustHostKey writes a user-confirmed public host key to known_hosts for this exact host and port.
func (c *Connector) TrustHostKey(profile serverprofile.Profile, encodedPublicKey string) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	publicKey, err := parseEncodedPublicKey(encodedPublicKey)
	if err != nil {
		return err
	}
	if c.knownHostsPath == "" {
		return fmt.Errorf("known_hosts path is not configured")
	}

	c.trustMu.Lock()
	defer c.trustMu.Unlock()
	if err := ensureKnownHostsFile(c.knownHostsPath); err != nil {
		return fmt.Errorf("prepare SSH host-key file: %w", err)
	}
	address := net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
	if err := ensureNotRevoked(c.knownHostsPath, address, publicKey); err != nil {
		return err
	}
	line := knownhosts.Line([]string{address}, publicKey)
	contents, err := os.ReadFile(c.knownHostsPath)
	if err != nil {
		return fmt.Errorf("read SSH host-key file: %w", err)
	}
	if strings.Contains(string(contents), line) {
		return nil
	}

	file, err := os.OpenFile(c.knownHostsPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open SSH host-key file: %w", err)
	}
	defer file.Close()
	if len(contents) > 0 && contents[len(contents)-1] != '\n' {
		if _, err := file.WriteString("\n"); err != nil {
			return fmt.Errorf("update SSH host-key file: %w", err)
		}
	}
	if _, err := file.WriteString(line + "\n"); err != nil {
		return fmt.Errorf("update SSH host-key file: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("flush SSH host-key file: %w", err)
	}
	return nil
}

// ReplaceHostKey removes existing known_hosts entries for this exact host and port
// and atomically writes the user-confirmed replacement key.
func (c *Connector) ReplaceHostKey(profile serverprofile.Profile, encodedPublicKey string) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	publicKey, err := parseEncodedPublicKey(encodedPublicKey)
	if err != nil {
		return err
	}
	if c.knownHostsPath == "" {
		return fmt.Errorf("known_hosts path is not configured")
	}

	c.trustMu.Lock()
	defer c.trustMu.Unlock()
	if err := ensureKnownHostsFile(c.knownHostsPath); err != nil {
		return fmt.Errorf("prepare SSH host-key file: %w", err)
	}
	address := net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
	if err := ensureNotRevoked(c.knownHostsPath, address, publicKey); err != nil {
		return err
	}

	contents, err := os.ReadFile(c.knownHostsPath)
	if err != nil {
		return fmt.Errorf("read SSH host-key file: %w", err)
	}
	updated := rewriteKnownHostsForReplacement(string(contents), address, publicKey)
	if err := writeFileAtomically(c.knownHostsPath, []byte(updated), 0o600); err != nil {
		return fmt.Errorf("update SSH host-key file: %w", err)
	}
	return nil
}

func parseEncodedPublicKey(encoded string) (ssh.PublicKey, error) {
	if len(encoded) > 16*1024 {
		return nil, fmt.Errorf("server public key is too large")
	}
	publicKeyBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("server public key is invalid")
	}
	publicKey, err := ssh.ParsePublicKey(publicKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("server public key is invalid")
	}
	return publicKey, nil
}

func ensureNotRevoked(knownHostsPath, address string, key ssh.PublicKey) error {
	cb, err := knownhosts.New(knownHostsPath)
	if err != nil {
		return nil
	}
	checkErr := cb(address, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 22}, key)
	var revokedErr *knownhosts.RevokedError
	if errors.As(checkErr, &revokedErr) {
		return fmt.Errorf("SSH host key is revoked in known_hosts")
	}
	return nil
}

func rewriteKnownHostsForReplacement(contents, address string, newKey ssh.PublicKey) string {
	targetNormalized := strings.ToLower(knownhosts.Normalize(address))
	rawLines := strings.Split(contents, "\n")
	if len(rawLines) > 0 && rawLines[len(rawLines)-1] == "" {
		rawLines = rawLines[:len(rawLines)-1]
	}

	kept := make([]string, 0, len(rawLines)+1)
	for _, rawLine := range rawLines {
		trimmedRight := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(trimmedRight)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			kept = append(kept, trimmedRight)
			continue
		}
		if strings.HasPrefix(trimmed, "@cert-authority ") || strings.HasPrefix(trimmed, "@cert-authority\t") ||
			strings.HasPrefix(trimmed, "@revoked ") || strings.HasPrefix(trimmed, "@revoked\t") {
			kept = append(kept, trimmedRight)
			continue
		}
		sep := strings.IndexAny(trimmed, " \t")
		if sep == -1 {
			kept = append(kept, trimmedRight)
			continue
		}
		hostsField := trimmed[:sep]
		rest := trimmed[sep:]

		if strings.HasPrefix(hostsField, "|1|") {
			if matchHashedHost(hostsField, address) {
				continue
			}
			kept = append(kept, trimmedRight)
			continue
		}

		patterns := strings.Split(hostsField, ",")
		remaining := make([]string, 0, len(patterns))
		removedAny := false
		for _, p := range patterns {
			if matchesExactHostPattern(p, targetNormalized) {
				removedAny = true
				continue
			}
			remaining = append(remaining, p)
		}
		if !removedAny {
			kept = append(kept, trimmedRight)
			continue
		}
		if len(remaining) == 0 {
			continue
		}
		kept = append(kept, strings.Join(remaining, ",")+rest)
	}

	kept = append(kept, knownhosts.Line([]string{address}, newKey))
	return strings.Join(kept, "\n") + "\n"
}

func matchesExactHostPattern(pattern, targetNormalized string) bool {
	if pattern == "" || strings.HasPrefix(pattern, "!") || strings.ContainsAny(pattern, "*?") {
		return false
	}
	return strings.ToLower(knownhosts.Normalize(pattern)) == targetNormalized
}

func matchHashedHost(pattern, address string) bool {
	parts := strings.Split(pattern, "|")
	if len(parts) != 4 || parts[0] != "" || parts[1] != "1" {
		return false
	}
	salt, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expectedHash, err := base64.StdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}

	normalized := knownhosts.Normalize(address)
	candidates := []string{normalized}
	if lower := strings.ToLower(normalized); lower != normalized {
		candidates = append(candidates, lower)
	}
	if host, port, err := net.SplitHostPort(address); err == nil && port == "22" {
		candidates = append(candidates, "["+host+"]:22")
	}

	for _, candidate := range candidates {
		mac := hmac.New(sha1.New, salt)
		_, _ = mac.Write([]byte(candidate))
		if hmac.Equal(mac.Sum(nil), expectedHash) {
			return true
		}
	}
	return false
}

func writeFileAtomically(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".known_hosts-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	if err := tmp.Chmod(perm); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func ensureKnownHostsFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	return file.Close()
}
