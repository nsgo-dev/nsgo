//go:build js && wasm

package harmonyos

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestScrollReportsKeepAGlide holds the page's scroll reports to keeping a glide under way.
func TestScrollReportsKeepAGlide(t *testing.T) {
	m := newMounter(&surface{dispatchFn: func(driver.Event) {}})
	m.views[2] = &view{id: 2, kind: driver.KindScroll}
	now := time.Second
	m.presses.now = func() time.Duration { return now }
	n := &touchNode{id: 2, kind: driver.KindScroll}
	m.presses.glides(2, true)
	for range 20 {
		now += glideSilence / 2
		m.scrolled(2, driver.Point{Y: 10})
	}
	if !m.presses.stopsGlide(n) {
		t.Error("a glide whose scroll reports keep coming is not under way")
	}
	now += glideSilence
	if m.presses.stopsGlide(n) {
		t.Error("a glide with no scroll reports is still under way")
	}
}
