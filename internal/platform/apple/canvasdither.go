//go:build darwin

package apple

import (
	"image"
	"math"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvasdither"
)

// then returns the matrix that applies n, then m.
func (m affine) then(n affine) affine {
	return affine{
		A: m.A*n.A + m.C*n.B, B: m.B*n.A + m.D*n.B,
		C: m.A*n.C + m.C*n.D, D: m.B*n.C + m.D*n.D,
		X: m.A*n.X + m.C*n.Y + m.X, Y: m.B*n.X + m.D*n.Y + m.Y,
	}
}

// pixelBounds returns the whole pixels m maps r into.
func (m affine) pixelBounds(r CGRect) image.Rectangle {
	x0, y0 := math.Inf(1), math.Inf(1)
	x1, y1 := math.Inf(-1), math.Inf(-1)
	for _, c := range [4][2]float64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		u, v := r.Origin.X+c[0]*r.Size.Width, r.Origin.Y+c[1]*r.Size.Height
		x, y := m.A*u+m.C*v+m.X, m.B*u+m.D*v+m.Y
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	return image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1)))
}

// canvasPixels is the context's pixels counted from the canvas's top left
// corner, right and down, whatever context it plays in: a dithered drawing has
// its pattern there, so that one kept in a layer fits one drawn directly.
type canvasPixels struct {
	device affine // to the context's device space
	user   affine // from the user space
	clip   image.Rectangle
}

func (p *player) pixels() canvasPixels {
	device := affine{A: 1, D: 1}
	if b := p.base; b.B == 0 && b.C == 0 {
		device = affine{A: math.Copysign(1, b.A), D: math.Copysign(1, b.D), X: math.Round(b.X), Y: math.Round(b.Y)}
	}
	px := canvasPixels{device: device, user: device.invert().then(cgContextGetCTM(p.ctx))}
	px.clip = px.user.pixelBounds(cgContextGetClipBoundingBox(p.ctx))
	return px
}

// drawPixels draws img, w by h pixels, at whole pixels from at on, under the
// context's clip and alpha.
func (p *player) drawPixels(px *canvasPixels, img uintptr, at image.Point, w, h int) {
	cgContextSaveGState(p.ctx)
	cgContextConcatCTM(p.ctx, cgContextGetCTM(p.ctx).invert())
	cgContextConcatCTM(p.ctx, px.device)
	p.drawImage(img, float64(at.X), float64(at.Y), float64(w), float64(h), driver.ImageSamplingNearest)
	cgContextRestoreGState(p.ctx)
}

// ditheredShadow plays the painting op at, whose shadow it draws itself: Core
// Graphics blurs one in 8 bits and leaves its steps. The op is played into a
// bitmap for its mask, blurred in 16 bits, and the shadow is dithered. The mask
// covers what can reach the clip, so a part drawn again gets the whole's
// pixels. It reports false when that is too much.
func (p *player) ditheredShadow(at int) bool {
	op := &p.ops[at]
	if sprites := p.atlasSprites(op); op.Kind == driver.DrawAtlas && len(sprites) > 1 && driver.PaintShader(op.Shader) == nil {
		// Each sprite casts its shadow on those before it.
		prev := p.atlasSlice
		defer func() { p.atlasSlice = prev }()
		for i := range sprites {
			p.atlasSlice = sprites[i : i+1]
			p.play(at)
		}
		return true
	}
	px, sh := p.pixels(), p.st().cast
	base := px.device.invert().then(p.base)
	x, y := float64(sh.X), float64(sh.Y)
	x, y = base.A*x+base.C*y, base.B*x+base.D*y
	sigma := float64(sh.R()) / 2 * math.Sqrt(math.Abs(base.A*base.D-base.B*base.C))
	area := px.clip.Inset(-canvasdither.Reach(sigma))
	if r, ok := p.paintBounds(op); ok {
		// Whatever the offset's fraction and the edges' antialiasing add.
		reach := px.user.pixelBounds(r).Add(image.Pt(int(math.Floor(x)), int(math.Floor(y)))).Inset(-2)
		area = area.Intersect(reach)
	}
	if area.Dx()*area.Dy() > 1<<24 {
		return false
	}
	if !px.clip.Empty() && !area.Empty() {
		mask := p.shadowMask(at, px.user, area, x, y)
		if mask == nil {
			return false
		}
		pix, to := canvasdither.Shadow(mask, sigma, sh.Color, px.clip)
		if img := bgraImage(pix, to.Dx(), to.Dy()); img != 0 {
			p.unshadowed(func() {
				cgContextSetAlpha(p.ctx, 1)
				p.drawPixels(&px, img, to.Min, to.Dx(), to.Dy())
			})
			Release(img)
		}
	}
	p.unshadowed(func() { p.play(at) })
	return true
}

// unshadowed runs draw with the shadow off.
func (p *player) unshadowed(draw func()) {
	st := p.st()
	cgContextSaveGState(p.ctx)
	cgContextSetShadowWithColor(p.ctx, CGSize{}, 0, 0)
	st.shadow = false
	draw()
	st.shadow = true
	cgContextRestoreGState(p.ctx)
}

// paintBounds returns the bounds in user space of what op paints, where that
// is simple to tell.
func (p *player) paintBounds(op *driver.DrawOp) (CGRect, bool) {
	switch op.Kind {
	case driver.DrawFill:
		return cgContextGetPathBoundingBox(p.ctx), p.open()
	case driver.DrawStroke:
		// Miter joins reach furthest, square caps less.
		by := p.st().width / 2 * max(p.st().miter, math.Sqrt2)
		r := cgContextGetPathBoundingBox(p.ctx)
		return Rect(r.Origin.X-by, r.Origin.Y-by, r.Size.Width+2*by, r.Size.Height+2*by), p.open()
	case driver.DrawImage, driver.DrawShader:
		r := Rect(float64(op.X), float64(op.Y), float64(op.W), float64(op.H))
		return r, op.W > 0 && op.H > 0
	case driver.DrawAtlas:
		if s := p.atlasSprites(op); len(s) == 1 {
			t := s[0].Transform
			m := affine{A: float64(t.A), B: float64(t.B), C: float64(t.C), D: float64(t.D), X: float64(t.TX), Y: float64(t.TY)}
			b := m.pixelBounds(Rect(0, 0, float64(s[0].Rect.Size.Width), float64(s[0].Rect.Size.Height)))
			return Rect(float64(b.Min.X), float64(b.Min.Y), float64(b.Dx()), float64(b.Dy())), true
		}
	}
	return CGRect{}, false
}

// shadowMask returns the coverage, moved by x, y, of what the op at paints over
// the pixels of area, which user maps the user space to.
func (p *player) shadowMask(at int, user affine, area image.Rectangle, x, y float64) *image.Alpha {
	w, h := area.Dx(), area.Dy()
	bitmapsLoaded.Do(loadBitmaps)
	const premultipliedFirst, byteOrder32Little = 2, 2 << 12
	ctx := cgBitmapContextCreate(0, uintptr(w), uintptr(h), 8, uintptr(w*4), srgb, premultipliedFirst|byteOrder32Little)
	if ctx == 0 {
		return nil
	}
	defer Release(ctx)
	// A bitmap's first row is the top of its device space.
	cgContextConcatCTM(ctx, affine{A: 1, D: -1, X: x - float64(area.Min.X), Y: float64(h) - y + float64(area.Min.Y)}.then(user))
	host := p.host
	host.BaseUp, host.shadowScale = true, 0
	q := newPlayer(ctx, p.drawing, p.ops[at:at+1], driver.CanvasSplit{}, host)
	q.atlasSlice = p.atlasSlice
	defer q.releaseColors()
	st := *p.st()
	st.shadow = false
	q.stack[0], q.path = st, p.path
	q.color(cgContextSetFillColor, st.fill)
	q.color(cgContextSetStrokeColor, st.stroke)
	cgContextSetAlpha(ctx, st.alpha)
	cgContextSetLineWidth(ctx, st.width)
	cgContextSetLineCap(ctx, st.cap)
	cgContextSetLineJoin(ctx, st.join)
	cgContextSetMiterLimit(ctx, st.miter)
	q.setDash(st.dash, -1)
	if p.open() {
		path := cgContextCopyPath(p.ctx)
		cgContextAddPath(ctx, path)
		Release(path)
	}
	q.play(0)
	p.waited = p.waited || q.waited
	data := cgBitmapContextGetData(ctx)
	if data == 0 {
		return nil
	}
	pix := unsafe.Slice(*(**byte)(unsafe.Pointer(&data)), 4*w*h)
	mask := image.NewAlpha(area)
	for i := range mask.Pix {
		mask.Pix[i] = pix[4*i+3]
	}
	return mask
}
