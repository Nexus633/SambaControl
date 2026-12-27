//go:build !windows

package networkdrive

func activeOEMCodePage() uint32 {
	return 850
}
