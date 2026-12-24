//go:build !unix

package restart

import "testing"

func inodeOf(t *testing.T, path string) (uint64, bool) {
	t.Helper()
	return 0, false
}
