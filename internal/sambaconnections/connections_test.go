package sambaconnections

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type fakeRunner struct {
	output  string
	err     error
	command string
}

func (r *fakeRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.command = command
	return r.output, r.err
}

func TestListParsesAndDeduplicatesSessions(t *testing.T) {
	runner := &fakeRunner{output: `{"sessions":{
		"1":{"username":"alice","remote_machine":"192.168.1.10","hostname":"alice-pc","connect_time":"2026-12-26T10:00:00"},
		"2":{"username":"bob","remote_machine":"192.168.1.11","hostname":"bob-pc"},
		"3":{"username":"alice","remote_machine":"192.168.1.10","hostname":"alice-pc"}
	}}`}
	connections, err := List(context.Background(), runner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if runner.command != "smbstatus -j" {
		t.Errorf("command = %q, want smbstatus -j", runner.command)
	}
	want := []Connection{
		{Username: "alice", RemoteMachine: "192.168.1.10", Hostname: "alice-pc", ConnectTime: "2026-12-26T10:00:00"},
		{Username: "bob", RemoteMachine: "192.168.1.11", Hostname: "bob-pc"},
	}
	if !reflect.DeepEqual(connections, want) {
		t.Errorf("connections = %#v, want %#v", connections, want)
	}
}

func TestListReturnsEmptySlice(t *testing.T) {
	connections, err := List(context.Background(), &fakeRunner{output: `{"sessions":{}}`})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if connections == nil {
		t.Fatal("connections = nil, want an empty slice")
	}
	if len(connections) != 0 {
		t.Errorf("len(connections) = %d, want 0", len(connections))
	}
}

func TestListErrors(t *testing.T) {
	if _, err := List(context.Background(), &fakeRunner{err: errors.New("smbstatus failed")}); err == nil {
		t.Fatal("List() error = nil, want an error")
	}
	if _, err := List(context.Background(), &fakeRunner{output: `not json`}); err == nil {
		t.Fatal("List() error = nil, want a JSON error")
	}
}
