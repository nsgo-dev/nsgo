package terminal

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/nsgo-dev/nsgo/base/terminal/internal/vt"
	"image"
	stdcolor "image/color"
	"image/png"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func kittyImage(id uint32, placement string, pixels ...byte) string {
	return fmt.Sprintf("\x1b_Ga=T,f=32,s=2,v=2,i=%d,C=1,q=2%s;%s\x1b\\", id, placement, base64.StdEncoding.EncodeToString(pixels))
}

var redImage = []byte{255, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255}
var greenImage = []byte{0, 255, 0, 255, 0, 255, 0, 255, 0, 255, 0, 255, 0, 255, 0, 255}

func graphicsView(t *testing.T, opts Options, theme *Theme) (*Terminal, *Ref, *nsgotest.App) {
	t.Helper()
	term := protocolTerminal(t, opts)
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, Theme: theme, DarkTheme: theme, TestID: "term", NoKeyBar: true, Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(480, 240))
	term.Feed([]byte("\x1b[?25l"))
	app.Settle()
	return term, ref, app
}

func canvasView(t *testing.T, app *nsgotest.App) *nsgotest.View {
	t.Helper()
	var find func(*nsgotest.View) *nsgotest.View
	find = func(v *nsgotest.View) *nsgotest.View {
		if v.Drawing != nil {
			return v
		}
		for _, c := range v.Children {
			if found := find(c); found != nil {
				return found
			}
		}
		return nil
	}
	v := find(app.Find("id:term"))
	if v == nil {
		t.Fatal("terminal canvas missing")
	}
	return v
}

func canvasOps(t *testing.T, app *nsgotest.App) []driver.DrawOp {
	t.Helper()
	return canvasView(t, app).Ops
}

func imageOps(t *testing.T, app *nsgotest.App) (*driver.Drawing, []driver.DrawOp) {
	v := canvasView(t, app)
	var out []driver.DrawOp
	for _, op := range v.Ops {
		if op.Kind == driver.DrawImage {
			out = append(out, op)
		}
	}
	return v.Drawing, out
}

func TestTerminalGraphicsLifecycle(t *testing.T) {
	term, ref, app := graphicsView(t, Options{}, nil)
	term.Feed([]byte(kittyImage(7, ",c=4,r=2", redImage...)))
	app.Settle()
	d, ops := imageOps(t, app)
	if len(ops) != 1 {
		t.Fatalf("image ops %d, want 1", len(ops))
	}
	first := d.Image(&ops[0]).Pixels
	if got := first.RGBAAt(0, 0); got != (stdcolor.RGBA{255, 0, 0, 255}) {
		t.Fatalf("pixels %v", got)
	}
	if ops[0].W != 4*ref.v.cellW || ops[0].H != 2*ref.v.cellH {
		t.Fatalf("image size %v×%v", ops[0].W, ops[0].H)
	}
	// A synchronized update holds the exact image snapshot, then releases new pixels.
	term.Feed([]byte("\x1b[?2026h" + kittyImage(7, ",c=4,r=2", greenImage...)))
	app.Settle()
	d, ops = imageOps(t, app)
	if got := d.Image(&ops[0]).Pixels; got != first {
		t.Fatal("image changed during synchronized update")
	}
	term.Feed([]byte("\x1b[?2026l"))
	app.Settle()
	d, ops = imageOps(t, app)
	second := d.Image(&ops[0]).Pixels
	if second == first || second.RGBAAt(0, 0) != (stdcolor.RGBA{0, 255, 0, 255}) {
		t.Fatal("replacement did not show")
	}
	// Unchanged generations reuse the same decoded source.
	term.Feed([]byte("text"))
	app.Settle()
	d, ops = imageOps(t, app)
	if d.Image(&ops[0]).Pixels != second {
		t.Fatal("recopied unchanged image")
	}
	term.Feed([]byte("\x1b[?1049h"))
	app.Settle()
	if _, ops := imageOps(t, app); len(ops) != 0 {
		t.Fatal("main-screen image leaked onto alternate screen")
	}
	term.Feed([]byte("\x1b[?1049l"))
	app.Settle()
	if _, ops := imageOps(t, app); len(ops) != 1 {
		t.Fatal("main-screen image missing after alternate screen")
	}
	term.Feed([]byte("\x1b_Ga=d,d=I,i=7,q=2\x1b\\"))
	app.Settle()
	if _, ops := imageOps(t, app); len(ops) != 0 || len(ref.v.imageCache) != 0 {
		t.Fatal("deleted image retained")
	}
}

func TestTerminalGraphicsPNGAndLimit(t *testing.T) {
	for _, limit := range []int64{0, -1, 8} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			term, _, app := graphicsView(t, Options{ImageLimit: limit}, nil)
			img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
			img.SetNRGBA(0, 0, stdcolor.NRGBA{200, 100, 50, 128})
			var b bytes.Buffer
			png.Encode(&b, img)
			term.Feed([]byte("\x1b_Ga=T,f=100,i=8,c=2,r=2,q=2;" + base64.StdEncoding.EncodeToString(b.Bytes()) + "\x1b\\"))
			app.Settle()
			d, ops := imageOps(t, app)
			if limit != 0 {
				if len(ops) != 0 {
					t.Fatal("image bypassed limit")
				}
				return
			}
			if len(ops) != 1 {
				t.Fatalf("PNG image ops %d", len(ops))
			}
			if got := d.Image(&ops[0]).Pixels.RGBAAt(0, 0); got.R != 100 || got.G != 50 || got.B != 25 || got.A != 128 {
				t.Fatalf("premultiplied PNG %v", got)
			}
		})
	}
}

func TestTerminalGraphicsPlaceholders(t *testing.T) {
	term, ref, app := graphicsView(t, Options{}, nil)
	// 0x01000009 exercises the high-byte diacritic; the second cell inherits its row, next column and high byte. Underline color names placement 3.
	id := uint32(0x01000009)
	text := kittyImage(id, ",U=1,p=3,c=2,r=1", redImage...) + "\x1b[38;2;0;0;9;58;2;0;0;3m" + string([]rune{vt.ImagePlaceholder, vt.ImageDiacritics[0], vt.ImageDiacritics[0], vt.ImageDiacritics[1], vt.ImagePlaceholder}) + "\x1b[0m"
	term.Feed([]byte(text))
	app.Settle()
	_, ops := imageOps(t, app)
	if len(ops) != 1 {
		t.Fatalf("virtual image ops %d, want one for both cells", len(ops))
	}
	// The square image is as high as its two cells or as wide, in their middle.
	side := min(2*ref.v.cellW, ref.v.cellH)
	if op := ops[0]; math.Abs(float64(op.W-side)) > 0.01 || math.Abs(float64(op.H-side)) > 0.01 {
		t.Fatalf("the placeholders show %vx%v, want %v", op.W, op.H, side)
	}
	cv := canvasView(t, app)
	for i := range cv.Ops {
		op := &cv.Ops[i]
		if op.Kind == driver.DrawFillText && strings.ContainsRune(cv.Drawing.OpText(op), vt.ImagePlaceholder) {
			t.Fatal("placeholder was drawn as text")
		}
	}
	app.Screenshot("terminal-graphics-placeholder")
}

// The areas of a picture that text cuts out of are drawn apart, each with its part of the image.
func TestTerminalPictureWrittenOver(t *testing.T) {
	term, ref, app := graphicsView(t, Options{}, nil)
	term.mu.Lock()
	cw, ch := term.size.cellW, term.size.cellH
	term.mu.Unlock()
	term.Feed(fmt.Appendf(nil, "\x1bPq\"1;1;%d;%d#1;2;100;0;0#1!%d~\x1b\\\x1b[2;2Hx", 3*cw, 4*ch, 3*cw))
	app.Settle()
	_, ops := imageOps(t, app)
	// Row 1 whole, the cells beside the x in row 2, rows 3 and 4 whole, in cells: x, y, width, height.
	want := [][4]float32{{0, 0, 3, 1}, {0, 1, 1, 1}, {2, 1, 1, 1}, {0, 2, 3, 2}}
	if len(ops) != len(want) {
		t.Fatalf("image ops %d, want %d", len(ops), len(want))
	}
	v := ref.v
	for _, w := range want {
		if !slices.ContainsFunc(ops, func(op driver.DrawOp) bool {
			near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }
			return near(op.X, v.padX+w[0]*v.cellW) && near(op.Y, v.padY+w[1]*v.cellH) && near(op.W, w[2]*v.cellW) && near(op.H, w[3]*v.cellH)
		}) {
			t.Errorf("no drawing over cells %v in %+v", w, ops)
		}
	}
}

func TestCellPixelsAreTheClosest(t *testing.T) {
	v := &view{cellW: 8.9, cellH: 17, ratio: 1}
	if w, h := v.cellPixels(); w != 9 || h != 17 {
		t.Errorf("a cell of 8.9x17 is %dx%d pixels", w, h)
	}
	v.ratio = 1.5
	if w, h := v.cellPixels(); w != 13 || h != 26 {
		t.Errorf("a cell of 13.35x25.5 is %dx%d pixels", w, h)
	}
}

// A Sixel picture shows pixel for pixel, moves with the text and is no part of what is copied.
func TestTerminalSixelPicture(t *testing.T) {
	term, ref, app := graphicsView(t, Options{}, nil)
	term.mu.Lock()
	cw, ch := term.size.cellW, term.size.cellH
	term.mu.Unlock()
	term.Feed(fmt.Appendf(nil, "ab\x1bPq\"1;1;%d;%d#1;2;100;0;0#1!%d~\x1b\\\r\nend", 2*cw, 2*ch, 2*cw))
	app.Settle()
	d, ops := imageOps(t, app)
	if len(ops) != 1 {
		t.Fatalf("image ops %d, want one for all 4 cells", len(ops))
	}
	if op := ops[0]; math.Abs(float64(op.W-2*ref.v.cellW)) > 0.01 || math.Abs(float64(op.H-2*ref.v.cellH)) > 0.01 {
		t.Fatalf("picture of %vx%v, want that of 2 by 2 cells", op.W, op.H)
	}
	pixels := d.Image(&ops[0]).Pixels
	if got := pixels.Rect.Size(); got != image.Pt(2*cw, 2*ch) {
		t.Fatalf("picture of %v, want %v", got, image.Pt(2*cw, 2*ch))
	}
	if pixels.RGBAAt(0, 5) != (stdcolor.RGBA{255, 0, 0, 255}) || pixels.RGBAAt(0, 6).A != 0 {
		t.Fatal("the picture's first row of six pixels is not alone")
	}
	if got, want := ops[0].X, ref.v.padX+2*ref.v.cellW; math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("picture at %v, want %v", got, want)
	}
	ref.SelectAll()
	term.mu.Lock()
	got, _ := term.term.SelectionText()
	term.mu.Unlock()
	if want := "ab\n\nend"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	// Pictures written over are not read again, however many are stored.
	term.Feed([]byte("\x1b[H\x1b[2J" + strings.Repeat("\x1b[H\x1bPq#1~\x1b\\", 5)))
	app.Settle()
	if _, ops := imageOps(t, app); len(ops) != 1 || len(ref.v.imageCache) != 1 {
		t.Fatalf("%d image ops, %d images read, want 1", len(ops), len(ref.v.imageCache))
	}
	app.Screenshot("terminal-graphics-sixel")
}

func TestTerminalSearchColorsAndUpdates(t *testing.T) {
	th := DarkTheme()
	th.Search = core.RGB(0x123456)
	th.SearchText = core.RGB(0xabcdef)
	th.SearchSelected = core.RGB(0x654321)
	th.SearchSelectedText = core.RGB(0xfedcba)
	var statuses []SearchStatus
	term, ref, app := graphicsView(t, Options{OnSearch: func(s SearchStatus) { statuses = append(statuses, s) }}, th)
	term.Feed([]byte("foo BAR foo\r\nfoo"))
	term.Search("FOO")
	app.WaitUntil(time.Second, func() bool { return term.SearchStatus().Total == 3 && !term.SearchStatus().Searching })
	app.Settle()
	if st := term.SearchStatus(); st.Selected != 1 {
		t.Fatalf("search status %+v", st)
	}
	// Configured foregrounds must be set for glyphs, and each opaque highlight must appear before its glyph run in the draw stream.
	fill := core.Color(0)
	highlights := 0
	texts := 0
	cv := canvasView(t, app)
	for i := range cv.Ops {
		op := &cv.Ops[i]
		if op.Kind == driver.DrawFillColor {
			fill = op.Color
		}
		if op.Kind == driver.DrawRect && (fill == th.Search || fill == th.SearchSelected) {
			highlights++
		}
		if op.Kind == driver.DrawFillText && strings.Contains(strings.ToLower(cv.Drawing.OpText(op)), "foo") {
			texts++
			if highlights == 0 || fill != th.SearchText && fill != th.SearchSelectedText {
				t.Fatalf("search glyph %q color %x before %d highlights", cv.Drawing.OpText(op), fill, highlights)
			}
		}
	}
	if highlights != 3 || texts != 3 {
		t.Fatalf("highlights %d, glyph runs %d", highlights, texts)
	}
	term.SearchNext()
	app.Settle()
	if term.SearchStatus().Selected != 2 {
		t.Fatal("next match did not select older result")
	}
	term.SearchPrevious()
	app.Settle()
	if term.SearchStatus().Selected != 1 {
		t.Fatal("previous match did not return")
	}
	term.Feed([]byte(" foo"))
	app.WaitUntil(time.Second, func() bool { return term.SearchStatus().Total == 4 })
	term.EndSearch()
	app.Settle()
	if len(ref.v.matches) != 0 || term.SearchStatus() != (SearchStatus{}) {
		t.Fatal("ended search left matches")
	}
	if len(statuses) < 4 || statuses[len(statuses)-1] != (SearchStatus{}) {
		t.Fatalf("OnSearch statuses %+v", statuses)
	}
	app.Screenshot("terminal-search-ended")
}

func TestTerminalGraphicsCropStackAndScroll(t *testing.T) {
	term, ref, app := graphicsView(t, Options{}, DarkTheme())
	// The same source is placed in all three layers over a nondefault cell background. Cropping and physical offsets must survive the canvas snapshot.
	term.Feed([]byte("\x1b[44mXX\x1b[0m\x1b[H" +
		kittyImage(11, ",c=2,r=2,z=-1073741825", redImage...) +
		kittyImage(12, ",c=2,r=2,z=-1,X=1,Y=2,x=1,w=1", greenImage...) +
		kittyImage(13, ",c=2,r=2,z=1", redImage...)))
	app.Settle()
	d, ops := imageOps(t, app)
	// z=-1 is split between rows, so later row backgrounds cannot erase it.
	if len(ops) != 4 {
		t.Fatalf("image draws %d, want 4", len(ops))
	}
	if d.Image(&ops[0]).Pixels.RGBAAt(0, 0) != (stdcolor.RGBA{255, 0, 0, 255}) || ops[1].X1 != 1 || ops[1].X2 != 1 {
		t.Fatal("source crop changed")
	}
	if ops[1].X != ref.v.padX+1/ref.v.ratio || ops[1].Y != ref.v.padY+2/ref.v.ratio {
		t.Fatalf("physical offset %+v", ops[1])
	}
	bg, text, front, back := -1, -1, -1, -1
	fill := core.Color(0)
	firstPix := d.Image(&ops[0]).Pixels
	lastPix := d.Image(&ops[len(ops)-1]).Pixels
	for i, op := range canvasOps(t, app) {
		if op.Kind == driver.DrawFillColor {
			fill = op.Color
		}
		if op.Kind == driver.DrawImage && d.Image(&op).Pixels == firstPix {
			back = i
		}
		if op.Kind == driver.DrawImage && d.Image(&op).Pixels == lastPix {
			front = i
		}
		if op.Kind == driver.DrawRect && fill == core.RGB(0x2472c8) {
			bg = i
		}
		if op.Kind == driver.DrawFillText && strings.Contains(d.OpText(&op), "XX") {
			text = i
		}
	}
	if !(back >= 0 && back < bg && bg < text && text < front) {
		t.Fatalf("stack back=%d bg=%d text=%d front=%d", back, bg, text, front)
	}
	term.Feed([]byte(fmt.Sprintf("\x1b[%d;1H\n", ref.v.rows)))
	app.Settle()
	for _, g := range ref.v.graphics {
		if g.y >= ref.v.padY {
			t.Fatal("scroll did not move image origin above viewport")
		}
	}
	_, scrolled := imageOps(t, app)
	for _, op := range scrolled {
		if op.Y < ref.v.padY || op.H > ref.v.cellH+0.01 {
			t.Fatalf("scrolled image not clipped %+v", op)
		}
	}
}

func TestGraphicsFractionalGridAndPixels(t *testing.T) {
	p := vt.Placement{XOffset: 2, YOffset: 3, Width: 40, Height: 20, SrcW: 40, SrcH: 20}
	x, y, w, h := placementGeometry(p, 7.8, 16.5, 1.25, 9, 20)
	if x != 1.6 || y != 2.4 || w != 32 || h != 16 {
		t.Fatalf("natural geometry %v %v %v %v", x, y, w, h)
	}
	p.ParamCols = 4
	_, _, w, h = placementGeometry(p, 7.8, 16.5, 1.25, 9, 20)
	if math.Abs(float64(w-29.6)) > 0.001 || math.Abs(float64(h-14.8)) > 0.001 {
		t.Fatalf("one-axis grid %v %v", w, h)
	}
	p.ParamRows = 2
	_, _, w, h = placementGeometry(p, 7.8, 16.5, 1.25, 9, 20)
	if math.Abs(float64(w-29.6)) > 0.001 || math.Abs(float64(h-30.6)) > 0.001 {
		t.Fatalf("two-axis grid %v %v", w, h)
	}
}

// TestTerminalGraphicsPixels checks real platform output in addition to draw records. Capture skips on headless runs, where there are no native pixels.
func TestTerminalGraphicsPixels(t *testing.T) {
	th := DarkTheme()
	th.Search = core.RGB(0xffe082)
	th.SearchSelected = core.RGB(0xf2a57e)
	term, ref, app := graphicsView(t, Options{}, th)
	term.Feed([]byte("foo and foo\x1b[3;3H" + kittyImage(1, ",c=6,r=3", redImage...)))
	term.Search("foo")
	app.WaitUntil(time.Second, func() bool { return term.SearchStatus().Total == 2 })
	app.Settle()
	app.Screenshot("terminal-search-and-images")
	pixels := app.Capture()
	sx, sy := float32(pixels.Bounds().Dx())/480, float32(pixels.Bounds().Dy())/240
	at := func(x, y float32) stdcolor.RGBA {
		return stdcolor.RGBAModel.Convert(pixels.At(int(x*sx), int(y*sy))).(stdcolor.RGBA)
	}
	v := ref.v
	if got := at(v.padX+4*v.cellW, v.padY+3*v.cellH); got.R < 240 || got.G > 20 || got.B > 20 {
		t.Fatalf("native image pixel %v", got)
	}
	// Sample low in each match cell, outside the text glyphs.
	for _, x := range []float32{0.25, 8.25} {
		got := at(v.padX+x*v.cellW, v.padY+0.9*v.cellH)
		if got.R < 200 || got.G < 100 || got.B > 160 {
			t.Fatalf("native search pixel at %.2f: %v", x, got)
		}
	}
}

func TestSearchRevealsScrollbackInSameFrame(t *testing.T) {
	term, ref, app := graphicsView(t, Options{}, nil)
	term.Feed([]byte("anchor\r\n" + strings.Repeat("later\r\n", 50)))
	term.Search("anchor")
	app.WaitUntil(time.Second, func() bool { return term.SearchStatus().Total == 1 && !term.SearchStatus().Searching })
	app.Settle()
	if len(ref.v.matches) != 1 {
		t.Fatal("search did not bring its result into view")
	}
	found := false
	cv := canvasView(t, app)
	for i := range cv.Ops {
		op := &cv.Ops[i]
		if op.Kind == driver.DrawFillText && strings.Contains(cv.Drawing.OpText(op), "anchor") {
			found = true
		}
	}
	if !found {
		t.Fatal("search highlight used a newer viewport than its text snapshot")
	}
}

// kittyAnimatedImage returns Kitty graphics sequences for a looping 2×2 RGBA
// two-frame animation (frame 1 red for d1 ms, frame 2 green for d2 ms).
func kittyAnimatedImage(id uint32, d1, d2 int) string {
	return kittyImage(id, ",c=4,r=2", redImage...) +
		fmt.Sprintf("\x1b_Ga=f,f=32,s=2,v=2,i=%d,z=%d,q=2;%s\x1b\\", id, d2, base64.StdEncoding.EncodeToString(greenImage)) +
		fmt.Sprintf("\x1b_Ga=a,i=%d,r=1,z=%d,q=2\x1b\\", id, d1) +
		fmt.Sprintf("\x1b_Ga=a,i=%d,s=3,q=2\x1b\\", id)
}

func TestTerminalGraphicsAnimation(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("uses deterministic manual clock")
	}
	term, _, app := graphicsView(t, Options{}, nil)
	term.Feed([]byte(kittyAnimatedImage(21, 40, 60)))
	app.Settle()

	d, ops := imageOps(t, app)
	if len(ops) != 1 {
		t.Fatalf("initial image ops %d, want 1", len(ops))
	}
	if got := d.Image(&ops[0]).Pixels.RGBAAt(0, 0); got != (stdcolor.RGBA{255, 0, 0, 255}) {
		t.Fatalf("initial frame pixel %v, want red", got)
	}
	if _, due := app.Clock.NextDue(); !due {
		t.Fatal("playing animation scheduled no next frame timer")
	}

	// Halfway through the first frame: still red.
	app.Advance(20 * time.Millisecond)
	d, ops = imageOps(t, app)
	if got := d.Image(&ops[0]).Pixels.RGBAAt(0, 0); got != (stdcolor.RGBA{255, 0, 0, 255}) {
		t.Fatalf("mid-frame pixel %v, want red", got)
	}

	// At 40ms: advances to frame 2 (green).
	app.Advance(20 * time.Millisecond)
	d, ops = imageOps(t, app)
	if got := d.Image(&ops[0]).Pixels.RGBAAt(0, 0); got != (stdcolor.RGBA{0, 255, 0, 255}) {
		t.Fatalf("second frame pixel %v, want green", got)
	}

	// After 60ms more: loops back to frame 1 (red).
	app.Advance(60 * time.Millisecond)
	d, ops = imageOps(t, app)
	if got := d.Image(&ops[0]).Pixels.RGBAAt(0, 0); got != (stdcolor.RGBA{255, 0, 0, 255}) {
		t.Fatalf("looped frame pixel %v, want red", got)
	}

	// Stopping playback clears timer scheduling.
	term.Feed([]byte("\x1b_Ga=a,i=21,s=1,q=2\x1b\\"))
	app.Settle()
	if _, due := app.Clock.NextDue(); due {
		t.Fatal("stopped animation left a pending timer")
	}
}

func TestTerminalGraphicsAnimationStopsWhenHiddenOrUnmounted(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("uses deterministic manual clock")
	}
	term := protocolTerminal(t, Options{})
	ref := &Ref{}
	var shown, hidden *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown = core.NewSignal(cx, true)
		hidden = core.NewSignal(cx, false)
		return core.Show{
			When: shown.Get,
			Then: func(*core.Scope) core.Node {
				return core.View{
					StyleFunc: func() core.Style {
						s := core.Style{Width: core.Pct(100), Height: core.Pct(100)}
						if hidden.Get() {
							s.Display = core.DisplayNone
						}
						return s
					},
					Children: []core.Node{
						View{Terminal: term, Ref: ref, TestID: "term", NoKeyBar: true, Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}},
					},
				}
			},
		}
	}, nsgotest.Size(480, 240))
	term.Feed([]byte("\x1b[?25l" + kittyAnimatedImage(22, 40, 60)))
	app.Settle()

	if _, due := app.Clock.NextDue(); !due {
		t.Fatal("animation did not schedule a timer while visible")
	}

	// Hiding with DisplayNone cancels pending timers and stops ticking/redrawing.
	draws := 0
	ref.v.paintHook = func() { draws++ }
	app.Post(func() { hidden.Set(true) })
	app.Settle()
	if _, due := app.Clock.NextDue(); due {
		t.Fatal("hidden view kept an animation timer pending")
	}
	term.mu.Lock()
	genWhileHidden := term.term.ImageGeneration(22)
	term.mu.Unlock()
	draws = 0
	app.Advance(200 * time.Millisecond)
	if draws != 0 {
		t.Fatalf("hidden view drew %d times while hidden", draws)
	}
	term.mu.Lock()
	genAfterHiddenAdvance := term.term.ImageGeneration(22)
	term.mu.Unlock()
	if genAfterHiddenAdvance != genWhileHidden {
		t.Fatalf("animation ticked while hidden: gen %d -> %d", genWhileHidden, genAfterHiddenAdvance)
	}

	// Showing the view again resumes ticking and advances to frame 2 (green).
	app.Post(func() { hidden.Set(false) })
	app.Settle()
	d, ops := imageOps(t, app)
	if len(ops) != 1 || d.Image(&ops[0]).Pixels.RGBAAt(0, 0) != (stdcolor.RGBA{0, 255, 0, 255}) {
		t.Fatalf("resumed view did not advance to green frame (ops=%d)", len(ops))
	}
	if _, due := app.Clock.NextDue(); !due {
		t.Fatal("resumed view did not schedule next animation frame")
	}

	// Unmounting the view cancels pending timers and stops ticking/redrawing.
	app.Post(func() { shown.Set(false) })
	app.Settle()
	if _, due := app.Clock.NextDue(); due {
		t.Fatal("unmounted view kept an animation timer pending")
	}
	term.mu.Lock()
	genWhileUnmounted := term.term.ImageGeneration(22)
	term.mu.Unlock()
	draws = 0
	app.Advance(200 * time.Millisecond)
	if draws != 0 {
		t.Fatalf("unmounted view drew %d times", draws)
	}
	term.mu.Lock()
	genAfterUnmountAdvance := term.term.ImageGeneration(22)
	term.mu.Unlock()
	if genAfterUnmountAdvance != genWhileUnmounted {
		t.Fatalf("animation ticked while unmounted: gen %d -> %d", genWhileUnmounted, genAfterUnmountAdvance)
	}
}

func TestTerminalGraphicsAnimationNoTimerWhenIdle(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("uses deterministic manual clock")
	}
	term, ref, app := graphicsView(t, Options{}, nil)
	if _, due := app.Clock.NextDue(); due {
		t.Fatal("idle terminal without images scheduled a timer")
	}

	term.Feed([]byte(kittyImage(23, ",c=4,r=2", redImage...)))
	app.Settle()
	if _, due := app.Clock.NextDue(); due {
		t.Fatal("static Kitty image scheduled an animation timer")
	}

	draws := 0
	ref.v.paintHook = func() { draws++ }
	app.Advance(time.Second)
	if draws != 0 {
		t.Fatalf("static image redrew %d times without animation", draws)
	}
	if _, due := app.Clock.NextDue(); due {
		t.Fatal("static image left a pending timer after advancing clock")
	}
}

func TestTerminalConnKittyProbeDirectOnly(t *testing.T) {
	p := newPipe()
	term := protocolTerminal(t, Options{Conn: p})
	waitReply := func(want string) string {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			p.mu.Lock()
			got := string(p.sent)
			p.mu.Unlock()
			if strings.Contains(got, want) {
				return got
			}
			time.Sleep(time.Millisecond)
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		return string(p.sent)
	}
	clearPipe := func() {
		p.mu.Lock()
		p.sent = nil
		p.mu.Unlock()
	}

	term.Feed([]byte("\x1b_Gi=31,s=32,v=32,a=q,t=d,f=24;AAAA\x1b\\"))
	if got := waitReply("i=31;OK\x1b\\"); !strings.Contains(got, "i=31;OK\x1b\\") {
		t.Fatalf("direct probe over Conn = %q, want OK", got)
	}

	for _, medium := range []string{"f", "t", "s"} {
		clearPipe()
		term.Feed([]byte("\x1b_Gi=32,s=1,v=1,a=q,t=" + medium + ",f=24;AAAA\x1b\\"))
		got := waitReply("i=32;")
		if strings.Contains(got, ";OK\x1b\\") || !strings.Contains(got, "EINVAL") {
			t.Errorf("local medium t=%s over Conn = %q, want EINVAL", medium, got)
		}
	}
}
