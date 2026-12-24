//go:build darwin && !ios && !nsgo_appstore

package apple

import "github.com/ebitengine/purego/objc"

// webPointerLock lets pages lock the pointer, as other engines do. WebKit asks its UI delegate through a private method and refuses when it has none, so a Mac App Store build leaves this out. WebKit itself wants a click or key press first, and releases the pointer for Escape, for a window that is no longer active and for a page that goes away.
func webPointerLock() []objc.MethodDef {
	return []objc.MethodDef{{Cmd: sel("_webViewDidRequestPointerLock:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _, decide objc.ID) {
		allow := uintptr(0)
		if webHandlers[self] != nil {
			allow = 1
		}
		CallBlock(decide, allow)
	}}}
}
