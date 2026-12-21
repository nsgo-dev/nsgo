//go:build darwin && !ios

package macos

import (
	"maps"
	"strconv"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// AppKit hands a tracking area's events to its owner by the area's rect, whatever the window's hit test finds there, so a WKWebView under an NSGo overlay takes the pointer's entries, moves and cursor updates. Some WebKit versions drop them when the hit test lands elsewhere, and others (macOS 26's) do not. NSGo gives each owner of a WKWebView's tracking areas a subclass of its own class that drops them while the web view is covered, so every version behaves alike. Exits always pass, so a covered page can clear :hover (leaveWeb).
var (
	// webTrackingClasses maps a tracking area owner's class to the NSGo subclass that filters it.
	webTrackingClasses = map[objc.Class]objc.Class{}
	// webTrackingOwn holds those subclasses.
	webTrackingOwn = map[objc.Class]bool{}
	// webTrackers maps a filtered owner to the WKWebView whose areas it owns.
	webTrackers = map[objc.ID]objc.ID{}
)

// webTrackingSelectors are the events a filtered owner drops while its web view is covered.
var webTrackingSelectors = []objc.SEL{sel("mouseEntered:"), sel("mouseMoved:"), sel("cursorUpdate:")}

// guardWebTracking gives the owners of web's tracking areas their filtering subclasses. Views, the web view among them, are left alone: key-value observing gives the web view a runtime subclass of its own, which a second one would break.
func guardWebTracking(web objc.ID) {
	if web == 0 {
		return
	}
	areas := ffi.GetID(web, sel("trackingAreas"))
	n := ffi.GetUint(areas, selCount)
	for i := range n {
		owner := ffi.GetID(ffi.GetIDOfUint(areas, sel("objectAtIndex:"), i), sel("owner"))
		if owner == 0 || owner == web || ffi.GetBoolOfID(owner, sel("isKindOfClass:"), objc.ID(apple.Class("NSView"))) {
			continue
		}
		webTrackers[owner] = web
		class := ffi.ClassOf(owner)
		if webTrackingOwn[class] {
			continue
		}
		sub, ok := webTrackingClasses[class]
		if !ok {
			sub = webTrackingClass(class)
			webTrackingClasses[class] = sub
		}
		if sub != 0 {
			loadSetClass()
			ffi.ObjectSetClass(owner, sub)
		}
	}
}

// webTrackingClass registers the subclass of class that drops covered events, 0 when class takes none of them.
func webTrackingClass(class objc.Class) objc.Class {
	var methods []objc.MethodDef
	for _, cmd := range webTrackingSelectors {
		if ffi.GetBoolOfSel(objc.ID(class), sel("instancesRespondToSelector:"), cmd) {
			methods = append(methods, objc.MethodDef{Cmd: cmd, Fn: webTrackingEvent})
		}
	}
	if len(methods) == 0 {
		return 0
	}
	sub := register("NSGoWebTracking"+strconv.Itoa(len(webTrackingClasses)), class, nil, methods)
	webTrackingOwn[sub] = true
	return sub
}

// webTrackingEvent passes an owner's event on unless its web view is covered where the event happened.
func webTrackingEvent(self objc.ID, cmd objc.SEL, event objc.ID) {
	if webCoveredAt(webTrackers[self], event) {
		return
	}
	apple.SuperID(self, cmd, event)
}

// webCoveredAt reports whether the surface's hit test at event's window point lands on a view other than web and its descendants.
func webCoveredAt(web, event objc.ID) bool {
	v := views[web]
	if web == 0 || event == 0 || v == nil || v.surface == nil || v.surface.window == 0 || ffi.GetID(web, selWindow) != v.surface.window {
		return false
	}
	hit := v.surface.hitAt(eventLocation(event))
	return hit != 0 && hit != web && !ffi.GetBoolOfID(hit, sel("isDescendantOf:"), web)
}

// forgetWebTracking drops the owners of web's tracking areas from webTrackers. They keep their subclass, which passes everything once its owner is unknown.
func forgetWebTracking(web objc.ID) {
	maps.DeleteFunc(webTrackers, func(_ objc.ID, w objc.ID) bool {
		return w == web
	})
}
