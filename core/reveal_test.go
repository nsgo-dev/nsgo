package core_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Reveal scrolls every scroll view around a view, innermost first, each
// clamped to its content, to where the alignments say.
func TestRevealScrollsNestedScrollViews(t *testing.T) {
	target := new(core.Ref)
	rows := func(n int, mark int) []core.Node {
		var out []core.Node
		for i := range n {
			v := core.View{Style: core.Style{Height: core.Pt(50), Width: core.Pt(50)}}
			if i == mark {
				v.Ref, v.TestID = target, "target"
			}
			out = append(out, v)
		}
		return out
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{TestID: "outer", Style: core.Style{Height: core.Pt(200)}, Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(300)}},
			core.Scroll{TestID: "inner", Horizontal: true, Style: core.Style{Height: core.Pt(50), MinHeight: core.Pt(50), Width: core.Pt(100)},
				Children: []core.Node{core.View{Style: core.Style{Direction: core.Row}, Children: rows(10, 6)}}},
			core.View{Style: core.Style{Height: core.Pt(300)}},
		}}
	}, nsgotest.Size(200, 400))
	target.Reveal(core.RevealOptions{})
	app.Settle()
	// Nearest horizontally: its right edge at the inner view's end; the
	// start vertically: the inner view at the outer's top.
	if x := app.Find("id:inner").Offset.X; x != 250 {
		t.Errorf("inner offset %v, want 250", x)
	}
	if y := app.Find("id:outer").Offset.Y; y != 300 {
		t.Errorf("outer offset %v, want 300", y)
	}
	// Centered, and clamped to the content at the end.
	target.Reveal(core.RevealOptions{Vertical: core.ScrollAlignEnd, Horizontal: core.ScrollAlignCenter})
	app.Settle()
	if x := app.Find("id:inner").Offset.X; x != 275 {
		t.Errorf("centered inner offset %v, want 275", x)
	}
	if y := app.Find("id:outer").Offset.Y; y != 150 {
		t.Errorf("outer offset at its end %v, want 150", y)
	}
	// Nearest leaves a view that shows whole where it is.
	target.Reveal(core.RevealOptions{Vertical: core.ScrollAlignNearest, Horizontal: core.ScrollAlignNearest})
	app.Settle()
	if x, y := app.Find("id:inner").Offset.X, app.Find("id:outer").Offset.Y; x != 275 || y != 150 {
		t.Errorf("nearest moved a shown view to %v, %v", x, y)
	}
}

// RevealBox reveals a box within a view, as a match in a long line, through every scroll view around it, with the margin kept clear at the outermost one's edges.
func TestRevealBoxKeepsTheMarginClear(t *testing.T) {
	target, outer := new(core.Ref), new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{Ref: outer, TestID: "outer", Style: core.Style{Height: core.Pt(200)}, Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(300)}},
			core.Scroll{TestID: "inner", Horizontal: true, Style: core.Style{Height: core.Pt(50), MinHeight: core.Pt(50), Width: core.Pt(100)},
				Children: []core.Node{core.View{Ref: target, Style: core.Style{Width: core.Pt(1000), Height: core.Pt(50)}}}},
			core.View{Style: core.Style{Height: core.Pt(300)}},
		}}
	}, nsgotest.Size(200, 400))
	box := core.Bounds{Origin: core.Point{X: 600, Y: 10}, Size: core.Size{Width: 20, Height: 20}}
	opts := core.RevealOptions{Vertical: core.ScrollAlignNearest, Margin: core.Edges{Top: 40, Bottom: 30}}
	target.RevealBox(box, opts)
	app.Settle()
	// The box's right edge at the inner view's end, and its bottom 30 points above the outer one's.
	if x := app.Find("id:inner").Offset.X; x != 520 {
		t.Errorf("inner offset %v, want 520", x)
	}
	if y := app.Find("id:outer").Offset.Y; y != 160 {
		t.Errorf("outer offset %v, want 160", y)
	}
	// From below, its top lands 40 points under the outer view's top.
	outer.ScrollTo(core.Point{Y: 400}, false)
	app.Settle()
	target.RevealBox(box, opts)
	app.Settle()
	if y := app.Find("id:outer").Offset.Y; y != 270 {
		t.Errorf("outer offset from below %v, want 270", y)
	}
}

// The keyboard moving the focus scrolls the stop it reaches into view; a
// press's focus scrolls nothing.
func TestKeyboardFocusScrollsIntoView(t *testing.T) {
	var rows []core.Node
	for i := range 20 {
		rows = append(rows, core.View{TestID: fmt.Sprint("row", i), Focusable: func() bool { return true },
			OnPress: func(core.PressEvent) {}, Style: core.Style{Height: core.Pt(50)}})
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{TestID: "scroll", Style: core.Style{Height: core.Pt(200)}, Children: rows}
	}, nsgotest.Size(200, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	for range 5 {
		app.Key("tab")
	}
	if !app.Find("id:row4").Focused {
		t.Fatal("Tab did not reach the fifth row")
	}
	if y := app.Find("id:scroll").Offset.Y; y != 50 {
		t.Errorf("offset %v, want the fifth row at the end (50)", y)
	}
	app.Press("id:row1")
	if y := app.Find("id:scroll").Offset.Y; y != 50 {
		t.Errorf("a press scrolled to %v", y)
	}
}

// A list keeps the rows beside the focused one, so Tab walks every row,
// each scrolled into view as the keyboard reaches it.
func TestTabWalksEveryRowOfAList(t *testing.T) {
	list := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.List{Ref: list, TestID: "list", Style: core.Style{Height: core.Pt(200)}, Count: func() int { return 100 },
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				return core.View{OnPress: func(core.PressEvent) {}, Style: core.Style{Height: core.Pt(50)},
					Children: []core.Node{core.Text{ContentFunc: func() string { return fmt.Sprint("row ", row.Index()) }}}}
			}}
	}, nsgotest.Size(200, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	for i := range 40 {
		app.Key("tab")
		if !app.Find(fmt.Sprint("text:row ", i)).Parent.Focused {
			t.Fatalf("Tab %d did not reach row %d\n%s", i+1, i, app.Dump())
		}
	}
	if y := app.Find("id:list").Offset.Y; y != 39*50+50-200 {
		t.Errorf("offset %v, want row 39 at the end", y)
	}
	// Scrolled far from the focus, the list keeps its row and the next.
	list.ScrollTo(core.Point{Y: 4000}, false)
	app.Settle()
	app.Key("tab")
	if !app.Find("text:row 40").Parent.Focused {
		t.Fatalf("Tab after a scroll away did not reach row 40\n%s", app.Dump())
	}
}

// A list keeps a row holding an open overlay, such as its menu, however
// far it scrolls away.
func TestListKeepsARowHoldingAnOverlay(t *testing.T) {
	list := new(core.Ref)
	var open *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		return core.List{Ref: list, Style: core.Style{Height: core.Pt(200)}, Count: func() int { return 100 },
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				return core.View{Style: core.Style{Height: core.Pt(50)}, Children: []core.Node{
					core.Text{ContentFunc: func() string { return fmt.Sprint("row ", row.Index()) }},
					core.Show{When: func() bool { return row.Index() == 0 && open.Get() }, Then: func(*core.Scope) core.Node {
						return core.Overlay{TestID: "menu", Children: []core.Node{core.Text{Content: "menu of row 0"}}}
					}},
				}}
			}}
	}, nsgotest.Size(200, 400))
	open.Set(true)
	app.Settle()
	list.ScrollTo(core.Point{Y: 3000}, false)
	app.Settle()
	if !app.Exists("text:menu of row 0") {
		t.Fatal("scrolled away, the list let go of the row holding an open overlay")
	}
	open.Set(false)
	list.ScrollTo(core.Point{Y: 3500}, false)
	app.Settle()
	if app.Exists("text:row 0") {
		t.Error("the list kept row 0 after its overlay closed")
	}
}

// Reveal stops at an overlay: it scrolls the scroll views inside it, never those around the view the overlay is put in, which do not move it.
func TestRevealStopsAtAnOverlay(t *testing.T) {
	target := new(core.Ref)
	var rows []core.Node
	for i := range 10 {
		v := core.View{Style: core.Style{Height: core.Pt(50), MinHeight: core.Pt(50)}}
		if i == 6 {
			v.Ref = target
		}
		rows = append(rows, v)
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{TestID: "outer", Style: core.Style{Height: core.Pt(200)}, Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(300)}},
			core.View{Style: core.Style{Height: core.Pt(50)}, Children: []core.Node{core.Overlay{Style: core.Style{Width: core.Pt(100)}, Children: []core.Node{
				core.Scroll{TestID: "inner", Style: core.Style{MaxHeight: core.Pt(100), MinHeight: core.Pt(0)}, Children: rows},
			}}}},
			core.View{Style: core.Style{Height: core.Pt(300)}},
		}}
	}, nsgotest.Size(200, 400))
	target.Reveal(core.RevealOptions{Vertical: core.ScrollAlignNearest})
	app.Settle()
	if y := app.Find("id:inner").Offset.Y; y != 250 {
		t.Errorf("inner offset %v, want 250", y)
	}
	if y := app.Find("id:outer").Offset.Y; y != 0 {
		t.Errorf("outer offset %v, want 0", y)
	}
}

// Programmatic Ref.Focus (such as returning focus to a trigger when closing an
// overlay with Escape) must not scroll an enclosing Scroll view even in
// keyboard modality, while keeping focus-visible and preserving scroll-reveal
// for keyboard Tab traversal and core.MoveFocus.
func TestProgrammaticFocusDoesNotScrollEnclosingScroll(t *testing.T) {
	var (
		scrollRef  core.Ref
		triggerRef core.Ref
		belowRef   core.Ref
		open       *core.Signal[bool]
		scope      *core.Scope
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		open = core.NewSignal(cx, false)
		return core.Scroll{Ref: &scrollRef, TestID: "scroll", Style: core.Style{Height: core.Pt(200)}, Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(50)}},
			core.View{
				Ref: &triggerRef, TestID: "trigger",
				Focusable: func() bool { return true },
				OnPress:   func(core.PressEvent) { open.Set(true) },
				Style:     core.Style{Height: core.Pt(40), FocusVisible: &core.Style{Background: core.RGB(0x222222)}},
			},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{
					Anchor: &triggerRef, Placement: core.PlaceBottom, TestID: "popup",
					OnCancel: func() {
						open.Set(false)
						triggerRef.Focus()
					},
					Children: []core.Node{
						core.Input{TestID: "search", AutoFocus: true, Style: core.Style{Width: core.Pt(120), Height: core.Pt(30)}},
					},
				}
			}},
			core.View{Style: core.Style{Height: core.Pt(400)}},
			core.View{
				Ref: &belowRef, TestID: "below",
				Focusable: func() bool { return true },
				OnPress:   func(core.PressEvent) {},
				Style:     core.Style{Height: core.Pt(40)},
			},
			core.View{Style: core.Style{Height: core.Pt(300)}},
		}}
	}, nsgotest.Size(200, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// Scroll down so the trigger (Y=50..90) is above the viewport (Y=250..450).
	scrollRef.ScrollTo(core.Point{Y: 250}, false)
	app.Settle()
	if y := app.Find("id:scroll").Offset.Y; y != 250 {
		t.Fatalf("initial scroll offset = %v, want 250", y)
	}

	// Open the overlay (AutoFocus focuses search); AutoFocus must not jump the scroll.
	app.Post(func() { open.Set(true) })
	app.Settle()
	if !app.Find("id:search").Focused {
		t.Fatal("overlay AutoFocus input did not focus")
	}
	if y := app.Find("id:scroll").Offset.Y; y != 250 {
		t.Fatalf("AutoFocus scrolled outer Scroll to %v, want 250", y)
	}

	// Close the overlay with Escape (keyboard modality), restoring focus via triggerRef.Focus().
	app.Key("escape")
	app.Settle()
	if !app.Find("id:trigger").Focused {
		t.Fatal("Escape did not restore focus to trigger")
	}
	if app.Find("id:trigger").Style.Background != core.RGB(0x222222) {
		t.Errorf("trigger lost focus-visible style after Escape (Background=%x, want 222222)", app.Find("id:trigger").Style.Background)
	}
	if y := app.Find("id:scroll").Offset.Y; y != 250 {
		t.Errorf("programmatic Ref.Focus on Escape jumped scroll offset from 250 to %v", y)
	}

	// Legitimate keyboard Tab traversal must still reveal the next stop below the viewport.
	app.Key("tab")
	app.Settle()
	if !app.Find("id:below").Focused {
		t.Fatal("Tab did not move focus to below")
	}
	// below is at Y=490..530; ScrollAlignNearest in a 200pt viewport lands at 330.
	if y := app.Find("id:scroll").Offset.Y; y != 330 {
		t.Errorf("Tab did not reveal below: offset = %v, want 330", y)
	}

	// Directional core.MoveFocus back up to trigger must still reveal it into view.
	app.Post(func() { core.MoveFocus(scope, core.FocusDirPrev, false) })
	app.Settle()
	if !app.Find("id:trigger").Focused {
		t.Fatal("MoveFocus(Prev) did not move focus back to trigger")
	}
	if y := app.Find("id:scroll").Offset.Y; y != 50 {
		t.Errorf("MoveFocus(Prev) did not reveal trigger: offset = %v, want 50", y)
	}
}
