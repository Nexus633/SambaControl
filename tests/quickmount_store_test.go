package tests

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"SambaClient/internal/networkdrive"
	"SambaClient/internal/quickmount"
	"SambaClient/internal/serverprofile"
)

func TestQuickMountStorePersistenceAndPruning(t *testing.T) {
	path := filepath.Join(t.TempDir(), "quick-mount.json")
	store, err := quickmount.NewStore(path)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	if err := store.UpdateProfileShares("srv-1", []quickmount.CachedShare{
		{Name: "media", Comment: "Media", GuestOK: true},
		{Name: "homes", Special: true},
		{Name: "bad/share"},
	}); err != nil {
		t.Fatalf("UpdateProfileShares() error = %v", err)
	}

	base := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 25; i++ {
		if err := store.RecordMount(quickmount.RecentMount{
			ProfileID:   "srv-1",
			ProfileName: "NAS",
			Host:        "192.168.1.20",
			ShareName:   fmt.Sprintf("share-%02d", i),
			DriveLetter: "z",
			Username:    "alice",
			LastUsedAt:  base.Add(time.Duration(i) * time.Minute),
		}); err != nil {
			t.Fatalf("RecordMount(%d) error = %v", i, err)
		}
	}

	snap := store.Snapshot()
	if len(snap.SharesByProfile["srv-1"]) != 1 || snap.SharesByProfile["srv-1"][0].Name != "media" {
		t.Fatalf("cached shares = %+v, want only [media]", snap.SharesByProfile["srv-1"])
	}
	if len(snap.RecentMounts) != 20 {
		t.Fatalf("len(RecentMounts) = %d, want 20 cap", len(snap.RecentMounts))
	}
	if snap.RecentMounts[0].ShareName != "share-24" || snap.RecentMounts[0].DriveLetter != "Z:" {
		t.Fatalf("newest mount = %+v, want share-24 on Z:", snap.RecentMounts[0])
	}

	if err := store.RecordMount(quickmount.RecentMount{
		ProfileID:   "srv-1",
		Host:        "192.168.1.20",
		ShareName:   "SHARE-24",
		DriveLetter: "y",
		Guest:       true,
		Username:    "ignored-for-guest",
		LastUsedAt:  base.Add(30 * time.Minute),
	}); err != nil {
		t.Fatalf("RecordMount(dedup) error = %v", err)
	}
	snap = store.Snapshot()
	if len(snap.RecentMounts) != 20 || snap.RecentMounts[0].DriveLetter != "Y:" || snap.RecentMounts[0].Username != "" {
		t.Fatalf("dedup mount = %+v, want Y: with cleared username", snap.RecentMounts[0])
	}

	if err := store.Prune(map[string]struct{}{}); err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if len(store.Snapshot().SharesByProfile) != 0 {
		t.Fatalf("SharesByProfile after Prune = %+v, want empty", store.Snapshot().SharesByProfile)
	}
}

func TestBuildTrayQuickMountItemsExcludesActiveMounts(t *testing.T) {
	data := quickmount.StoreData{
		SharesByProfile: map[string][]quickmount.CachedShare{
			"srv-1": {
				{Name: "media", GuestOK: true},
				{Name: "docs"},
			},
		},
		RecentMounts: []quickmount.RecentMount{
			{ProfileID: "srv-1", ProfileName: "OldName", Host: "192.168.1.20", ShareName: "media", DriveLetter: "Z:", Username: "alice"},
			{ProfileID: "srv-1", ProfileName: "OldName", Host: "192.168.1.20", ShareName: "backup", DriveLetter: "Y:", Username: "bob"},
		},
	}
	profiles := []serverprofile.Profile{
		{ID: "srv-1", Name: "NAS Home", Host: "192.168.1.20", Port: 22, Username: "admin"},
	}
	active := []networkdrive.Mapping{
		{Drive: "Z:", RemotePath: `\\192.168.1.20\media`, Status: "OK"},
	}

	items := quickmount.BuildTrayQuickMountItems(data, profiles, active, 10)
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2 (backup + docs); got %+v", len(items), items)
	}
	if items[0].ShareName != "backup" || items[0].Label != "NAS Home — backup" || items[0].DriveLetter != "Y:" {
		t.Fatalf("items[0] = %+v, want backup with updated profile name and Y: prefill hint", items[0])
	}
	if items[1].ShareName != "docs" || items[1].Label != "NAS Home — docs" {
		t.Fatalf("items[1] = %+v, want docs", items[1])
	}
}
