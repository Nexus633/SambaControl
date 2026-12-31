package mcpserver

import "context"

// ConfirmRequest describes a Tier 2 action awaiting explicit user approval.
type ConfirmRequest struct {
	Language    string
	Tool        string
	ActionTitle string
	Target      string
	Summary     string
}

// Confirmer prompts the user before executing a Tier 2 security-critical action.
type Confirmer interface {
	Confirm(ctx context.Context, req ConfirmRequest) (bool, error)
}

// NewPlatformConfirmer returns the default desktop confirmation prompt for the OS.
func NewPlatformConfirmer() Confirmer {
	return newPlatformConfirmer()
}
