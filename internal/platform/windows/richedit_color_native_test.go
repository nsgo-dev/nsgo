//go:build windows

package windows

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Exercise the real TxDrawD2D path rather than the DirectWrite fallback.
func TestRichEditTextAlphaAndColorEmoji(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !richEditAvailable() {
		t.Skip("msftedit.dll windowless RichEdit unavailable on this architecture")
	}
	hwnd := startApp(t, "nsgo-richedit-color", func(cx *core.Scope) core.Node {
		return core.Input{TestID: "field", DefaultValue: "MMMM", HideCaret: true, NoAutoCorrect: true,
			Style: core.Style{Width: core.Pt(220), Height: core.Pt(64), FontSize: 28,
				Color: 0x0000004d, Background: driver.RGB(0xffffff), SelectionColor: driver.RGB(0xff0000)}}
	}, 240, 100)
	onMain(t, hwnd, func(w *window) {
		// RichEdit's highlight is composed over the theme's base, so its tint
		// below holds only in light mode, whatever the system's is.
		w.setAppearance(driver.AppearanceLight)
		in := inputField(w, "field")
		if in == nil || in.ensureRichEdit() == nil {
			t.Fatal("field did not initialize RichEdit")
		}
		re := in.re
		g, err := devices()
		if err != nil {
			t.Fatal(err)
		}
		render := func() *image.RGBA {
			return drawImage(t, g, 220, 64, func(p *painter) {
				p.fillRect(rectF{right: 220, bottom: 64}, richEditBackground(in.v, driver.RGB(0xffffff)))
				if !re.drawD2D(p, identity) {
					t.Fatal("TxDrawD2D failed")
				}
			}, w)
		}
		darkest := func(img *image.RGBA) byte {
			lo := byte(255)
			for y := range img.Rect.Dy() {
				for x := range img.Rect.Dx() {
					lo = min(lo, img.RGBAAt(x, y).R)
				}
			}
			return lo
		}
		prepared := w.Prepare(&driver.AttributedText{Text: "MMMM", Style: in.config.Style})
		layout := prepared.Layout(driver.Size{Width: 220, Height: 64}).(*textLayout)
		defer layout.Release()
		prepared.Release()
		reference := drawImage(t, g, 220, 64, func(p *painter) { layout.draw(p, 0, 0) }, w)
		got, want := darkest(render()), darkest(reference)
		if delta := int(got) - int(want); delta < -4 || delta > 4 {
			t.Errorf("Input darkest = %d, core.Text darkest = %d, want matching alpha", got, want)
		}
		if got < 175 || got > 190 {
			t.Errorf("30%% black on white: darkest = %d, want about 178", got)
		}
		// An ancestor-only repaint must update the COLORREF without a text
		// config change, and preserve selection and the absence of undo edits.
		in.v.ownStyle().Background = 0
		parent := &view{style: &driver.ViewStyle{Background: driver.RGB(0x808080)}, parent: in.v.parent}
		in.v.parent = parent
		re.setSel(1, 3)
		if got := darkest(render()); got < 86 || got > 100 {
			t.Errorf("30%% black on gray: darkest = %d, want about 89", got)
		}
		if start, end := re.getSel(); start != 1 || end != 3 {
			t.Errorf("color update moved selection to %d..%d", start, end)
		}
		if in.canUndo() {
			t.Error("color update created an undo edit")
		}
		in.v.parent = parent.parent
		in.v.ownStyle().Background = driver.RGB(0xffffff)

		w.setFocus(in)
		re.setSel(0, 4)
		// The full-strength native selection must remain the same tint when
		// only text alpha changes. Count pixels in its flat red background.
		highlight := func(img *image.RGBA) int {
			n := 0
			for y := range img.Rect.Dy() {
				for x := range img.Rect.Dx() {
					c := img.RGBAAt(x, y)
					if c.R > 245 && c.G >= 170 && c.G <= 185 && c.B >= 170 && c.B <= 185 {
						n++
					}
				}
			}
			return n
		}
		faded := highlight(render())
		cfg := in.config
		cfg.Style.Color = driver.RGB(0x000000)
		in.configure(&cfg)
		opaque := highlight(render())
		delta := max(faded-opaque, opaque-faded)
		if faded == 0 || opaque == 0 || delta > max(faded, opaque)/20 {
			t.Errorf("selection background pixels: translucent=%d opaque=%d, want unchanged", faded, opaque)
		}

		re.setText("😀")
		re.setSel(0, 0)
		options, ok := re.sendMessage(emGetTypographyOptions, 0, 0)
		if !ok || uint32(options)&richEditColorTypography != richEditColorTypography {
			t.Errorf("typography options = %#x (ok=%v), want color-font options", options, ok)
		}
		yellow := 0
		img := render()
		for y := range img.Rect.Dy() {
			for x := range img.Rect.Dx() {
				c := img.RGBAAt(x, y)
				if c.R > 180 && c.G > 100 && int(c.B)+50 < int(c.G) {
					yellow++
				}
			}
		}
		if yellow < 20 {
			t.Errorf("emoji has %d yellow pixels, want a color glyph", yellow)
		}
	})
}
