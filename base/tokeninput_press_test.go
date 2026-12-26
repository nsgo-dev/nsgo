package base

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// tokenPressForms are the ways a press reaches token input: a mouse, a finger
// on a desktop's touchscreen and a phone's finger.
var tokenPressForms = []struct {
	name    string
	env     core.Environment
	pointer core.PointerKind
}{
	{"mouse", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, core.PointerMouse},
	{"touchscreen", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, core.PointerTouch},
	{"phone", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}, core.PointerTouch},
}

func tokenPressApp(t *testing.T, env core.Environment, sel *core.TextRange) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		d := core.NewSignalFunc(cx, TokenDraft{Runs: []TokenRun{{Text: "Review "}, {Token: &InlineToken{ID: "f", Label: "FILE"}}}}, TokenDraft.Equal)
		return TokenInput{Value: d.Get, OnChange: d.Set, OnSelectionChange: func(r core.TextRange) { *sel = r }, Label: "M"}
	}, nsgotest.Size(600, 300), nsgotest.Environment(env))
}

// TestTokenInputPressesTokenThroughAWobble presses a token after a press in
// the text, with a pointer that moves a little before its release: the token
// still takes the press and selects itself.
func TestTokenInputPressesTokenThroughAWobble(t *testing.T) {
	for _, form := range tokenPressForms {
		wobbles := []core.Point{{}, {X: 2}}
		if form.pointer == core.PointerTouch {
			wobbles = append(wobbles, core.Point{X: 6})
		}
		for _, by := range wobbles {
			t.Run(form.name+"/"+pointName(by), func(t *testing.T) {
				var sel core.TextRange
				app := tokenPressApp(t, form.env, &sel)
				// A press in the text leaves a press behind for its drag.
				app.Press("text:Review")
				v := app.Find("label:FILE")
				at := core.Point{X: v.Frame.Size.Width / 2, Y: v.Frame.Size.Height / 2}
				f := app.TouchWith("label:FILE", at, core.PointerState{Pointer: form.pointer})
				if by != (core.Point{}) {
					f.Move(core.Point{X: at.X + by.X, Y: at.Y + by.Y})
				}
				f.Lift()
				app.Settle()
				if want := (core.TextRange{Start: 7, End: 8}); sel != want {
					t.Errorf("moved by %v: selected %v, want %v", by, sel, want)
				}
			})
		}
	}
}

// TestTokenInputDragsSelectionAfterPress drags across the text: the content
// still takes the drag after its press and selects what it goes over.
func TestTokenInputDragsSelectionAfterPress(t *testing.T) {
	for _, form := range tokenPressForms {
		if form.pointer == core.PointerTouch && form.env.Idiom == core.IdiomPhone {
			continue // a phone's text selects through its own press, not the desktop drag responder
		}
		t.Run(form.name, func(t *testing.T) {
			var sel core.TextRange
			app := tokenPressApp(t, form.env, &sel)
			v := app.Find("text:Review")
			at := core.Point{X: 2, Y: v.Frame.Size.Height / 2}
			f := app.TouchWith("text:Review", at, core.PointerState{Pointer: form.pointer})
			f.Move(core.Point{X: at.X + 30, Y: at.Y})
			f.Lift()
			app.Settle()
			if sel.Start == sel.End {
				t.Errorf("a drag selected %v, want a range", sel)
			}
		})
	}
}

func pointName(p core.Point) string {
	switch p {
	case (core.Point{}):
		return "still"
	case (core.Point{X: 2}):
		return "x2"
	case (core.Point{X: 6}):
		return "x6"
	}
	return "moved"
}
