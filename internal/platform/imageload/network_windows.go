package imageload

import (
	"syscall"
	"unsafe"
)

var (
	getVolumePathName = syscall.NewLazyDLL("kernel32.dll").NewProc("GetVolumePathNameW")
	getDriveType      = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDriveTypeW")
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
	if ok, _, _ := getVolumePathName.Call(uintptr(unsafe.Pointer(&p[0])), uintptr(unsafe.Pointer(&root[0])), uintptr(len(root))); ok == 0 {
		return false
	}
	t, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(&root[0])))
	return t == driveRemote
}
