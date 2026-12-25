package imageload

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// adminSharePath returns path through its drive's administrative share on
// this machine (\\localhost\C$\...), which Windows reaches as a remote drive,
// or skips when the share is not reachable.
func adminSharePath(t *testing.T, path string) string {
	t.Helper()
	vol := filepath.VolumeName(path)
	if len(vol) != 2 || vol[1] != ':' {
		t.Skipf("%s is not on a drive letter", path)
	}
	unc := `\\localhost\` + strings.ToUpper(vol[:1]) + `$` + path[2:]
	if _, err := os.Stat(unc); err != nil {
		t.Skipf("the administrative share is not reachable: %v", err)
	}
	return unc
}

// TestOnNetworkVolumeUNC sees a file reached through a UNC share as on a
// network volume, and the same file through its drive letter as not.
func TestOnNetworkVolumeUNC(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.bin")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if OnNetworkVolume(p) {
		t.Errorf("OnNetworkVolume(%s) = true, want false", p)
	}
	unc := adminSharePath(t, p)
	if !OnNetworkVolume(unc) {
		t.Errorf("OnNetworkVolume(%s) = false, want true", unc)
	}
}
