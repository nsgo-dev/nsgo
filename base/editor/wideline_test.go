package editor

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A text of more than measureAll lines measures only the lines it shows, so a long one among them must still widen what scrolls sideways.
func TestLongLineScrollsInLargeText(t *testing.T) {
	const near, far, long = 3, measureAll + 500, 400
	lines := make([]string, measureAll+1000)
	for i := range lines {
		lines[i] = "short"
	}
	lines[near] = strings.Repeat("a", long)
	lines[far] = strings.Repeat("b", 2*long)
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{Ref: &ref, DefaultValue: strings.Join(lines, "\n"), Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	})
	app.Settle()
	e := ref.e
	text := float32(long) * e.charW
	if box := e.boxWidth(); box < text {
		t.Fatalf("the text's box is %v wide, its long row %v", box, text)
	}
	ref.SetScrollOffset(core.Point{X: 1e6})
	app.Settle()
	if x, want := float32(ref.ScrollOffset().X), text-400; x < want {
		t.Fatalf("scrolled sideways to %v, want %v or more", x, want)
	}

	// A place in a line that has not shown yet is reached at once.
	ref.RevealPosition(Position{Line: far, Column: 2 * long}, true)
	if box := e.boxWidth(); box < 2*text {
		t.Fatalf("the box is %v wide on the way to a row %v wide", box, 2*text)
	}
	app.Settle()
	x := float32(ref.ScrollOffset().X)
	if at := 2 * text; x > at || x < at-400 {
		t.Fatalf("scrolled sideways to %v, want column %d at %v in view", x, 2*long, at)
	}
}

// A wrapped text has no width to scroll, so taking the wrap off in place must find how wide its rows are.
func TestLongLineScrollsOnceUnwrappedInLargeText(t *testing.T) {
	const long = 400
	lines := make([]string, measureAll+1000)
	for i := range lines {
		lines[i] = "short"
	}
	lines[3] = strings.Repeat("a", long)
	var ref Ref
	var wrap *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		wrap = core.NewSignal(cx, true)
		return Editor{Ref: &ref, DefaultValue: strings.Join(lines, "\n"), SoftWrapFunc: wrap.Get, Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	})
	app.Settle()
	wrap.Set(false)
	app.Settle()
	ref.SetScrollOffset(core.Point{X: 1e6})
	app.Settle()
	if x, want := float32(ref.ScrollOffset().X), float32(long)*ref.e.charW-400; x < want {
		t.Fatalf("scrolled sideways to %v, want %v or more", x, want)
	}
}
