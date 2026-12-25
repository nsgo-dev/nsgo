//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestCanvasWithoutPango150Symbols binds the Pango 1.50 symbols from Cairo's library, which has none of them as Pango 1.48 does, and checks that text still measures and renders, ignoring line heights, then that they apply again once bound from Pango where it has them.
func TestCanvasWithoutPango150Symbols(t *testing.T) {
	if err := openCanvasLibs(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { bindPango150(pangoLib) })

	font := driver.Font{Family: "Sans", Size: 12}
	measure := func(text string, lineHeight driver.Points) driver.Size {
		t.Helper()
		p := PlatformTextEngine().Prepare(&driver.AttributedText{
			Text:  text,
			Style: driver.TextStyle{Font: font, Color: driver.RGB(0x111111), LineHeight: lineHeight, BaselineShift: 2},
		})
		defer p.Release()
		return p.Measure(400)
	}
	render := func(text string) {
		t.Helper()
		d := &driver.Drawing{}
		d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, 120, 40)
		d.SetFillColor(driver.RGB(0x000000)).FillText(text, 4, 28, font)
		img, err := RenderDrawing(d, driver.Size{Width: 120, Height: 40}, 1)
		if err != nil {
			t.Fatalf("RenderDrawing(%q): %v", text, err)
		}
		for y := range 40 {
			for x := range 120 {
				if img.RGBAAt(x, y).R < 0x80 {
					return
				}
			}
		}
		t.Fatalf("RenderDrawing(%q) drew no text", text)
	}

	bindPango150(cairoLib)
	if pangoAttrLineHeightNew != nil || pangoAttrLineHeightAbsoluteNew != nil || pangoLayoutIterGetRunBaseline != nil {
		t.Fatal("bindPango150 bound a symbol the library lacks")
	}
	if with, without := measure("first\nsecond", 40), measure("first\nsecond", 0); with != without {
		t.Errorf("without Pango 1.50 a 40pt line height measured %v, want the font's %v", with, without)
	}
	render("Pango 1.48")

	bindPango150(pangoLib)
	if pangoLayoutIterGetRunBaseline == nil {
		t.Skip("this host's Pango predates 1.50")
	}
	if with, without := measure("third\nfourth", 40), measure("third\nfourth", 0); with.Height <= without.Height {
		t.Errorf("with Pango 1.50 a 40pt line height measured %v, not taller than the font's %v", with, without)
	}
	render("Pango 1.50")

	// Pango 1.48's glyph items end before yOffset, so without the symbols alignRuns must not write it.
	w := &window{}
	defer w.releaseTextContextsLocked()
	l := newLayout(w.measureContext(false), &textSource{text: "raised", style: driver.TextStyle{Font: font, BaselineShift: 2}}, driver.Auto)
	defer gObjectUnref(l)
	offset := func() int32 {
		for gi := range lineRuns(pangoLayoutGetLinesReadonly(l)) {
			return gi.yOffset
		}
		t.Fatal("the layout has no run")
		return 0
	}
	raised := offset()
	if raised == 0 {
		t.Fatal("Pango left a raised run on its line's baseline")
	}
	bindPango150(cairoLib)
	alignRuns(l, nil)
	if got := offset(); got != raised {
		t.Errorf("without Pango 1.50 alignRuns moved a run from %d to %d", raised, got)
	}
	bindPango150(pangoLib)
	alignRuns(l, nil)
	if got := offset(); got != 0 {
		t.Errorf("with Pango 1.50 alignRuns left a run at %d, want 0", got)
	}
}
