package tests

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/credential"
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

func TestAppDeleteServerProfileCleansUpSettingsAndCredentials(t *testing.T) {
	dataDir := t.TempDir()
	app := appcore.NewAppWithDataDir(dataDir)

	p1, err := app.CreateServerProfile(serverprofile.Profile{
		Name: "Server 1", Host: "s1.example.internal", Port: 22, Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile(p1) error = %v", err)
	}
	p2, err := app.CreateServerProfile(serverprofile.Profile{
		Name: "Server 2", Host: "s2.example.internal", Port: 22, Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile(p2) error = %v", err)
	}

	if _, err := app.SaveServerSettings(p1.ID, serversettings.Settings{ProfileID: p1.ID, LogLines: 300}); err != nil {
		t.Fatalf("SaveServerSettings(p1) error = %v", err)
	}
	if _, err := app.SaveServerSettings(p2.ID, serversettings.Settings{ProfileID: p2.ID, LogLines: 400}); err != nil {
		t.Fatalf("SaveServerSettings(p2) error = %v", err)
	}
	if err := app.SaveServerPassword(p1.ID, "pw-1"); err != nil {
		t.Fatalf("SaveServerPassword(p1) error = %v", err)
	}
	if err := app.SaveServerPassword(p2.ID, "pw-2"); err != nil {
		t.Fatalf("SaveServerPassword(p2) error = %v", err)
	}

	if err := app.DeleteServerProfile(p1.ID); err != nil {
		t.Fatalf("DeleteServerProfile(p1) error = %v", err)
	}
	if got, err := app.GetServerPassword(p1.ID); err != nil || got != "" {
		t.Fatalf("GetServerPassword(p1) after delete = (%q, %v), want empty", got, err)
	}
	if got, err := app.GetServerPassword(p2.ID); err != nil || got != "pw-2" {
		t.Fatalf("GetServerPassword(p2) = (%q, %v), want %q", got, err, "pw-2")
	}
	if got, err := app.GetServerSettings(p1.ID); err != nil || got.LogLines != 200 {
		t.Fatalf("GetServerSettings(p1) after delete = (%#v, %v), want default 200", got, err)
	}
	if got, err := app.GetServerSettings(p2.ID); err != nil || got.LogLines != 400 {
		t.Fatalf("GetServerSettings(p2) = (%#v, %v), want 400", got, err)
	}

	if err := app.DeleteServerProfile(p2.ID); err != nil {
		t.Fatalf("DeleteServerProfile(p2) error = %v", err)
	}
	settingsBytes, err := os.ReadFile(filepath.Join(dataDir, "settings.json"))
	if err != nil {
		t.Fatalf("ReadFile(settings.json) error = %v", err)
	}
	if strings.TrimSpace(string(settingsBytes)) != "{}" {
		t.Fatalf("settings.json = %q, want \"{}\"", string(settingsBytes))
	}
	credBytes, err := os.ReadFile(filepath.Join(dataDir, "credentials.bin"))
	if err != nil {
		t.Fatalf("ReadFile(credentials.bin) error = %v", err)
	}
	if strings.TrimSpace(string(credBytes)) != "{}" {
		t.Fatalf("credentials.bin = %q, want \"{}\"", string(credBytes))
	}
}

func TestAppStartupPrunesOrphanedSettingsAndCredentials(t *testing.T) {
	dataDir := t.TempDir()
	profiles, err := serverprofile.NewStore(filepath.Join(dataDir, "profiles.json"))
	if err != nil {
		t.Fatalf("serverprofile.NewStore() error = %v", err)
	}
	valid, err := profiles.Upsert(serverprofile.Profile{
		Name: "Valid", Host: "valid.example.internal", Port: 22, Username: "admin",
	})
	if err != nil {
		t.Fatalf("Upsert(valid) error = %v", err)
	}

	settings, err := serversettings.NewStore(filepath.Join(dataDir, "settings.json"))
	if err != nil {
		t.Fatalf("serversettings.NewStore() error = %v", err)
	}
	if _, err := settings.Save(serversettings.Settings{ProfileID: valid.ID, LogLines: 350}); err != nil {
		t.Fatalf("Save(valid) error = %v", err)
	}
	if _, err := settings.Save(serversettings.Settings{ProfileID: "orphaned-id", LogLines: 100}); err != nil {
		t.Fatalf("Save(orphaned) error = %v", err)
	}

	creds, err := credential.New(filepath.Join(dataDir, "credentials.bin"))
	if err != nil {
		t.Fatalf("credential.New() error = %v", err)
	}
	if err := creds.Set(valid.ID, "valid-pw"); err != nil {
		t.Fatalf("Set(valid) error = %v", err)
	}
	if err := creds.Set("orphaned-id", "orphan-pw"); err != nil {
		t.Fatalf("Set(orphaned) error = %v", err)
	}

	app := appcore.NewAppWithDataDir(dataDir)
	if got, err := app.GetServerSettings(valid.ID); err != nil || got.LogLines != 350 {
		t.Fatalf("GetServerSettings(valid) = (%#v, %v), want 350", got, err)
	}
	if got, err := app.GetServerPassword(valid.ID); err != nil || got != "valid-pw" {
		t.Fatalf("GetServerPassword(valid) = (%q, %v), want %q", got, err, "valid-pw")
	}
	if got, err := app.GetServerPassword("orphaned-id"); err != nil || got != "" {
		t.Fatalf("GetServerPassword(orphaned) = (%q, %v), want empty", got, err)
	}
	settingsBytes, err := os.ReadFile(filepath.Join(dataDir, "settings.json"))
	if err != nil {
		t.Fatalf("ReadFile(settings.json) error = %v", err)
	}
	if strings.Contains(string(settingsBytes), "orphaned-id") {
		t.Fatalf("settings.json still contains orphaned-id: %s", string(settingsBytes))
	}
}
