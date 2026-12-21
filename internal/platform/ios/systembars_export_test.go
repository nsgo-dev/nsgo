//go:build ios && nsgotest

package ios

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// SystemBarsForTest reads UIKit's status bar, home indicator preference and safe area.
func SystemBarsForTest() (statusHidden, homeAutoHidden bool, safe core.Edges) {
	onMainSync(func() {
		manager := ffi.GetID(ffi.GetID(runner.window, sel("windowScene")), sel("statusBarManager"))
		statusHidden = ffi.GetBool(manager, sel("isStatusBarHidden"))
		homeAutoHidden = ffi.GetBool(runner.controller, sel("prefersHomeIndicatorAutoHidden"))
		safe = runner.environment().SafeArea
	})
	return
}
