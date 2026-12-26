package editor

import (
	"slices"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var editorWobbleForms = []struct {
	name    string
	env     core.Environment
	pointer core.PointerKind
}{
	{"mouse", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, core.PointerMouse},
	{"touchscreen", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, core.PointerTouch},
}

// TestEditorPressesBlockControlThroughAWobble presses a block decoration's
// button after a press in the text, with a pointer that moves a little before
// its release: the button takes the press and the text selection stays put.
func TestEditorPressesBlockControlThroughAWobble(t *testing.T) {
	for _, form := range editorWobbleForms {
		for _, by := range []core.Point{{X: 2}, {X: 6}} {
			t.Run(form.name+"/x"+strconv.Itoa(int(by.X)), func(t *testing.T) {
				var ref Ref
				presses := 0
				var last []Selection
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					return Editor{
						Ref:          &ref,
						TestID:       "editor",
						DefaultValue: "intro\nreplaced line\nafter",
						LineHeight:   20,
						Style:        core.Style{Width: core.Pt(400), Height: core.Pt(240)},
						Decorations: func() []Decoration {
							return []Decoration{{
								Range:  Range{Start: Position{Line: 1, Column: 0}, End: Position{Line: 2, Column: 0}},
								Block:  true,
								Height: 40,
								Replace: core.View{
									TestID: "block-replace",
									Style:  core.Style{Width: core.Pt(100), Height: core.Pt(24)},
									Children: []core.Node{core.View{
										TestID:  "block-btn",
										Style:   core.Style{Width: core.Pt(80), Height: core.Pt(24)},
										OnPress: func(core.PressEvent) { presses++ },
									}},
								},
							}}
						},
						OnSelectionChange: func(s []Selection) { last = slices.Clone(s) },
					}
				}, nsgotest.Size(600, 300), nsgotest.Environment(form.env))

				app.Press("text:intro")
				want := slices.Clone(last)
				v := app.Find("id:block-btn")
				at := core.Point{X: v.Frame.Size.Width / 2, Y: v.Frame.Size.Height / 2}
				f := app.TouchWith("id:block-btn", at, core.PointerState{Pointer: form.pointer})
				f.Move(core.Point{X: at.X + by.X, Y: at.Y})
				f.Lift()
				app.Settle()
				if presses != 1 {
					t.Errorf("moved by %v: %d presses, want 1", by, presses)
				}
				if !slices.Equal(last, want) {
					t.Errorf("moved by %v: selection %v, want it unchanged at %v", by, last, want)
				}
			})
		}
	}
}

// TestEditorDragsTextAfterPress drags across the text: the content still
// takes the drag after its press and selects what it goes over.
func TestEditorDragsTextAfterPress(t *testing.T) {
	for _, form := range editorWobbleForms {
		t.Run(form.name, func(t *testing.T) {
			var ref Ref
			var last []Selection
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return Editor{
					Ref:               &ref,
					TestID:            "editor",
					DefaultValue:      "hello world",
					LineHeight:        20,
					Style:             core.Style{Width: core.Pt(400), Height: core.Pt(200)},
					OnSelectionChange: func(s []Selection) { last = slices.Clone(s) },
				}
			}, nsgotest.Size(600, 300), nsgotest.Environment(form.env))

			f := app.TouchWith("id:editor-text", core.Point{X: 20, Y: 10}, core.PointerState{Pointer: form.pointer})
			f.Move(core.Point{X: 90, Y: 10})
			f.Lift()
			app.Settle()
			if len(last) == 0 || last[0].Anchor == last[0].Head {
				t.Fatalf("a drag selected %v, want a range", last)
			}
		})
	}
}
