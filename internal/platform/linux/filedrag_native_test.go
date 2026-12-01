//go:build linux && !android

package linux

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestFileDragOutAnswersOnlyThePressOnItsView drives the surface's drag source by hand: a press on a view offering files released short of GTK's threshold stays a press and leaves nothing to drag, a later press that a text selection takes prepares no drag, and a press on the view prepares one whose cancellation reaches OnDragFilesEnd.
func TestFileDragOutAnswersOnlyThePressOnItsView(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	file := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(file, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	presses := 0
	var ended []core.DragOperation
	title := "nsgo-filedrag"
	app := func(cx *core.Scope) core.Node {
		cx.SetTitle(title + "|ready")
		return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(200), Gap: 10, Background: driver.RGB(0xffffff)}, Children: []core.Node{
			core.View{Style: core.Style{Width: driver.Pt(80), Height: driver.Pt(80), Background: driver.RGB(0x3366cc)},
				OnPress: func(core.PressEvent) { mu.Lock(); presses++; mu.Unlock() },
				Desktop: core.DesktopViewProps{DragFiles: func() []string { return []string{file} },
					OnDragFilesEnd: func(op core.DragOperation) { mu.Lock(); ended = append(ended, op); mu.Unlock() }}},
			core.View{Selectable: true, Children: []core.Node{core.Text{Content: "Select me", Style: core.Style{FontSize: 16}}}},
		}}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 320, Height: 200})
	waitForTitle(t, w, title+"|ready")
	var thumb *view
	w.onLoop(t, func() {
		thumb = nil
		var text *view
		for _, v := range w.views {
			switch {
			case v == nil:
			case v.dragsFiles():
				thumb = v
			case v.kind == driver.KindText && v.plain == "Select me":
				text = v
			}
		}
		if thumb == nil || text == nil {
			t.Errorf("thumb %v text %v", thumb != nil, text != nil)
			return
		}
		center := func(v *view) driver.Point {
			b, _ := w.surfaceBounds(v)
			return driver.Point{X: b.Origin.X + b.Size.Width/2, Y: b.Origin.Y + b.Size.Height/2}
		}
		onThumb, onText := center(thumb), center(text)
		var gtkDragSourceGetActions func(uintptr) uint32
		purego.RegisterLibFunc(&gtkDragSourceGetActions, gtkLib, "gtk_drag_source_get_actions")
		source := gtkDragSourceNew()
		defer gObjectUnref(source)

		// A press released short of the threshold is a press, and leaves nothing for a later drag.
		w.pointerDown(onThumb, 1, 0, 0, 1)
		if w.dragOut.from != thumb {
			t.Error("a press on the view did not note it")
		}
		w.pointerUp(onThumb)
		if w.dragOut.from != nil || w.dragOut.dragging != nil {
			t.Error("a released press left a view to drag")
		}

		// A press the text selection takes returns before panDown: its drag must not carry the earlier view's files.
		w.pointerDown(onText, 1, 0, 0, 1)
		if content := w.prepareFileDrag(source, onText); content != 0 {
			gObjectUnref(content)
			t.Error("a press on the selection area prepared a file drag")
		}
		w.pointerUp(onText)

		// A press on the view past the threshold drags its files, and a cancelled drag ends as none.
		w.pointerDown(onThumb, 1, 0, 0, 1)
		content := w.prepareFileDrag(source, onThumb)
		if content == 0 {
			t.Error("a press on the view prepared no file drag")
			return
		}
		gObjectUnref(content)
		if w.dragOut.dragging != thumb || w.dragOut.from != nil || !w.pressConsumed {
			t.Errorf("dragging %v from %v consumed %v", w.dragOut.dragging != nil, w.dragOut.from != nil, w.pressConsumed)
		}
		if got := gtkDragSourceGetActions(source); got != gdkActionCopy|gdkActionLink {
			t.Errorf("actions %b, want copy and link", got)
		}
		w.dragOut.cancelled = true
		w.endFileDrag(0)
		if w.dragOut.dragging != nil || w.dragOut.cancelled {
			t.Error("the ended drag left its state")
		}
	})
	if thumb == nil {
		return
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		p, e := presses, append([]core.DragOperation(nil), ended...)
		mu.Unlock()
		if p == 1 && len(e) == 1 {
			if e[0] != core.DragCancelled {
				t.Errorf("drag ended %v, want cancelled", e[0])
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("presses %d, drag ends %v: want one press and one cancelled drag", p, e)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
