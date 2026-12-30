package sshclient

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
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
	AgentAuth      AuthMethod = "ssh-agent"
)

// Auth is passed only for a connection attempt and is never persisted.
type Auth struct {
	Method               AuthMethod `json:"method"`
	Password             string     `json:"password,omitempty"`
	PrivateKeyPath       string     `json:"privateKeyPath,omitempty"`
	PrivateKeyPassphrase string     `json:"privateKeyPassphrase,omitempty"`
}

// ConnectResult describes either a completed handshake, a host key awaiting
// explicit trust or replacement, or a private key that needs a passphrase.
type ConnectResult struct {
	Connected            bool     `json:"connected"`
	RequiresTrust        bool     `json:"requiresTrust"`
	HostKeyChanged       bool     `json:"hostKeyChanged,omitempty"`
	RequiresPassphrase   bool     `json:"requiresPassphrase"`
	Fingerprint          string   `json:"fingerprint,omitempty"`
	PreviousFingerprints []string `json:"previousFingerprints,omitempty"`
	PublicKey            string   `json:"publicKey,omitempty"`
}

var (
	ErrPassphraseRequired = errors.New("SSH private key requires a passphrase")
	ErrHostKeyChanged     = errors.New("SSH host key does not match known_hosts; verify the server identity before changing trusted keys")
)

// Connector establishes SSH sessions with strict known_hosts verification.
type Connector struct {
	knownHostsPath string
	dialTimeout    time.Duration
	trustMu        sync.Mutex

	agentCandidates []agentCandidate
	agentDialer     func() (io.ReadWriteCloser, string, error)
}

// SetAgentDialerForTest injects an agent source so tests can use an in-memory
// agent without touching the SSH agent of the host machine.
func (c *Connector) SetAgentDialerForTest(dialer func() (io.ReadWriteCloser, string, error)) {
	c.agentDialer = dialer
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
	authMethods, cleanupAuth, err := c.authMethods(auth)
	if err != nil {
		return ConnectResult{}, nil, err
	}
	if cleanupAuth != nil {
		defer cleanupAuth()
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
	var hostKeyChanged bool
	var previousFingerprints []string
	config := &ssh.ClientConfig{
		User: profile.Username,
		Auth: authMethods,
		HostKeyCallback: func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			verifyErr := knownHostCallback(hostname, remote, key)
			if verifyErr == nil {
				return nil
			}
			var keyErr *knownhosts.KeyError
			if errors.As(verifyErr, &keyErr) {
				pendingKey = &key
				if len(keyErr.Want) > 0 {
					hostKeyChanged = true
					previousFingerprints = uniqueFingerprints(keyErr.Want)
				}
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
			fingerprint := ssh.FingerprintSHA256(key)
			encodedKey := base64.StdEncoding.EncodeToString(key.Marshal())
			if hostKeyChanged {
				return ConnectResult{
					HostKeyChanged:       true,
					Fingerprint:          fingerprint,
					PreviousFingerprints: previousFingerprints,
					PublicKey:            encodedKey,
				}, nil, ErrHostKeyChanged
			}
			return ConnectResult{
				RequiresTrust: true,
				Fingerprint:   fingerprint,
				PublicKey:     encodedKey,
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

func uniqueFingerprints(want []knownhosts.KnownKey) []string {
	seen := make(map[string]struct{}, len(want))
	fingerprints := make([]string, 0, len(want))
	for _, entry := range want {
		fp := ssh.FingerprintSHA256(entry.Key)
		if _, ok := seen[fp]; ok {
			continue
		}
		seen[fp] = struct{}{}
		fingerprints = append(fingerprints, fp)
	}
	return fingerprints
}

// authMethods builds the authentication methods for one attempt and a cleanup that
// releases agent-backed resources once the handshake has finished.
func (c *Connector) authMethods(auth Auth) ([]ssh.AuthMethod, func(), error) {
	switch auth.Method {
	case AgentAuth:
		ag, conn, err := c.openAgentForAuth()
		if err != nil {
			return nil, nil, err
		}
		cleanup := func() {
			_ = conn.Close()
		}
		return []ssh.AuthMethod{ssh.PublicKeysCallback(ag.Signers)}, cleanup, nil
	case PasswordAuth:
		if auth.Password == "" {
			return nil, nil, fmt.Errorf("SSH password is required")
		}
		return []ssh.AuthMethod{ssh.Password(auth.Password)}, nil, nil
	case PrivateKeyAuth:
		if strings.TrimSpace(auth.PrivateKeyPath) == "" {
			return nil, nil, fmt.Errorf("private key file path is required")
		}
		keyBytes, err := os.ReadFile(auth.PrivateKeyPath)
		if err != nil {
			return nil, nil, fmt.Errorf("read private key file: %w", err)
		}
		var signer ssh.Signer
		if auth.PrivateKeyPassphrase == "" {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		} else {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(auth.PrivateKeyPassphrase))
		}
		if err != nil {
			var missing *ssh.PassphraseMissingError
			if errors.As(err, &missing) {
				return nil, nil, ErrPassphraseRequired
			}
			return nil, nil, fmt.Errorf("private key could not be loaded; check the file and passphrase")
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil, nil
	default:
		return nil, nil, fmt.Errorf("unsupported SSH authentication method")
	}
}
