package tests

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"SambaClient/internal/sambaconnections"
)

type fakeConnectionsRunner struct {
	output  string
	err     error
	command string
}

func (r *fakeConnectionsRunner) Execute(_ context.Context, command, _ string) (string, error) {
	r.command = command
	return r.output, r.err
}

func TestListSambaConnectionsParsesAndDeduplicatesSessions(t *testing.T) {
	runner := &fakeConnectionsRunner{output: `{"sessions":{
		"1":{"username":"alice","remote_machine":"192.168.1.10","hostname":"alice-pc","connect_time":"2026-12-26T10:00:00"},
		"2":{"username":"bob","remote_machine":"192.168.1.11","hostname":"bob-pc"},
		"3":{"username":"alice","remote_machine":"192.168.1.10","hostname":"alice-pc"}
	}}`}
	connections, err := sambaconnections.List(context.Background(), runner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if runner.command != "smbstatus -j" {
		t.Errorf("command = %q, want smbstatus -j", runner.command)
	}
	want := []sambaconnections.Connection{
		{Username: "alice", RemoteMachine: "192.168.1.10", Hostname: "alice-pc", ConnectTime: "2026-12-26T10:00:00"},
		{Username: "bob", RemoteMachine: "192.168.1.11", Hostname: "bob-pc"},
	}
	if !reflect.DeepEqual(connections, want) {
		t.Errorf("connections = %#v, want %#v", connections, want)
	}
}

func TestListSambaConnectionsPrefersNonEmptyConnectTimeRegardlessOfSessionOrder(t *testing.T) {
	runner := &fakeConnectionsRunner{output: `{"sessions":{
		"0":{"username":"alice","remote_machine":"192.168.1.10","hostname":"alice-pc","connect_time":""},
		"9":{"username":"alice","remote_machine":"192.168.1.10","hostname":"alice-pc","connect_time":"2026-12-26T10:00:00"},
		"5":{"username":"","remote_machine":"192.168.1.20","hostname":"guest-pc"}
	}}`}
	want := []sambaconnections.Connection{
		{Username: "alice", RemoteMachine: "192.168.1.10", Hostname: "alice-pc", ConnectTime: "2026-12-26T10:00:00"},
		{Username: "anonym", RemoteMachine: "192.168.1.20", Hostname: "guest-pc"},
	}
	for i := 0; i < 20; i++ {
		connections, err := sambaconnections.List(context.Background(), runner)
		if err != nil {
			t.Fatalf("iteration %d: List() error = %v", i, err)
		}
		if !reflect.DeepEqual(connections, want) {
			t.Fatalf("iteration %d: connections = %#v, want %#v", i, connections, want)
		}
	}
}

func TestListSambaConnectionsReturnsEmptySlice(t *testing.T) {
	connections, err := sambaconnections.List(context.Background(), &fakeConnectionsRunner{output: `{"sessions":{}}`})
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

func TestListSambaConnectionsErrors(t *testing.T) {
	if _, err := sambaconnections.List(context.Background(), &fakeConnectionsRunner{err: errors.New("smbstatus failed")}); err == nil {
		t.Fatal("List() error = nil, want an error")
	}
	if _, err := sambaconnections.List(context.Background(), &fakeConnectionsRunner{output: `not json`}); err == nil {
		t.Fatal("List() error = nil, want a JSON error")
	}
}
