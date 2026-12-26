//go:build windows

package networkdrive

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

func hideCommandWindow(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
