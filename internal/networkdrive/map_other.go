//go:build !windows

package networkdrive

import "os/exec"

func connectNetworkDrive(drive, unc, username, password string, savePassword bool) error {
	persistent := "no"
	if savePassword {
		persistent = "yes"
	}
	args := []string{"use", drive, unc, password, "/persistent:" + persistent, "/user:" + username}
	command := exec.Command("net", args...)
	hideCommandWindow(command)
	output, err := command.CombinedOutput()
	if err != nil {
		message := decodeCommandOutput(output)
		if message == "" {
			message = err.Error()
		}
		return &CommandError{
			Message: DescribeNetConnectError(drive, message),
			Detail:  Redact(message, password),
			Code:    ParseNetErrorCode(message),
		}
	}
	return nil
}
