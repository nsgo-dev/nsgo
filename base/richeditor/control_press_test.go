package richeditor_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// pressForms are the ways a press reaches the editor: a mouse, a finger on a
// desktop's touchscreen and a finger on a phone.
var pressForms = []struct {
	name    string
	opt     nsgotest.Option
	pointer core.PointerKind
	phone   bool
}{
	{"mouse", nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), core.PointerMouse, false},
	{"touchscreen", nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}), core.PointerTouch, false},
	{"phone", nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}), core.PointerTouch, true},
}

// pressControl is something in the content with a press of its own.
type pressControl struct {
	name, html string
	// sel names the control, or text the text it is.
	sel, text string
	// beside is text near it, where a selection starts.
	beside   string
	readOnly bool
}

var pressControls = []pressControl{
	{name: "fold marker", html: foldHTML(true, "title words", "<p>body</p>"), sel: foldMarker, beside: "title"},
	{name: "checkbox", html: `<ul data-type="taskList"><li data-type="taskItem" data-checked="false"><p>task words</p></li></ul>`, sel: "role:checkbox", beside: "task"},
	{name: "link", html: `<p>plain words <a href="https://a.test">linked</a> after</p>`, text: "linked", beside: "plain", readOnly: true},
	{name: "node view", html: `<p>plain words after</p>`, sel: "id:chip", beside: "plain"},
	{name: "table grip", html: `<table><tbody><tr><td><p>cell words</p></td><td><p>two</p></td></tr><tr><td><p>three</p></td><td><p>four</p></td></tr></tbody></table>`, sel: "id:rich-editor-table-grip >> nth=0", beside: "cell"},
}

// controlApp shows c, and returns how many presses it has taken.
func controlApp(t *testing.T, c pressControl, opt nsgotest.Option) (*richeditor.Session, *nsgotest.App, func() int) {
	t.Helper()
	pressed := 0
	exts := append(richeditor.StarterKit(richeditor.StarterOptions{NoTrailingNode: true,
		Link: richeditor.LinkOptions{Open: func(string) { pressed++ }}}),
		richeditor.TableKit(richeditor.TableOptions{}), richeditor.Details(), richeditor.Mention(richeditor.MentionOptions{}))
	s, err := richeditor.NewSession(richeditor.SessionConfig{HTML: c.html, Extensions: exts})
	if err != nil {
		t.Fatal(err)
	}
	s.SetEditable(!c.readOnly)
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
		v.Styles.TaskCheckbox = core.Style{Left: core.Pt(0), Height: core.Pt(16)}
		v.Styles.Nodes = map[string]core.Style{"taskItem": {Padding: core.Edges{Left: 24}}}
		v.OnTableMenu = func(richeditor.TableMenu) { pressed++ }
		v.NodeViews = map[string]richeditor.NodeView{"mention": func(*core.Scope, richeditor.NodeProps) core.Node {
			return core.View{TestID: "chip", Style: core.Style{Width: core.Pt(60), Height: core.Pt(16)}, OnPress: func(core.PressEvent) { pressed++ }}
		}}
	}), opt)
	if c.name == "node view" {
		at := posOf(t, s, "after")
		caretAt(app, s, at, at)
		app.Post(func() { s.RunNamed("insertMention", richeditor.Attrs{"id": "1", "label": "Alice"}) })
	}
	at := posOf(t, s, c.beside)
	caretAt(app, s, at, at)
	state := func() string { return fmt.Sprint(s.HTML(), app.Exists("text:body")) }
	last := state()
	return s, app, func() int {
		if c.name == "fold marker" || c.name == "checkbox" {
			// They change what is shown.
			if now := state(); now != last {
				last = now
				pressed++
			}
		}
		return pressed
	}
}

// controlPoint is where c is in the content, and its text beside it.
func controlPoint(t *testing.T, s *richeditor.Session, app *nsgotest.App, c pressControl) (at, beside core.Point) {
	t.Helper()
	beside = contentPoint(t, app, s, posOf(t, s, c.beside)+1)
	if c.text != "" {
		return contentPoint(t, app, s, posOf(t, s, c.text)+2), beside
	}
	v := app.Find(c.sel)
	o, content := pageOrigin(v), pageOrigin(app.Find("id:rich-editor-content"))
	return core.Point{X: o.X - content.X + v.Frame.Size.Width/2, Y: o.Y - content.Y + v.Frame.Size.Height/2}, beside
}

// TestViewPressesItsControlsThroughAWobble presses each control in the
// content with a pointer that moves a little before its release, after a press
// in the text: it is the control's press each time, never a drag of the
// content.
func TestViewPressesItsControlsThroughAWobble(t *testing.T) {
	for _, form := range pressForms {
		for _, c := range pressControls {
			t.Run(form.name+"/"+c.name, func(t *testing.T) {
				wobbles := []core.Point{{}, {X: 1}, {X: 2}, {X: -2}, {Y: 2}, {X: 1, Y: -3}}
				if form.pointer == core.PointerTouch {
					wobbles = append(wobbles, core.Point{X: 5, Y: 4})
				}
				for _, by := range wobbles {
					s, app, presses := controlApp(t, c, form.opt)
					_, beside := controlPoint(t, s, app, c)
					app.PressAt("id:rich-editor-content", beside)
					app.Clock.Advance(time.Second)
					before := presses()
					at, _ := controlPoint(t, s, app, c)
					f := app.TouchWith("id:rich-editor-content", at, core.PointerState{Pointer: form.pointer})
					f.Hold(150 * time.Millisecond)
					f.Move(core.Point{X: at.X + by.X/2, Y: at.Y + by.Y/2})
					f.Move(core.Point{X: at.X + by.X, Y: at.Y + by.Y})
					f.Lift()
					app.Settle()
					if got := presses() - before; got != 1 {
						t.Errorf("by %v: %d presses, want 1", by, got)
					}
					if sel, ok := s.State().Selection.(*richeditor.TextSelection); ok && !sel.Empty() {
						t.Errorf("by %v: selected %d-%d", by, sel.From(), sel.To())
					}
				}
			})
		}
	}
}

// TestViewSelectsFromTextBesideItsControls drags from the text beside each
// control, over the control and off it: it selects, and presses nothing. A
// phone's finger selects after a long press.
func TestViewSelectsFromTextBesideItsControls(t *testing.T) {
	for _, form := range pressForms {
		for _, c := range pressControls {
			t.Run(form.name+"/"+c.name, func(t *testing.T) {
				s, app, presses := controlApp(t, c, form.opt)
				at, beside := controlPoint(t, s, app, c)
				f := app.TouchWith("id:rich-editor-content", beside, core.PointerState{Pointer: form.pointer})
				if form.phone {
					f.Hold(700 * time.Millisecond)
				}
				f.Move(core.Point{X: beside.X + 40, Y: beside.Y})
				if sel, ok := s.State().Selection.(*richeditor.TextSelection); !ok || sel.Empty() {
					t.Errorf("a drag from the text selected %T %d-%d", s.State().Selection, s.State().Selection.From(), s.State().Selection.To())
				}
				f.Move(at)
				f.Lift()
				app.Settle()
				if got := presses(); got != 0 {
					t.Errorf("the drag pressed the control %d times", got)
				}
			})
		}
	}
}
