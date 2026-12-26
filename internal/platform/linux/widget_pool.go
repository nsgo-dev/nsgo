//go:build linux && !android

package linux

import (
	"sync"
	"time"
)

const (
	// spareWidgetTarget is how many blank default NsgoView widgets warmSpareWidgets keeps ready.
	spareWidgetTarget = 256
	// spareWidgetSlice bounds how long one low-priority idle pass may build spare widgets.
	spareWidgetSlice = 500 * time.Microsecond
	// gPriorityLow is GLib's G_PRIORITY_LOW (300), below frames (120) and default idle (200).
	gPriorityLow = 300
)

var (
	spareWidgets struct {
		views     []uintptr
		scheduled bool
		sourceID  uint32
	}
	cbWarmSparesOnce sync.Once
	cbWarmSpares     uintptr
)

func warmSparesCallbackPtr() uintptr {
	cbWarmSparesOnce.Do(func() {
		cbWarmSpares = newCallback(warmSparesCallback)
	})
	return cbWarmSpares
}

// warmSpareWidgets tops up the blank NsgoView spare pool at low idle priority
// in bounded slices so frames and input always run first. Creating a GTK widget
// (its CSS node and accessibility context) is most of a view's mount cost;
// building spares while the engine renders on its own goroutine removes that
// work from the commit path.
func warmSpareWidgets() {
	if viewType == 0 || gIdleAddFull == nil || spareWidgets.scheduled || len(spareWidgets.views) >= spareWidgetTarget {
		return
	}
	spareWidgets.scheduled = true
	spareWidgets.sourceID = gIdleAddFull(gPriorityLow, warmSparesCallbackPtr(), 0, 0)
}

func warmSparesCallback(uintptr) int32 {
	if viewType == 0 {
		spareWidgets.scheduled = false
		spareWidgets.sourceID = 0
		return 0
	}
	started := time.Now()
	for len(spareWidgets.views) < spareWidgetTarget {
		widget := newBlankViewWidget()
		if widget == 0 {
			spareWidgets.scheduled = false
			spareWidgets.sourceID = 0
			return 0
		}
		spareWidgets.views = append(spareWidgets.views, widget)
		if time.Since(started) >= spareWidgetSlice {
			return 1 // G_SOURCE_CONTINUE
		}
	}
	spareWidgets.scheduled = false
	spareWidgets.sourceID = 0
	return 0 // G_SOURCE_REMOVE
}

// newBlankViewWidget constructs a fresh default-role NsgoView ready to be
// claimed by newViewWidget.
func newBlankViewWidget() uintptr {
	widget := newAccessibleWidget(viewType, -1)
	if widget == 0 {
		return 0
	}
	gObjectRefSink(widget)
	gtkWidgetSetFocusable(widget, 0)
	return widget
}

// takeSpareWidget pops a pre-warmed blank NsgoView from the spare pool, or
// returns 0 when none are ready.
func takeSpareWidget() uintptr {
	n := len(spareWidgets.views)
	if n == 0 {
		return 0
	}
	w := spareWidgets.views[n-1]
	spareWidgets.views[n-1] = 0
	spareWidgets.views = spareWidgets.views[:n-1]
	return w
}

// spareWidgetCount reports how many pre-warmed blank widgets are currently ready.
func spareWidgetCount() int {
	return len(spareWidgets.views)
}

// dropSpareWidgets cancels any pending warm pass and releases all spare widgets.
func dropSpareWidgets() {
	if spareWidgets.sourceID != 0 && gSourceRemove != nil {
		gSourceRemove(spareWidgets.sourceID)
		spareWidgets.sourceID = 0
	}
	spareWidgets.scheduled = false
	for _, w := range spareWidgets.views {
		if w != 0 {
			gObjectUnref(w)
		}
	}
	spareWidgets.views = nil
}
