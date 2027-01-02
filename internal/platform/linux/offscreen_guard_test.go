//go:build linux && !android

package linux

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestOffscreenBatches(t *testing.T) {
	windowItem := driver.NewOpenSurfaceItem(&driver.SurfaceConfig{Kind: driver.SurfaceWindow, Main: true})
	closeWindow := driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowDestroy})
	hideBar := driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowSetTitleBar, TitleBar: driver.TitleBarHidden, Height: 40})
	moveControls := driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowSetControls})
	viewItem := driver.MountItem{Kind: driver.ItemCreate, View: driver.KindView, ID: 1}
	takeBack := driver.MountItem{Kind: driver.ItemHistory, BackTaken: true}
	block := driver.MountItem{Kind: driver.ItemBlockNative, ID: 1}
	endDrag := []driver.MountItem{{Kind: driver.ItemHistory}, {Kind: driver.ItemBlockNative}}
	for _, it := range []driver.MountItem{
		driver.NewAlertItem(&driver.AlertConfig{}),
		{Kind: driver.ItemSaveFile}, {Kind: driver.ItemPickMedia}, {Kind: driver.ItemPickFiles}, {Kind: driver.ItemPopupMenu},
		{Kind: driver.ItemTray}, {Kind: driver.ItemSetClipboard}, {Kind: driver.ItemOpenURL},
		{Kind: driver.ItemCreate, View: driver.KindNative},
		driver.NewViewPropsItem(1, &driver.ViewProps{BeyondWindow: true}),
		driver.NewOpenSurfaceItem(&driver.SurfaceConfig{Kind: driver.SurfacePanel}),
		driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowShow}),
		driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowToggleFullScreen}),
		{Kind: 255},
	} {
		var message string
		guard := testhost.OffscreenGuard(func(format string, args ...any) {
			message = fmt.Sprintf(format, args...)
		})
		accept := func(items ...driver.MountItem) bool {
			return guard(&driver.MountBatch{Items: items})
		}
		if !accept(windowItem) || !accept(hideBar, moveControls) || !accept(viewItem, takeBack, block) || !accept(endDrag...) || message != "" {
			t.Fatalf("refused window, title bar or in-window drag: %s", message)
		}
		if accept(viewItem, takeBack, block, it) || !strings.Contains(message, "-offscreen") || !strings.Contains(message, it.Kind.String()) {
			t.Errorf("did not reject %s with a diagnostic: %s", it.Kind, message)
		}
		if accept(viewItem) || !accept(closeWindow) {
			t.Errorf("after %s only teardown should proceed", it.Kind)
		}
	}

	t.Run("drawings", func(t *testing.T) {
		var refusals int
		w := &window{opts: Options{test: &testOpen{offscreen: testhost.OffscreenGuard(func(string, ...any) { refusals++ })}}}
		first, later := driver.NewPooledDrawing(nil, nil), driver.NewPooledDrawing(nil, nil)
		// A separate owner must keep its retain when the batch is discarded.
		first.Retain()
		queue := func(items ...driver.MountItem) {
			b := &driver.MountBatch{Items: items}
			driver.RetainBatchDrawings(b)
			w.batches.PushCommit(0, b)
		}
		queue(driver.MountItem{Kind: driver.ItemCanvas, Drawing: first},
			driver.MountItem{Kind: driver.ItemCreate, View: driver.KindNative})
		queue(driver.MountItem{Kind: driver.ItemCanvas, Drawing: later})
		for _, c := range w.batches.DrainCommits() {
			w.apply(c.Batch)
		}
		if refusals != 1 || w.batch != 0 {
			t.Fatalf("refusals = %d, applied = %d, want 1 and 0", refusals, w.batch)
		}
		if !first.InUse() {
			t.Fatal("refusal released another owner's retain")
		}
		first.Release()
		if first.InUse() || later.InUse() {
			t.Errorf("drawing still in use after refusal: first=%v later=%v", first.InUse(), later.InUse())
		}
	})
}

func TestOffscreenViewPropertyDiagnostic(t *testing.T) {
	paths := []string{"private-file"}
	for _, tc := range []struct {
		property string
		props    driver.ViewProps
	}{
		{"BeyondWindow", driver.ViewProps{BeyondWindow: true}},
		{"SelectionArea", driver.ViewProps{SelectionArea: true}},
		{"DragFiles", driver.ViewProps{DragFiles: &paths}},
		{"AcceptsValueDrop", driver.ViewProps{AcceptsValueDrop: true}},
	} {
		t.Run(tc.property, func(t *testing.T) {
			var message string
			guard := testhost.OffscreenGuard(func(format string, args ...any) {
				message = fmt.Sprintf(format, args...)
			})
			apply := func(p *driver.ViewProps) bool {
				return guard(&driver.MountBatch{Items: []driver.MountItem{driver.NewViewPropsItem(1, p)}})
			}
			for _, drag := range []driver.WindowDrag{driver.WindowDragOff, driver.WindowDragOn} {
				if !apply(&driver.ViewProps{WindowDrag: drag}) {
					t.Fatalf("view with WindowDrag %d refused: %s", drag, message)
				}
			}
			tc.props.Label = "private-label"
			if apply(&tc.props) || !strings.Contains(message, "ItemViewProps") || !strings.Contains(message, tc.property) ||
				!strings.Contains(message, "-offscreen") || strings.Contains(message, "private-") {
				t.Fatalf("unexpected diagnostic: %q", message)
			}
			if apply(&driver.ViewProps{}) {
				t.Fatal("accepted another view after refusal")
			}
		})
	}
}
