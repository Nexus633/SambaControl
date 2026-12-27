package tests

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"path/filepath"
	"strconv"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/serverprofile"
	"SambaClient/internal/serversettings"
	"SambaClient/internal/sshclient"
	"golang.org/x/crypto/ssh"
)

func TestAppProfileSettingsAndLogPersistence(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())

	created, err := app.CreateServerProfile(serverprofile.Profile{
		Name:     "NAS",
		Host:     "nas.example.internal",
		Port:     22,
		Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}
	if created.ID == "" {
		t.Fatal("CreateServerProfile() returned an empty ID")
	}

	profiles, err := app.ListServerProfiles()
	if err != nil {
		t.Fatalf("ListServerProfiles() error = %v", err)
	}
	if len(profiles) != 1 || profiles[0].ID != created.ID || profiles[0].Name != "NAS" {
		t.Fatalf("profiles = %#v, want saved NAS profile", profiles)
	}

	saved, err := app.SaveServerSettings(created.ID, serversettings.Settings{
		ProfileID: created.ID,
		LogLines:  120,
	})
	if err != nil {
		t.Fatalf("SaveServerSettings() error = %v", err)
	}
	if saved.LogLines != 120 {
		t.Fatalf("saved settings = %#v, want 120 lines", saved)
	}
	reloaded, err := app.GetServerSettings(created.ID)
	if err != nil {
		t.Fatalf("GetServerSettings() error = %v", err)
	}
	if reloaded.LogLines != 120 {
		t.Fatalf("reloaded LogLines = %d, want 120", reloaded.LogLines)
	}

	if err := app.RecordAppEvent("info", "profile saved", created.ID); err != nil {
		t.Fatalf("RecordAppEvent() error = %v", err)
	}
	entries, err := app.GetAppLogs(10)
	if err != nil {
		t.Fatalf("GetAppLogs() error = %v", err)
	}
	found := false
	for _, entry := range entries {
		if entry.Message == "profile saved" {
			found = true
		}
	}
	if len(entries) == 0 || !found {
		t.Fatalf("app logs = %#v, want a profile saved entry", entries)
	}
	if err := app.ClearAppLogs(); err != nil {
		t.Fatalf("ClearAppLogs() error = %v", err)
	}
	entries, err = app.GetAppLogs(10)
	if err != nil {
		t.Fatalf("GetAppLogs() after clear error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("app logs after clear = %#v, want empty", entries)
	}
}

func TestAppConnectServerUnknownHostKeyPromptsTrustWithoutPanic(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	config := &ssh.ServerConfig{
		PasswordCallback: func(conn ssh.ConnMetadata, candidate []byte) (*ssh.Permissions, error) {
			if conn.User() == "test-user" && string(candidate) == "secret" {
				return nil, nil
			}
			return nil, ssh.ErrNoAuth
		},
	}
	config.AddHostKey(signer)
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go func() {
				defer conn.Close()
				srvConn, channels, requests, hsErr := ssh.NewServerConn(conn, config)
				if hsErr != nil {
					return
				}
				defer srvConn.Close()
				go ssh.DiscardRequests(requests)
				for ch := range channels {
					_ = ch.Reject(ssh.Prohibited, "unused")
				}
			}()
		}
	}()

	_, portText, _ := net.SplitHostPort(listener.Addr().String())
	port, _ := strconv.Atoi(portText)

	dataDir := t.TempDir()
	app := appcore.NewAppWithDataDir(dataDir)
	appcore.SetConnector(app, sshclient.NewConnector(filepath.Join(dataDir, "known_hosts")))

	profile := serverprofile.Profile{
		Name:     "Onboarding",
		Host:     "127.0.0.1",
		Port:     port,
		Username: "test-user",
	}
	created, err := app.CreateServerProfile(profile)
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}
	auth := sshclient.Auth{Method: sshclient.PasswordAuth, Password: "secret"}

	result, err := app.ConnectServer(created.ID, created, auth)
	if err != nil {
		t.Fatalf("first ConnectServer() error = %v", err)
	}
	if !result.RequiresTrust || result.Fingerprint == "" || result.PublicKey == "" {
		t.Fatalf("first ConnectServer() = %#v, want RequiresTrust with key details", result)
	}

	if err := app.TrustServerHostKey(created, result.PublicKey); err != nil {
		t.Fatalf("TrustServerHostKey() error = %v", err)
	}

	result, err = app.ConnectServer(created.ID, created, auth)
	if err != nil {
		t.Fatalf("second ConnectServer() error = %v", err)
	}
	if !result.Connected || result.RequiresTrust {
		t.Fatalf("second ConnectServer() = %#v, want Connected", result)
	}
	if err := app.DisconnectServer(created.ID); err != nil {
		t.Fatalf("DisconnectServer() error = %v", err)
	}
}
