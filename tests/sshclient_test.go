package tests

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"

	"SambaClient/internal/serverprofile"
	"SambaClient/internal/sshclient"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func TestSSHConnectionRequiresExplicitTrustBeforePasswordAuthentication(t *testing.T) {
	server := startSSHTestServer(t, "correct-password")
	knownHostsPath := filepath.Join(t.TempDir(), ".ssh", "known_hosts")
	connector := sshclient.NewConnector(knownHostsPath)
	profile := serverProfileForTest(server)
	auth := sshclient.Auth{Method: sshclient.PasswordAuth, Password: "correct-password"}

	result, client, err := connector.Connect(context.Background(), profile, auth)
	if err != nil {
		t.Fatalf("Connect() error = %v, want host-key confirmation result", err)
	}
	if client != nil {
		t.Fatal("Connect() client is non-nil before host-key trust")
	}
	if !result.RequiresTrust || result.Fingerprint == "" || result.PublicKey == "" {
		t.Fatalf("Connect() result = %#v, want untrusted host key details", result)
	}
	if got := server.passwordAttempts.Load(); got != 0 {
		t.Fatalf("password authentication attempts before trust = %d, want 0", got)
	}

	if err := connector.TrustHostKey(profile, result.PublicKey); err != nil {
		t.Fatalf("TrustHostKey() error = %v", err)
	}

	result, client, err = connector.Connect(context.Background(), profile, auth)
	if err != nil {
		t.Fatalf("Connect() after trust error = %v", err)
	}
	if client == nil || !result.Connected || result.RequiresTrust {
		t.Fatalf("Connect() after trust = (%#v, %v), want established SSH session", result, client)
	}
	if got := server.passwordAttempts.Load(); got != 1 {
		t.Fatalf("password authentication attempts after trust = %d, want 1", got)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}

	result, client, err = connector.Connect(context.Background(), profile, sshclient.Auth{
		Method: sshclient.PasswordAuth, Password: "wrong-password",
	})
	if err == nil || client != nil || result.Connected {
		t.Fatalf("Connect() with wrong password = (%#v, %v, %v), want authentication error", result, client, err)
	}
	if got := server.passwordAttempts.Load(); got != 2 {
		t.Fatalf("password authentication attempts after wrong password = %d, want 2", got)
	}
}

func TestSSHConnectionAcceptsPrivateKeyAfterHostTrust(t *testing.T) {
	privateKeyPath, signer := writePrivateKeyFile(t, "unlock-private-key")
	server := startSSHTestServer(t, "", signer.PublicKey())
	connector := sshclient.NewConnector(filepath.Join(t.TempDir(), "known_hosts"))
	profile := serverProfileForTest(server)
	auth := sshclient.Auth{
		Method: sshclient.PrivateKeyAuth, PrivateKeyPath: privateKeyPath, PrivateKeyPassphrase: "unlock-private-key",
	}

	result, client, err := connector.Connect(context.Background(), profile, auth)
	if err != nil {
		t.Fatalf("first Connect() error = %v", err)
	}
	if !result.RequiresTrust || client != nil {
		t.Fatalf("first Connect() = (%#v, %v), want host-key confirmation", result, client)
	}
	if got := server.publicKeyAttempts.Load(); got != 0 {
		t.Fatalf("public-key authentication attempts before trust = %d, want 0", got)
	}
	if err := connector.TrustHostKey(profile, result.PublicKey); err != nil {
		t.Fatalf("TrustHostKey() error = %v", err)
	}

	result, client, err = connector.Connect(context.Background(), profile, auth)
	if err != nil {
		t.Fatalf("Connect() with trusted host and private key error = %v", err)
	}
	if client == nil || !result.Connected {
		t.Fatalf("private-key Connect() = (%#v, %v), want established SSH session", result, client)
	}
	if got := server.publicKeyAttempts.Load(); got != 1 {
		t.Fatalf("public-key authentication attempts after trust = %d, want 1", got)
	}
	_ = client.Close()
}

func TestSSHConnectionRejectsChangedKnownHostKey(t *testing.T) {
	server := startSSHTestServer(t, "correct-password")
	knownHostsPath := filepath.Join(t.TempDir(), "known_hosts")
	otherSigner := generateSSHSigner(t)
	profile := serverProfileForTest(server)
	address := net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
	line := knownhosts.Line([]string{address}, otherSigner.PublicKey()) + "\n"
	if err := os.WriteFile(knownHostsPath, []byte(line), 0o600); err != nil {
		t.Fatalf("write known_hosts: %v", err)
	}

	connector := sshclient.NewConnector(knownHostsPath)
	result, client, err := connector.Connect(context.Background(), profile, sshclient.Auth{
		Method: sshclient.PasswordAuth, Password: "correct-password",
	})
	if err == nil {
		t.Fatalf("Connect() = (%#v, %v, nil), want changed host key rejected", result, client)
	}
	if !errors.Is(err, sshclient.ErrHostKeyChanged) {
		t.Fatalf("Connect() error = %v, want ErrHostKeyChanged", err)
	}
	if result.RequiresTrust || client != nil {
		t.Fatalf("changed key result = (%#v, %v), want no pending trust or client", result, client)
	}
	if !result.HostKeyChanged || result.Fingerprint == "" || result.PublicKey == "" || len(result.PreviousFingerprints) != 1 {
		t.Fatalf("changed key result = %#v, want HostKeyChanged details with previous fingerprint", result)
	}
	if got := server.passwordAttempts.Load(); got != 0 {
		t.Fatalf("password authentication attempts for changed key = %d, want 0", got)
	}
}

type sshTestServer struct {
	listener          net.Listener
	signer            ssh.Signer
	passwordAttempts  atomic.Int32
	publicKeyAttempts atomic.Int32
}

func startSSHTestServer(t *testing.T, password string, authorizedKeys ...ssh.PublicKey) *sshTestServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	server := &sshTestServer{listener: listener, signer: generateSSHSigner(t)}
	config := &ssh.ServerConfig{PasswordCallback: func(conn ssh.ConnMetadata, candidate []byte) (*ssh.Permissions, error) {
		server.passwordAttempts.Add(1)
		if conn.User() != "test-user" || string(candidate) != password {
			return nil, ssh.ErrNoAuth
		}
		return nil, nil
	}}
	if len(authorizedKeys) > 0 {
		config.PublicKeyCallback = func(conn ssh.ConnMetadata, candidate ssh.PublicKey) (*ssh.Permissions, error) {
			server.publicKeyAttempts.Add(1)
			if conn.User() != "test-user" {
				return nil, ssh.ErrNoAuth
			}
			for _, authorizedKey := range authorizedKeys {
				if bytes.Equal(candidate.Marshal(), authorizedKey.Marshal()) {
					return nil, nil
				}
			}
			return nil, ssh.ErrNoAuth
		}
	}
	config.AddHostKey(server.signer)
	go func() {
		for {
			connection, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go func() {
				defer connection.Close()
				serverConnection, channels, requests, handshakeErr := ssh.NewServerConn(connection, config)
				if handshakeErr != nil {
					return
				}
				defer serverConnection.Close()
				go ssh.DiscardRequests(requests)
				for channel := range channels {
					_ = channel.Reject(ssh.Prohibited, "test server does not open channels")
				}
			}()
		}
	}()
	t.Cleanup(func() { _ = listener.Close() })
	return server
}

func serverProfileForTest(server *sshTestServer) serverprofile.Profile {
	_, portText, _ := net.SplitHostPort(server.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	return serverprofile.Profile{
		Name: "Test SSH server", Host: "127.0.0.1", Port: port, Username: "test-user",
	}
}

func writePrivateKeyFile(t *testing.T, passphrase string) (string, ssh.Signer) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate Ed25519 key: %v", err)
	}
	keyBlock, err := ssh.MarshalPrivateKeyWithPassphrase(privateKey, "test", []byte(passphrase))
	if err != nil {
		t.Fatalf("encode private key: %v", err)
	}
	path := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(path, pem.EncodeToMemory(keyBlock), 0o600); err != nil {
		t.Fatalf("write private key file: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		t.Fatalf("create SSH signer: %v", err)
	}
	return path, signer
}

func generateSSHSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate Ed25519 key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		t.Fatalf("create SSH signer: %v", err)
	}
	return signer
}
