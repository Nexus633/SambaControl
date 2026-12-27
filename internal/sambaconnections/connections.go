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

// Runner executes a remote command and returns its output.
type Runner interface {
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
func List(ctx context.Context, runner Runner) ([]Connection, error) {
	output, err := runner.Execute(ctx, "smbstatus -j", "")
	if err != nil {
		return nil, fmt.Errorf("SMB-Verbindungen konnten nicht gelesen werden: %s", remoteerr.Clean(err.Error()))
	}
	var parsed status
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		return nil, fmt.Errorf("SMB-Verbindungsdaten konnten nicht gelesen werden: %w", err)
	}
	sessionIDs := make([]string, 0, len(parsed.Sessions))
	for id := range parsed.Sessions {
		sessionIDs = append(sessionIDs, id)
	}
	sort.Strings(sessionIDs)

	connections := make([]Connection, 0, len(parsed.Sessions))
	indexByKey := make(map[string]int, len(parsed.Sessions))
	for _, id := range sessionIDs {
		session := parsed.Sessions[id]
		username := strings.TrimSpace(session.Username)
		if username == "" {
			username = "anonym"
		}
		remoteMachine := strings.TrimSpace(session.RemoteMachine)
		hostname := strings.TrimSpace(session.Hostname)
		connectTime := strings.TrimSpace(session.ConnectTime)
		key := strings.ToLower(username) + "\x00" + remoteMachine + "\x00" + hostname
		if idx, exists := indexByKey[key]; exists {
			if connections[idx].ConnectTime == "" && connectTime != "" {
				connections[idx].ConnectTime = connectTime
			}
			continue
		}
		indexByKey[key] = len(connections)
		connections = append(connections, Connection{
			Username:      username,
			RemoteMachine: remoteMachine,
			Hostname:      hostname,
			ConnectTime:   connectTime,
		})
	}
	sort.Slice(connections, func(i, j int) bool {
		leftUser := strings.ToLower(connections[i].Username)
		rightUser := strings.ToLower(connections[j].Username)
		if leftUser != rightUser {
			return leftUser < rightUser
		}
		if connections[i].RemoteMachine != connections[j].RemoteMachine {
			return connections[i].RemoteMachine < connections[j].RemoteMachine
		}
		return connections[i].Hostname < connections[j].Hostname
	})
	return connections, nil
}
