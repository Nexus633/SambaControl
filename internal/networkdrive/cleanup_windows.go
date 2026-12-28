//go:build windows

package networkdrive

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	resourceScopeConnected uintptr = 0x00000001
	resourceTypeAny        uintptr = 0x00000000
	errMoreData            uintptr = 234
	errNoMoreItems         uintptr = 259
	errNotConnected        uintptr = 2250
)

var (
	procWNetOpenEnumW         = mprDLL.NewProc("WNetOpenEnumW")
	procWNetEnumResourceW     = mprDLL.NewProc("WNetEnumResourceW")
	procWNetCloseEnum         = mprDLL.NewProc("WNetCloseEnum")
	procWNetCancelConnection2 = mprDLL.NewProc("WNetCancelConnection2W")
)

func listConnectedResources() ([]ConnectedResource, error) {
	var handle uintptr
	code, _, _ := procWNetOpenEnumW.Call(
		resourceScopeConnected,
		resourceTypeAny,
		0,
		0,
		uintptr(unsafe.Pointer(&handle)),
	)
	if code != 0 {
		return nil, &CommandError{
			Code:    uint32(code),
			Message: "Verbundene Netzwerkressourcen konnten nicht gelesen werden",
			Detail:  fmt.Sprintf("WNetOpenEnumW failed (code %d): %s", code, syscall.Errno(code).Error()),
		}
	}
	defer procWNetCloseEnum.Call(handle)

	buf := make([]byte, 16384)
	resources := make([]ConnectedResource, 0)
	entrySize := unsafe.Sizeof(netResource{})

	for {
		count := uint32(0xFFFFFFFF)
		bufSize := uint32(len(buf))
		code, _, _ := procWNetEnumResourceW.Call(
			handle,
			uintptr(unsafe.Pointer(&count)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&bufSize)),
		)
		if code == errMoreData {
			if bufSize == 0 {
				bufSize = uint32(len(buf) * 2)
			}
			buf = make([]byte, bufSize)
			continue
		}
		if code == errNoMoreItems {
			break
		}
		if code != 0 {
			return nil, &CommandError{
				Code:    uint32(code),
				Message: "Verbundene Netzwerkressourcen konnten nicht gelesen werden",
				Detail:  fmt.Sprintf("WNetEnumResourceW failed (code %d): %s", code, syscall.Errno(code).Error()),
			}
		}
		if count == 0 {
			continue
		}
		maxEntries := len(buf) / int(entrySize)
		if int(count) > maxEntries {
			return nil, &CommandError{
				Message: "Verbundene Netzwerkressourcen konnten nicht gelesen werden",
				Detail:  fmt.Sprintf("WNetEnumResourceW returned count %d exceeding buffer capacity %d", count, maxEntries),
			}
		}
		entries := unsafe.Slice((*netResource)(unsafe.Pointer(&buf[0])), int(count))
		for _, entry := range entries {
			resources = append(resources, ConnectedResource{
				LocalName:  windows.UTF16PtrToString(entry.lpLocalName),
				RemoteName: windows.UTF16PtrToString(entry.lpRemoteName),
			})
		}
	}
	return resources, nil
}

func cancelNetworkConnection(target string, force bool) (bool, error) {
	namePtr, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return false, err
	}
	var forceFlag uintptr
	if force {
		forceFlag = 1
	}
	code, _, _ := procWNetCancelConnection2.Call(
		uintptr(unsafe.Pointer(namePtr)),
		uintptr(CancelConnectionFlags(target)),
		forceFlag,
	)
	if code == 0 {
		return true, nil
	}
	if code == errNotConnected {
		return false, nil
	}
	return false, &CommandError{
		Code:    uint32(code),
		Message: fmt.Sprintf("Sitzung %s konnte nicht getrennt werden", target),
		Detail:  fmt.Sprintf("WNetCancelConnection2W(%s) failed (code %d): %s", target, code, syscall.Errno(code).Error()),
	}
}
