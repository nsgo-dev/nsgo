package tui

import (
	"context"
	"image"
	"math"

	"github.com/clipperhouse/uax29/v2/graphemes"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// pixels is a decoded image: premultiplied RGBA rows.
type pixels struct {
	w, h int
	pix  []byte
	size driver.Size // its natural size in points
}

func (p *pixels) at(x, y int) (driver.Color, uint8) {
	x, y = min(max(x, 0), p.w-1), min(max(y, 0), p.h-1)
	i := (y*p.w + x) * 4
	r, g, b, a := p.pix[i], p.pix[i+1], p.pix[i+2], p.pix[i+3]
	if a == 0 {
		return 0, 0
	}
	// Straight, as the terminal shows it on its own ground.
	un := func(c uint8) driver.Color { return driver.Color(min(int(c)*255/int(a), 255)) }
	return un(r)<<24 | un(g)<<16 | un(b)<<8 | 255, a
}

func fromRGBA(img *image.RGBA, size driver.Size) *pixels {
	b := img.Bounds()
	p := &pixels{w: b.Dx(), h: b.Dy(), pix: make([]byte, b.Dx()*b.Dy()*4), size: size}
	for y := range p.h {
		copy(p.pix[y*p.w*4:(y+1)*p.w*4], img.Pix[(y+b.Min.Y-img.Rect.Min.Y)*img.Stride+(b.Min.X-img.Rect.Min.X)*4:])
	}
	if p.size.Width <= 0 || p.size.Height <= 0 {
		p.size = driver.Size{Width: driver.Points(p.w), Height: driver.Points(p.h)}
	}
	return p
}

// setImage takes an image view's source and loads it, off the loop
// unless the app gave its pixels.
func (t *tree) setImage(v *view, cfg *driver.ImageConfig) {
	old := v.image
	v.image = cfg
	if cfg == nil {
		t.stopImage(v)
		v.pixels = nil
		return
	}
	if old != nil && old.Source.Same(cfg.Source) && (v.pixels != nil || v.loading != nil) {
		return
	}
	t.stopImage(v)
	v.pixels = nil
	v.imageGen++
	src := cfg.Source
	if src.Pixels != nil {
		v.pixels = fromRGBA(src.Pixels, src.Size)
		return
	}
	if src.URI == "" && len(src.Data) == 0 || t.post == nil {
		return
	}
	t.emit(driver.Event{Kind: driver.EventLoadStart, ID: v.id})
	ctx, cancel := context.WithCancel(context.Background())
	v.loading = cancel
	gen, id := v.imageGen, v.id
	go func() {
		var img *imagedecode.Image
		data, err := imageload.Load(ctx, src, nil)
		if err == nil {
			var done func()
			if done, err = imagedecode.Wait(ctx); err == nil {
				img, err = imagedecode.Decode(data, imagedecode.Options{Layout: imagedecode.RGBA, Still: true})
				done()
			}
		}
		t.post(func() {
			if t.views[id] != v || v.imageGen != gen {
				return
			}
			v.loading = nil
			if err == nil && (img == nil || len(img.Frames) == 0) {
				err = imagedecode.ErrFormat
			}
			if err != nil {
				t.emit(driver.Event{Kind: driver.EventError, ID: id, Text: err.Error()})
			} else {
				v.pixels = &pixels{w: img.Width, h: img.Height, pix: img.Frames[0].Pix, size: img.Size}
				if src.Size.Width > 0 && src.Size.Height > 0 {
					v.pixels.size = src.Size
				}
				t.emit(driver.Event{Kind: driver.EventLoad, ID: id, Size: driver.Size{Width: driver.Points(img.Width), Height: driver.Points(img.Height)}})
			}
			t.emit(driver.Event{Kind: driver.EventLoadEnd, ID: id})
		})
	}()
}

func (t *tree) stopImage(v *view) {
	if v.loading != nil {
		v.loading()
		v.loading = nil
	}
}

// drawContent draws what a view shows besides its box and text into the
// cell x, y, whose center is q in the view's points: a canvas's dots, an
// image's half blocks, or a hosted view's text alternative.
func (t *tree) drawContent(g *grid, v *view, x, y int, q driver.Point) {
	switch v.kind {
	case driver.KindCanvas:
		if v.dots == nil {
			v.dots = playCanvas(v.drawing, t.animator.CanvasOps(v.id, v.drawing), v.frame.Size)
		}
		col, row := int(math.Floor(float64(q.X/cellWidth))), int(math.Floor(float64(q.Y/cellHeight)))
		if s, c, ok := v.dots.braille(col, row); ok {
			g.put(x, y, s, 1, driver.TextStyle{Color: c})
		}
	case driver.KindImage:
		p := v.pixels
		if p == nil || v.image == nil {
			return
		}
		box := v.image.ResizeMode.Fit(p.size, v.frame.Size, v.image.Position)
		if box.Size.Width <= 0 || box.Size.Height <= 0 {
			return
		}
		sample := func(at driver.Point) (driver.Color, bool) {
			if !box.Contains(at) {
				return 0, false
			}
			px := int(float64(at.X-box.Origin.X) / float64(box.Size.Width) * float64(p.w))
			py := int(float64(at.Y-box.Origin.Y) / float64(box.Size.Height) * float64(p.h))
			c, a := p.at(px, py)
			return c, a >= 128
		}
		// Two pixels a cell: the upper half's in the foreground of an
		// upper half block, the lower's in its background.
		top, topOK := sample(driver.Point{X: q.X, Y: q.Y - cellHeight/4})
		bottom, bottomOK := sample(driver.Point{X: q.X, Y: q.Y + cellHeight/4})
		switch {
		case topOK && bottomOK:
			g.put(x, y, "▀", 1, driver.TextStyle{Color: top})
			g.at(x, y).bg = bottom
		case topOK:
			g.put(x, y, "▀", 1, driver.TextStyle{Color: top})
		case bottomOK:
			g.put(x, y, "▄", 1, driver.TextStyle{Color: bottom})
		}
	}
}

// hosted reports whether v hosts content a terminal cannot show: a web
// view, a video, a shader, a GPU view or a native component.
func hosted(v *view) bool {
	switch v.kind {
	case driver.KindWeb, driver.KindVideo, driver.KindNative, driver.KindShader, driver.KindGPU:
		return true
	}
	return false
}

// alternative is the text a hosted view shows in its box in place of its
// content: its accessibility label.
func alternative(v *view) string {
	return safeLine(v.viewProps().Label)
}

// drawCanvasTexts prints a canvas's texts on whole cells above its dots,
// with a cell clear of dots before and after each, so a label stands
// apart from the marks it names.
func drawCanvasTexts(g *grid, v *view, matrix driver.Matrix3D, clips []clip) {
	box := driver.Bounds{Size: v.frame.Size}
	for _, tx := range v.dots.texts {
		sx, sy := matrix.Apply(float64(tx.x), float64(tx.y))
		cx, cy := int(math.Round(sx/float64(cellWidth))), int(math.Round(sy/float64(cellHeight)))
		clear := func(x int) {
			if c := g.at(x, cy); c != nil && c.text >= "⠀" && c.text <= "⣿" {
				g.put(x, cy, " ", 1, driver.TextStyle{})
			}
		}
		clear(cx - 1)
		x := cx
		for _, gr := range splitGraphemes(safeLine(tx.text)) {
			w := max(cellWidthOf(gr), 1)
			p := driver.Point{X: (driver.Points(x) + .5) * cellWidth, Y: (driver.Points(cy) + .5) * cellHeight}
			q, ok := matrix.Unproject(p)
			if ok && box.Contains(q) && inside(clips, p) {
				g.put(x, cy, gr, w, tx.style)
			}
			x += w
		}
		clear(x)
	}
}

// drawAlternative prints a hosted view's text alternative in the middle
// of its box, which otherwise stays blank so what is around it keeps its
// place.
func drawAlternative(g *grid, v *view, matrix driver.Matrix3D, clips []clip) {
	text := alternative(v)
	if text == "" {
		return
	}
	cols := int(v.frame.Size.Width / cellWidth)
	if cols <= 0 {
		return
	}
	if w := cellWidthOf(text); w > cols {
		cut := driver.AttributedText{Text: text, MaxLines: 1}
		l := (textEngine{}).Prepare(&cut).Layout(driver.Size{Width: driver.Points(cols) * cellWidth}).(*textLayout)
		text = ""
		for _, gl := range l.glyphs {
			text += gl.text
		}
	}
	sx, sy := matrix.Apply(float64(v.frame.Size.Width)/2, float64(v.frame.Size.Height)/2)
	cx := int(math.Round(sx/float64(cellWidth))) - cellWidthOf(text)/2
	cy := int(math.Floor(sy / float64(cellHeight)))
	box := driver.Bounds{Size: v.frame.Size}
	x := cx
	for _, gr := range splitGraphemes(text) {
		w := max(cellWidthOf(gr), 1)
		p := driver.Point{X: (driver.Points(x) + .5) * cellWidth, Y: (driver.Points(cy) + .5) * cellHeight}
		if q, ok := matrix.Unproject(p); ok && box.Contains(q) && inside(clips, p) {
			g.put(x, cy, gr, w, driver.TextStyle{})
			if c := g.at(x, cy); c != nil {
				c.dim = true
			}
		}
		x += w
	}
}

func splitGraphemes(s string) []string {
	var out []string
	it := graphemes.FromString(s)
	for it.Next() {
		out = append(out, it.Value())
	}
	return out
}
