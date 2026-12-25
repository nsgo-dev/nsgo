//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollBarThumbCursorShowsArrowOverTextContent(t *testing.T) {
	w := &window{root: 1}
	baseStyle := driver.DefaultViewStyle
	root := &view{id: 1, kind: driver.KindView, frame: driver.Bounds{Size: driver.Size{Width: 200, Height: 200}}, style: &baseStyle, window: w}
	scroll := &view{
		id:       2,
		kind:     driver.KindScroll,
		parent:   root,
		frame:    driver.Bounds{Size: driver.Size{Width: 200, Height: 200}},
		size:     driver.Size{Width: 200, Height: 1000},
		scroll:   &driver.ScrollConfig{},
		style:    &baseStyle,
		barAlpha: 1,
		window:   w,
	}
	textStyle := driver.DefaultViewStyle
	textStyle.Cursor = driver.CursorText
	content := &view{
		id:     3,
		kind:   driver.KindView,
		parent: scroll,
		frame:  driver.Bounds{Size: driver.Size{Width: 200, Height: 1000}},
		style:  &textStyle,
		window: w,
	}
	root.children = []*view{scroll}
	scroll.children = []*view{content}
	w.views = []*view{nil, root, scroll, content}

	// Over content: I-beam.
	if c, _, ok := w.cursorAt(driver.Point{X: 50, Y: 15}); !ok || c != driver.CursorText {
		t.Fatalf("over content: cursor = (%v, %v), want CursorText", c, ok)
	}
	// Over visible thumb: arrow.
	if c, _, ok := w.cursorAt(driver.Point{X: 195, Y: 15}); !ok || c != driver.CursorDefault {
		t.Fatalf("over thumb: cursor = (%v, %v), want CursorDefault", c, ok)
	}
	// Track below thumb: content's I-beam.
	if c, _, ok := w.cursorAt(driver.Point{X: 195, Y: 150}); !ok || c != driver.CursorText {
		t.Fatalf("over track below thumb: cursor = (%v, %v), want CursorText", c, ok)
	}
	// Dragging thumb while pointer moves over content: arrow.
	w.barDrag = &barDrag{v: scroll}
	if c, _, ok := w.cursorAt(driver.Point{X: 50, Y: 100}); !ok || c != driver.CursorDefault {
		t.Fatalf("while dragging thumb over content: cursor = (%v, %v), want CursorDefault", c, ok)
	}
	// After release over content: back to I-beam.
	w.barDrag = nil
	if c, _, ok := w.cursorAt(driver.Point{X: 50, Y: 100}); !ok || c != driver.CursorText {
		t.Fatalf("after release over content: cursor = (%v, %v), want CursorText", c, ok)
	}
}
