//go:build !windows

package networkdrive

import "os/exec"

func hideCommandWindow(command *exec.Cmd) {}
