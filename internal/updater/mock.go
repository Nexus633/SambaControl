package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveMockInstallerFromEnv() string {
	if explicit := strings.TrimSpace(os.Getenv("SAMBA_CONTROL_UPDATE_MOCK_INSTALLER")); explicit != "" {
		return explicit
	}
	flag := strings.ToLower(strings.TrimSpace(os.Getenv("SAMBA_CONTROL_UPDATE_MOCK")))
	if flag != "1" && flag != "true" {
		return ""
	}
	searchRoots := []string{"."}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		searchRoots = append(searchRoots, dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir)))
	}
	for _, root := range searchRoots {
		matches, _ := filepath.Glob(filepath.Join(root, "installer", "dist", "SambaControl-*-setup.exe"))
		if len(matches) > 0 {
			return matches[len(matches)-1]
		}
	}
	return ""
}

func (m *Manager) checkMock() (Status, error) {
	if !hasPEHeader(m.mockInstallerPath) {
		return Status{}, fmt.Errorf("mock installer not found or invalid: %s", m.mockInstallerPath)
	}
	expected, err := fileSHA256(m.mockInstallerPath)
	if err != nil {
		return Status{}, err
	}
	latest := nextMockVersion(m.currentVersion)
	assetName := fmt.Sprintf("SambaControl-%s-setup.exe", latest)
	status := Status{
		CurrentVersion:  m.currentVersion,
		LatestVersion:   latest,
		UpdateAvailable: true,
		ReleaseNotes:    "- Automatische Update-Prüfung & Hintergrund-Download\n- Changelog-Vorschau vor dem Neustart\n- Nativer Explorer für Backup Export & Import",
		AssetName:       assetName,
		ExpectedSHA256:  expected,
		MockMode:        true,
	}
	if m.updatesDir != "" {
		candidate := filepath.Join(m.updatesDir, assetName)
		if isValidDownloadedInstaller(candidate, expected) {
			status.Downloaded = true
			status.InstallerPath = candidate
		}
	}
	m.mu.Lock()
	cp := status
	m.lastStatus = &cp
	m.mu.Unlock()
	return status, nil
}

func (m *Manager) downloadMock() (Status, error) {
	status, err := m.checkMock()
	if err != nil {
		return Status{}, err
	}
	target := filepath.Join(m.updatesDir, status.AssetName)
	if !isValidDownloadedInstaller(target, status.ExpectedSHA256) {
		src, err := os.Open(m.mockInstallerPath)
		if err != nil {
			return Status{}, err
		}
		defer src.Close()
		if err := writeVerifiedInstaller(target, src, status.ExpectedSHA256); err != nil {
			return Status{}, err
		}
	}
	status.Downloaded = true
	status.InstallerPath = target
	m.mu.Lock()
	cp := status
	m.lastStatus = &cp
	m.mu.Unlock()
	return status, nil
}

func nextMockVersion(current string) string {
	parts := parseNumericParts(NormalizeVersion(current))
	if len(parts) >= 2 {
		return fmt.Sprintf("%d.%d.0", parts[0], parts[1]+1)
	}
	return "1.1.0"
}
