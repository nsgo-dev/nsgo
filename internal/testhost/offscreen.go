package testhost

import (
	"os"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ConsumeOffscreenFlag reports whether the test tool started this test process
// with its private -nsgo.offscreen flag and strips it from os.Args before
// testing.M.Run parses Go's test flags.
func ConsumeOffscreenFlag() bool {
	if len(os.Args) > 1 && os.Args[1] == "-nsgo.offscreen" {
		os.Args = append(os.Args[:1:1], os.Args[2:]...)
		return true
	}
	return false
}

// IsWindowDestroyBatch reports whether b is a single-item surface teardown
// batch, which remains allowed even after an offscreen refusal so tests clean
// up cleanly.
func IsWindowDestroyBatch(b *driver.MountBatch) bool {
	return b != nil && len(b.Items) == 1 && b.Items[0].Kind == driver.ItemWindow &&
		b.Items[0].Window() != nil && b.Items[0].Window().Action == driver.WindowDestroy
}

// OffscreenGuard checks whole batches on a desktop UI thread before applying
// them. Once a batch is refused, later batches may refer to views never
// created, so only window teardown may proceed.
func OffscreenGuard(errorf func(string, ...any)) func(*driver.MountBatch) bool {
	failed := false
	return func(b *driver.MountBatch) bool {
		if IsWindowDestroyBatch(b) {
			return true
		}
		if failed {
			return false
		}
		for i := range b.Items {
			if op := OffscreenRefusal(&b.Items[i]); op != "" {
				failed = true
				if errorf != nil {
					errorf("nsgotest: %s is unavailable with -offscreen", op)
				}
				return false
			}
		}
		return true
	}
}

// OffscreenRefusal limits offscreen desktop tests to a single ordinary window
// and local view updates so new platform services never open system UI by
// default. An empty string accepts the item. Diagnostics report operation
// names only, never view data.
func OffscreenRefusal(it *driver.MountItem) string {
	switch it.Kind {
	case driver.ItemOpenSurface:
		w := it.Surface()
		if w != nil && w.Kind == driver.SurfaceWindow && w.Main && !w.Maximized && w.Parent == 0 && !w.ParentMain {
			return ""
		}
	case driver.ItemWindow:
		// These only lay out and color the window's own title bar. The engine sends the background to match the bar to the top of the content.
		if c := it.Window(); c != nil {
			switch c.Action {
			case driver.WindowSetBackground, driver.WindowSetTitleBar, driver.WindowSetControls:
				return ""
			}
		}
	case driver.ItemCreate:
		switch it.View {
		case driver.KindView, driver.KindText, driver.KindScroll, driver.KindImage, driver.KindCanvas:
			return ""
		}
		return it.Kind.String() + " " + it.View.String()
	case driver.ItemViewProps:
		p := it.ViewProps
		switch {
		case p == nil:
			return ""
		case p.BeyondWindow:
			return it.Kind.String() + " BeyondWindow"
		case p.SelectionArea:
			return it.Kind.String() + " SelectionArea"
		case p.DragFiles != nil:
			return it.Kind.String() + " DragFiles"
		case p.AcceptsValueDrop:
			return it.Kind.String() + " AcceptsValueDrop"
		}
		return ""
	case driver.ItemHistory, driver.ItemBlockNative:
		// History is a no-op on desktop hosts, and ItemBlockNative only updates
		// the surface's pan-blocking state; both are safe offscreen.
		return ""
	case driver.ItemTrimMemory:
		// The runtime sends this when the system is short of memory, not the app, and it only drops caches that are rebuilt on demand.
		return ""
	case driver.ItemIdleTime:
		// Reads how long ago the user's last input was and answers with an event.
		return ""
	case driver.ItemAnnounce:
		// Mount leaves an offscreen test's announcement unsaid, so a running screen reader does not speak it.
		return ""
	case driver.ItemBadge, driver.ItemTaskProgress:
		// Mount leaves the Dock/taskbar/launcher badge and progress alone in an offscreen test.
		return ""
	case driver.ItemAudio:
		// Observing only registers for interruptions and route changes. The other commands stay refused: they load or play a sound, or open or change the output.
		if r, _ := it.Payload.(*driver.AudioRequest); r != nil && r.Command == driver.AudioObserve {
			return ""
		}
	case driver.ItemInsert, driver.ItemRemove, driver.ItemDelete, driver.ItemFrame, driver.ItemViewStyle,
		driver.ItemText, driver.ItemEvents, driver.ItemScrollConfig, driver.ItemScrollContent, driver.ItemImage,
		driver.ItemScrollTo, driver.ItemCanvas, driver.ItemKeymap, driver.ItemFocusStart, driver.ItemTreeOrder, driver.ItemTitle, driver.ItemAnimation,
		driver.ItemZoomTo, driver.ItemImageInfo, driver.ItemSelection, driver.ItemInsertText, driver.ItemEditCommand, driver.ItemCommitComposition, driver.ItemScrollBy, driver.ItemStickyCells,
		driver.ItemAccessibilityLabel, driver.ItemOverflow, driver.ItemAppearance, driver.ItemDirection,
		driver.ItemKeepImage, driver.ItemReleaseImage, driver.ItemReleaseOffscreen, driver.ItemClearTextSelection,
		driver.ItemStatusBar:
		return ""
	}
	return it.Kind.String()
}
