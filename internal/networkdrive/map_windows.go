//go:build windows

package networkdrive

import (
	"fmt"
	"syscall"
	"unsafe"
)

type netResource struct {
	dwScope       uint32
	dwType        uint32
	dwDisplayType uint32
	dwUsage       uint32
	lpLocalName   *uint16
	lpRemoteName  *uint16
	lpComment     *uint16
	lpProvider    *uint16
}

const resourceTypeDisk = 0x00000001

var (
	mprDLL                  = syscall.NewLazyDLL("mpr.dll")
	procWNetAddConnection2W = mprDLL.NewProc("WNetAddConnection2W")
)

// connectNetworkDrive maps a Windows drive using WNetAddConnection2W so
// credentials never appear in a child process command line.
func connectNetworkDrive(drive, unc, username, password string, savePassword bool) error {
	localNamePtr, err := syscall.UTF16PtrFromString(drive)
	if err != nil {
		return err
	}
	remoteNamePtr, err := syscall.UTF16PtrFromString(unc)
	if err != nil {
		return err
	}

	resource := netResource{
		dwType:       resourceTypeDisk,
		lpLocalName:  localNamePtr,
		lpRemoteName: remoteNamePtr,
	}
	flags := uintptr(ConnectFlags(savePassword))

	var code uintptr
	if username == "" && password == "" {
		// Try NULL/NULL first so existing Explorer guest sessions are reused cleanly;
		// if Windows rejects the local user's implicit credentials (1326/86), retry
		// with explicit empty strings (L""/L"") for an anonymous null session.
		code, _, _ = procWNetAddConnection2W.Call(
			uintptr(unsafe.Pointer(&resource)),
			0,
			0,
			flags,
		)
		if code == 1326 || code == 86 {
			emptyPtr, emptyErr := syscall.UTF16PtrFromString("")
			if emptyErr == nil {
				code, _, _ = procWNetAddConnection2W.Call(
					uintptr(unsafe.Pointer(&resource)),
					uintptr(unsafe.Pointer(emptyPtr)),
					uintptr(unsafe.Pointer(emptyPtr)),
					flags,
				)
			}
		}
	} else {
		userPtr, err := syscall.UTF16PtrFromString(username)
		if err != nil {
			return err
		}
		pwPtr, err := syscall.UTF16PtrFromString(password)
		if err != nil {
			return err
		}
		code, _, _ = procWNetAddConnection2W.Call(
			uintptr(unsafe.Pointer(&resource)),
			uintptr(unsafe.Pointer(pwPtr)),
			uintptr(unsafe.Pointer(userPtr)),
			flags,
		)
	}
	if code != 0 {
		errno := syscall.Errno(code)
		return &CommandError{
			Message: DescribeNetConnectCode(drive, uint32(code)),
			Detail:  Redact(fmt.Sprintf("WNetAddConnection2W failed (code %d): %s", code, errno.Error()), password),
			Code:    uint32(code),
		}
	}
	return nil
}
