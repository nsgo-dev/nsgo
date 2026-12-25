//go:build linux && !android

package linux

import (
	"image"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// canvasTextModes are the ways a canvas draws text, each through another part of canvasPlayer.text.
var canvasTextModes = []struct {
	name string
	draw func(d *driver.Drawing, s string, x, y float32, f driver.Font)
}{
	{"fill", func(d *driver.Drawing, s string, x, y float32, f driver.Font) { d.FillText(s, x, y, f) }},
	{"stroke", func(d *driver.Drawing, s string, x, y float32, f driver.Font) { d.StrokeText(s, x, y, f) }},
	{"precise", func(d *driver.Drawing, s string, x, y float32, f driver.Font) {
		d.SetTextRendering(driver.TextRenderingGeometricPrecision).FillText(s, x, y, f)
	}},
	{"gradient", func(d *driver.Drawing, s string, x, y float32, f driver.Font) {
		d.SetFillGradient(driver.CanvasLinear(0, 0, 400, 0, driver.GradientStop{Color: driver.RGB(0)}, driver.GradientStop{Offset: 1, Color: driver.RGB(0)})).FillText(s, x, y, f)
	}},
	{"shadow", func(d *driver.Drawing, s string, x, y float32, f driver.Font) {
		d.SetShadow(driver.RGB(0), 0, -1, 0).FillText(s, x, y, f)
	}},
	{"box", func(d *driver.Drawing, s string, x, y float32, f driver.Font) {
		m := d.TextMetrics(s, f)
		d.FillTextBox(s, x, y-m.Ascent-(m.LineHeight-m.Ascent-m.Descent)/2, 0, f)
	}},
}

func baselineTestWindow(t *testing.T) *window {
	t.Helper()
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	return &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: canvastest.Scale}}
}

// pangoShiftsRuns reports whether Pango by itself draws a run of text off its line's baseline in the system's fonts, read from a layout nothing has aligned.
func pangoShiftsRuns(w *window, st driver.TextStyle, text string) bool {
	l := newLayout(w.measureContext(st.RTL), &textSource{text: text, style: st, ui: uiFontFamily()}, driver.Auto)
	defer gObjectUnref(l)
	iter := pangoLayoutGetIter(l)
	defer pangoLayoutIterFree(iter)
	for more := true; more; more = pangoLayoutIterNextRun(iter) != 0 {
		if pangoLayoutIterGetRun(iter) != 0 && pangoLayoutIterGetRunBaseline(iter) != pangoLayoutIterGetBaseline(iter) {
			return true
		}
	}
	return false
}

// fontsDraw reports whether the system's fonts have every character of text: Pango draws a box for one they lack, which is no letter to compare and takes another size measured than drawn.
func fontsDraw(w *window, st driver.TextStyle, text string) bool {
	const unknown = 1 << 28 // PANGO_GLYPH_UNKNOWN_FLAG
	l := newLayout(w.measureContext(st.RTL), &textSource{text: text, style: st, ui: uiFontFamily()}, driver.Auto)
	defer gObjectUnref(l)
	for gi := range lineRuns(pangoLayoutGetLinesReadonly(l)) {
		for _, g := range unsafe.Slice(gi.glyphs.glyphs, gi.glyphs.numGlyphs) {
			if g.glyph&unknown != 0 {
				return false
			}
		}
	}
	return true
}

// inkBottom is the last row of img with dark ink between the points x0 and x1, or -1.
func inkBottom(img *image.RGBA, x0, x1 float32) int {
	for y := img.Rect.Max.Y - 1; y >= 0; y-- {
		for x := int(x0 * canvastest.Scale); x < int(x1*canvastest.Scale); x++ {
			if img.RGBAAt(x, y).G < 128 {
				return y
			}
		}
	}
	return -1
}

// A letter stands on the baseline a canvas is given, and a Han, kana or Hangul character where it does after a Latin letter, whatever starts the line (#5490).
func TestCanvasBaselineIgnoresTheFirstScript(t *testing.T) {
	w := baselineTestWindow(t)
	drawn := func(texts ...string) []string {
		return slices.DeleteFunc(texts, func(s string) bool {
			if fontsDraw(w, driver.TextStyle{Font: driver.Font{Size: 48}}, s+"H1") {
				return false
			}
			t.Logf("no font draws %q", s)
			return true
		})
	}
	firsts, hans := drawn("中", "あ", "한", "1中", "「中", "骨。", "क"), drawn("中", "あ", "한")
	if len(firsts) == 0 {
		t.Skip("the system's fonts draw none of the scripts")
	}
	for _, mode := range canvasTextModes {
		for _, size := range []driver.Points{12, 48} {
			f := driver.Font{Size: size}
			// bottom is where the ink of s's part after prefix ends.
			bottom := func(prefix, part, suffix string) int {
				d := driver.NewDrawing(w)
				d.SetFillColor(driver.RGB(0)).SetStrokeColor(driver.RGB(0))
				x0 := 10 + d.MeasureText(prefix, f)
				x1 := 10 + d.MeasureText(prefix+part, f)
				mode.draw(d, prefix+part+suffix, 10, 70, f)
				return inkBottom(playImage(w, d, 400, 100), x0, x1)
			}
			latin := bottom("", "H", "")
			if mode.name != "shadow" && mode.name != "stroke" && latin != 70*canvastest.Scale-1 {
				t.Errorf("%s at %v: H ends at row %d, not on its baseline", mode.name, size, latin)
			}
			for _, first := range firsts {
				if got := bottom(first, "H", ""); got != latin {
					t.Errorf("%s at %v: the H of %q ends at row %d, want %d", mode.name, size, first+"H", got, latin)
				}
			}
			for _, han := range hans {
				// A curve's last row takes its shade from where it falls across a pixel.
				after := bottom("H", han, "H")
				if got := bottom("", han, "H"); got < after-1 || got > after+1 {
					t.Errorf("%s at %v: %s ends at row %d first, %d after a letter", mode.name, size, han, got, after)
				}
				if got := bottom("1", han, "H"); got < after-1 || got > after+1 {
					t.Errorf("%s at %v: %s ends at row %d after a digit, %d after a letter", mode.name, size, han, got, after)
				}
			}
		}
	}
}

// A line's extent comes from the fonts it is drawn in, not from the character it starts with.
func TestTextMetricsIgnoreTheFirstScript(t *testing.T) {
	w := baselineTestWindow(t)
	d := driver.NewDrawing(w)
	f := driver.Font{Size: 48}
	want := d.TextMetrics("Hxg中", f)
	for _, s := range []string{"中Hxg", "1中Hxg"} {
		got := d.TextMetrics(s, f)
		if got.Ascent != want.Ascent || got.Descent != want.Descent || got.LineHeight != want.LineHeight {
			t.Errorf("%q measures %+v, want the extent of %+v", s, got, want)
		}
	}
	// Each line of a wrapped box too, the second starting in Han.
	lines := d.WrapText("Hxg中\n中Hxg", 0, f)
	if len(lines) != 2 || lines[0].Ascender != lines[1].Ascender || lines[0].Bounds.Size.Height != lines[1].Bounds.Size.Height {
		t.Errorf("wrapped lines %+v, want one extent", lines)
	}
}

// A canvas draws in the language it measures with, and changes it within a drawing (#5491).
func TestCanvasDrawsInTheFontsLanguage(t *testing.T) {
	w := baselineTestWindow(t)
	const text = "骨直。"
	surface := cairoImageSurfaceCreate(0, 1, 1)
	cr := cairoCreate(surface)
	defer func() { cairoDestroy(cr); cairoSurfaceDestroy(surface) }()
	p := &canvasPlayer{cr: cr}
	defer p.cleanup()
	d := driver.NewDrawing(w)
	drawn := fontsDraw(w, driver.TextStyle{Font: driver.Font{Size: 36}}, text)
	for _, language := range []string{"ja", "zh-Hant", "", "zh-Hans", "ja"} {
		f := driver.Font{Size: 36, Language: language}
		for _, precise := range []bool{false, true} {
			l := p.sharedTextLayout(text, f, precise)
			for gi := range lineRuns(pangoLayoutGetLinesReadonly(l)) {
				if language != "" && gi.item.analysis.language != pangoLanguageFromString(cstr(language)) {
					t.Errorf("%q, precise %v: a run is shaped in another language", language, precise)
				}
			}
			var width, height int32
			pangoLayoutGetSize(l, &width, &height)
			if got, want := float32(fromPango(width)), d.MeasureText(text, f); drawn && (got < want-1 || got > want+1) {
				t.Errorf("%q, precise %v: drawn %v wide, measured %v", language, precise, got, want)
			}
		}
	}

	// Where the system's fonts tell the languages apart, so do the pixels.
	glyphs := func(language string) (out []uint32) {
		l := p.sharedTextLayout(text, driver.Font{Size: 36, Language: language}, false)
		for gi := range lineRuns(pangoLayoutGetLinesReadonly(l)) {
			for _, g := range unsafe.Slice(gi.glyphs.glyphs, gi.glyphs.numGlyphs) {
				out = append(out, g.glyph)
			}
		}
		return out
	}
	if slices.Equal(glyphs("ja"), glyphs("zh-Hant")) {
		t.Skip("the system's fonts draw Japanese and Traditional Chinese alike")
	}
	for _, mode := range canvasTextModes {
		draw := func(language string) *image.RGBA {
			d := driver.NewDrawing(w)
			d.SetFillColor(driver.RGB(0)).SetStrokeColor(driver.RGB(0))
			mode.draw(d, text, 10, 60, driver.Font{Size: 36, Language: language})
			return playImage(w, d, 200, 100)
		}
		if slices.Equal(draw("ja").Pix, draw("zh-Hant").Pix) {
			t.Errorf("%s: Japanese and Traditional Chinese draw the same", mode.name)
		}
	}
}

// A Text's runs stand on its line's baseline however it is drawn, moved only by their own BaselineShift.
func TestTextRunsKeepTheBaseline(t *testing.T) {
	w := baselineTestWindow(t)
	st := driver.TextStyle{Font: driver.Font{Size: 48}, Color: driver.RGB(0)}
	raised := st
	raised.BaselineShift = 10
	for _, text := range []string{"Hx中H", "中xHx", "1x中H"} {
		i := strings.Index(text, "x")
		src := driver.AttributedText{Text: text, Style: st, Spans: []driver.TextSpan{{Start: i, End: i + 1, Style: raised}}}
		l := layoutText(t, w, &src, driver.Auto)
		if len(l.runs) < 3 {
			t.Fatalf("%q: %d runs", text, len(l.runs))
		}
		for k, r := range l.runs {
			want := l.runs[0].baseline
			if k == 1 {
				want -= 10
			}
			if r.baseline != want {
				t.Errorf("%q: run %d drawn on %v, want %v", text, k, r.baseline, want)
			}
		}
		// The layout Pango draws itself, as for a strikethrough or a clipped text.
		l.ensure(scratchCairo())
		for gi := range lineRuns(pangoLayoutGetLinesReadonly(l.layout)) {
			want := int32(0)
			if int(gi.item.offset) == i {
				want = toPango(10)
			}
			if gi.yOffset != want {
				t.Errorf("%q: Pango draws the run at %d %d up, want %d", text, gi.item.offset, gi.yOffset, want)
			}
		}
		l.Release()
	}
}

// The mask of a text filled with its background has the text's own glyphs, on the same baseline.
func TestBackgroundClipMaskKeepsTheBaseline(t *testing.T) {
	w := baselineTestWindow(t)
	ready := make(chan bool, 1)
	testWindowCalls() <- func() { ready <- gtkDisplayReady() }
	if !<-ready {
		t.Skip("no display")
	}
	st := driver.TextStyle{Font: driver.Font{Size: 48}, Color: driver.RGB(0)}
	raised := st
	raised.BaselineShift = 10
	for _, text := range []string{"中xHx", "1x中H"} {
		i := strings.Index(text, "x")
		l := layoutText(t, w, &driver.AttributedText{Text: text, Style: st, Spans: []driver.TextSpan{{Start: i, End: i + 1, Style: raised}}}, driver.Auto)
		same := make(chan bool, 1)
		testWindowCalls() <- func() {
			glyphs := l.buildLayoutNode(4, 4)
			same <- slices.Equal(renderNodeCairo(l.maskNode(4, 4), 2, 440, 200).Pix, renderNodeCairo(glyphs, 2, 440, 200).Pix)
			gskRenderNodeUnref(glyphs)
			l.Release()
		}
		if !<-same {
			t.Errorf("%q: the mask's glyphs are not where the text's are", text)
		}
	}
}
