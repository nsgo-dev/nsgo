//go:build android && nsgotest

package android

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestIMECaretColorFollowsChanges changes a focused field's caret color after its caret has drawn, then clears it back to the theme, and checks the pixels of the caret on screen.
func TestIMECaretColorFollowsChanges(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("requires Android pixels")
	}
	red := color.NRGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff}
	green := color.NRGBA{R: 0x00, G: 0xaa, B: 0x00, A: 0xff}
	near := func(a, b color.NRGBA) bool {
		diff := func(x, y uint8) int {
			if x > y {
				return int(x - y)
			}
			return int(y - x)
		}
		return a.A > 200 && diff(a.R, b.R) <= 16 && diff(a.G, b.G) <= 16 && diff(a.B, b.B) <= 16
	}
	var setCaret func(core.Color)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		theme := core.DefaultTheme()
		theme.Light.Accent, theme.Light.Selection = 0, 0
		theme.Dark.Accent, theme.Dark.Selection = 0, 0
		cx.SetTheme(theme)
		caret := core.NewSignal(cx, core.Color(0))
		setCaret = func(c core.Color) { cx.Post(func() { caret.Set(c) }) }
		return core.View{
			TestID: "root",
			Style:  core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: core.RGB(0xffffff), Padding: core.Edges{Top: 100, Left: 24, Right: 24, Bottom: 24}},
			Children: []core.Node{core.Input{
				TestID: "field", AutoFocus: true,
				StyleFunc: func() core.Style {
					return core.Style{
						Width: core.Pt(260), Height: core.Pt(56), Background: core.RGB(0xffffff), Color: core.RGB(0x000000), FontSize: 22,
						CaretColor: caret.Get(),
					}
				},
			}},
		}
	})
	app.Focus("id:field")
	app.Settle()
	field := app.Find("id:field").Bounds()
	img := app.Capture()
	scale := float64(img.Bounds().Dx()) / float64(app.Find("id:root").Frame.Size.Width)
	rect := image.Rect(
		int(float64(field.Origin.X)*scale), int(float64(field.Origin.Y)*scale),
		int(float64(field.Origin.X+field.Size.Width)*scale), int(float64(field.Origin.Y+field.Size.Height)*scale),
	).Intersect(img.Bounds())

	scan := func(img image.Image, match func(color.NRGBA) bool) int {
		n := 0
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				if match(color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)) {
					n++
				}
			}
		}
		return n
	}
	await := func(name string, match func(color.NRGBA) bool) {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for {
			captured := app.Capture()
			if scan(captured, match) >= 4 {
				return
			}
			if time.Now().After(deadline) {
				top := map[color.NRGBA]int{}
				for y := rect.Min.Y; y < rect.Max.Y; y++ {
					for x := rect.Min.X; x < rect.Max.X; x++ {
						c := color.NRGBAModel.Convert(captured.At(x, y)).(color.NRGBA)
						if c.A > 200 && (c.R < 230 || c.G < 230 || c.B < 230) {
							top[c]++
						}
					}
				}
				t.Fatalf("%s: no matching caret pixels in %v; colors %v", name, rect, top)
			}
			time.Sleep(40 * time.Millisecond)
		}
	}

	// The field starts with the theme's cursor. Save its solid color to recognize it after clearing.
	var theme color.NRGBA
	for deadline := time.Now().Add(4 * time.Second); ; {
		img := app.Capture()
		counts := map[color.NRGBA]int{}
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
				if c.A > 200 && (c.R < 230 || c.G < 230 || c.B < 230) {
					counts[c]++
				}
			}
		}
		for c, n := range counts {
			if counts[theme] < n {
				theme = c
			}
		}
		if counts[theme] >= 4 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the theme's caret did not appear")
		}
		time.Sleep(40 * time.Millisecond)
	}
	if near(theme, red) || near(theme, green) {
		t.Fatalf("theme caret color %v matches a test color", theme)
	}

	setCaret(core.RGB(0xff0000))
	app.Settle()
	await("red caret", func(c color.NRGBA) bool { return near(c, red) })
	setCaret(core.RGB(0x00aa00))
	app.Settle()
	await("green caret", func(c color.NRGBA) bool { return near(c, green) })
	if img := app.Capture(); scan(img, func(c color.NRGBA) bool { return near(c, red) }) > 0 {
		t.Fatalf("the red caret stayed visible after the color changed to green in %v", rect)
	}
	setCaret(core.Color(0))
	app.Settle()
	await("theme caret restored", func(c color.NRGBA) bool { return near(c, theme) })
}
