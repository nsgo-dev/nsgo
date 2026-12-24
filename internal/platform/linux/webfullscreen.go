//go:build linux && !android

package linux

import "github.com/nsgo-dev/nsgo/internal/driver"

// webEnterFullScreenCallback and webLeaveFullScreenCallback report a page's element entering and leaving full screen. They leave the window to WebKitGTK, which puts it in full screen and back unless it was there already: with the signal handled, it would wait for a change of the window's state that nothing makes.
func webEnterFullScreenCallback(page, data uintptr) int32 {
	reportWebFullScreen(data, page, true)
	return 0
}

func webLeaveFullScreenCallback(page, data uintptr) int32 {
	reportWebFullScreen(data, page, false)
	return 0
}

func reportWebFullScreen(data, page uintptr, full bool) {
	if w, v := webOf(data, page); v != nil {
		w.report(v, driver.Event{Kind: driver.EventWebFullScreen, ID: v.id, Finished: full})
	}
}
