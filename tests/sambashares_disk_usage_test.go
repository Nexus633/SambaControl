package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestBuildDiskUsageCommandQuotesPathsAndSkipsInvalid(t *testing.T) {
	cmd := sambashares.BuildDiskUsageCommand([]string{
		"/srv/samba/public",
		"/srv/my share/it's here",
		"/srv/samba/public/",
		"relative/path",
		"/home/%S",
		"",
	})
	if cmd == "" {
		t.Fatal("BuildDiskUsageCommand() = empty, want command")
	}
	if !strings.Contains(cmd, `'/srv/samba/public'`) {
		t.Errorf("command missing quoted /srv/samba/public: %s", cmd)
	}
	if !strings.Contains(cmd, `'/srv/my share/it'\''s here'`) {
		t.Errorf("command missing shellQuoted path with spaces/apostrophe: %s", cmd)
	}
	if strings.Contains(cmd, "relative/path") || strings.Contains(cmd, "%S") {
		t.Errorf("command included invalid paths: %s", cmd)
	}
	if strings.Count(cmd, "/srv/samba/public") != 1 {
		t.Errorf("duplicate path was not deduplicated: %s", cmd)
	}
	if got := sambashares.BuildDiskUsageCommand([]string{"", "relative"}); got != "" {
		t.Errorf("BuildDiskUsageCommand(invalid) = %q, want empty", got)
	}
}

func TestParseDiskUsageOutput(t *testing.T) {
	output := strings.Join([]string{
		"/srv/samba/public\t/dev/sda1 52428800 10485760 41943040 20% /srv/samba/public",
		"/srv/media\t/dev/nvme0n1p1 104857600 94371840 10485760 90% /mnt/My Media Drive",
		"/srv/empty\ttmpfs 0 0 0 - /srv/empty",
		"malformed-line-without-tab",
		"relative/path\t/dev/sda1 100 10 90 10% /",
	}, "\n")

	parsed := sambashares.ParseDiskUsageOutput(output)
	if len(parsed) != 3 {
		t.Fatalf("len(parsed) = %d, want 3: %#v", len(parsed), parsed)
	}

	pub := parsed["/srv/samba/public"]
	if pub.TotalBytes != 52428800*1024 || pub.UsedBytes != 10485760*1024 || pub.AvailableBytes != 41943040*1024 {
		t.Errorf("public bytes = %+v", pub)
	}
	if pub.UsedPercent != 20 || pub.MountPoint != "/srv/samba/public" {
		t.Errorf("public meta = %+v", pub)
	}

	media := parsed["/srv/media"]
	if media.UsedPercent != 90 || media.MountPoint != "/mnt/My Media Drive" {
		t.Errorf("media = %+v, want mountPoint '/mnt/My Media Drive'", media)
	}
}

type fakeDiskUsageRunner struct {
	output   string
	err      error
	commands []string
}

func (r *fakeDiskUsageRunner) Output(_ context.Context, command string) (string, error) {
	r.commands = append(r.commands, command)
	return r.output, r.err
}

func TestAttachDiskUsagePopulatesSharesAndIgnoresMissing(t *testing.T) {
	shares := []sambashares.Share{
		{Name: "public", Path: "/srv/samba/public", Special: false},
		{Name: "missing", Path: "/srv/missing", Special: false},
		{Name: "homes", Path: "/home", Special: true},
	}
	runner := &fakeDiskUsageRunner{
		output: "/srv/samba/public\t/dev/sda1 1048576 524288 524288 50% /srv",
	}

	sambashares.AttachDiskUsage(context.Background(), runner, shares)

	if len(runner.commands) != 1 {
		t.Fatalf("commands = %d, want 1", len(runner.commands))
	}
	if shares[0].DiskUsage == nil || shares[0].DiskUsage.TotalBytes != 1048576*1024 {
		t.Fatalf("shares[0].DiskUsage = %+v, want populated", shares[0].DiskUsage)
	}
	if shares[1].DiskUsage != nil {
		t.Errorf("shares[1].DiskUsage = %+v, want nil", shares[1].DiskUsage)
	}
	if shares[2].DiskUsage != nil {
		t.Errorf("special share DiskUsage = %+v, want nil", shares[2].DiskUsage)
	}

	// Command failure must never panic or corrupt shares.
	errRunner := &fakeDiskUsageRunner{err: errors.New("df failed")}
	sambashares.AttachDiskUsage(context.Background(), errRunner, shares)
}
