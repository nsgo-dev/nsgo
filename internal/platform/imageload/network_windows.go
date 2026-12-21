package imageload

import (
	"syscall"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// driveRemote is DRIVE_REMOTE: a mapped network drive or a UNC share.
const driveRemote = 4

func onNetworkVolume(path string) bool {
	p, err := syscall.UTF16FromString(path)
	if err != nil {
		return false
	}
	// The volume's root is never longer than the path and its separator.
	root := make([]uint16, len(p)+1)
	if ffi.GetVolumePathNameW(&p[0], &root[0], uintptr(len(root))) == 0 {
		return false
	}
	return ffi.GetDriveTypeW(&root[0]) == driveRemote
}
