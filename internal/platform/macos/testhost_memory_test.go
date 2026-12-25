//go:build darwin && !ios && nsgotest

package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The runtime trims its caches when the Mac is short of memory, whatever the test does, so an offscreen test goes on.
func TestOffscreenAcceptsMemoryTrim(t *testing.T) {
	accept := offscreenGuard(t.Errorf)
	if !accept(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemTrimMemory, Count: 1}}}) {
		t.Error("the trim is refused")
	}
	if !accept(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemFrame}}}) {
		t.Error("the batches after the trim are refused")
	}
}
