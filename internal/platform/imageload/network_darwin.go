package imageload

import "syscall"

// mntLocal is MNT_LOCAL in <sys/mount.h>: the volume is on local storage.
const mntLocal = 0x1000

func onNetworkVolume(path string) bool {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return false
	}
	return st.Flags&mntLocal == 0
}
