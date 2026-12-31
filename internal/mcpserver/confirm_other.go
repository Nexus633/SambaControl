//go:build !windows

package mcpserver

import (
	"context"
	"fmt"
)

type unsupportedConfirmer struct{}

func newPlatformConfirmer() Confirmer {
	return unsupportedConfirmer{}
}

func (unsupportedConfirmer) Confirm(_ context.Context, req ConfirmRequest) (bool, error) {
	return false, fmt.Errorf("native confirmation dialog is not available on this OS for tool %s; restart with --confirm=chat", req.Tool)
}
