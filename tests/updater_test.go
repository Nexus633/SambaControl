package tests

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/updater"
)

func TestUpdaterSemVerComparison(t *testing.T) {
	cases := []struct {
		current string
		latest  string
		want    bool
	}{
		{"1.0.0", "1.0.1", true},
		{"1.0.0", "v1.1.0", true},
		{"1.2.0", "1.10.0", true},
		{"1.0.0-rc.1", "1.0.0", true},
		{"1.0.0", "1.0.0", false},
		{"1.2.0", "1.1.9", false},
	}
	for _, tc := range cases {
		if got := updater.IsNewerVersion(tc.current, tc.latest); got != tc.want {
			t.Errorf("IsNewerVersion(%q, %q) = %v, want %v", tc.current, tc.latest, got, tc.want)
		}
	}
}

func TestUpdaterValidateDownloadURLRejectsUntrustedHosts(t *testing.T) {
	valid := []string{
		"https://github.com/Nexus633/SambaControl/releases/download/v1.1.0/SambaControl-1.1.0-setup.exe",
		"https://objects.githubusercontent.com/github-production-release-asset/12345",
	}
	for _, u := range valid {
		if err := updater.ValidateDownloadURL(u, false); err != nil {
			t.Errorf("ValidateDownloadURL(%q) error = %v, want nil", u, err)
		}
	}

	invalid := []string{
		"http://github.com/Nexus633/SambaControl/releases/download/v1.1.0/setup.exe",
		"https://evil.example.com/setup.exe",
		"http://127.0.0.1:8080/setup.exe",
	}
	for _, u := range invalid {
		if err := updater.ValidateDownloadURL(u, false); err == nil {
			t.Errorf("ValidateDownloadURL(%q) error = nil, want rejection", u)
		}
	}
}

func TestUpdaterCheckDownloadVerifyAndLaunchViaHTTP(t *testing.T) {
	installerBytes := append([]byte("MZ"), make([]byte, 256)...)
	sum := sha256.Sum256(installerBytes)
	hexSum := hex.EncodeToString(sum[:])

	var serverURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/Nexus633/SambaControl/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"tag_name": "v1.1.0",
			"html_url": "https://github.com/Nexus633/SambaControl/releases/tag/v1.1.0",
			"body": "## Changes\n- Added auto-updater\n",
			"assets": [
				{"name": "SambaControl-1.1.0-setup.exe", "browser_download_url": "%s/download/SambaControl-1.1.0-setup.exe"},
				{"name": "checksums.txt", "browser_download_url": "%s/download/checksums.txt"}
			]
		}`, serverURL, serverURL)
	})
	mux.HandleFunc("/download/checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  SambaControl-1.1.0-setup.exe\n", hexSum)
	})
	mux.HandleFunc("/download/SambaControl-1.1.0-setup.exe", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(installerBytes)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	serverURL = srv.URL

	var launchedPath string
	var quitCalled bool
	dataDir := t.TempDir()
	updatesDir := filepath.Join(dataDir, "updates")

	mgr := updater.NewManagerWithConfig(updater.Config{
		CurrentVersion: "1.0.0",
		UpdatesDir:     updatesDir,
		APIBaseURL:     srv.URL,
		AllowLocalURL:  true,
		LaunchFn: func(p string) error {
			launchedPath = p
			return nil
		},
	})

	app := appcore.NewAppWithDataDir(dataDir)
	appcore.SetUpdater(app, mgr)
	appcore.SetQuitFunc(app, func() { quitCalled = true })

	status, err := app.CheckForUpdates()
	if err != nil {
		t.Fatalf("CheckForUpdates() error = %v", err)
	}
	if !status.UpdateAvailable || status.LatestVersion != "1.1.0" || status.Downloaded {
		t.Fatalf("CheckForUpdates() = %#v, want UpdateAvailable=true, Latest=1.1.0, Downloaded=false", status)
	}
	if status.ReleaseNotes != "## Changes\n- Added auto-updater" {
		t.Fatalf("ReleaseNotes = %q, want trimmed release body", status.ReleaseNotes)
	}

	downloaded, err := app.DownloadUpdate()
	if err != nil {
		t.Fatalf("DownloadUpdate() error = %v", err)
	}
	if !downloaded.Downloaded || downloaded.InstallerPath == "" {
		t.Fatalf("DownloadUpdate() = %#v, want Downloaded=true", downloaded)
	}

	if err := app.InstallUpdateAndRestart(); err != nil {
		t.Fatalf("InstallUpdateAndRestart() error = %v", err)
	}
	if launchedPath != downloaded.InstallerPath {
		t.Fatalf("launchedPath = %q, want %q", launchedPath, downloaded.InstallerPath)
	}
	if !quitCalled {
		t.Fatal("quitCalled = false, want true")
	}

	logs, err := app.GetAppLogs(10)
	if err != nil {
		t.Fatalf("GetAppLogs() error = %v", err)
	}
	seen := map[string]bool{}
	for _, entry := range logs {
		seen[entry.Message] = true
	}
	for _, key := range []string{"log.updateAvailable", "log.updateDownloaded", "log.updateInstallStarted"} {
		if !seen[key] {
			t.Fatalf("missing expected log key %q in %#v", key, logs)
		}
	}
}

func TestUpdaterRejectsChecksumMismatch(t *testing.T) {
	installerBytes := append([]byte("MZ"), []byte("bad-installer-payload")...)
	wrongSum := "0000000000000000000000000000000000000000000000000000000000000000"

	var serverURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/Nexus633/SambaControl/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{
			"tag_name": "v1.1.0",
			"assets": [
				{"name": "SambaControl-1.1.0-setup.exe", "browser_download_url": "%s/setup.exe"},
				{"name": "checksums.txt", "browser_download_url": "%s/checksums.txt"}
			]
		}`, serverURL, serverURL)
	})
	mux.HandleFunc("/checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  SambaControl-1.1.0-setup.exe\n", wrongSum)
	})
	mux.HandleFunc("/setup.exe", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(installerBytes)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	serverURL = srv.URL

	mgr := updater.NewManagerWithConfig(updater.Config{
		CurrentVersion: "1.0.0",
		UpdatesDir:     t.TempDir(),
		APIBaseURL:     srv.URL,
		AllowLocalURL:  true,
	})
	if _, err := mgr.Download(context.Background()); err == nil {
		t.Fatal("Download() with wrong checksum = nil error, want mismatch error")
	}
}

func TestUpdaterMockModeUsesBuiltInstaller(t *testing.T) {
	builtInstaller := filepath.Join("..", "installer", "dist", "SambaControl-1.0.0-setup.exe")
	if _, err := os.Stat(builtInstaller); err != nil {
		// Fallback for environments where the Inno Setup installer hasn't been built.
		builtInstaller = filepath.Join(t.TempDir(), "SambaControl-1.0.0-setup.exe")
		if writeErr := os.WriteFile(builtInstaller, append([]byte("MZ"), []byte("mock-pe")...), 0o600); writeErr != nil {
			t.Fatalf("WriteFile(mock installer) error = %v", writeErr)
		}
	}

	var launchedPath string
	var quitCalled bool
	dataDir := t.TempDir()
	mgr := updater.NewManagerWithConfig(updater.Config{
		CurrentVersion:    "1.0.0",
		UpdatesDir:        filepath.Join(dataDir, "updates"),
		MockInstallerPath: builtInstaller,
		LaunchFn: func(p string) error {
			launchedPath = p
			return nil
		},
	})

	app := appcore.NewAppWithDataDir(dataDir)
	appcore.SetUpdater(app, mgr)
	appcore.SetQuitFunc(app, func() { quitCalled = true })

	status, err := app.CheckForUpdates()
	if err != nil {
		t.Fatalf("CheckForUpdates(mock) error = %v", err)
	}
	if !status.MockMode || !status.UpdateAvailable || status.LatestVersion != "1.1.0" || status.ReleaseNotes == "" {
		t.Fatalf("CheckForUpdates(mock) = %#v, want MockMode+UpdateAvailable+1.1.0+ReleaseNotes", status)
	}

	downloaded, err := app.DownloadUpdate()
	if err != nil {
		t.Fatalf("DownloadUpdate(mock) error = %v", err)
	}
	if !downloaded.Downloaded || downloaded.InstallerPath == "" {
		t.Fatalf("DownloadUpdate(mock) = %#v, want Downloaded=true", downloaded)
	}

	if err := app.InstallUpdateAndRestart(); err != nil {
		t.Fatalf("InstallUpdateAndRestart(mock) error = %v", err)
	}
	if launchedPath != downloaded.InstallerPath || !quitCalled {
		t.Fatalf("launch/quit = (%q, %v), want (%q, true)", launchedPath, quitCalled, downloaded.InstallerPath)
	}
}
