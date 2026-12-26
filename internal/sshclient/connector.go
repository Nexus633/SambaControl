package sshclient

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"SambaClient/internal/serverprofile"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// AuthMethod identifies an ephemeral SSH authentication method.
type AuthMethod string

const (
	PasswordAuth   AuthMethod = "password"
	PrivateKeyAuth AuthMethod = "private-key"
)

// Auth is passed only for a connection attempt and is never persisted.
type Auth struct {
	Method               AuthMethod `json:"method"`
	Password             string     `json:"password,omitempty"`
	PrivateKeyPath       string     `json:"privateKeyPath,omitempty"`
	PrivateKeyPassphrase string     `json:"privateKeyPassphrase,omitempty"`
}

// ConnectResult describes either a completed handshake, a host key awaiting
// explicit trust, or a private key that needs a passphrase.
type ConnectResult struct {
	Connected          bool   `json:"connected"`
	RequiresTrust      bool   `json:"requiresTrust"`
	RequiresPassphrase bool   `json:"requiresPassphrase"`
	Fingerprint        string `json:"fingerprint,omitempty"`
	PublicKey          string `json:"publicKey,omitempty"`
}

var ErrPassphraseRequired = errors.New("SSH private key requires a passphrase")

// Connector establishes SSH sessions with strict known_hosts verification.
type Connector struct {
	knownHostsPath string
	dialTimeout    time.Duration
	trustMu        sync.Mutex
}

// NewConnector creates a connector using the supplied OpenSSH known_hosts file.
func NewConnector(knownHostsPath string) *Connector {
	return &Connector{knownHostsPath: knownHostsPath, dialTimeout: 8 * time.Second}
}

// DefaultKnownHostsPath returns the current user's OpenSSH known_hosts path.
func DefaultKnownHostsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find current user's home directory: %w", err)
	}
	if strings.TrimSpace(home) == "" {
		return "", fmt.Errorf("current user's home directory is unavailable")
	}
	return filepath.Join(home, ".ssh", "known_hosts"), nil
}

// Connect dials the configured host. Unknown keys are returned for explicit user confirmation,
// and no authentication is attempted until the key has been trusted and Connect is retried.
func (c *Connector) Connect(ctx context.Context, profile serverprofile.Profile, auth Auth) (ConnectResult, *ssh.Client, error) {
	if err := profile.Validate(); err != nil {
		return ConnectResult{}, nil, err
	}
	authMethods, err := auth.methods()
	if err != nil {
		return ConnectResult{}, nil, err
	}
	if c.knownHostsPath == "" {
		return ConnectResult{}, nil, fmt.Errorf("known_hosts path is not configured")
	}
	if err := ensureKnownHostsFile(c.knownHostsPath); err != nil {
		return ConnectResult{}, nil, fmt.Errorf("prepare SSH host-key file: %w", err)
	}

	knownHostCallback, err := knownhosts.New(c.knownHostsPath)
	if err != nil {
		return ConnectResult{}, nil, fmt.Errorf("read SSH host-key file: %w", err)
	}

	address := net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
	var pendingKey *ssh.PublicKey
	config := &ssh.ClientConfig{
		User: profile.Username,
		Auth: authMethods,
		HostKeyCallback: func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			verifyErr := knownHostCallback(hostname, remote, key)
			if verifyErr == nil {
				return nil
			}
			var keyErr *knownhosts.KeyError
			if errors.As(verifyErr, &keyErr) && len(keyErr.Want) == 0 {
				pendingKey = &key
			}
			return verifyErr
		},
		Timeout: c.dialTimeout,
	}

	dialer := net.Dialer{Timeout: c.dialTimeout}
	connection, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return ConnectResult{}, nil, fmt.Errorf("SSH connection to %s failed: %w", address, err)
	}
	deadline := time.Now().Add(c.dialTimeout)
	if contextDeadline, ok := ctx.Deadline(); ok && contextDeadline.Before(deadline) {
		deadline = contextDeadline
	}
	if err := connection.SetDeadline(deadline); err != nil {
		_ = connection.Close()
		return ConnectResult{}, nil, fmt.Errorf("set SSH handshake deadline: %w", err)
	}

	clientConnection, channels, requests, err := ssh.NewClientConn(connection, address, config)
	if err != nil {
		_ = connection.Close()
		if pendingKey != nil {
			key := *pendingKey
			return ConnectResult{
				RequiresTrust: true,
				Fingerprint:   ssh.FingerprintSHA256(key),
				PublicKey:     base64.StdEncoding.EncodeToString(key.Marshal()),
			}, nil, nil
		}
		if strings.Contains(strings.ToLower(err.Error()), "knownhosts") || strings.Contains(strings.ToLower(err.Error()), "host key") {
			return ConnectResult{}, nil, fmt.Errorf("SSH host key does not match known_hosts; verify the server identity before changing trusted keys")
		}
		return ConnectResult{}, nil, fmt.Errorf("SSH handshake failed: %w", err)
	}
	if err := connection.SetDeadline(time.Time{}); err != nil {
		_ = clientConnection.Close()
		return ConnectResult{}, nil, fmt.Errorf("clear SSH handshake deadline: %w", err)
	}

	client := ssh.NewClient(clientConnection, channels, requests)
	return ConnectResult{Connected: true}, client, nil
}

// TrustHostKey writes a user-confirmed public host key to known_hosts for this exact host and port.
func (c *Connector) TrustHostKey(profile serverprofile.Profile, encodedPublicKey string) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	if len(encodedPublicKey) > 16*1024 {
		return fmt.Errorf("server public key is too large")
	}
	publicKeyBytes, err := base64.StdEncoding.DecodeString(encodedPublicKey)
	if err != nil {
		return fmt.Errorf("server public key is invalid")
	}
	publicKey, err := ssh.ParsePublicKey(publicKeyBytes)
	if err != nil {
		return fmt.Errorf("server public key is invalid")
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

func (a Auth) methods() ([]ssh.AuthMethod, error) {
	switch a.Method {
	case PasswordAuth:
		if a.Password == "" {
			return nil, fmt.Errorf("SSH password is required")
		}
		return []ssh.AuthMethod{ssh.Password(a.Password)}, nil
	case PrivateKeyAuth:
		if strings.TrimSpace(a.PrivateKeyPath) == "" {
			return nil, fmt.Errorf("private key file path is required")
		}
		keyBytes, err := os.ReadFile(a.PrivateKeyPath)
		if err != nil {
			return nil, fmt.Errorf("read private key file: %w", err)
		}
		var signer ssh.Signer
		if a.PrivateKeyPassphrase == "" {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		} else {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(a.PrivateKeyPassphrase))
		}
		if err != nil {
			var missing *ssh.PassphraseMissingError
			if errors.As(err, &missing) {
				return nil, ErrPassphraseRequired
			}
			return nil, fmt.Errorf("private key could not be loaded; check the file and passphrase")
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	default:
		return nil, fmt.Errorf("unsupported SSH authentication method")
	}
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
