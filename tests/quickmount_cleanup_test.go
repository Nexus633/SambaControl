package tests

import (
	"path/filepath"
	"testing"
	"time"

	"SambaClient/internal/quickmount"
	"SambaClient/internal/serverprofile"
)

func TestQuickMountRemoveShareAndPruneStaleRecentMounts(t *testing.T) {
	store, err := quickmount.NewStore(filepath.Join(t.TempDir(), "quick-mount.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	profiles := []serverprofile.Profile{
		{ID: "p-rhel", Name: "Samba-Test RHEL", Host: "192.168.178.115", Port: 22, Username: "samba"},
		{ID: "p-other", Name: "Samba-Other", Host: "192.168.178.102", Port: 22, Username: "root"},
	}

	if err := store.UpdateProfileShares("p-rhel", []quickmount.CachedShare{
		{Name: "Test"},
		{Name: "MCPDemo", GuestOK: true},
	}); err != nil {
		t.Fatalf("UpdateProfileShares() error = %v", err)
	}
	if err := store.RecordMount(quickmount.RecentMount{
		ProfileID: "p-rhel", ProfileName: "Samba-Test RHEL", Host: "192.168.178.115",
		ShareName: "MCPDemo", DriveLetter: "Z:", Guest: true, LastUsedAt: time.Now(),
	}); err != nil {
		t.Fatalf("RecordMount(MCPDemo) error = %v", err)
	}
	if err := store.RecordMount(quickmount.RecentMount{
		ProfileID: "p-rhel", ProfileName: "Samba-Test RHEL", Host: "192.168.178.115",
		ShareName: "Test", DriveLetter: "Y:", LastUsedAt: time.Now().Add(-time.Minute),
	}); err != nil {
		t.Fatalf("RecordMount(Test) error = %v", err)
	}
	if err := store.RecordMount(quickmount.RecentMount{
		ProfileID: "p-other", ProfileName: "Samba-Other", Host: "192.168.178.102",
		ShareName: "Test", DriveLetter: "H:", LastUsedAt: time.Now().Add(-2 * time.Minute),
	}); err != nil {
		t.Fatalf("RecordMount(other) error = %v", err)
	}
	if err := store.RecordMount(quickmount.RecentMount{
		Host: "10.0.0.50", ShareName: "ManualShare", DriveLetter: "M:", LastUsedAt: time.Now().Add(-3 * time.Minute),
	}); err != nil {
		t.Fatalf("RecordMount(manual) error = %v", err)
	}

	// RemoveShare deletes MCPDemo from both SharesByProfile and RecentMounts.
	if err := store.RemoveShare("p-rhel", "MCPDemo"); err != nil {
		t.Fatalf("RemoveShare() error = %v", err)
	}
	snap := store.Snapshot()
	if len(snap.SharesByProfile["p-rhel"]) != 1 || snap.SharesByProfile["p-rhel"][0].Name != "Test" {
		t.Fatalf("unexpected SharesByProfile after RemoveShare: %+v", snap.SharesByProfile["p-rhel"])
	}
	for _, r := range snap.RecentMounts {
		if r.ProfileID == "p-rhel" && r.ShareName == "MCPDemo" {
			t.Fatalf("expected MCPDemo removed from RecentMounts, still got %+v", r)
		}
	}

	// UpdateProfileShares prunes stale RecentMounts (e.g. GhostShare) while preserving p-other and manual host-only mounts.
	if err := store.RecordMount(quickmount.RecentMount{
		ProfileID: "p-rhel", ProfileName: "Samba-Test RHEL", Host: "192.168.178.115",
		ShareName: "GhostShare", DriveLetter: "Z:", Guest: true, LastUsedAt: time.Now(),
	}); err != nil {
		t.Fatalf("RecordMount(GhostShare) error = %v", err)
	}
	if err := store.UpdateProfileShares("p-rhel", []quickmount.CachedShare{{Name: "Test"}}); err != nil {
		t.Fatalf("UpdateProfileShares() #2 error = %v", err)
	}
	if len(profiles) != 2 {
		t.Fatalf("unexpected profile count: %d", len(profiles))
	}
	snap2 := store.Snapshot()
	if len(snap2.RecentMounts) != 3 {
		t.Fatalf("expected 3 recent mounts left (p-rhel Test, p-other Test, ManualShare), got %+v", snap2.RecentMounts)
	}

	// DeleteProfile removes RecentMounts belonging to p-other too.
	if err := store.DeleteProfile("p-other"); err != nil {
		t.Fatalf("DeleteProfile() error = %v", err)
	}
	snap3 := store.Snapshot()
	for _, r := range snap3.RecentMounts {
		if r.ProfileID == "p-other" {
			t.Fatalf("expected p-other recent mount deleted, got %+v", r)
		}
	}

	// Prune removes orphaned profile recent mounts when only p-rhel remains valid.
	if err := store.RecordMount(quickmount.RecentMount{
		ProfileID: "p-orphan", Host: "10.0.0.99", ShareName: "Old", LastUsedAt: time.Now(),
	}); err != nil {
		t.Fatalf("RecordMount(orphan) error = %v", err)
	}
	if err := store.Prune(map[string]struct{}{"p-rhel": {}}); err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	for _, r := range store.Snapshot().RecentMounts {
		if r.ProfileID == "p-orphan" {
			t.Fatalf("expected p-orphan pruned from RecentMounts, got %+v", r)
		}
	}
}
