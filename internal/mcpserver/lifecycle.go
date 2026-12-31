package mcpserver

import (
	"strconv"
	"strings"
	"time"

	"SambaClient/internal/mcpipc"
)

func (s *Server) touchActivity() {
	s.activityMu.Lock()
	s.lastActivity = s.now()
	s.activityMu.Unlock()
}

// LastActivity returns the timestamp of the most recent authorized MCP call.
func (s *Server) LastActivity() time.Time {
	s.activityMu.Lock()
	defer s.activityMu.Unlock()
	return s.lastActivity
}

func (s *Server) effectiveIdleTimeout() time.Duration {
	if s.cfg.IdleTimeout > 0 {
		return s.cfg.IdleTimeout
	}
	return DefaultIdleTimeout
}

func (s *Server) disconnectOnDisable() int {
	if s.app == nil {
		return 0
	}
	n := s.app.DisconnectAllServers()
	if n == 0 {
		return 0
	}
	s.audit("info", "log.mcpDisabledDisconnected", map[string]string{"count": strconv.Itoa(n)}, "")
	if s.notifier != nil {
		_ = s.notifier.Notify(mcpipc.Event{
			Scope:     "mcpSession",
			Action:    "stopped",
			Timestamp: s.now().UTC().Format(time.RFC3339),
		})
	}
	return n
}

// EnforceGuards enforces the live MCP kill-switch and idle auto-disconnect timeout.
// It returns whether MCP is currently enabled, how many SSH sessions were closed,
// and the disconnect reason ("disabled" or "idle_timeout") if any were closed.
func (s *Server) EnforceGuards() (enabled bool, disconnected int, reason string) {
	if !s.mcpAllowed() {
		n := s.disconnectOnDisable()
		return false, n, "disabled"
	}
	if s.app == nil {
		return true, 0, ""
	}
	active := s.app.ActiveConnectedProfileIDs()
	if len(active) == 0 {
		return true, 0, ""
	}
	timeout := s.effectiveIdleTimeout()
	if s.now().Sub(s.LastActivity()) < timeout {
		return true, 0, ""
	}

	n := s.app.DisconnectAllServers()
	if n > 0 {
		s.audit(
			"info",
			"log.mcpIdleTimeoutDisconnected",
			map[string]string{"minutes": strconv.Itoa(int(timeout.Minutes()))},
			strings.Join(active, ", "),
		)
		if s.notifier != nil {
			_ = s.notifier.Notify(mcpipc.Event{
				Scope:               "mcpSession",
				Action:              "heartbeat",
				ConnectedProfileIDs: []string{},
				Timestamp:           s.now().UTC().Format(time.RFC3339),
			})
		}
		return true, n, "idle_timeout"
	}
	return true, 0, ""
}
