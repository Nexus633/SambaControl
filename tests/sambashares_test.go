package tests

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestParseTestparmOutputListsSharesWithoutGlobalSettings(t *testing.T) {
	output := `# Global parameters
[global]
	workgroup = LAB
	server role = standalone server
[public]
	path = /srv/samba/public
	comment = Shared files
	read only = No
	valid users = samba-test
[archive]
	path = /srv/archive
	comment = Long term files
	read only = Yes`

	shares := sambashares.ParseTestparmOutput(output)
	if len(shares) != 2 {
		t.Fatalf("got %d shares, want 2: %#v", len(shares), shares)
	}
	if shares[0].Name != "public" || shares[0].Path != "/srv/samba/public" || shares[0].Comment != "Shared files" {
		t.Fatalf("first share = %#v", shares[0])
	}
	if shares[0].ReadOnly || shares[0].ValidUsers != "samba-test" {
		t.Fatalf("public access = %#v, want writable to samba-test", shares[0])
	}
	if shares[1].Name != "archive" || !shares[1].ReadOnly {
		t.Fatalf("archive share = %#v, want read-only", shares[1])
	}
}

func TestParseTestparmOutputDefaultsSharesToReadOnly(t *testing.T) {
	shares := sambashares.ParseTestparmOutput("[dropbox]\npath = /srv/dropbox\ncomment = \"incoming = files\"")
	if len(shares) != 1 {
		t.Fatalf("got %d shares, want 1", len(shares))
	}
	if !shares[0].ReadOnly {
		t.Fatal("share without an explicit writable setting should default to read-only")
	}
	if shares[0].Comment != "incoming = files" {
		t.Fatalf("comment = %q, want embedded equals preserved", shares[0].Comment)
	}
}

func TestParseTestparmOutputSupportsWritableAliasAndSpecialShares(t *testing.T) {
	output := `[homes]
	comment = Home Directories
	writable = yes
[print$]
	path = /var/lib/samba/printers`
	shares := sambashares.ParseTestparmOutput(output)
	if len(shares) != 2 {
		t.Fatalf("got %d shares, want 2", len(shares))
	}
	if shares[0].ReadOnly || !shares[0].Special {
		t.Fatalf("homes share = %#v, want writable special share", shares[0])
	}
	if !shares[1].Special || shares[1].Path != "/var/lib/samba/printers" {
		t.Fatalf("print$ share = %#v, want special share and path", shares[1])
	}
}

func TestListRunsOnlyReadOnlyTestparmCommand(t *testing.T) {
	runner := &fakeShareRunner{output: "[docs]\npath = /srv/docs\nread only = Yes"}
	shares, err := sambashares.List(context.Background(), runner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(shares) != 1 || shares[0].Name != "docs" {
		t.Fatalf("List() shares = %#v", shares)
	}
	if !reflect.DeepEqual(runner.commands, []string{"testparm -s"}) {
		t.Fatalf("remote commands = %v, want only read-only testparm -s", runner.commands)
	}
}

func TestListReturnsRemoteCommandError(t *testing.T) {
	wantErr := errors.New("testparm failed")
	_, err := sambashares.List(context.Background(), &fakeShareRunner{err: wantErr})
	if !errors.Is(err, wantErr) {
		t.Fatalf("List() error = %v, want %v", err, wantErr)
	}
}

type fakeShareRunner struct {
	output   string
	err      error
	commands []string
}

func (r *fakeShareRunner) Output(_ context.Context, command string) (string, error) {
	r.commands = append(r.commands, command)
	return r.output, r.err
}
