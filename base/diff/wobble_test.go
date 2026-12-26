package diff

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// diffWobblePatch has adjacent lines on both sides for a drag to select.
const diffWobblePatch = "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,3 +1,3 @@\n a\n-b\n+c\n d\n"

var diffPressForms = []struct {
	name    string
	env     core.Environment
	pointer core.PointerKind
}{
	{"mouse", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, core.PointerMouse},
	{"touchscreen", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, core.PointerTouch},
}

// TestDiffLineNumberPressThroughAWobble presses a line number with a pointer
// that moves a little before its release: the number still takes the press.
func TestDiffLineNumberPressThroughAWobble(t *testing.T) {
	for _, form := range diffPressForms {
		wobbles := []core.Point{{}, {X: 2}}
		if form.pointer == core.PointerTouch {
			wobbles = append(wobbles, core.Point{X: 6})
		}
		for _, by := range wobbles {
			t.Run(form.name+"/"+diffPointName(by), func(t *testing.T) {
				pressed := 0
				app := nsgotest.Start(t, func(*core.Scope) core.Node {
					return DiffView{Patch: func() string { return twoFiles }, OnLineNumberPress: func(Line) { pressed++ },
						Style: core.Style{Width: core.Pt(800), Height: core.Pt(400)}}
				}, nsgotest.Size(800, 400), nsgotest.Environment(form.env))

				v := app.Find("text:/^1$/ >> nth=1")
				at := core.Point{X: v.Frame.Size.Width / 2, Y: v.Frame.Size.Height / 2}
				f := app.TouchWith("text:/^1$/ >> nth=1", at, core.PointerState{Pointer: form.pointer})
				if by != (core.Point{}) {
					f.Move(core.Point{X: at.X + by.X, Y: at.Y + by.Y})
				}
				f.Lift()
				app.Settle()
				if pressed != 1 {
					t.Errorf("moved by %v: %d presses, want 1", by, pressed)
				}
			})
		}
	}
}

// TestDiffLineNumberDragSelectsLines drags down the numbers: leaving the
// number it started on takes the drag and extends the selected lines.
func TestDiffLineNumberDragSelectsLines(t *testing.T) {
	for _, form := range diffPressForms {
		t.Run(form.name, func(t *testing.T) {
			var last *LineRange
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return DiffView{Patch: func() string { return diffWobblePatch },
					OnLineSelectionChange: func(r *LineRange) {
						if r != nil {
							c := *r
							last = &c
						}
					},
					Style: core.Style{Width: core.Pt(800), Height: core.Pt(400)}}
			}, nsgotest.Size(800, 400), nsgotest.Environment(form.env))

			v := app.Find("text:/^1$/ >> nth=0")
			at := core.Point{X: v.Frame.Size.Width / 2, Y: v.Frame.Size.Height / 2}
			f := app.TouchWith("text:/^1$/ >> nth=0", at, core.PointerState{Pointer: form.pointer})
			f.Move(core.Point{X: at.X, Y: at.Y + 30})
			f.Lift()
			app.Settle()
			if last == nil || last.Start == last.End {
				t.Errorf("a drag selected %v, want a range", last)
			}
		})
	}
}

// longDiffApp shows 40 unchanged lines, more than fit, and returns the lines
// selected and how many numbers were pressed.
func longDiffApp(t *testing.T) (app *nsgotest.App, selected *LineRange, pressed *int) {
	t.Helper()
	patch := "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,40 +1,40 @@\n" + strings.Repeat(" word\n", 40)
	selected, pressed = new(LineRange), new(int)
	app = nsgotest.Start(t, func(*core.Scope) core.Node {
		return DiffView{Patch: func() string { return patch }, Unified: true, OnLineNumberPress: func(Line) { *pressed++ },
			OnLineSelectionChange: func(r *LineRange) {
				if r != nil {
					*selected = *r
				}
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	}, nsgotest.Size(400, 300), nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}))
	return app, selected, pressed
}

// TestDiffFingerPressWobblesOverARowsEdge presses a number near its row's
// edge with a finger that wobbles into the next row: it is still the number's
// press, and selects its line alone.
func TestDiffFingerPressWobblesOverARowsEdge(t *testing.T) {
	app, selected, pressed := longDiffApp(t)
	at := core.Point{X: 5, Y: 18}
	f := app.TouchWith("text:/^6$/", at, core.PointerState{Pointer: core.PointerTouch})
	f.Move(core.Point{X: at.X, Y: at.Y + 6})
	f.Lift()
	app.Settle()
	if want := (LineRange{File: "f", Side: New, Start: 5, End: 5}); *selected != want || *pressed != 1 {
		t.Errorf("selected %+v with %d presses, want %+v with 1", *selected, *pressed, want)
	}
}

// TestDiffFingerDragSelectsBeforeScrolling drags a finger up from low in a
// number's row: the numbers take the drag before the scroll view around them
// does, though the finger is still in the row.
func TestDiffFingerDragSelectsBeforeScrolling(t *testing.T) {
	app, selected, _ := longDiffApp(t)
	at := core.Point{X: 5, Y: 18}
	f := app.TouchWith("text:/^6$/", at, core.PointerState{Pointer: core.PointerTouch})
	for by := core.Points(3); by <= 45; by += 3 {
		f.Move(core.Point{X: at.X, Y: at.Y - by})
	}
	f.Lift()
	app.Settle()
	if want := (LineRange{File: "f", Side: New, Start: 3, End: 5}); *selected != want {
		t.Errorf("selected %+v, want %+v", *selected, want)
	}
}

func diffPointName(p core.Point) string {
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
