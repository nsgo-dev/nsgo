package richeditor_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func label(s string) []core.Node { return []core.Node{core.Text{Content: s}} }

// toolbarApp shows a toolbar over an editor.
func toolbarApp(t *testing.T, s *richeditor.Session, children ...core.Node) *nsgotest.App {
	t.Helper()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			richeditor.Toolbar{Editor: s, Label: "Format", TestID: "bar", Children: children},
			view(s)(cx),
		}}
	}, desktop())
	app.Settle()
	return app
}

func TestToolbarFollowsTheSession(t *testing.T) {
	s := session(t, "# Title\n\nplain **bold**\n")
	presses := 0
	app := toolbarApp(t, s,
		base.ToolbarGroup{Label: "Marks", Children: []core.Node{
			richeditor.ToolbarButton{Command: "toggleBold", Active: "bold", TestID: "bold", Children: label("B")},
			richeditor.ToolbarButton{Command: "toggleHeading", Args: richeditor.Attrs{"level": 1}, Active: "heading", TestID: "h1", Children: label("1")},
			richeditor.ToolbarButton{Command: "toggleHeading", Args: richeditor.Attrs{"level": 2}, Active: "heading", TestID: "h2", Children: label("2")},
		}},
		base.ToolbarSeparator{TestID: "line"},
		richeditor.ToolbarButton{Command: "undo", TestID: "undo", Children: label("U")},
		richeditor.ToolbarButton{Run: richeditor.SelectAll, TestID: "all", Children: label("A"),
			ActiveFunc: func(s *richeditor.Session) bool { _, all := s.State().Selection.(*richeditor.AllSelection); return all }},
		richeditor.ToolbarButton{Command: "nothing", TestID: "unknown", Children: label("?")},
		base.Button{TestID: "own", OnPress: func(core.PressEvent) { presses++ }, Children: label("O")},
	)
	if app.Find("id:bar").Props.Role != core.RoleToolbar {
		t.Fatal("not a toolbar")
	}
	for _, v := range []string{"bar", "bold"} {
		if st := app.Find("id:" + v).Style; st.Background != 0 || st.BorderWidth != 0 {
			t.Fatalf("base's %s has a look: %+v", v, st)
		}
	}
	pressed := func(id string) bool { return app.Find("id:" + id).Props.Pressed }
	disabled := func(id string) bool { return app.Find("id:" + id).Props.Disabled }
	at := posOf(t, s, "Title")
	caretAt(app, s, at, at)
	if pressed("bold") || !pressed("h1") || pressed("h2") {
		t.Fatalf("in a title: bold %v, h1 %v, h2 %v", pressed("bold"), pressed("h1"), pressed("h2"))
	}
	if !disabled("undo") || !disabled("unknown") || disabled("bold") {
		t.Fatal("a button is not disabled as its command")
	}
	bold := posOf(t, s, "bold")
	caretAt(app, s, bold, bold+4)
	if !pressed("bold") || pressed("h1") {
		t.Fatal("the buttons did not follow the selection")
	}
	app.Focus("id:bold")
	app.Press("id:bold")
	app.Settle()
	if pressed("bold") || s.IsActive("bold", nil) || disabled("undo") {
		t.Fatal("a press did not run the command")
	}
	if !app.Find("role:textbox").Focused {
		t.Fatal("a press did not give the keyboard back to the editor")
	}
	app.Press("id:undo")
	app.Settle()
	if !s.IsActive("bold", nil) || !disabled("undo") {
		t.Fatal("undo did not run")
	}
	app.Press("id:all")
	app.Settle()
	if !pressed("all") {
		t.Fatal("ActiveFunc is not followed")
	}
	app.Press("id:own")
	if presses != 1 {
		t.Fatal("the app's button does not press")
	}
	app.Post(func() { s.SetEditable(false) })
	app.Settle()
	if !disabled("bold") || !disabled("all") || disabled("own") {
		t.Fatal("a read-only editor's buttons run commands")
	}
}

func TestToolbarIsOneStop(t *testing.T) {
	s := session(t, "text\n")
	app := toolbarApp(t, s,
		richeditor.ToolbarButton{Command: "toggleBold", TestID: "bold", Children: label("B")},
		richeditor.ToolbarButton{Command: "undo", TestID: "undo", Children: label("U")},
		richeditor.ToolbarButton{TestID: "code", Command: "toggleCode", Draw: func(_ *core.Scope, p richeditor.ToolbarButtonProps) core.Node {
			if p.Active != nil {
				t.Error("a button without Active is a toggle")
			}
			return base.Button{TestID: "drawn", Disabled: p.Disabled, OnPress: func(core.PressEvent) { p.OnPress() }, Children: label("D")}
		}},
	)
	app.Focus("id:bold")
	app.Key("right")
	if !app.Find("id:drawn").Focused {
		t.Fatal("the arrow does not pass the disabled button to the drawn one")
	}
	app.Key("space")
	app.Settle()
	if !app.Find("role:textbox").Focused {
		t.Fatal("Space does not press the button")
	}
}

func TestBubbleMenuToolbarFollowsItsView(t *testing.T) {
	s := session(t, "plain **bold**\n")
	made := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return view(s, func(v *richeditor.View) {
			v.Styles.BubbleMenu = core.Style{Padding: core.All(3)}
			v.Classes.BubbleMenu = "bg-[#123456]"
			v.BubbleMenu = func() core.Node {
				made++
				return richeditor.Toolbar{TestID: "menu", Children: []core.Node{
					richeditor.ToolbarButton{Command: "toggleBold", Active: "bold", TestID: "bold", Children: label("B")}}}
			}
		})(cx)
	}, desktop())
	app.Settle()
	was := made
	at := posOf(t, s, "bold")
	caretAt(app, s, at, at+4)
	if !app.Find("id:bold").Props.Pressed {
		t.Fatal("the button does not follow the view's session")
	}
	app.Press("id:bold")
	app.Settle()
	if s.IsActive("bold", nil) || app.Find("id:bold").Props.Pressed {
		t.Fatal("the button does not run on the view's session")
	}
	if made != was {
		t.Fatalf("the menu was made again %d times", made-was)
	}
	if st := app.Find("id:rich-editor-bubble-menu").Style; st.Background != core.RGB(0x123456) {
		t.Fatalf("the menu's class gives %x", st.Background)
	}
}

func TestBubbleMenuHasNoLookInBase(t *testing.T) {
	s := session(t, "text\n")
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
		v.BubbleMenu = func() core.Node { return core.Text{Content: "menu"} }
	}), desktop())
	app.Settle()
	st := app.Find("id:rich-editor-bubble-menu").Style
	if st.Background != 0 || st.BorderWidth != 0 || st.ShadowColor != 0 || st.Effects != nil || st.CornerRadius != 0 || st.Animation.Active() {
		t.Fatalf("base's bubble menu draws a surface: %+v", st)
	}
}

// TestBubbleMenuGoesByItsEndingStyle keeps the menu, its content and its
// place while its ending style's transition runs.
func TestBubbleMenuGoesByItsEndingStyle(t *testing.T) {
	const menu = "id:rich-editor-bubble-menu"
	for name, tc := range map[string]struct {
		ending core.Style
		reduce bool
		stays  bool
	}{
		"none":           {},
		"faded":          {ending: core.Style{Opacity: core.Alpha(0)}, stays: true},
		"reduced motion": {ending: core.Style{Opacity: core.Alpha(0)}, reduce: true},
	} {
		t.Run(name, func(t *testing.T) {
			s := session(t, "some text\n")
			var rev *core.Signal[int]
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				rev = core.NewSignal(cx, 0)
				cx.Cleanup(s.Subscribe(func(*richeditor.State, []*richeditor.Transaction) { rev.Update(func(n int) int { return n + 1 }) }))
				return view(s, func(v *richeditor.View) {
					v.Style.Padding = core.All(60)
					v.Styles.BubbleMenu = core.Style{Transition: core.Transition{Duration: 100 * time.Millisecond, Properties: core.TransitionOpacity},
						Animation: core.KeyframeAnimation{Duration: 100 * time.Millisecond, Iterations: 1, Keyframes: core.KeyframesPulse}}
					v.Styles.BubbleMenuEnding = tc.ending
					v.BubbleMenu = func() core.Node {
						if rev.Get(); s.State().Selection.Empty() {
							return nil
						}
						return core.Text{Content: "menu"}
					}
				})(cx)
			}, nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, ReduceMotion: tc.reduce}))
			app.Settle()
			caretAt(app, s, 6, 10)
			was := pageFrame(app.Find(menu))
			app.Post(func() { s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 1, 1))) })
			app.Settle()
			if app.Exists(menu) != tc.stays {
				t.Fatalf("the menu stays: %v, want %v", !tc.stays, tc.stays)
			}
			if tc.stays {
				if at := pageFrame(app.Find(menu)); at != was || app.Find(menu).Style.Opacity != 0 || app.Find(menu).Style.Animation.Active() || !app.Exists("text:menu") {
					t.Fatalf("the menu goes at %+v from %+v by %+v", at, was, app.Find(menu).Style)
				}
				app.Advance(time.Second)
				if app.Exists(menu) {
					t.Fatal("the menu never goes")
				}
			}
			caretAt(app, s, 1, 5)
			if len(app.Query(menu)) != 1 {
				t.Fatal("the menu does not come back")
			}
		})
	}
}
