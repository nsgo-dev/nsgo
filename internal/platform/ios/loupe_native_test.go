//go:build ios && nsgotest

package ios_test

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
	styledEditor "github.com/nsgo-dev/nsgo/ui/editor"
	styledRich "github.com/nsgo-dev/nsgo/ui/richeditor"
)

func TestSelectionAreaHandleDragShowsNativeLoupe(t *testing.T) {
	if !ios.NativeLoupeAvailableForTest() {
		t.Skip("UITextLoupeSession requires iOS 17+")
	}
	const wait = 10 * time.Second
	var selectedText string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1, Padding: core.Edges{Top: 120, Left: 24, Right: 24}},
			Children: []core.Node{
				core.View{
					TestID:     "area",
					Selectable: true,
					OnTextSelection: func(s core.TextSelection) {
						selectedText = s.Text
					},
					Children: []core.Node{
						core.Text{
							TestID:  "sample",
							Content: "alpha beta gamma delta epsilon",
							Style:   core.Style{FontSize: 22},
						},
					},
				},
			},
		}
	})

	sample := app.Find("id:sample").Bounds()
	// Long-press over "beta".
	app.LongPressAt("id:sample", core.Point{X: 78, Y: sample.Size.Height / 2})
	var handle core.Bounds
	app.WaitUntil(wait, func() bool {
		var ok bool
		handle, ok = ios.NativeSelectionHandleBoundsForTest(true)
		return ok && selectedText != ""
	})
	if ios.NativeLoupeActiveForTest() {
		t.Fatal("loupe active before dragging a handle")
	}
	beforeText := selectedText

	stop := ios.RecordNativeLoupeForTest()
	// Drag the end handle right across "gamma".
	area := app.Find("id:area").Bounds()
	start := core.Point{
		X: handle.Origin.X + handle.Size.Width/2 - area.Origin.X,
		Y: handle.Origin.Y + handle.Size.Height/2 - area.Origin.Y,
	}
	app.DragAt("id:area", start, core.Point{X: 80, Y: 0})
	app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
	trace := stop()

	t.Logf("SelectionArea loupe trace: %+v (selected %q -> %q)", trace, beforeText, selectedText)
	if trace.Began == 0 || trace.Moved == 0 || trace.Ended == 0 {
		t.Fatalf("SelectionArea handle drag did not drive UITextLoupeSession lifecycle: %+v", trace)
	}
	if len(trace.VisibleViews) == 0 {
		t.Fatalf("UIKit did not mount a visible loupe view during SelectionArea handle drag: %+v", trace)
	}
	if len(selectedText) <= len(beforeText) {
		t.Fatalf("dragging end handle did not extend selection: before=%q after=%q", beforeText, selectedText)
	}
}

func TestEditorHandleDragShowsNativeLoupe(t *testing.T) {
	if !ios.NativeLoupeAvailableForTest() {
		t.Skip("UITextLoupeSession requires iOS 17+")
	}
	const wait = 10 * time.Second
	var ref editor.Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1, Padding: core.Edges{Top: 120, Left: 20, Right: 20}},
			Children: []core.Node{
				styledEditor.Editor{
					Ref:          &ref,
					TestID:       "code",
					DefaultValue: "alpha beta gamma delta\nsecond line of code\nthird line here\n",
					Style:        core.Style{Height: core.Pt(200), FontSize: 18},
				},
			},
		}
	})

	// Long-press on "line" on the second row of editor-text so both handles sit
	// inside the unclipped editor viewport.
	app.LongPressAt("id:editor-text", core.Point{X: 85, Y: 27})
	app.WaitFor("id:selection-handle-end", wait)
	if ios.NativeLoupeActiveForTest() {
		t.Fatal("loupe active before dragging Editor handle")
	}
	before := ref.Selections()
	if len(before) != 1 || before[0].Head.Column <= before[0].Anchor.Column {
		t.Fatalf("unexpected initial Editor selection: %+v", before)
	}

	stop := ios.RecordNativeLoupeForTest()
	handle := app.Find("id:selection-handle-end").Bounds()
	app.DragAt("id:selection-handle-end",
		core.Point{X: handle.Size.Width / 2, Y: handle.Size.Height - 4},
		core.Point{X: 70, Y: 0})
	app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
	trace := stop()

	after := ref.Selections()
	t.Logf("Editor loupe trace: %+v (selection %+v -> %+v)", trace, before, after)
	if trace.Began == 0 || trace.Moved == 0 || trace.Ended == 0 {
		t.Fatalf("Editor handle drag did not drive UITextLoupeSession lifecycle: %+v", trace)
	}
	if len(trace.VisibleViews) == 0 {
		t.Fatalf("UIKit did not mount a visible loupe view during Editor handle drag: %+v", trace)
	}
	if len(after) != 1 || after[0].Head.Column <= before[0].Head.Column {
		t.Fatalf("dragging Editor end handle did not extend selection: before=%+v after=%+v", before, after)
	}
}

func TestRichEditorHandleDragShowsNativeLoupe(t *testing.T) {
	if !ios.NativeLoupeAvailableForTest() {
		t.Skip("UITextLoupeSession requires iOS 17+")
	}
	const wait = 10 * time.Second
	s, err := richeditor.NewSession(richeditor.SessionConfig{
		Extensions: richeditor.StarterKit(richeditor.StarterOptions{}),
		Markdown:   "one two three four\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1, Padding: core.Edges{Top: 120, Left: 24, Right: 24}},
			Children: []core.Node{
				styledRich.View{
					Editor: s,
					Label:  "Loupe rich editor",
					Style:  core.Style{Height: core.Pt(200), FontSize: 20},
				},
			},
		}
	})
	onGraph := func(fn func()) {
		t.Helper()
		ran := make(chan struct{})
		app.Post(func() {
			defer close(ran)
			fn()
		})
		app.Settle()
		select {
		case <-ran:
		case <-time.After(wait):
			t.Fatal("app goroutine did not run")
		}
	}
	var word richeditor.Rect2
	app.WaitUntil(wait, func() bool {
		var ok bool
		onGraph(func() { word, ok = s.PageCoordsAtPos(6, 1) })
		return ok
	})
	content := app.Find("id:rich-editor-content").Bounds()
	app.LongPressAt("id:rich-editor-content", core.Point{
		X: core.Points(word.X) - content.Origin.X,
		Y: core.Points(word.Y+word.Height/2) - content.Origin.Y,
	})
	app.WaitFor("id:rich-editor-selection-handle-end", wait)
	if ios.NativeLoupeActiveForTest() {
		t.Fatal("loupe active before dragging RichEditor handle")
	}

	var end, target richeditor.Rect2
	var endOK, targetOK bool
	onGraph(func() {
		end, endOK = s.PageCoordsAtPos(8, 1)
		target, targetOK = s.PageCoordsAtPos(14, 1)
	})
	if !endOK || !targetOK {
		t.Fatal("native selection endpoints have no geometry")
	}

	stop := ios.RecordNativeLoupeForTest()
	handle := app.Find("id:rich-editor-selection-handle-end").Bounds()
	app.DragAt("id:rich-editor-selection-handle-end",
		core.Point{X: handle.Size.Width / 2, Y: handle.Size.Height - 8},
		core.Point{X: core.Points(target.X - end.X), Y: core.Points(target.Y - end.Y)})
	app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
	trace := stop()

	t.Logf("RichEditor loupe trace: %+v", trace)
	if trace.Began == 0 || trace.Moved == 0 || trace.Ended == 0 {
		t.Fatalf("RichEditor handle drag did not drive UITextLoupeSession lifecycle: %+v", trace)
	}
	if len(trace.VisibleViews) == 0 {
		t.Fatalf("UIKit did not mount a visible loupe view during RichEditor handle drag: %+v", trace)
	}
	var selected string
	onGraph(func() {
		sel := s.State().Selection
		selected = s.State().Doc.TextBetween(sel.From(), sel.To(), "", "")
	})
	if !strings.Contains(selected, "three") {
		t.Fatalf("dragging RichEditor end handle selected %q, expected to include \"three\"", selected)
	}
}

func TestTextLoupeDismissesOnHideAndUnmountNative(t *testing.T) {
	if !ios.NativeLoupeAvailableForTest() {
		t.Skip("UITextLoupeSession requires iOS 17+")
	}
	const wait = 10 * time.Second
	var ref core.Ref
	var show, hidden *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show = core.NewSignal(cx, true)
		hidden = core.NewSignal(cx, false)
		return core.View{
			Style: core.Style{FlexGrow: 1, Padding: core.All(80)},
			Children: []core.Node{
				core.Show{When: show.Get, Then: func(*core.Scope) core.Node {
					return core.View{
						Ref:    &ref,
						TestID: "host",
						StyleFunc: func() core.Style {
							if hidden.Get() {
								return core.Style{Display: core.DisplayNone}
							}
							return core.Style{Width: core.Pt(200), Height: core.Pt(80)}
						},
						Children: []core.Node{core.Text{Content: "Magnify me", Style: core.Style{FontSize: 20}}},
					}
				}},
			},
		}
	})

	box := app.Find("id:host").Bounds()
	caret := core.Bounds{Origin: core.Point{X: box.Origin.X + 40, Y: box.Origin.Y + 4}, Size: core.Size{Width: 2, Height: 22}}
	app.Post(func() { ref.ShowTextLoupe(core.Point{X: box.Origin.X + 40, Y: box.Origin.Y + 20}, caret) })
	app.WaitUntil(wait, ios.NativeLoupeActiveForTest)

	// Hiding the owning view dismisses the active UITextLoupeSession.
	app.Post(func() { hidden.Set(true) })
	app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })

	// Re-showing and opening again works, and unmounting dismisses it.
	app.Post(func() { hidden.Set(false) })
	app.Settle()
	app.Post(func() { ref.ShowTextLoupe(core.Point{X: box.Origin.X + 60, Y: box.Origin.Y + 20}, caret) })
	app.WaitUntil(wait, ios.NativeLoupeActiveForTest)

	app.Post(func() { show.Set(false) })
	app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
}

func TestSelectionAreaLongPressAndSweepShowsNativeLoupe(t *testing.T) {
	if !ios.NativeLoupeAvailableForTest() {
		t.Skip("UITextLoupeSession requires iOS 17+")
	}
	const wait = 10 * time.Second
	var selectedText string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1, Padding: core.Edges{Top: 120, Left: 24, Right: 24}},
			Children: []core.Node{
				core.View{
					TestID:     "area",
					Selectable: true,
					OnTextSelection: func(s core.TextSelection) {
						selectedText = s.Text
					},
					Children: []core.Node{
						core.Text{
							TestID:  "sample",
							Content: "alpha beta gamma delta epsilon",
							Style:   core.Style{FontSize: 22},
						},
					},
				},
			},
		}
	})

	stop := ios.RecordNativeLoupeForTest()
	app.LongPressDrag("id:sample", core.Point{X: 70, Y: 0}, core.Point{X: 120, Y: 0})
	app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
	trace := stop()

	t.Logf("SelectionArea long-press sweep loupe trace: %+v (selected %q)", trace, selectedText)
	if trace.Began == 0 || trace.Moved == 0 || trace.Ended == 0 {
		t.Fatalf("SelectionArea long-press sweep did not drive UITextLoupeSession lifecycle: %+v", trace)
	}
	if len(trace.VisibleViews) == 0 {
		t.Fatalf("UIKit did not mount a visible loupe view during SelectionArea long-press sweep: %+v", trace)
	}
	if selectedText == "" {
		t.Fatal("SelectionArea long-press sweep produced empty selection")
	}
}

func TestEditorLongPressAndSweepShowsNativeLoupe(t *testing.T) {
	if !ios.NativeLoupeAvailableForTest() {
		t.Skip("UITextLoupeSession requires iOS 17+")
	}
	const wait = 10 * time.Second
	var ref editor.Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1, Padding: core.Edges{Top: 120, Left: 20, Right: 20}},
			Children: []core.Node{
				styledEditor.Editor{
					Ref:    &ref,
					TestID: "code",
					DefaultValue: strings.Join([]string{
						"alpha beta gamma delta",
						"second line of code here",
						"third line of code here",
						"fourth line of code here",
						"fifth line of code here",
						"sixth line of code here",
						"seventh line of code here",
						"eighth line of code here",
					}, "\n") + "\n",
					Style: core.Style{Height: core.Pt(200), FontSize: 18},
				},
			},
		}
	})

	stop := ios.RecordNativeLoupeForTest()
	app.LongPressDrag("text:second line of code >> nth=0", core.Point{X: 40, Y: 0}, core.Point{X: 80, Y: 30})
	app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
	trace := stop()

	sels := ref.Selections()
	t.Logf("Editor long-press sweep loupe trace: %+v (selections=%+v)", trace, sels)
	if trace.Began == 0 || trace.Moved == 0 || trace.Ended == 0 {
		t.Fatalf("Editor long-press sweep did not drive UITextLoupeSession lifecycle: %+v", trace)
	}
	if len(trace.VisibleViews) == 0 {
		t.Fatalf("UIKit did not mount a visible loupe view during Editor long-press sweep: %+v", trace)
	}
	if len(sels) != 1 || sels[0].Head == sels[0].Anchor {
		t.Fatalf("Editor long-press sweep did not produce a non-empty selection: %+v", sels)
	}
}
