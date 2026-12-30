package tests

import (
	"testing"

	"SambaClient/internal/appcore"
	"SambaClient/internal/hostprobe"
	"SambaClient/internal/serverprofile"
	"golang.org/x/crypto/ssh"
)

func TestLoadQuickMountServerSharesRequiresPasswordOrProfile(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())

	if _, err := app.LoadQuickMountServerShares(appcore.QuickMountConnectRequest{
		ProfileID: "missing-profile",
	}); err == nil {
		t.Fatal("LoadQuickMountServerShares(missing) error = nil, want error")
	}

	created, err := app.CreateServerProfile(serverprofile.Profile{
		Name:     "Samba RHEL",
		Host:     "192.168.178.115",
		Port:     22,
		Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}

	res, err := app.LoadQuickMountServerShares(appcore.QuickMountConnectRequest{
		ProfileID: created.ID,
	})
	if err != nil {
		t.Fatalf("LoadQuickMountServerShares() error = %v", err)
	}
	if res.Connected || !res.RequiresPassword {
		t.Fatalf("res = %+v, want Connected=false and RequiresPassword=true", res)
	}
}

func TestLoadQuickMountServerSharesKeepsPromptingForSudoWhenCached(t *testing.T) {
	app := appcore.NewAppWithDataDir(t.TempDir())
	created, err := app.CreateServerProfile(serverprofile.Profile{
		Name:     "Samba sudo",
		Host:     "192.168.178.102",
		Port:     22,
		Username: "admin",
	})
	if err != nil {
		t.Fatalf("CreateServerProfile() error = %v", err)
	}

	appcore.SetQuickMountTestSession(app, created.ID, &ssh.Client{}, hostprobe.PrivilegeSudoPasswordRequired)
	res, err := app.LoadQuickMountServerShares(appcore.QuickMountConnectRequest{
		ProfileID: created.ID,
	})
	if err != nil {
		t.Fatalf("LoadQuickMountServerShares() error = %v", err)
	}
	if !res.Connected || !res.RequiresSudo {
		t.Fatalf("res = %+v, want Connected=true and RequiresSudo=true", res)
	}
}
