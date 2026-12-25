//go:build unix

package restart

import (
	"os"
	"syscall"
	"testing"
)

func inodeOf(t *testing.T, path string) (uint64, bool) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return st.Ino, true
	}
	return 0, false
}
