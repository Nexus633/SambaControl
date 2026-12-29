package tests

import (
	"context"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestMergeVFSObjectsAndNormalizeShareOptions(t *testing.T) {
	if got := sambashares.MergeVFSObjects("", true, false); got != "recycle" {
		t.Fatalf("MergeVFSObjects(recycle) = %q", got)
	}
	if got := sambashares.MergeVFSObjects("", false, true); got != "catia fruit streams_xattr" {
		t.Fatalf("MergeVFSObjects(macos) = %q", got)
	}
	if got := sambashares.MergeVFSObjects("shadow_copy2 acl_xattr", true, true); got != "catia fruit streams_xattr shadow_copy2 acl_xattr recycle" {
		t.Fatalf("MergeVFSObjects(custom+both) = %q", got)
	}
	if got := sambashares.MergeVFSObjects("catia fruit streams_xattr shadow_copy2 recycle", false, false); got != "shadow_copy2" {
		t.Fatalf("MergeVFSObjects(custom only) = %q", got)
	}

	tmReadOnly, err := sambashares.NormalizeShareOptions(sambashares.ShareOptions{MacOS: true, TimeMachine: true}, true)
	if err != nil || tmReadOnly.TimeMachine {
		t.Fatalf("expected TimeMachine=false when ReadOnly=true, got (%+v, %v)", tmReadOnly, err)
	}
	tmNoMac, err := sambashares.NormalizeShareOptions(sambashares.ShareOptions{MacOS: false, TimeMachine: true}, false)
	if err != nil || tmNoMac.TimeMachine {
		t.Fatalf("expected TimeMachine=false when MacOS=false, got (%+v, %v)", tmNoMac, err)
	}
	guestWritable, err := sambashares.NormalizeShareOptions(sambashares.ShareOptions{GuestOK: true}, false)
	if err != nil || guestWritable.GuestOK {
		t.Fatalf("expected GuestOK=false when ReadOnly=false, got (%+v, %v)", guestWritable, err)
	}
	noRecycle, err := sambashares.NormalizeShareOptions(sambashares.ShareOptions{RecycleBin: false, RecycleDir: "#recycle", RecycleExcludeTemp: true, HideRecycleDir: true}, false)
	if err != nil || noRecycle.RecycleDir != "" || noRecycle.RecycleExcludeTemp || noRecycle.HideRecycleDir {
		t.Fatalf("expected recycle sub-options cleared when RecycleBin=false, got (%+v, %v)", noRecycle, err)
	}

	if got := sambashares.MergeVetoFiles("", true, false); got != "/.DS_Store/Thumbs.db/desktop.ini/.Spotlight-V100/.Trashes/._*/" {
		t.Fatalf("MergeVetoFiles(junk, !macOS) = %q", got)
	}
	if got := sambashares.MergeVetoFiles("/*.exe/._*/Thumbs.db/", true, true); got != "/*.exe/.DS_Store/Thumbs.db/desktop.ini/.Spotlight-V100/.Trashes/" {
		t.Fatalf("MergeVetoFiles(custom+macOS) = %q", got)
	}
	if got := sambashares.MergeVetoFiles("/*.exe/.DS_Store/Thumbs.db/._*/", false, false); got != "/*.exe/" {
		t.Fatalf("MergeVetoFiles(custom only) = %q", got)
	}

	if got := sambashares.MergeHideFiles("/secret/", ".recycle", "#recycle", true); got != "/secret/#recycle/" {
		t.Fatalf("MergeHideFiles(rename) = %q", got)
	}
	if got := sambashares.MergeHideFiles("/secret/#recycle/", "#recycle", "#recycle", false); got != "/secret/" {
		t.Fatalf("MergeHideFiles(disable) = %q", got)
	}

	for _, valid := range []string{"", "#recycle", "@recycle", "Papierkorb", "Gelöschte Dateien"} {
		got, err := sambashares.ValidateRecycleDir(valid)
		if err != nil || got == "" {
			t.Fatalf("ValidateRecycleDir(%q) = (%q, %v)", valid, got, err)
		}
	}
	for _, invalid := range []string{"..", ".", "/etc", "foo/bar", "foo\\bar", "bad%name", "trail.", "a:b"} {
		if _, err := sambashares.ValidateRecycleDir(invalid); err == nil {
			t.Fatalf("ValidateRecycleDir(%q) succeeded, want error", invalid)
		}
	}
}

func TestParseTestparmOutputConvenienceOptions(t *testing.T) {
	// testparm -s prints keys alphabetically, so hide files appears before recycle:repository and vfs objects.
	out := `
[media]
	path = /srv/media
	read only = Yes
	browseable = No
	guest ok = Yes
	hide dot files = No
	hide files = /#recycle/
	veto files = /.DS_Store/Thumbs.db/desktop.ini/.Spotlight-V100/.Trashes/
	vfs objects = catia fruit streams_xattr recycle
	recycle:exclude = *.tmp|*.temp|~$*|*.part|*.crdownload
	recycle:repository = #recycle
	fruit:time machine = Yes
`
	shares := sambashares.ParseTestparmOutput(out)
	if len(shares) != 1 {
		t.Fatalf("shares = %+v, want 1", shares)
	}
	s := shares[0]
	if !s.Hidden || !s.RecycleBin || s.RecycleDir != "#recycle" || !s.RecycleExcludeTemp || !s.HideRecycleDir ||
		!s.MacOS || !s.TimeMachine || !s.ShowDotFiles || !s.BlockJunkFiles || !s.GuestOK {
		t.Fatalf("parsed options = %+v, want all true with RecycleDir=#recycle", s)
	}
}

func TestCreateAndUpdateShareWithConvenienceOptions(t *testing.T) {
	ctx := context.Background()
	runner := newFakeEditRunner("[global]\n   workgroup = LAB\n")
	runner.files["/etc/samba/smb.d/custom.conf"] = "[custom]\n\tpath = /srv/custom\n\tread only = no\n\tvalid users = staff\n\tvfs objects = shadow_copy2\n"

	err := sambashares.Create(ctx, runner, sambashares.ShareInput{
		Name:       "timemachine",
		Path:       "/srv/tm",
		ReadOnly:   false,
		ValidUsers: "staff",
		Options: sambashares.ShareOptions{
			Hidden:      true,
			RecycleBin:  true,
			RecycleDir:  "#recycle",
			MacOS:       true,
			TimeMachine: true,
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	dropIn := runner.files["/etc/samba/smb.d/timemachine.conf"]
	for _, want := range []string{
		"browseable = no",
		"vfs objects = catia fruit streams_xattr recycle",
		"recycle:repository = #recycle",
		"fruit:metadata = stream",
		"fruit:time machine = yes",
	} {
		if !strings.Contains(dropIn, want) {
			t.Errorf("drop-in missing %q:\n%s", want, dropIn)
		}
	}

	// Update existing share with custom vfs_objects: preserves shadow_copy2 and adds managed modules.
	err = sambashares.Update(ctx, runner, "custom", sambashares.ShareInput{
		Name:       "custom",
		Path:       "/srv/custom",
		ReadOnly:   false,
		ValidUsers: "staff",
		Options: sambashares.ShareOptions{
			Hidden:     true,
			RecycleBin: true,
		},
	})
	if err != nil {
		t.Fatalf("Update(enable) error = %v", err)
	}
	updated := runner.files["/etc/samba/smb.d/custom.conf"]
	if !strings.Contains(updated, "vfs objects = shadow_copy2 recycle") {
		t.Errorf("custom vfs module not preserved:\n%s", updated)
	}
	if !strings.Contains(updated, "browseable = no") || !strings.Contains(updated, "recycle:keeptree = yes") {
		t.Errorf("recycle/hidden options missing:\n%s", updated)
	}

	// Disabling options removes managed keys while keeping shadow_copy2 intact.
	err = sambashares.Update(ctx, runner, "custom", sambashares.ShareInput{
		Name:       "custom",
		Path:       "/srv/custom",
		ReadOnly:   false,
		ValidUsers: "staff",
		Options:    sambashares.ShareOptions{},
	})
	if err != nil {
		t.Fatalf("Update(disable) error = %v", err)
	}
	cleared := runner.files["/etc/samba/smb.d/custom.conf"]
	if !strings.Contains(cleared, "vfs objects = shadow_copy2") {
		t.Errorf("expected shadow_copy2 to remain:\n%s", cleared)
	}
	for _, unwanted := range []string{"browseable", "recycle:", "fruit:", "hide dot files", "hide files", "veto files", "delete veto files", "guest ok"} {
		if strings.Contains(cleared, unwanted) {
			t.Errorf("stale option %q remained after disabling:\n%s", unwanted, cleared)
		}
	}

	// Read-only guest share with empty ValidUsers stays active (no available = no).
	err = sambashares.Create(ctx, runner, sambashares.ShareInput{
		Name:       "publicro",
		Path:       "/srv/publicro",
		ReadOnly:   true,
		ValidUsers: "",
		Options: sambashares.ShareOptions{
			RecycleBin:         true,
			RecycleDir:         "#recycle",
			RecycleExcludeTemp: true,
			HideRecycleDir:     true,
			ShowDotFiles:       true,
			BlockJunkFiles:     true,
			GuestOK:            true,
		},
	})
	if err != nil {
		t.Fatalf("Create(guest) error = %v", err)
	}
	guestDropIn := runner.files["/etc/samba/smb.d/publicro.conf"]
	if strings.Contains(guestDropIn, "available = no") {
		t.Errorf("guest share should not be deactivated:\n%s", guestDropIn)
	}
	for _, want := range []string{
		"guest ok = yes",
		"hide dot files = no",
		"hide files = /#recycle/",
		"recycle:exclude = *.tmp|*.temp|~$*|*.part|*.crdownload",
		"veto files = /.DS_Store/Thumbs.db/desktop.ini/.Spotlight-V100/.Trashes/._*/",
		"delete veto files = yes",
	} {
		if !strings.Contains(guestDropIn, want) {
			t.Errorf("guest drop-in missing %q:\n%s", want, guestDropIn)
		}
	}

	// Regression: enabling HideRecycleDir then disabling it must never leak @@END@@ into hide files.
	runner.files["/etc/samba/smb.d/Test.conf"] = "[Test]\n\tpath = /srv\n\tread only = no\n\tvalid users = staff\n\thide files = /@@END@@/"
	err = sambashares.Update(ctx, runner, "Test", sambashares.ShareInput{
		Name:       "Test",
		Path:       "/srv",
		ReadOnly:   false,
		ValidUsers: "staff",
		Options: sambashares.ShareOptions{
			RecycleBin:     true,
			RecycleDir:     "Papierkorb",
			HideRecycleDir: true,
		},
	})
	if err != nil {
		t.Fatalf("Update(Test enable hide) error = %v", err)
	}
	testDropIn := runner.files["/etc/samba/smb.d/Test.conf"]
	if !strings.HasSuffix(testDropIn, "\n") {
		t.Errorf("Test drop-in should end with newline:\n%q", testDropIn)
	}
	if strings.Contains(testDropIn, "@@END@@") {
		t.Errorf("Test drop-in leaked @@END@@:\n%s", testDropIn)
	}
	if !strings.Contains(testDropIn, "hide files = /Papierkorb/") {
		t.Errorf("Test drop-in missing hide files:\n%s", testDropIn)
	}

	err = sambashares.Update(ctx, runner, "Test", sambashares.ShareInput{
		Name:       "Test",
		Path:       "/srv",
		ReadOnly:   false,
		ValidUsers: "staff",
		Options: sambashares.ShareOptions{
			RecycleBin:     true,
			RecycleDir:     "Papierkorb",
			HideRecycleDir: false,
		},
	})
	if err != nil {
		t.Fatalf("Update(Test disable hide) error = %v", err)
	}
	testDropIn = runner.files["/etc/samba/smb.d/Test.conf"]
	if strings.Contains(testDropIn, "hide files") || strings.Contains(testDropIn, "@@END@@") {
		t.Errorf("Test drop-in still contains hide files or @@END@@ after disabling:\n%s", testDropIn)
	}
}
