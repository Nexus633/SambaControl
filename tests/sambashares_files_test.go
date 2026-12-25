package tests

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"SambaClient/internal/sambashares"
)

type fileRunner struct {
	outputs  map[string]string
	errs     map[string]error
	commands []string
}

func (r *fileRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.commands = append(r.commands, command)
	if err, ok := r.errs[command]; ok {
		return "", err
	}
	if output, ok := r.outputs[command]; ok {
		return output, nil
	}
	switch command {
	case "id -un":
		return "root", nil
	case "id -u":
		return "0", nil
	}
	return "", nil
}

func TestListDirectoriesReturnsSortedSubdirectories(t *testing.T) {
	runner := &fileRunner{
		outputs: map[string]string{
			"test -d '/srv/share'": "",
			"find '/srv/share' -mindepth 1 -maxdepth 1 -type d -printf '%f\\n%p\\n'": "zeta\n/srv/share/zeta\nalpha\n/srv/share/alpha\n",
		},
	}
	entries, err := sambashares.ListDirectories(context.Background(), runner, "/srv/share")
	if err != nil {
		t.Fatalf("ListDirectories() error = %v", err)
	}
	want := []sambashares.DirectoryEntry{
		{Name: "alpha", Path: "/srv/share/alpha"},
		{Name: "zeta", Path: "/srv/share/zeta"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("ListDirectories() = %#v, want %#v", entries, want)
	}
}

func TestCreateDirectoryCreatesMissingFolder(t *testing.T) {
	runner := &fileRunner{
		errs: map[string]error{"test -d '/srv/new'": errors.New("not a directory")},
	}
	if err := sambashares.CreateDirectory(context.Background(), runner, "/srv/new"); err != nil {
		t.Fatalf("CreateDirectory() error = %v", err)
	}
	if got := runner.commands[len(runner.commands)-1]; got != "mkdir '/srv/new'" {
		t.Fatalf("last command = %q, want mkdir", got)
	}
}

func TestCreateDirectoryRejectsExistingFolder(t *testing.T) {
	runner := &fileRunner{outputs: map[string]string{"test -d '/srv/new'": ""}}
	err := sambashares.CreateDirectory(context.Background(), runner, "/srv/new")
	if err == nil {
		t.Fatal("CreateDirectory() error = nil, want existing folder")
	}
	for _, command := range runner.commands {
		if command == "mkdir '/srv/new'" {
			t.Fatalf("mkdir ran for existing folder: %v", runner.commands)
		}
	}
}

func TestCreateDirectoryRejectsRelativePath(t *testing.T) {
	runner := &fileRunner{}
	if err := sambashares.CreateDirectory(context.Background(), runner, "relative/new"); err == nil {
		t.Fatal("CreateDirectory() error = nil, want relative path rejection")
	}
	if len(runner.commands) != 0 {
		t.Fatalf("commands ran for invalid path: %v", runner.commands)
	}
}
