package editor_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestFoldMarkersAreNamedButtons holds the gutter to one button a line that folds, named for what pressing it does, and none on the other lines, whose numbers stay in the same column.
func TestFoldMarkersAreNamedButtons(t *testing.T) {
	ref := &editor.Ref{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return editor.Editor{Ref: ref, Language: "go", DefaultValue: "package main\n\nfunc main() {\n\tprintln(1)\n}\n",
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	})
	app.Settle()
	buttons := func(want string) {
		t.Helper()
		found := app.Query("role:button")
		if len(found) != 1 || found[0].Props.Label != want {
			t.Fatalf("the gutter's buttons are %v, want one named %q", found, want)
		}
	}
	buttons("Fold line 3")
	plain, folds := app.Find(`text:"2"`).Frame, app.Find(`text:"3"`).Frame
	if plain.Size.Width != folds.Size.Width {
		t.Errorf("the number of a line that folds nothing is %v wide, want %v as one that does", plain.Size.Width, folds.Size.Width)
	}
	app.Press("role:button Fold line 3")
	if app.Exists("text:println(1)") {
		t.Fatal("pressing the marker folded nothing")
	}
	buttons("Unfold line 3")
	app.Press("role:button Unfold line 3")
	app.Find("text:println(1)")
	buttons("Fold line 3")
}
