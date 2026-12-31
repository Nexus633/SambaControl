// Package mcpipc provides lightweight, best-effort cross-process notifications
// so an external MCP server invocation can ask a running Samba Control desktop
// instance to reload local stores and refresh its UI. Secrets are never sent.
package mcpipc

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
)

// Event describes a non-secret state change notification from MCP to the GUI.
type Event struct {
	Scope               string   `json:"scope"`
	ProfileID           string   `json:"profileId,omitempty"`
	Action              string   `json:"action,omitempty"`
	Drive               string   `json:"drive,omitempty"`
	Share               string   `json:"share,omitempty"`
	ConnectedProfileIDs []string `json:"connectedProfileIds,omitempty"`
	Timestamp           string   `json:"timestamp"`
}

// Notifier sends best-effort refresh events to a running desktop instance.
type Notifier interface {
	Notify(event Event) error
}

// DeliveryNotifier optionally reports whether a running desktop instance
// actually received the event (true) or was not running (false).
type DeliveryNotifier interface {
	NotifyDelivered(event Event) (bool, error)
}

// NotifyWithDelivery sends event and reports whether a running GUI received it.
func NotifyWithDelivery(n Notifier, event Event) (bool, error) {
	if n == nil {
		return false, nil
	}
	if dn, ok := n.(DeliveryNotifier); ok {
		return dn.NotifyDelivered(event)
	}
	return false, n.Notify(event)
}

// Listener receives refresh events from MCP server processes until closed.
type Listener interface {
	Close() error
}

// EndpointID derives a deterministic, collision-resistant short identifier for dataDir.
func EndpointID(dataDir string) string {
	cleaned := strings.ToLower(filepath.Clean(strings.TrimSpace(dataDir)))
	sum := sha256.Sum256([]byte(cleaned))
	return hex.EncodeToString(sum[:8])
}

// NewNotifier creates a platform-specific best-effort Notifier for dataDir.
func NewNotifier(dataDir string) Notifier {
	return newPlatformNotifier(dataDir)
}

// StartListener starts a platform-specific IPC listener for dataDir.
func StartListener(dataDir string, onEvent func(Event)) (Listener, error) {
	return startPlatformListener(dataDir, onEvent)
}
