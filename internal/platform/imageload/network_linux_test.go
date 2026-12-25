package imageload

import "testing"

func TestNetworkFS(t *testing.T) {
	for _, fs := range []struct {
		name  string
		magic uint32
		want  bool
	}{
		{"nfs", 0x6969, true},
		{"smbfs", 0x517b, true},
		{"cifs", 0xff534d42, true},
		{"smb2", 0xfe534d42, true},
		{"9p", 0x01021997, true},
		{"fuse", 0x65735546, true},
		{"ext4", 0xef53, false},
		{"btrfs", 0x9123683e, false},
		{"tmpfs", 0x01021994, false},
		{"xfs", 0x58465342, false},
		{"overlayfs", 0x794c7630, false},
	} {
		if got := networkFS(fs.magic); got != fs.want {
			t.Errorf("networkFS(%s) = %v, want %v", fs.name, got, fs.want)
		}
	}
}
