package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	defaultRepoOwner       = "Nexus633"
	defaultRepoName        = "SambaControl"
	defaultAPIBaseURL      = "https://api.github.com"
	maxInstallerBytes      = 200 << 20
	maxMetadataBytes       = 1 << 20
	defaultRequestTimeout  = 30 * time.Second
	defaultDownloadTimeout = 5 * time.Minute
)

// Status describes the current update state for the desktop client.
type Status struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion,omitempty"`
	UpdateAvailable bool   `json:"updateAvailable"`
	Downloaded      bool   `json:"downloaded"`
	InstallerPath   string `json:"installerPath,omitempty"`
	ReleaseURL      string `json:"releaseUrl,omitempty"`
	ReleaseNotes    string `json:"releaseNotes,omitempty"`
	AssetName       string `json:"assetName,omitempty"`
	AssetURL        string `json:"assetUrl,omitempty"`
	ExpectedSHA256  string `json:"expectedSha256,omitempty"`
	MockMode        bool   `json:"mockMode,omitempty"`
}

// Config configures the GitHub release update manager and optional mock mode.
type Config struct {
	CurrentVersion    string
	RepoOwner         string
	RepoName          string
	UpdatesDir        string
	APIBaseURL        string
	HTTPClient        *http.Client
	AllowLocalURL     bool
	MockInstallerPath string
	LaunchFn          func(string) error
}

// Manager checks GitHub releases, downloads verified installers, and launches updates.
type Manager struct {
	currentVersion    string
	repoOwner         string
	repoName          string
	updatesDir        string
	apiBaseURL        string
	httpClient        *http.Client
	allowLocalURL     bool
	mockInstallerPath string
	launchFn          func(string) error

	mu         sync.Mutex
	lastStatus *Status
}

type githubRelease struct {
	TagName string        `json:"tag_name"`
	HTMLURL string        `json:"html_url"`
	Body    string        `json:"body"`
	Assets  []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// NewManager creates an updater configured for GitHub Releases and optional env mock mode.
func NewManager(currentVersion, updatesDir string) *Manager {
	return NewManagerWithConfig(Config{
		CurrentVersion:    currentVersion,
		UpdatesDir:        updatesDir,
		MockInstallerPath: resolveMockInstallerFromEnv(),
	})
}

// NewManagerWithConfig creates an updater with explicit endpoints and hooks (used by tests).
func NewManagerWithConfig(cfg Config) *Manager {
	owner := strings.TrimSpace(cfg.RepoOwner)
	if owner == "" {
		owner = defaultRepoOwner
	}
	name := strings.TrimSpace(cfg.RepoName)
	if name == "" {
		name = defaultRepoName
	}
	apiBase := strings.TrimRight(strings.TrimSpace(cfg.APIBaseURL), "/")
	if apiBase == "" {
		apiBase = defaultAPIBaseURL
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: defaultDownloadTimeout}
	}
	launch := cfg.LaunchFn
	if launch == nil {
		launch = launchInstallerDetached
	}
	return &Manager{
		currentVersion:    NormalizeVersion(cfg.CurrentVersion),
		repoOwner:         owner,
		repoName:          name,
		updatesDir:        cfg.UpdatesDir,
		apiBaseURL:        apiBase,
		httpClient:        client,
		allowLocalURL:     cfg.AllowLocalURL,
		mockInstallerPath: strings.TrimSpace(cfg.MockInstallerPath),
		launchFn:          launch,
	}
}

// Check queries GitHub Releases (or the local mock installer) for a newer version.
func (m *Manager) Check(ctx context.Context) (Status, error) {
	if m.mockInstallerPath != "" {
		return m.checkMock()
	}

	reqCtx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()

	endpoint := fmt.Sprintf("%s/repos/%s/%s/releases/latest", m.apiBaseURL, m.repoOwner, m.repoName)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Status{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "SambaControl/"+m.currentVersion)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return Status{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Status{}, fmt.Errorf("GitHub release check returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadataBytes))
	if err != nil {
		return Status{}, err
	}
	var release githubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return Status{}, fmt.Errorf("parse GitHub release: %w", err)
	}

	latest := NormalizeVersion(release.TagName)
	installerAsset, checksumAsset := selectReleaseAssets(release.Assets)
	available := latest != "" && IsNewerVersion(m.currentVersion, latest)

	status := Status{
		CurrentVersion:  m.currentVersion,
		LatestVersion:   latest,
		UpdateAvailable: available,
		ReleaseURL:      release.HTMLURL,
		ReleaseNotes:    strings.TrimSpace(release.Body),
		AssetName:       installerAsset.Name,
		AssetURL:        installerAsset.BrowserDownloadURL,
	}

	if available && checksumAsset.BrowserDownloadURL != "" {
		if expected, sumErr := m.fetchExpectedChecksum(reqCtx, checksumAsset.BrowserDownloadURL, installerAsset.Name); sumErr == nil {
			status.ExpectedSHA256 = expected
		}
	}

	if available && installerAsset.Name != "" && m.updatesDir != "" {
		if safeName, nameErr := sanitizeInstallerName(installerAsset.Name); nameErr == nil {
			candidate := filepath.Join(m.updatesDir, safeName)
			if isValidDownloadedInstaller(candidate, status.ExpectedSHA256) {
				status.Downloaded = true
				status.InstallerPath = candidate
			}
		}
	}

	m.mu.Lock()
	copyStatus := status
	m.lastStatus = &copyStatus
	m.mu.Unlock()
	return status, nil
}

// Download fetches the available update installer into updatesDir and verifies it.
func (m *Manager) Download(ctx context.Context) (Status, error) {
	m.mu.Lock()
	var current *Status
	if m.lastStatus != nil {
		cp := *m.lastStatus
		current = &cp
	}
	m.mu.Unlock()

	if current == nil || !current.UpdateAvailable {
		checked, err := m.Check(ctx)
		if err != nil {
			return Status{}, err
		}
		current = &checked
	}
	if !current.UpdateAvailable {
		return *current, nil
	}
	if m.mockInstallerPath != "" || current.MockMode {
		return m.downloadMock()
	}
	if current.AssetURL == "" || current.AssetName == "" {
		return Status{}, fmt.Errorf("release has no Windows installer asset")
	}
	if err := ValidateDownloadURL(current.AssetURL, m.allowLocalURL); err != nil {
		return Status{}, err
	}
	safeName, err := sanitizeInstallerName(current.AssetName)
	if err != nil {
		return Status{}, err
	}

	target := filepath.Join(m.updatesDir, safeName)
	if isValidDownloadedInstaller(target, current.ExpectedSHA256) {
		current.Downloaded = true
		current.InstallerPath = target
		m.mu.Lock()
		cp := *current
		m.lastStatus = &cp
		m.mu.Unlock()
		return *current, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, current.AssetURL, nil)
	if err != nil {
		return Status{}, err
	}
	req.Header.Set("User-Agent", "SambaControl/"+m.currentVersion)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return Status{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Status{}, fmt.Errorf("installer download returned HTTP %d", resp.StatusCode)
	}

	if err := writeVerifiedInstaller(target, io.LimitReader(resp.Body, maxInstallerBytes+1), current.ExpectedSHA256); err != nil {
		return Status{}, err
	}

	current.Downloaded = true
	current.InstallerPath = target
	m.mu.Lock()
	cp := *current
	m.lastStatus = &cp
	m.mu.Unlock()
	return *current, nil
}

// LaunchDownloadedInstaller validates the downloaded installer path and starts it detached.
func (m *Manager) LaunchDownloadedInstaller() error {
	m.mu.Lock()
	var status *Status
	if m.lastStatus != nil {
		cp := *m.lastStatus
		status = &cp
	}
	m.mu.Unlock()

	if status == nil || !status.Downloaded || status.InstallerPath == "" {
		return fmt.Errorf("no downloaded update installer is ready")
	}
	if !isPathWithinDir(m.updatesDir, status.InstallerPath) {
		return fmt.Errorf("installer path is outside the updates directory")
	}
	if !isValidDownloadedInstaller(status.InstallerPath, status.ExpectedSHA256) {
		return fmt.Errorf("downloaded installer failed verification")
	}
	return m.launchFn(status.InstallerPath)
}

func (m *Manager) fetchExpectedChecksum(ctx context.Context, rawURL, assetName string) (string, error) {
	if err := ValidateDownloadURL(rawURL, m.allowLocalURL); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "SambaControl/"+m.currentVersion)
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("checksum download returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadataBytes))
	if err != nil {
		return "", err
	}
	sum := ParseChecksumForAsset(string(body), assetName)
	if sum == "" {
		return "", fmt.Errorf("checksum for %s not found", assetName)
	}
	return sum, nil
}

func selectReleaseAssets(assets []githubAsset) (installer githubAsset, checksum githubAsset) {
	for _, asset := range assets {
		lower := strings.ToLower(asset.Name)
		if checksum.Name == "" && (lower == "checksums.txt" || strings.Contains(lower, "sha256")) {
			checksum = asset
		}
		if strings.HasSuffix(lower, "-setup.exe") && installer.Name == "" {
			installer = asset
		}
	}
	if installer.Name == "" {
		for _, asset := range assets {
			lower := strings.ToLower(asset.Name)
			if strings.HasSuffix(lower, ".exe") && strings.Contains(lower, "installer") {
				installer = asset
				break
			}
		}
	}
	if installer.Name == "" {
		for _, asset := range assets {
			if strings.HasSuffix(strings.ToLower(asset.Name), ".exe") {
				installer = asset
				break
			}
		}
	}
	return installer, checksum
}
