package tests

import (
	"context"
	"encoding/base64"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/sshclient"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func TestSSHReplaceHostKeyReplacesPlainAndHashedEntriesAndPreservesOtherHosts(t *testing.T) {
	server := startSSHTestServer(t, "correct-password")
	profile := serverProfileForTest(server)
	address := net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
	normalized := knownhosts.Normalize(address)

	oldSigner := generateSSHSigner(t)
	otherSigner := generateSSHSigner(t)
	caSigner := generateSSHSigner(t)

	initial := strings.Join([]string{
		"# comment line",
		knownhosts.Line([]string{address}, oldSigner.PublicKey()),
		knownhosts.Line([]string{address, "other.example.internal"}, oldSigner.PublicKey()),
		knownhosts.Line([]string{knownhosts.HashHostname(normalized)}, oldSigner.PublicKey()),
		knownhosts.Line([]string{"unrelated.example.internal"}, otherSigner.PublicKey()),
		"@cert-authority *.example.internal " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(caSigner.PublicKey()))),
	}, "\n") + "\n"

	knownHostsPath := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(knownHostsPath, []byte(initial), 0o600); err != nil {
		t.Fatalf("write known_hosts: %v", err)
	}

	connector := sshclient.NewConnector(knownHostsPath)
	auth := sshclient.Auth{Method: sshclient.PasswordAuth, Password: "correct-password"}
	result, client, err := connector.Connect(context.Background(), profile, auth)
	if err == nil || client != nil || !result.HostKeyChanged || result.PublicKey == "" {
		t.Fatalf("Connect() = (%#v, %v, %v), want HostKeyChanged result", result, client, err)
	}

	if err := connector.ReplaceHostKey(profile, result.PublicKey); err != nil {
		t.Fatalf("ReplaceHostKey() error = %v", err)
	}

	updatedBytes, err := os.ReadFile(knownHostsPath)
	if err != nil {
		t.Fatalf("read updated known_hosts: %v", err)
	}
	updated := string(updatedBytes)
	if !strings.Contains(updated, "# comment line") {
		t.Fatal("ReplaceHostKey() dropped comment line")
	}
	if !strings.Contains(updated, "other.example.internal") {
		t.Fatal("ReplaceHostKey() dropped unrelated host from comma-separated line")
	}
	if !strings.Contains(updated, "unrelated.example.internal") {
		t.Fatal("ReplaceHostKey() dropped unrelated host entry")
	}
	if !strings.Contains(updated, "@cert-authority *.example.internal") {
		t.Fatal("ReplaceHostKey() dropped @cert-authority line")
	}
	if strings.Contains(updated, "|1|") {
		t.Fatal("ReplaceHostKey() left stale hashed entry for replaced host")
	}

	// Reconnecting with the new server key must now succeed.
	result, client, err = connector.Connect(context.Background(), profile, auth)
	if err != nil || client == nil || !result.Connected {
		t.Fatalf("Connect() after ReplaceHostKey = (%#v, %v, %v), want connected session", result, client, err)
	}
	_ = client.Close()

	// The old key must no longer be accepted for this host.
	cb, err := knownhosts.New(knownHostsPath)
	if err != nil {
		t.Fatalf("knownhosts.New() error = %v", err)
	}
	if verifyErr := cb(address, &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: profile.Port}, oldSigner.PublicKey()); verifyErr == nil {
		t.Fatal("old host key was still accepted after ReplaceHostKey()")
	}
}

func TestSSHConnectionAndReplaceRejectRevokedHostKey(t *testing.T) {
	server := startSSHTestServer(t, "correct-password")
	profile := serverProfileForTest(server)
	knownHostsPath := filepath.Join(t.TempDir(), "known_hosts")

	revokedLine := "@revoked * " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(server.signer.PublicKey()))) + "\n"
	if err := os.WriteFile(knownHostsPath, []byte(revokedLine), 0o600); err != nil {
		t.Fatalf("write known_hosts: %v", err)
	}

	connector := sshclient.NewConnector(knownHostsPath)
	result, client, err := connector.Connect(context.Background(), profile, sshclient.Auth{
		Method: sshclient.PasswordAuth, Password: "correct-password",
	})
	if err == nil || client != nil || result.HostKeyChanged || result.RequiresTrust {
		t.Fatalf("Connect() with revoked key = (%#v, %v, %v), want hard rejection", result, client, err)
	}
	if got := server.passwordAttempts.Load(); got != 0 {
		t.Fatalf("password attempts with revoked key = %d, want 0", got)
	}

	encoded := base64.StdEncoding.EncodeToString(server.signer.PublicKey().Marshal())
	if err := connector.ReplaceHostKey(profile, encoded); err == nil {
		t.Fatal("ReplaceHostKey() succeeded for a @revoked host key, want error")
	}
}

func TestAppConnectServerChangedHostKeyAllowsExplicitReplacement(t *testing.T) {
	server := startSSHTestServer(t, "correct-password")
	dataDir := t.TempDir()
	app := appcore.NewAppWithDataDir(dataDir)
	knownHostsPath := filepath.Join(dataDir, "known_hosts")
	appcore.SetConnector(app, sshclient.NewConnector(knownHostsPath))

	created, err := app.CreateServerProfile(serverProfileForTest(server))
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}

	oldSigner := generateSSHSigner(t)
	address := net.JoinHostPort(created.Host, strconv.Itoa(created.Port))
	if err := os.WriteFile(knownHostsPath, []byte(knownhosts.Line([]string{address}, oldSigner.PublicKey())+"\n"), 0o600); err != nil {
		t.Fatalf("write known_hosts: %v", err)
	}

	auth := sshclient.Auth{Method: sshclient.PasswordAuth, Password: "correct-password"}
	result, err := app.ConnectServer(created.ID, created, auth)
	if err != nil {
		t.Fatalf("ConnectServer() error = %v, want HostKeyChanged result without error", err)
	}
	if !result.HostKeyChanged || result.Fingerprint == "" || result.PublicKey == "" || len(result.PreviousFingerprints) != 1 {
		t.Fatalf("ConnectServer() result = %#v, want HostKeyChanged details", result)
	}

	if err := app.ReplaceServerHostKey(created, result.PublicKey); err != nil {
		t.Fatalf("ReplaceServerHostKey() error = %v", err)
	}

	result, err = app.ConnectServer(created.ID, created, auth)
	if err != nil || !result.Connected {
		t.Fatalf("ConnectServer() after ReplaceServerHostKey = (%#v, %v), want connected", result, err)
	}
	if err := app.DisconnectServer(created.ID); err != nil {
		t.Fatalf("DisconnectServer() error = %v", err)
	}
}
