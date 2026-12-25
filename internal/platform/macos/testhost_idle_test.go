//go:build darwin && !ios && nsgotest

package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Asking for the idle time only reads it, so an offscreen test of an app that does goes on.
func TestOffscreenAcceptsIdleTime(t *testing.T) {
	accept := offscreenGuard(t.Errorf)
	if !accept(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemIdleTime, Count: 1}}}) {
		t.Error("reading the idle time is refused")
	}
	if !accept(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemFrame}}}) {
		t.Error("the batches after it are refused")
	}
}
