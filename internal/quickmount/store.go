// Package quickmount persists non-secret share metadata and recent mount
// history so the Windows system tray can offer quick-mount actions offline.
package quickmount

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"SambaClient/internal/networkdrive"
	"SambaClient/internal/serverprofile"
)

const (
	maxRecentMounts         = 20
	defaultTrayQuickLimit   = 15
	uncSeparator            = `\`
)

// CachedShare stores non-secret metadata for a Samba share discovered on a server.
type CachedShare struct {
	Name       string `json:"name"`
	Comment    string `json:"comment,omitempty"`
	GuestOK    bool   `json:"guestOK,omitempty"`
	ValidUsers string `json:"validUsers,omitempty"`
	Special    bool   `json:"special,omitempty"`
}

// RecentMount records a previously mounted share without storing any password.
type RecentMount struct {
	ProfileID   string    `json:"profileId,omitempty"`
	ProfileName string    `json:"profileName,omitempty"`
	Host        string    `json:"host"`
	ShareName   string    `json:"shareName"`
	DriveLetter string    `json:"driveLetter,omitempty"`
	Username    string    `json:"username,omitempty"`
	Guest       bool      `json:"guest,omitempty"`
	LastUsedAt  time.Time `json:"lastUsedAt"`
}

// TrayQuickMountItem represents one unmounted share offered in the tray menu.
type TrayQuickMountItem struct {
	ProfileID   string `json:"profileId,omitempty"`
	ProfileName string `json:"profileName,omitempty"`
	Host        string `json:"host"`
	ShareName   string `json:"shareName"`
	DriveLetter string `json:"driveLetter,omitempty"`
	Username    string `json:"username,omitempty"`
	Guest       bool   `json:"guest,omitempty"`
	Label       string `json:"label"`
}

// StoreData is the serialized JSON payload of quick-mount.json.
type StoreData struct {
	SharesByProfile map[string][]CachedShare `json:"sharesByProfile"`
	RecentMounts    []RecentMount            `json:"recentMounts"`
}

// Store persists quick-mount history atomically on disk.
type Store struct {
	path string
	mu   sync.RWMutex
	data StoreData
}

// NewStore opens or initializes quick-mount.json at path.
func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	store := &Store{
		path: path,
		data: StoreData{
			SharesByProfile: map[string][]CachedShare{},
			RecentMounts:    []RecentMount{},
		},
	}
	content, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if len(content) > 0 {
		var loaded StoreData
		if err := json.Unmarshal(content, &loaded); err != nil {
			return nil, fmt.Errorf("parse quick-mount store: %w", err)
		}
		if loaded.SharesByProfile == nil {
			loaded.SharesByProfile = map[string][]CachedShare{}
		}
		if loaded.RecentMounts == nil {
			loaded.RecentMounts = []RecentMount{}
		}
		store.data = loaded
	}
	return store, nil
}

// Snapshot returns a deep copy of the stored shares and recent mounts.
func (s *Store) Snapshot() StoreData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sharesCopy := make(map[string][]CachedShare, len(s.data.SharesByProfile))
	for profileID, shares := range s.data.SharesByProfile {
		cloned := make([]CachedShare, len(shares))
		copy(cloned, shares)
		sharesCopy[profileID] = cloned
	}
	recentCopy := make([]RecentMount, len(s.data.RecentMounts))
	copy(recentCopy, s.data.RecentMounts)
	return StoreData{
		SharesByProfile: sharesCopy,
		RecentMounts:    recentCopy,
	}
}

// UpdateProfileShares replaces the cached non-special shares for profileID.
func (s *Store) UpdateProfileShares(profileID string, shares []CachedShare) error {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" {
		return fmt.Errorf("server profile ID is required")
	}
	cleaned := make([]CachedShare, 0, len(shares))
	for _, share := range shares {
		name := strings.TrimSpace(share.Name)
		if name == "" || share.Special || strings.ContainsAny(name, "\r\n\x00/\\\"") {
			continue
		}
		cleaned = append(cleaned, CachedShare{
			Name:       name,
			Comment:    strings.TrimSpace(share.Comment),
			GuestOK:    share.GuestOK,
			ValidUsers: strings.TrimSpace(share.ValidUsers),
			Special:    false,
		})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.SharesByProfile[profileID] = cleaned
	return s.write()
}

// RecordMount validates and records a recent non-secret mount entry.
func (s *Store) RecordMount(entry RecentMount) error {
	host := strings.TrimSpace(entry.Host)
	shareName := strings.TrimSpace(entry.ShareName)
	if host == "" || strings.ContainsAny(host, " \t\r\n\x00/\\\"") {
		return fmt.Errorf("server host is invalid")
	}
	if shareName == "" || strings.ContainsAny(shareName, "\r\n\x00/\\\"") {
		return fmt.Errorf("share name is invalid")
	}
	drive := normalizeDriveLetter(entry.DriveLetter)
	username := strings.TrimSpace(entry.Username)
	if entry.Guest {
		username = ""
	}
	lastUsed := entry.LastUsedAt.UTC()
	if lastUsed.IsZero() {
		lastUsed = time.Now().UTC()
	}
	normalized := RecentMount{
		ProfileID:   strings.TrimSpace(entry.ProfileID),
		ProfileName: strings.TrimSpace(entry.ProfileName),
		Host:        host,
		ShareName:   shareName,
		DriveLetter: drive,
		Username:    username,
		Guest:       entry.Guest,
		LastUsedAt:  lastUsed,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := make([]RecentMount, 0, len(s.data.RecentMounts)+1)
	filtered = append(filtered, normalized)
	for _, existing := range s.data.RecentMounts {
		if strings.EqualFold(existing.Host, normalized.Host) &&
			strings.EqualFold(existing.ShareName, normalized.ShareName) {
			continue
		}
		filtered = append(filtered, existing)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].LastUsedAt.After(filtered[j].LastUsedAt)
	})
	if len(filtered) > maxRecentMounts {
		filtered = filtered[:maxRecentMounts]
	}
	s.data.RecentMounts = filtered
	return s.write()
}

// RemoveRecentMount deletes a recent mount entry matching host and shareName.
func (s *Store) RemoveRecentMount(host, shareName string) error {
	host = strings.TrimSpace(host)
	shareName = strings.TrimSpace(shareName)
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]RecentMount, 0, len(s.data.RecentMounts))
	removed := false
	for _, item := range s.data.RecentMounts {
		if strings.EqualFold(item.Host, host) && strings.EqualFold(item.ShareName, shareName) {
			removed = true
			continue
		}
		next = append(next, item)
	}
	if !removed {
		return nil
	}
	s.data.RecentMounts = next
	return s.write()
}

// DeleteProfile removes cached shares belonging to profileID.
func (s *Store) DeleteProfile(profileID string) error {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data.SharesByProfile[profileID]; !ok {
		return nil
	}
	delete(s.data.SharesByProfile, profileID)
	return s.write()
}

// Prune removes cached share entries whose profile ID is no longer present.
func (s *Store) Prune(validProfileIDs map[string]struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := false
	for profileID := range s.data.SharesByProfile {
		if _, ok := validProfileIDs[profileID]; !ok {
			delete(s.data.SharesByProfile, profileID)
			removed = true
		}
	}
	if !removed {
		return nil
	}
	return s.write()
}

// BuildTrayQuickMountItems builds the list of unmounted quick-mount targets for
// the system tray menu, prioritizing recent mounts followed by cached shares.
func BuildTrayQuickMountItems(
	data StoreData,
	profiles []serverprofile.Profile,
	activeMappings []networkdrive.Mapping,
	limit int,
) []TrayQuickMountItem {
	if limit <= 0 {
		limit = defaultTrayQuickLimit
	}
	mounted := make(map[string]bool, len(activeMappings))
	for _, mapping := range activeMappings {
		host, share := parseUNCShare(mapping.RemotePath)
		if host != "" && share != "" {
			mounted[mountKey(host, share)] = true
		}
	}

	profileByID := make(map[string]serverprofile.Profile, len(profiles))
	for _, profile := range profiles {
		profileByID[profile.ID] = profile
	}

	seen := make(map[string]bool)
	items := make([]TrayQuickMountItem, 0, limit)

	for _, recent := range data.RecentMounts {
		if len(items) >= limit {
			return items
		}
		key := mountKey(recent.Host, recent.ShareName)
		if mounted[key] || seen[key] {
			continue
		}
		seen[key] = true
		displayName := recent.ProfileName
		if profile, ok := profileByID[recent.ProfileID]; ok && strings.TrimSpace(profile.Name) != "" {
			displayName = profile.Name
		}
		if strings.TrimSpace(displayName) == "" {
			displayName = recent.Host
		}
		label := fmt.Sprintf("%s — %s", displayName, recent.ShareName)
		if recent.DriveLetter != "" {
			label = fmt.Sprintf("%s (%s)", label, recent.DriveLetter)
		}
		items = append(items, TrayQuickMountItem{
			ProfileID:   recent.ProfileID,
			ProfileName: displayName,
			Host:        recent.Host,
			ShareName:   recent.ShareName,
			DriveLetter: recent.DriveLetter,
			Username:    recent.Username,
			Guest:       recent.Guest,
			Label:       label,
		})
	}

	for _, profile := range profiles {
		shares := data.SharesByProfile[profile.ID]
		for _, share := range shares {
			if len(items) >= limit {
				return items
			}
			if share.Special || strings.TrimSpace(share.Name) == "" {
				continue
			}
			key := mountKey(profile.Host, share.Name)
			if mounted[key] || seen[key] {
				continue
			}
			seen[key] = true
			displayName := strings.TrimSpace(profile.Name)
			if displayName == "" {
				displayName = profile.Host
			}
			items = append(items, TrayQuickMountItem{
				ProfileID:   profile.ID,
				ProfileName: displayName,
				Host:        profile.Host,
				ShareName:   share.Name,
				Guest:       share.GuestOK && strings.TrimSpace(share.ValidUsers) == "",
				Label:       fmt.Sprintf("%s — %s", displayName, share.Name),
			})
		}
	}

	return items
}

func mountKey(host, share string) string {
	return strings.ToLower(strings.TrimSpace(host)) + "\x00" + strings.ToLower(strings.TrimSpace(share))
}

func parseUNCShare(unc string) (string, string) {
	normalized := strings.ReplaceAll(strings.TrimSpace(unc), "/", uncSeparator)
	if !strings.HasPrefix(normalized, `\\`) {
		return "", ""
	}
	parts := strings.SplitN(strings.TrimPrefix(normalized, `\\`), uncSeparator, 3)
	if len(parts) < 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

func normalizeDriveLetter(raw string) string {
	cleaned := strings.ToUpper(strings.TrimSpace(raw))
	if len(cleaned) == 1 && cleaned[0] >= 'A' && cleaned[0] <= 'Z' {
		return cleaned + ":"
	}
	if len(cleaned) == 2 && cleaned[1] == ':' && cleaned[0] >= 'A' && cleaned[0] <= 'Z' {
		return cleaned
	}
	return ""
}

func (s *Store) write() error {
	content, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(s.path), ".quick-mount-*.tmp")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if _, err := temp.Write(content); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tempName, 0o600); err != nil {
		return err
	}
	return os.Rename(tempName, s.path)
}
