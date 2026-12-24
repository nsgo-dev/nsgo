package richeditor

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const (
	blockHandle = "id:rich-editor-block-handle"
	dragPreview = "id:rich-editor-drag-preview"
	dropLine    = "id:rich-editor-drop-cursor"
)

// handleView is an editor 500 by 300 points with a handle, whose text starts
// 40 points in.
func handleView(s *Session) func(*core.Scope) core.Node {
	indent := core.Style{Padding: core.Edges{Left: 24}}
	return func(*core.Scope) core.Node {
		return View{Editor: s, TestID: "rich", Style: core.Style{Width: core.Pt(500), Height: core.Pt(300)},
			BlockHandle: func(*core.Scope) core.Node { return core.Text{Content: "⠿"} },
			Styles: Styles{Content: core.Style{Padding: core.Symmetric(10, 40), Gap: 8}, DragSource: core.Style{Opacity: core.Alpha(0.5)},
				Nodes: map[string]core.Style{"bulletList": indent, "taskList": indent, "detailsContent": indent}}}
	}
}

var handleDesktop = core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}

func startHandle(t *testing.T, s *Session, env core.Environment) *nsgotest.App {
	t.Helper()
	app := nsgotest.Start(t, handleView(s), nsgotest.Environment(env), nsgotest.Size(800, 600))
	app.Settle()
	return app
}

// pageAt is a view's top left in the surface.
func pageAt(v *nsgotest.View) driver.Point {
	at := v.Frame.Origin
	for p := v.Parent; p != nil; p = p.Parent {
		at.X += p.Frame.Origin.X - p.Offset.X
		at.Y += p.Frame.Origin.Y - p.Offset.Y
	}
	return at
}

// grip is a pointer that went down on the handle.
type grip struct {
	*nsgotest.Finger
	from driver.Point
}

func grab(app *nsgotest.App) grip {
	h := app.Find(blockHandle)
	return grip{app.Touch(blockHandle, driver.Point{X: 7, Y: 10}), pageAt(h)}
}

// to moves the pointer to a point of the surface.
func (g grip) to(at driver.Point) { g.Move(driver.Point{X: at.X - g.from.X, Y: at.Y - g.from.Y}) }

// spot is a point across the text needle, part of its line's height down,
// where the handle keeps the pointer.
func spot(t *testing.T, app *nsgotest.App, s *Session, needle string, part float64) driver.Point {
	t.Helper()
	at := -1
	s.State().Doc.Descendants(func(n *Node, pos int, _ *Node, _ int) bool {
		if n.IsText() && at < 0 && strings.Contains(n.Text, needle) {
			at = pos + strings.Index(n.Text, needle)
		}
		return at < 0
	})
	r, ok := s.PageCoordsAtPos(at, 1)
	if at < 0 || !ok {
		t.Fatalf("%q is not shown", needle)
	}
	return driver.Point{X: core.Points(r.X) + 3, Y: core.Points(math.Round(r.Y + r.Height*part))}
}

// carried says a block shows Styles.DragSource.
func carried(app *nsgotest.App) bool {
	var in func(v *nsgotest.View) bool
	in = func(v *nsgotest.View) bool { return v.Style.Opacity == 0.5 || slices.ContainsFunc(v.Children, in) }
	return in(app.Find("id:rich-editor-content"))
}

func TestHandleDragsLive(t *testing.T) {
	const doc = "<p>on‸e</p><p>two</p><p>three</p>"
	s := foldSession(t, doc)
	app := startHandle(t, s, handleDesktop)
	// The focused editor has keys of its own.
	app.PressAt("id:rich-editor-content", driver.Point{X: 50, Y: 18})
	was, sel := s.State().Doc, s.State().Selection
	idle := func(when string) {
		t.Helper()
		if app.Exists(dragPreview) || app.Exists(dropLine) || carried(app) {
			t.Fatalf("a drag is left %s", when)
		}
	}
	kept := func(when string) {
		t.Helper()
		idle(when)
		if s.State().Doc != was || !s.State().Selection.Eq(sel) || UndoDepth(s.State()) != 0 {
			t.Fatalf("%s: %s", when, shape(t, s))
		}
	}

	g := grab(app)
	g.to(driver.Point{X: g.from.X + 9, Y: g.from.Y + 11})
	kept("by a press that wobbles")
	at := spot(t, app, s, "two", 0.9)
	g.to(at)
	p := app.Find(dragPreview)
	if got := pageAt(p); got != (driver.Point{X: at.X + 8, Y: at.Y + 8}) {
		t.Fatalf("the preview is at %v for the pointer at %v", got, at)
	}
	if !app.Exists(dragPreview + " >> text:one") {
		t.Fatal("the preview does not show the block")
	}
	first := pageAt(app.Find(dropLine)).Y
	at = spot(t, app, s, "three", 0.9)
	g.to(at)
	if got := pageAt(app.Find(dragPreview)); got.Y != at.Y+8 {
		t.Fatalf("the preview stays at %v for the pointer at %v", got, at)
	}
	if second := pageAt(app.Find(dropLine)).Y; second <= first {
		t.Fatalf("the drop line stays at %v, was %v", second, first)
	}
	if s.State().Doc != was || !s.State().Selection.Eq(sel) {
		t.Fatal("the drag changed the document or the selection before the drop")
	}

	// Escape leaves everything, and so does letting go after it.
	app.Key("escape")
	kept("by Escape")
	g.Lift()
	kept("by letting go after Escape")

	// A place that takes nothing: the block's own, and outside the editor.
	for _, at := range []driver.Point{spot(t, app, s, "one", 0.5), {X: 200, Y: 400}} {
		g = grab(app)
		g.to(spot(t, app, s, "three", 0.9))
		g.to(at)
		if app.Exists(dropLine) {
			t.Fatalf("a drop line at %v", at)
		}
		g.Lift()
		kept("by letting go where nothing lands")
	}

	// The system takes the pointer.
	g = grab(app)
	g.to(spot(t, app, s, "three", 0.9))
	g.Cancel()
	kept("by a cancelled pointer")

	g = grab(app)
	g.to(spot(t, app, s, "three", 0.9))
	g.Lift()
	idle("after the drop")
	if got := s.Text(); got != "two\n\nthree\n\none" || UndoDepth(s.State()) != 1 {
		t.Fatalf("dropped to %q in %d steps", got, UndoDepth(s.State()))
	}

	// Presses after a drag move nothing.
	dropped := s.State().Doc
	app.PressAt("id:rich-editor-content", driver.Point{X: 60, Y: 20})
	app.Press(blockHandle)
	if s.State().Doc != dropped {
		t.Fatalf("a later press moved a block: %q", s.Text())
	}
	s.Run(Undo)
	if s.Text() != "one\n\ntwo\n\nthree" {
		t.Fatalf("undone to %q", s.Text())
	}
}

// TestHandleCarriesPastAWobble holds the handle to the table grips' rule: a
// mouse carries past 4 points, a finger past 8.
func TestHandleCarriesPastAWobble(t *testing.T) {
	for kind, slop := range map[core.PointerKind]core.Points{core.PointerMouse: 4, core.PointerTouch: 8} {
		s := foldSession(t, "<p>on‸e</p><p>two</p>")
		app := startHandle(t, s, handleDesktop)
		sel := s.State().Selection
		at := driver.Point{X: 7, Y: 10}
		f := app.TouchWith(blockHandle, at, core.PointerState{Pointer: kind})
		f.Move(driver.Point{X: at.X, Y: at.Y + slop})
		if app.Exists(dragPreview) || !s.State().Selection.Eq(sel) {
			t.Fatalf("%v: %v points carry or select", kind, slop)
		}
		f.Move(driver.Point{X: at.X, Y: at.Y + slop + 1})
		if !app.Exists(dragPreview) {
			t.Fatalf("%v: %v points carry nothing", kind, slop+1)
		}
		f.Cancel()
	}
}

func TestHandleCarriesBlocks(t *testing.T) {
	const table = "<table><tbody><tr><td><p>c‸1</p></td><td><p>c2</p></td></tr></tbody></table>"
	for _, tc := range []struct {
		name, html, to string
		part           float64
		want           string
	}{
		{"several blocks", "<p>o‸ne</p><p>tw‸o</p><p>three</p>", "three", 0.9, "p(three) p(one) p(two)"},
		{"up", "<p>one</p><p>two</p><p>thr‸ee</p>", "one", 0.1, "p(three) p(one) p(two)"},
		{"a list item", "<ul><li><p>a‸</p></li><li><p>b</p></li></ul><p>end</p>", "b", 0.9, "bulletList(listItem(p(b)) listItem(p(a))) p(end)"},
		{"an item out of its list", "<ul><li><p>a‸</p></li><li><p>b</p></li></ul><p>end</p>", "end", 0.9, "bulletList(listItem(p(b))) p(end) bulletList(listItem(p(a)))"},
		{"an item into another list", "<ul><li><p>a‸</p></li><li><p>b</p></li></ul><p>mid</p><ul><li><p>c</p></li></ul>", "c", 0.1,
			"bulletList(listItem(p(b))) p(mid) bulletList(listItem(p(a)) listItem(p(c)))"},
		{"a task", `<ul data-type="taskList"><li data-type="taskItem" data-checked="true"><p>a‸</p></li><li data-type="taskItem" data-checked="false"><p>b</p></li></ul>`, "b", 0.9,
			"taskList(taskItem(p(b)) taskItem(p(a)))"},
		{"a table", table + "<p>end</p>", "end", 0.9, "p(end) table(tableRow(tableCell(p(c1)) tableCell(p(c2))))"},
		{"into a cell", "<p>o‸ne</p>" + strings.ReplaceAll(table, "‸", ""), "c2", 0.9, "table(tableRow(tableCell(p(c1)) tableCell(p(c2) p(one))))"},
		{"an open fold", fold(true, "su‸m", "<p>in</p>") + "<p>end</p>", "end", 0.9, "p(end) D(S(sum) C(p(in)))"},
		{"a closed fold", fold(false, "su‸m", "<p>in</p>") + "<p>end</p>", "end", 0.9, "p(end) D(S(sum) C(p(in)))"},
		{"into a fold", "<p>o‸ne</p>" + fold(true, "sum", "<p>in</p>"), "in", 0.9, "D(S(sum) C(p(in) p(one)))"},
		{"out of a fold", fold(true, "sum", "<p>i‸n</p><p>two</p>") + "<p>end</p>", "end", 0.9, "D(S(sum) C(p(two))) p(end) p(in)"},
		{"the only block out of a fold", fold(true, "sum", "<p>i‸n</p>") + "<p>end</p>", "end", 0.9, "D(S(sum) C(p)) p(end) p(in)"},
		{"past a closed fold", "<p>o‸ne</p>" + fold(false, "sum", "<p>in</p>") + "<p>end</p>", "sum", 0.9, "D(S(sum) C(p(in))) p(one) p(end)"},
		{"into a quote", "<p>o‸ne</p><blockquote><p>q</p></blockquote>", "q", 0.9, "blockquote(p(q) p(one))"},
		{"out of a quote", "<blockquote><p>q</p><p>r‸</p></blockquote><p>end</p>", "end", 0.9, "blockquote(p(q)) p(end) p(r)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, rtl := range []bool{false, true} {
				s := foldSession(t, tc.html)
				env := handleDesktop
				env.RTL = rtl
				app := startHandle(t, s, env)
				g := grab(app)
				if text := pageAt(app.Find("id:rich-editor-content")).X + 40; !rtl && g.from.X+14 > text || rtl && g.from.X < text+420 {
					t.Fatalf("rtl %v: the handle at %v is over the text", rtl, g.from.X)
				}
				at := spot(t, app, s, tc.to, tc.part)
				g.to(at)
				if !app.Exists(dropLine) || !carried(app) {
					t.Fatalf("rtl %v: no drop line or no marked source", rtl)
				}
				if p := app.Find(dragPreview); !rtl && pageAt(p).X != at.X+8 || rtl && pageAt(p).X+p.Frame.Size.Width != at.X-8 {
					t.Fatalf("rtl %v: the preview is at %v, %v wide, for the pointer at %v", rtl, pageAt(p), p.Frame.Size.Width, at)
				}
				g.Lift()
				s.Dispatch(s.State().Tr().SetSelection(NodeSelectionAt(s.State().Doc, 0)))
				if got := shape(t, s); got != tc.want {
					t.Errorf("rtl %v: dropped to\n%s, want\n%s", rtl, got, tc.want)
				}
				if got := UndoDepth(s.State()); got != 1 {
					t.Errorf("rtl %v: the drop took %d steps", rtl, got)
				}
			}
		})
	}
}

// The preview is as wide as its text, but a table's as wide as it was.
func TestHandlePreviewFitsWhatItShows(t *testing.T) {
	for _, tc := range []struct {
		html string
		want core.Points
	}{
		{"<h1>o‸ne</h1><p>end</p>", 0}, {fold(false, "su‸m", "<p>in</p>") + "<p>end</p>", 0},
		{"<table><tbody><tr><td><p>c‸1</p></td><td><p>c2</p></td></tr></tbody></table><p>end</p>", 420},
	} {
		s := foldSession(t, tc.html)
		app := startHandle(t, s, handleDesktop)
		grab(app).to(spot(t, app, s, "end", 0.9))
		if got := app.Find(dragPreview).Frame.Size.Width; tc.want > 0 && got != tc.want || tc.want == 0 && (got < 8 || got > 100) {
			t.Errorf("%s: the preview is %v wide", tc.html, got)
		}
	}
}

func TestHandleScrollsNearAnEdge(t *testing.T) {
	s := foldSession(t, "<p>fi‸rst</p>"+strings.Repeat("<p>line</p>", 200)+"<p>last</p>")
	app := startHandle(t, s, handleDesktop)
	view := pageAt(app.Find("id:rich"))
	g := grab(app)
	edge := driver.Point{X: view.X + 60, Y: view.Y + 295}
	g.to(edge)
	line := pageAt(app.Find(dropLine)).Y
	app.Advance(500 * time.Millisecond)
	app.Settle()
	first := app.Find("id:rich-editor-scroll").Offset.Y
	if first <= 0 {
		t.Fatal("the document does not scroll at its edge")
	}
	if now := pageAt(app.Find(dropLine)).Y; now < line-40 || now > view.Y+300 {
		t.Fatalf("the drop line at %v left the pointer's %v", now, line)
	}
	for range 60 {
		app.Advance(time.Second)
	}
	app.Settle()
	g.Lift()
	if got := s.Text(); !strings.HasSuffix(got, "last\n\nfirst") && !strings.HasSuffix(got, "first\n\nlast") {
		t.Fatalf("dropped short of the end: …%q", got[len(got)-30:])
	}
	if app.Exists(dragPreview) {
		t.Fatal("the preview stays")
	}
}

func TestHandleFollowsChanges(t *testing.T) {
	s := foldSession(t, "<p>one</p><p>tw‸o</p><p>three</p>")
	app := startHandle(t, s, handleDesktop)
	g := grab(app)
	g.to(spot(t, app, s, "three", 0.9))
	// Someone else writes before it.
	app.Post(func() { s.Dispatch(s.State().Tr().InsertText("more ", 1, 1)) })
	app.Settle()
	g.to(spot(t, app, s, "three", 0.95))
	g.Lift()
	if got := s.Text(); got != "more one\n\nthree\n\ntwo" {
		t.Fatalf("dropped to %q", got)
	}

	g = grab(app)
	g.to(spot(t, app, s, "more", 0.1))
	app.Post(func() { s.SetEditable(false) })
	app.Settle()
	if app.Exists(dragPreview) || app.Exists(blockHandle) {
		t.Fatal("a read-only editor carries")
	}
	g.Lift()
	if got := s.Text(); got != "more one\n\nthree\n\ntwo" {
		t.Fatalf("a read-only editor changed to %q", got)
	}
}
