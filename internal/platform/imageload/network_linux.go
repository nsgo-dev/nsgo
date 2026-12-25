package imageload

import "syscall"

func onNetworkVolume(path string) bool {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return false
	}
	return networkFS(uint32(st.Type))
}

// networkFS reports whether a filesystem of statfs's magic number fsType
// reaches a server. FUSE counts, as GNOME's gvfs mounts shares through it,
// as do sshfs and rclone; a local FUSE file read in one pass costs only a
// copy of its encoded bytes, which the decoder reads all of anyway.
func networkFS(fsType uint32) bool {
	switch fsType {
	case 0x6969, // NFS_SUPER_MAGIC
		0x517b,     // SMB_SUPER_MAGIC (smbfs)
		0xff534d42, // CIFS_SUPER_MAGIC
		0xfe534d42, // SMB2_SUPER_MAGIC
		0x01021997, // V9FS_MAGIC (9p, WSL's Windows drives)
		0x00c36400, // CEPH_SUPER_MAGIC
		0x6b414653, // AFS_FS_MAGIC
		0x5346414f, // OPENAFS_SUPER_MAGIC
		0x73757245, // CODA_SUPER_MAGIC
		0x564c,     // NCP_SUPER_MAGIC
		0x65735546: // FUSE_SUPER_MAGIC
		return true
	}
	return false
}
