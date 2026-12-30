package tests

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"SambaClient/internal/appcore"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/sshclient"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

func newInMemoryAgentKeyring(t *testing.T, comment string) (agent.Agent, ssh.PublicKey) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate Ed25519 key: %v", err)
	}
	keyring := agent.NewKeyring()
	if err := keyring.Add(agent.AddedKey{
		PrivateKey: privateKey,
		Comment:    comment,
	}); err != nil {
		t.Fatalf("add key to agent keyring: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		t.Fatalf("create SSH signer: %v", err)
	}
	return keyring, signer.PublicKey()
}

func dialInMemoryAgent(t *testing.T, ag agent.Agent, source string) func() (io.ReadWriteCloser, string, error) {
	t.Helper()
	return func() (io.ReadWriteCloser, string, error) {
		clientConn, serverConn := net.Pipe()
		go func() {
			defer serverConn.Close()
			_ = agent.ServeAgent(ag, serverConn)
		}()
		return clientConn, source, nil
	}
}

func TestSSHConnectionAcceptsAgentAfterHostTrust(t *testing.T) {
	keyring, pubKey := newInMemoryAgentKeyring(t, "workstation-ed25519")
	server := startSSHTestServer(t, "", pubKey)
	connector := sshclient.NewConnector(filepath.Join(t.TempDir(), "known_hosts"))
	connector.SetAgentDialerForTest(dialInMemoryAgent(t, keyring, "openssh"))

	profile := serverProfileForTest(server)
	auth := sshclient.Auth{Method: sshclient.AgentAuth}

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
		t.Fatalf("Connect() with trusted host and agent error = %v", err)
	}
	if client == nil || !result.Connected {
		t.Fatalf("agent Connect() = (%#v, %v), want established SSH session", result, client)
	}
	if got := server.publicKeyAttempts.Load(); got != 1 {
		t.Fatalf("public-key authentication attempts after trust = %d, want 1", got)
	}
	_ = client.Close()
}

func TestSSHAgentReturnsNoKeysWhenKeyringEmpty(t *testing.T) {
	server := startSSHTestServer(t, "")
	connector := sshclient.NewConnector(filepath.Join(t.TempDir(), "known_hosts"))
	connector.SetAgentDialerForTest(dialInMemoryAgent(t, agent.NewKeyring(), "openssh"))

	_, _, err := connector.Connect(context.Background(), serverProfileForTest(server), sshclient.Auth{
		Method: sshclient.AgentAuth,
	})
	if !errors.Is(err, sshclient.ErrAgentNoKeys) {
		t.Fatalf("Connect() error = %v, want ErrAgentNoKeys", err)
	}
}

func TestSSHAgentReturnsUnavailableWhenDialFails(t *testing.T) {
	server := startSSHTestServer(t, "")
	connector := sshclient.NewConnector(filepath.Join(t.TempDir(), "known_hosts"))
	connector.SetAgentDialerForTest(func() (io.ReadWriteCloser, string, error) {
		return nil, "", errors.New("agent not running")
	})

	_, _, err := connector.Connect(context.Background(), serverProfileForTest(server), sshclient.Auth{
		Method: sshclient.AgentAuth,
	})
	if !errors.Is(err, sshclient.ErrAgentUnavailable) {
		t.Fatalf("Connect() error = %v, want ErrAgentUnavailable", err)
	}
}

func TestConnectorAgentStatusReportsKeysAndUnavailable(t *testing.T) {
	keyring, pubKey := newInMemoryAgentKeyring(t, "laptop-key")
	connector := sshclient.NewConnector(filepath.Join(t.TempDir(), "known_hosts"))
	connector.SetAgentDialerForTest(dialInMemoryAgent(t, keyring, "pageant"))

	status := connector.AgentStatus()
	if !status.Available || status.Source != "pageant" || status.KeyCount != 1 || len(status.Keys) != 1 {
		t.Fatalf("AgentStatus() = %#v, want 1 key from pageant", status)
	}
	if status.Keys[0].Comment != "laptop-key" {
		t.Fatalf("Key comment = %q, want laptop-key", status.Keys[0].Comment)
	}
	wantFP := ssh.FingerprintSHA256(pubKey)
	if status.Keys[0].Fingerprint != wantFP || !strings.HasPrefix(status.Keys[0].Fingerprint, "SHA256:") {
		t.Fatalf("Key fingerprint = %q, want %q", status.Keys[0].Fingerprint, wantFP)
	}

	connector.SetAgentDialerForTest(func() (io.ReadWriteCloser, string, error) {
		return nil, "", errors.New("offline")
	})
	unavailable := connector.AgentStatus()
	if unavailable.Available || unavailable.KeyCount != 0 || unavailable.Keys == nil || len(unavailable.Keys) != 0 {
		t.Fatalf("unavailable AgentStatus() = %#v, want empty non-nil Keys", unavailable)
	}
}

func TestPageantConnFramingAndValidation(t *testing.T) {
	keyring, pubKey := newInMemoryAgentKeyring(t, "pageant-test")
	query := func(request []byte) ([]byte, error) {
		clientConn, serverConn := net.Pipe()
		defer clientConn.Close()
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer serverConn.Close()
			_ = agent.ServeAgent(keyring, serverConn)
		}()
		if _, err := clientConn.Write(request); err != nil {
			return nil, err
		}
		var header [4]byte
		if _, err := io.ReadFull(clientConn, header[:]); err != nil {
			return nil, err
		}
		n := binary.BigEndian.Uint32(header[:])
		reply := make([]byte, 4+n)
		copy(reply[:4], header[:])
		if _, err := io.ReadFull(clientConn, reply[4:]); err != nil {
			return nil, err
		}
		_ = clientConn.Close()
		<-done
		return reply, nil
	}

	conn := sshclient.NewPageantConn(query)
	client := agent.NewClient(conn)
	keys, err := client.List()
	if err != nil || len(keys) != 1 {
		t.Fatalf("agent.List() = (%d keys, %v), want 1 key", len(keys), err)
	}
	if !bytes.Equal(keys[0].Marshal(), pubKey.Marshal()) {
		t.Fatal("agent.List() returned unexpected public key")
	}
	sig, err := client.Sign(keys[0], []byte("hello-pageant"))
	if err != nil || sig == nil {
		t.Fatalf("agent.Sign() = (%v, %v), want signature", sig, err)
	}

	// Oversized request (>8192 bytes) must be rejected.
	oversized := make([]byte, 8)
	binary.BigEndian.PutUint32(oversized[:4], 8192)
	if _, err := conn.Write(oversized); err == nil {
		t.Fatal("Write(oversized) error = nil, want size limit error")
	}

	// Truncated reply must be rejected.
	badConn := sshclient.NewPageantConn(func([]byte) ([]byte, error) {
		return []byte{0, 0, 0, 10, 1, 2}, nil
	})
	if _, err := badConn.Write([]byte{0, 0, 0, 1, 11}); err == nil {
		t.Fatal("Write(truncated reply) error = nil, want length mismatch error")
	}

	// Closing must unblock/reject subsequent Read and Write.
	if err := conn.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if _, err := conn.Write([]byte{0, 0, 0, 1, 11}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("Write after Close error = %v, want io.ErrClosedPipe", err)
	}
	var buf [8]byte
	if _, err := conn.Read(buf[:]); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("Read after Close error = %v, want io.ErrClosedPipe", err)
	}
}

func TestProfileUseSSHAgentAndQuickMountIntegration(t *testing.T) {
	raw := []byte(`{"id":"p1","name":"Legacy","host":"10.0.0.5","port":22,"username":"admin"}`)
	var legacy serverprofile.Profile
	if err := json.Unmarshal(raw, &legacy); err != nil {
		t.Fatalf("Unmarshal legacy profile: %v", err)
	}
	if legacy.UseSSHAgent {
		t.Fatal("legacy profile UseSSHAgent = true, want false")
	}

	profile := serverprofile.Profile{
		ID:          "p2",
		Name:        "Agent NAS",
		Host:        "127.0.0.1",
		Port:        22,
		Username:    "test-user",
		UseSSHAgent: true,
	}
	encoded, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("Marshal profile: %v", err)
	}
	var decoded serverprofile.Profile
	if err := json.Unmarshal(encoded, &decoded); err != nil || !decoded.UseSSHAgent {
		t.Fatalf("round-trip decoded = (%+v, %v), want UseSSHAgent=true", decoded, err)
	}

	// Verify App.GetSSHAgentStatus and QuickMount with UseSSHAgent=true.
	keyring, _ := newInMemoryAgentKeyring(t, "qm-agent")
	var agentDialCalled atomic.Bool
	connector := sshclient.NewConnector(filepath.Join(t.TempDir(), "known_hosts"))
	connector.SetAgentDialerForTest(func() (io.ReadWriteCloser, string, error) {
		agentDialCalled.Store(true)
		return dialInMemoryAgent(t, keyring, "openssh")()
	})

	app := appcore.NewAppWithDataDir(t.TempDir())
	appcore.SetConnector(app, connector)

	status := app.GetSSHAgentStatus()
	if !status.Available || status.Source != "openssh" || status.KeyCount != 1 {
		t.Fatalf("App.GetSSHAgentStatus() = %+v, want available openssh with 1 key", status)
	}

	server := startSSHTestServer(t, "")
	p := serverProfileForTest(server)
	p.UseSSHAgent = true
	saved, err := app.CreateServerProfile(p)
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}

	agentDialCalled.Store(false)
	res, err := app.LoadQuickMountServerShares(appcore.QuickMountConnectRequest{
		ProfileID: saved.ID,
	})
	if err != nil {
		t.Fatalf("LoadQuickMountServerShares() error = %v", err)
	}
	if !agentDialCalled.Load() {
		t.Fatal("LoadQuickMountServerShares did not attempt SSH agent authentication")
	}
	if !res.RequiresTrust {
		t.Fatalf("LoadQuickMountServerShares() = %+v, want RequiresTrust=true before host trust", res)
	}
}

type syncSerializedConn struct {
	io.ReadWriteCloser
	mu sync.Mutex
}

func (c *syncSerializedConn) Read(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ReadWriteCloser.Read(p)
}

func (c *syncSerializedConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ReadWriteCloser.Write(p)
}

func TestSSHAgentDoesNotDeadlockOnSynchronousSerializedPipe(t *testing.T) {
	keyring, pubKey := newInMemoryAgentKeyring(t, "sync-pipe-key")
	server := startSSHTestServer(t, "", pubKey)
	connector := sshclient.NewConnector(filepath.Join(t.TempDir(), "known_hosts"))
	connector.SetAgentDialerForTest(func() (io.ReadWriteCloser, string, error) {
		conn, source, err := dialInMemoryAgent(t, keyring, "openssh")()
		if err != nil {
			return nil, "", err
		}
		return &syncSerializedConn{ReadWriteCloser: conn}, source, nil
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		status := connector.AgentStatus()
		if !status.Available || status.Source != "openssh" || status.KeyCount != 1 {
			t.Errorf("AgentStatus() = %+v, want 1 key from openssh", status)
			return
		}
		profile := serverProfileForTest(server)
		res, _, err := connector.Connect(context.Background(), profile, sshclient.Auth{Method: sshclient.AgentAuth})
		if err != nil || !res.RequiresTrust {
			t.Errorf("first Connect() = (%+v, %v), want RequiresTrust", res, err)
			return
		}
		if err := connector.TrustHostKey(profile, res.PublicKey); err != nil {
			t.Errorf("TrustHostKey() error = %v", err)
			return
		}
		res, client, err := connector.Connect(context.Background(), profile, sshclient.Auth{Method: sshclient.AgentAuth})
		if err != nil || client == nil || !res.Connected {
			t.Errorf("second Connect() = (%+v, %v, %v), want Connected", res, client, err)
			return
		}
		_ = client.Close()
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SSH agent operation deadlocked on synchronous serialized pipe")
	}
}
