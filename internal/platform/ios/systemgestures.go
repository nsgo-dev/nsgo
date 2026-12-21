//go:build ios

package ios

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func (s *surface) setSystemGestureEdges(edges driver.SystemGestureEdge) {
	if s.gestureEdges == edges {
		return
	}
	s.gestureEdges = edges
	update := sel("setNeedsUpdateOfScreenEdgesDeferringSystemGestures")
	if c := s.viewController(); c != 0 && ffi.GetBoolOfSel(c, sel("respondsToSelector:"), update) {
		ffi.Send(c, update)
	}
	for c, v := range sheets {
		if v.surface == s && ffi.GetBoolOfSel(c, sel("respondsToSelector:"), update) {
			ffi.Send(c, update)
		}
	}
}
