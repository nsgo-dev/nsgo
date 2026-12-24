//go:build darwin

package apple

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webFullScreenState is WKWebView's key for its WKFullscreenState, observable since macOS 13 and iOS 16.
const webFullScreenState = "fullscreenState"

// allowWebFullScreen lets the pages of a view made with config put an element in full screen, which WebKit refuses by default and shows in a window of its own (macOS 12.3, iOS 15.4).
func allowWebFullScreen(config objc.ID) {
	const allow = "setElementFullscreenEnabled:"
	if preferences := config.Send(sel("preferences")); responds(preferences, allow) {
		preferences.Send(sel(allow), true)
	}
}

func (w *Web) observeFullScreen() {
	if responds(w.web, webFullScreenState) {
		w.web.Send(sel("addObserver:forKeyPath:options:context:"), w.handler, NSString(webFullScreenState), uint(0), uintptr(0))
	}
}

func (w *Web) unobserveFullScreen() {
	if responds(w.web, webFullScreenState) {
		w.web.Send(sel("removeObserver:forKeyPath:context:"), w.handler, NSString(webFullScreenState), uintptr(0))
	}
}

// fullScreenChanged reports an element that finished entering or leaving full screen. WebKit passes through a state of its own on each way, and goes straight back when it could not enter.
func (w *Web) fullScreenChanged() {
	const out, in = 0, 2 // WKFullscreenState: not in, entering, in, exiting
	state := objc.Send[int](w.web, sel(webFullScreenState))
	if full := state == in; (full || state == out) && full != w.fullScreen {
		w.fullScreen = full
		w.Dispatch(driver.Event{Kind: driver.EventWebFullScreen, Finished: full})
	}
}
