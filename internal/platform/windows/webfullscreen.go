//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ICoreWebView2.
const (
	webAddContainsFullScreenElementChanged = 52
	webGetContainsFullScreenElement        = 54
)

var iidContainsFullScreenElementChanged = parseGUID("e45d98b1-afef-45be-8baf-6c7728867f73")

// listenFullScreen follows the page's element in full screen, which WebView2 fills the view with and leaves the window to the host.
func (wv *webView) listenFullScreen() {
	web := wv.web
	web.subscribe(webAddContainsFullScreenElementChanged, newHandler(&iidContainsFullScreenElementChanged, func(uintptr, unsafe.Pointer) {
		if !wv.closed && wv.web == web {
			wv.setFullScreen(web.getBool(webGetContainsFullScreenElement))
		}
	}))
}

// setFullScreen reports an element of the page entering or leaving full screen and takes the window along, as WebKitGTK does: into full screen unless it is there already, and back only if this put it there.
func (wv *webView) setFullScreen(on bool) {
	if on == wv.fullScreen {
		return
	}
	wv.fullScreen = on
	wv.report(driver.Event{Kind: driver.EventWebFullScreen, Finished: on})
	w := wv.w
	// After WebView2's handler returns, as the window's new size lays the view out again.
	w.post(func() {
		switch {
		case wv.fullScreen && !w.chrome.fullScreen && w.canGoFullScreen():
			wv.tookFullScreen = true
			w.setFullScreen(true, "")
		case !wv.fullScreen && wv.tookFullScreen:
			wv.tookFullScreen = false
			if w.canGoFullScreen() {
				w.setFullScreen(false, "")
			}
		}
	})
}
