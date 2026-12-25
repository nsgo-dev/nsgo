package canvasdither

import (
	"image"
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// radius is the reach of one of the three box blurs that make a Gaussian of
// deviation sigma: boxes of width sqrt(12σ²/3 + 1).
func radius(sigma float64) int {
	if !(sigma >= 0.5) {
		return 0
	}
	return max(int(math.Round((math.Sqrt(4*sigma*sigma+1)-1)/2)), 1)
}

// Reach is how far from a mask its blur by sigma pixels goes: a shadow over
// some pixels needs the mask this far around them.
func Reach(sigma float64) int { return 3 * radius(sigma) }

// maxSigma keeps a box's sums within 32 bits, and their division exact.
const maxSigma = 2000

// Shadow returns the shadow in c of mask, blurred by sigma pixels, within
// clip: the pixels it covers, as rows of premultiplied BGRA without padding,
// and where they are. mask has nothing outside its bounds. The pixels do not
// depend on clip.
func Shadow(mask *image.Alpha, sigma float64, c driver.Color, clip image.Rectangle) ([]byte, image.Rectangle) {
	r := radius(min(sigma, maxSigma))
	ink := inked(mask)
	at := ink.Inset(-3 * r).Intersect(clip)
	if ink.Empty() || at.Empty() {
		return nil, image.Rectangle{}
	}
	// The blur at at depends on the mask 3r around it.
	area := at.Inset(-3 * r).Intersect(ink.Inset(-3 * r))
	w, h := area.Dx(), area.Dy()
	buf := make([]uint16, w*h)
	in := ink.Intersect(area)
	for y := in.Min.Y; y < in.Max.Y; y++ {
		row := mask.Pix[mask.PixOffset(in.Min.X, y):][:in.Dx()]
		out := buf[(y-area.Min.Y)*w+in.Min.X-area.Min.X:][:len(row)]
		for x, v := range row {
			out[x] = uint16(v) * 257
		}
	}
	blur(buf, w, h, r)

	// A channel's value is the coverage, of 65535, times the color and its
	// alpha, of 255 each: one level is 65535 × 255 of these, and all fit
	// 32 bits with the pattern's rise.
	const level = 65535 * 255
	var rise [Side][Side]uint32
	for y := range rise {
		for x := range rise[y] {
			rise[y][x] = uint32(pattern[y][x] * level)
		}
	}
	red, green, blue, alpha := literal(c)
	red, green, blue, alpha = red*alpha, green*alpha, blue*alpha, 255*alpha
	pix := make([]byte, 4*at.Dx()*at.Dy())
	split(at.Dy(), at.Dx()*at.Dy(), func(from, to int) {
		for y := from; y < to; y++ {
			row := buf[(y+at.Min.Y-area.Min.Y)*w+at.Min.X-area.Min.X:][:at.Dx()]
			out := pix[4*at.Dx()*y:][:4*len(row)]
			rises := &rise[(y+at.Min.Y)&(Side-1)]
			for x, v := range row {
				if v == 0 {
					continue
				}
				v, up := uint32(v), rises[(x+at.Min.X)&(Side-1)]
				o := out[4*x : 4*x+4 : 4*x+4]
				o[0] = byte((v*blue + up) / level)
				o[1] = byte((v*green + up) / level)
				o[2] = byte((v*red + up) / level)
				o[3] = byte((v*alpha + up) / level)
			}
		}
	})
	return pix, at
}

// inked returns the bounds of what mask covers at all.
func inked(mask *image.Alpha) image.Rectangle {
	b := mask.Rect
	out := image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := mask.Pix[mask.PixOffset(b.Min.X, y):][:b.Dx()]
		x0 := 0
		for x0 < len(row) && row[x0] == 0 {
			x0++
		}
		if x0 == len(row) {
			continue
		}
		x1 := len(row)
		for row[x1-1] == 0 {
			x1--
		}
		out.Min.X, out.Max.X = min(out.Min.X, b.Min.X+x0), max(out.Max.X, b.Min.X+x1)
		out.Min.Y, out.Max.Y = min(out.Min.Y, y), y+1
	}
	return out
}

// blur box-blurs buf three times each way, r pixels to each side, with
// nothing outside it. It goes down the rows for both directions, summing a
// row of columns at a time.
func blur(buf []uint16, w, h, r int) {
	if r == 0 {
		return
	}
	// A sum times mul, shifted down, is the sum over the box's width
	// rounded down, exactly for the widths maxSigma allows.
	const shift = 40
	n := 2*r + 1
	mul, half := uint64(1<<shift/n+1), uint32(n/2)
	tmp := make([]uint16, w*h)
	none := make([]uint16, w)
	for range 3 {
		split(h, w*h, func(from, to int) {
			for y := from; y < to; y++ {
				in, out := buf[y*w:][:w], tmp[y*w:][:w]
				sum := half
				for _, v := range in[:min(r, w)] {
					sum += uint32(v)
				}
				for x := range out {
					if x+r < w {
						sum += uint32(in[x+r])
					}
					out[x] = uint16(uint64(sum) * mul >> shift)
					if x >= r {
						sum -= uint32(in[x-r])
					}
				}
			}
		})
		split(w, w*h, func(from, to int) {
			row := func(y int) []uint16 {
				if y < 0 || y >= h {
					return none[from:to]
				}
				return tmp[y*w:][from:to]
			}
			sums := make([]uint32, to-from)
			for x := range sums {
				sums[x] = half
			}
			for y := range min(r, h) {
				for x, v := range row(y) {
					sums[x] += uint32(v)
				}
			}
			for y := range h {
				out := buf[y*w:][from:to]
				enter, leave := row(y + r)[:len(out)], row(y - r)[:len(out)]
				for x, sum := range sums[:len(out)] {
					sum += uint32(enter[x])
					out[x] = uint16(uint64(sum) * mul >> shift)
					sums[x] = sum - uint32(leave[x])
				}
			}
		})
	}
}
