//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// NSUserInterfaceLayoutDirection's and NSWritingDirection's values.
const (
	layoutLTR  = 0
	layoutRTL  = 1
	writingLTR = 0
	writingRTL = 1
)

var (
	selLayoutDirection     = sel("userInterfaceLayoutDirection")
	selSetLayoutDirection  = sel("setUserInterfaceLayoutDirection:")
	selSetWritingDirection = sel("setBaseWritingDirection:")
)

func nsWritingDirection(rtl bool) int {
	if rtl {
		return writingRTL
	}
	return writingLTR
}

func (s *surface) layoutDirection() int {
	if s.rtl {
		return layoutRTL
	}
	return layoutLTR
}

// directTree lays a view and the views inside it out in the app's
// direction, as its language is written, whatever the system's: the
// fields, scroll bars and native components the surface shows.
func (s *surface) directTree(v objc.ID) {
	if !s.directed || v == 0 {
		return
	}
	want := s.layoutDirection()
	if ffi.GetInt(v, selLayoutDirection) != want {
		ffi.SendInt(v, selSetLayoutDirection, want)
	}
	subs := ffi.GetID(v, sel("subviews"))
	n := ffi.GetUint(subs, sel("count"))
	for i := range n {
		s.directTree(ffi.GetIDOfUint(subs, sel("objectAtIndex:"), i))
	}
}

// inheritLayoutDirection propagates a view's userInterfaceLayoutDirection to
// subviews AppKit adds lazily (such as NSTextField's internal label subview).
func inheritLayoutDirection(self objc.ID, cmd objc.SEL, sub objc.ID) {
	apple.SuperID(self, cmd, sub)
	if sub == 0 {
		return
	}
	want := ffi.GetInt(self, selLayoutDirection)
	if ffi.GetInt(sub, selLayoutDirection) != want {
		ffi.SendInt(sub, selSetLayoutDirection, want)
	}
}

// directMenu lays a menu the surface shows, and its submenus, out in the
// app's direction.
func (s *surface) directMenu(m objc.ID) {
	if !s.directed || m == 0 {
		return
	}
	ffi.SendInt(m, selSetLayoutDirection, s.layoutDirection())
	items := ffi.GetID(m, sel("itemArray"))
	n := ffi.GetUint(items, sel("count"))
	for i := range n {
		s.directMenu(ffi.GetID(ffi.GetIDOfUint(items, sel("objectAtIndex:"), i), sel("submenu")))
	}
}
