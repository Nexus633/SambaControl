// Package sambaconnections reads active SMB sessions from smbstatus -j.
package sambaconnections

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"SambaClient/internal/remoteerr"
)

// Connection is one active SMB session.
type Connection struct {
	Username      string `json:"username"`
	RemoteMachine string `json:"remote_machine"`
	Hostname      string `json:"hostname"`
	ConnectTime   string `json:"connect_time,omitempty"`
}

type runner interface {
	Execute(ctx context.Context, command, stdin string) (string, error)
}

type status struct {
	Sessions map[string]struct {
		Username      string `json:"username"`
		RemoteMachine string `json:"remote_machine"`
		Hostname      string `json:"hostname"`
		ConnectTime   string `json:"connect_time,omitempty"`
	} `json:"sessions"`
}

// List returns all active SMB sessions, deduplicated by user and endpoint.
// It returns an empty slice (not nil) when there are no sessions.
func List(ctx context.Context, runner runner) ([]Connection, error) {
	output, err := runner.Execute(ctx, "smbstatus -j", "")
	if err != nil {
		return nil, fmt.Errorf("SMB-Verbindungen konnten nicht gelesen werden: %s", remoteerr.Clean(err.Error()))
	}
	var parsed status
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		return nil, fmt.Errorf("SMB-Verbindungsdaten konnten nicht gelesen werden: %w", err)
	}
	connections := make([]Connection, 0, len(parsed.Sessions))
	seen := make(map[string]bool, len(parsed.Sessions))
	for _, session := range parsed.Sessions {
		username := strings.TrimSpace(session.Username)
		if username == "" {
			username = "anonym"
		}
		key := strings.ToLower(username) + "\x00" + strings.TrimSpace(session.RemoteMachine) + "\x00" + strings.TrimSpace(session.Hostname)
		if seen[key] {
			continue
		}
		seen[key] = true
		connections = append(connections, Connection{
			Username:      username,
			RemoteMachine: strings.TrimSpace(session.RemoteMachine),
			Hostname:      strings.TrimSpace(session.Hostname),
			ConnectTime:   strings.TrimSpace(session.ConnectTime),
		})
	}
	sort.Slice(connections, func(i, j int) bool {
		if connections[i].Username != connections[j].Username {
			return strings.ToLower(connections[i].Username) < strings.ToLower(connections[j].Username)
		}
		return connections[i].RemoteMachine < connections[j].RemoteMachine
	})
	return connections, nil
}
