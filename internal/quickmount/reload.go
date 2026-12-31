package quickmount

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Reload refreshes the in-memory quick-mount store from disk.
func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	empty := StoreData{
		SharesByProfile: map[string][]CachedShare{},
		RecentMounts:    []RecentMount{},
	}
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			s.data = empty
			return nil
		}
		return err
	}
	if len(content) == 0 {
		s.data = empty
		return nil
	}
	var loaded StoreData
	if err := json.Unmarshal(content, &loaded); err != nil {
		return fmt.Errorf("parse quick-mount store: %w", err)
	}
	if loaded.SharesByProfile == nil {
		loaded.SharesByProfile = map[string][]CachedShare{}
	}
	if loaded.RecentMounts == nil {
		loaded.RecentMounts = []RecentMount{}
	}
	s.data = loaded
	return nil
}

// RemoveShare removes a deleted share from both cached profile shares and recent mounts.
func (s *Store) RemoveShare(profileID, shareName string) error {
	profileID = strings.TrimSpace(profileID)
	shareName = strings.TrimSpace(shareName)
	if profileID == "" || shareName == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	changed := false
	if existing, ok := s.data.SharesByProfile[profileID]; ok {
		filtered := make([]CachedShare, 0, len(existing))
		for _, share := range existing {
			if strings.EqualFold(strings.TrimSpace(share.Name), shareName) {
				changed = true
				continue
			}
			filtered = append(filtered, share)
		}
		if changed {
			s.data.SharesByProfile[profileID] = filtered
		}
	}

	nextRecent := make([]RecentMount, 0, len(s.data.RecentMounts))
	for _, item := range s.data.RecentMounts {
		if item.ProfileID == profileID && strings.EqualFold(strings.TrimSpace(item.ShareName), shareName) {
			changed = true
			continue
		}
		nextRecent = append(nextRecent, item)
	}
	if !changed {
		return nil
	}
	s.data.RecentMounts = nextRecent
	return s.write()
}

func (s *Store) pruneRecentForProfileLocked(profileID string, validShares map[string]bool) bool {
	next := make([]RecentMount, 0, len(s.data.RecentMounts))
	removed := false
	for _, item := range s.data.RecentMounts {
		if item.ProfileID == profileID {
			key := strings.ToLower(strings.TrimSpace(item.ShareName))
			if validShares == nil || !validShares[key] {
				removed = true
				continue
			}
		}
		next = append(next, item)
	}
	if removed {
		s.data.RecentMounts = next
	}
	return removed
}

func (s *Store) pruneRecentByValidProfilesLocked(validProfileIDs map[string]struct{}) bool {
	next := make([]RecentMount, 0, len(s.data.RecentMounts))
	removed := false
	for _, item := range s.data.RecentMounts {
		if item.ProfileID != "" {
			if _, ok := validProfileIDs[item.ProfileID]; !ok {
				removed = true
				continue
			}
		}
		next = append(next, item)
	}
	if removed {
		s.data.RecentMounts = next
	}
	return removed
}

func validShareNameSet(shares []CachedShare) map[string]bool {
	out := make(map[string]bool, len(shares))
	for _, share := range shares {
		if share.Special {
			continue
		}
		if name := strings.ToLower(strings.TrimSpace(share.Name)); name != "" {
			out[name] = true
		}
	}
	return out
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
