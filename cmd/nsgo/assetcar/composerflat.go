package assetcar

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"

	"github.com/nsgo-dev/nsgo/image/svg"
)

// srgb is c in sRGB, of components from 0 to 1.
func (c iconColor) srgb() [4]float64 {
	v := c.components
	if c.space == 3 { // Display P3, of sRGB's curve
		linear := func(v float64) float64 {
			if v <= 0.04045 {
				return v / 12.92
			}
			return math.Pow((v+0.055)/1.055, 2.4)
		}
		r, g, b := linear(v[0]), linear(v[1]), linear(v[2])
		for i, l := range []float64{1.2249*r - 0.2249*g, -0.0421*r + 1.0421*g, -0.0196*r - 0.0786*g + 1.0983*b} {
			if l <= 0.0031308 {
				v[i] = 12.92 * l
			} else {
				v[i] = 1.055*math.Pow(l, 1/2.4) - 0.055
			}
		}
	}
	for i := range v {
		v[i] = min(max(v[i], 0), 1)
	}
	return v
}

// at is the fill's color at x, y of the area it fills, both from 0 to 1.
func (f *iconFill) at(x, y float64) [4]float64 {
	from := f.colors[0].srgb()
	to := from
	switch {
	case f.automatic: // the system's own lightens toward the top
		for i := range 3 {
			from[i] += (1 - from[i]) * 0.3
		}
	case len(f.colors) > 1:
		to = f.colors[1].srgb()
	default:
		return from
	}
	dx, dy := f.to.X-f.from.X, f.to.Y-f.from.Y
	t := 0.0
	if length := dx*dx + dy*dy; length > 0 {
		t = min(max(((x-f.from.X)*dx+(y-f.from.Y)*dy)/length, 0), 1)
	}
	for i := range from {
		from[i] += (to[i] - from[i]) * t
	}
	return from
}

// blended is the pixel src over dst, both premultiplied, in one of Icon Composer's blend modes.
func blended(mode uint32, dst, src [4]float64) [4]float64 {
	a := src[3] + dst[3] - src[3]*dst[3]
	if src[3] == 0 {
		return dst
	}
	var out [4]float64
	out[3] = a
	for i := range 3 {
		if mode == 27 { // plus lighter
			out[i] = min(src[i]+dst[i], a)
			continue
		}
		if mode == 26 { // plus darker
			out[i] = max(0, a-(src[3]-src[i])-(dst[3]-dst[i]))
			continue
		}
		v := src[i]
		if dst[3] > 0 {
			s, d := src[i]/src[3], dst[i]/dst[3]
			v = src[i]*(1-dst[3]) + src[3]*dst[3]*blend(mode, d, s)
		}
		out[i] = v + dst[i]*(1-src[3])
	}
	return out
}

// blend is the color s over d, neither premultiplied.
func blend(mode uint32, d, s float64) float64 {
	switch mode {
	case 1:
		return d * s
	case 2:
		return d + s - d*s
	case 3:
		return blend(9, s, d) // overlay is hard light the other way around
	case 4:
		return min(d, s)
	case 5:
		return max(d, s)
	case 8:
		if s <= 0.5 {
			return d - (1-2*s)*d*(1-d)
		}
		g := math.Sqrt(d)
		if d <= 0.25 {
			g = ((16*d-12)*d + 4) * d
		}
		return d + (2*s-1)*(g-d)
	case 9:
		if s <= 0.5 {
			return 2 * d * s
		}
		return blend(2, d, 2*s-1)
	}
	return s
}

// flatten draws the icon as systems without layered icons show it: every layer in its fill, without the light that plays on glass. A tinted one is gray on black, which the system tints.
func flatten(back *iconFill, groups []composedGroup, images map[string]composerImage, tinted bool) (*image.RGBA, error) {
	// As actool draws it, a background's gradient goes straight down, whichever way it points, within the margin macOS's grid leaves.
	down := *back
	down.from, down.to = iconPoint{0.5, tileMargin / iconCanvas}, iconPoint{0.5, 1 - tileMargin/iconCanvas}
	canvas := make([][4]float64, iconCanvas*iconCanvas)
	for i := range canvas {
		v := [4]float64{0, 0, 0, 1}
		if !tinted {
			c := down.at((float64(i%iconCanvas)+0.5)/iconCanvas, (float64(i/iconCanvas)+0.5)/iconCanvas)
			copy(v[:3], c[:3]) // an icon has no holes
		}
		canvas[i] = v
	}
	for _, g := range groups {
		if g.opacity <= 0 {
			continue
		}
		group := make([][4]float64, len(canvas))
		for _, l := range g.layers {
			if l.opacity <= 0 || l.rect.Empty() {
				continue
			}
			m, err := images[l.image].draw(l.rect.Size())
			if err != nil {
				return nil, fmt.Errorf("%s: %w", l.image, err)
			}
			visible := l.rect.Intersect(image.Rect(0, 0, iconCanvas, iconCanvas))
			shape := drawnBounds(m) // which a fill's gradient spans
			w, h := float64(shape.Dx()), float64(shape.Dy())
			for y := visible.Min.Y; y < visible.Max.Y; y++ {
				for x := visible.Min.X; x < visible.Max.X; x++ {
					p := m.Pix[m.PixOffset(x-l.rect.Min.X, y-l.rect.Min.Y):][:4]
					if p[3] == 0 {
						continue
					}
					v := [4]float64{float64(p[0]) / 255, float64(p[1]) / 255, float64(p[2]) / 255, float64(p[3]) / 255}
					if l.fill != nil {
						c := l.fill.at((float64(x-l.rect.Min.X-shape.Min.X)+0.5)/w, (float64(y-l.rect.Min.Y-shape.Min.Y)+0.5)/h)
						a := v[3] * c[3]
						v = [4]float64{c[0] * a, c[1] * a, c[2] * a, a}
					}
					for i := range v {
						v[i] *= float64(l.opacity)
					}
					at := &group[y*iconCanvas+x]
					*at = blended(l.blend, *at, v)
				}
			}
		}
		for i, v := range group {
			if v[3] == 0 {
				continue
			}
			if tinted {
				gray := 0.2126*v[0] + 0.7152*v[1] + 0.0722*v[2]
				v[0], v[1], v[2] = gray, gray, gray
			}
			for j := range v {
				v[j] *= float64(g.opacity)
			}
			canvas[i] = blended(g.blend, canvas[i], v)
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, iconCanvas, iconCanvas))
	for i, v := range canvas {
		for j := range 3 {
			out.Pix[4*i+j] = uint8(math.Round(min(max(v[j], 0), 1) * 255))
		}
		out.Pix[4*i+3] = 255
	}
	return out, nil
}

// maxDrawn is the most pixels a side an image is drawn at, beyond which it is scaled.
const maxDrawn = 4096

// draw is the image at size.
func (m composerImage) draw(size image.Point) (*image.RGBA, error) {
	if size.X > 4*maxDrawn || size.Y > 4*maxDrawn {
		return nil, fmt.Errorf("a layer of %dx%d is too large", size.X, size.Y)
	}
	if m.raster != nil {
		return resized(m.raster, size.X, size.Y), nil
	}
	at := size
	if most := max(size.X, size.Y); most > maxDrawn {
		at = image.Pt(max(1, size.X*maxDrawn/most), max(1, size.Y*maxDrawn/most))
	}
	drawn, err := svg.Rasterize(m.data, at.X, at.Y)
	if err != nil || at == size {
		return drawn, err
	}
	return resized(drawn, size.X, size.Y), nil
}

func resized(m image.Image, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	if m.Bounds().Size() == out.Rect.Size() {
		draw.Draw(out, out.Rect, m, m.Bounds().Min, draw.Src)
	} else {
		xdraw.CatmullRom.Scale(out, out.Rect, m, m.Bounds(), xdraw.Src, nil)
	}
	return out
}

// drawnBounds is the smallest rectangle holding all of m that is not transparent.
func drawnBounds(m *image.RGBA) image.Rectangle {
	out := image.Rectangle{}
	for y := range m.Rect.Dy() {
		row := m.Pix[y*m.Stride:][:4*m.Rect.Dx()]
		first, last := -1, 0
		for i := 3; i < len(row); i += 4 {
			if row[i] != 0 {
				if first < 0 {
					first = i / 4
				}
				last = i/4 + 1
			}
		}
		if first >= 0 {
			out = out.Union(image.Rect(first, y, last, y+1))
		}
	}
	return out
}

// tileMargin is what macOS's icon grid leaves free around a tile.
const tileMargin = 100.0

// macTile is m as macOS before 26 wants an icon: a tile of round corners within a margin, as Apple's grid has it.
func macTile(m image.Image) *image.RGBA {
	const margin, radius = int(tileMargin), 185.4
	const side = iconCanvas - 2*margin
	const half = iconCanvas/2 - tileMargin
	tile := resized(m, side, side)
	out := image.NewRGBA(image.Rect(0, 0, iconCanvas, iconCanvas))
	for y := range side {
		for x := range side {
			// How far the pixel lies within the edge, which softens the corners.
			dx := math.Abs(float64(x)+0.5-half) - (half - radius)
			dy := math.Abs(float64(y)+0.5-half) - (half - radius)
			inside := 1.0
			if dx > 0 && dy > 0 {
				inside = min(max(radius-math.Hypot(dx, dy)+0.5, 0), 1)
			}
			from, to := tile.Pix[tile.PixOffset(x, y):][:4], out.Pix[out.PixOffset(x+margin, y+margin):][:4]
			for i, v := range from {
				to[i] = uint8(math.Round(float64(v) * inside))
			}
		}
	}
	return out
}
