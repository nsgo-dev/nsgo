package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestGlassKnobs drives ui.Glass from its knobs: the variant the tabs pick
// and the press response the switch turns on.
func TestGlassKnobs(t *testing.T) {
	app := startDesktop(t)
	open(app, "Liquid Glass")
	if got := app.Find("id:glass-pane").Style.Glass; got != (core.Glass{Kind: core.GlassRegular}) {
		t.Fatalf("glass = %+v, want regular glass", got)
	}
	app.Press("role:switch Interactive")
	app.Press("role:tab Clear")
	if got := app.Find("id:glass-pane").Style.Glass; got != (core.Glass{Kind: core.GlassClear, Interactive: true}) {
		t.Fatalf("glass = %+v, want interactive clear glass", got)
	}
}
