//go:build darwin && !ios && (nsgotest || nsgoautomation)

package macos

import (
	"errors"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func (t *testSurface) WindowState() (testhost.WindowState, error) {
	var state testhost.WindowState
	var err error
	onMainSync(func() {
		t.follow()
		if t.s.window == 0 || t.s.embedded {
			err = errors.New("the surface has no desktop window")
			return
		}
		visible := ffi.GetBool(t.s.window, sel("isVisible"))
		// A window ordered out is never the key window, whatever AppKit still reports.
		state = testhost.WindowState{Frame: t.s.windowFrame(), Visible: visible, Focused: visible && ffi.GetBool(t.s.window, sel("isKeyWindow"))}
	})
	return state, err
}
