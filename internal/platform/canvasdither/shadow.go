package canvasdither

import (
	"encoding/binary"
	"image"
	"math"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const shadowLevel = 65535 * 255

var shadowRise = func() (rise [Side][Side]uint32) {
	for y := range rise {
		for x := range rise[y] {
			rise[y][x] = uint32(pattern[y][x] * shadowLevel)
		}
	}
	return rise
}()

const maxPooledShadowPixels = 4 << 20

type blurScratch struct {
	buf  []uint16
	tmp  []uint16
	sums []uint32
}

var blurScratchPool = sync.Pool{
	New: func() any { return new(blurScratch) },
}

func getBlurScratch(wh, w int, needTmp bool) *blurScratch {
	sc := blurScratchPool.Get().(*blurScratch)
	if cap(sc.buf) < wh {
		sc.buf = make([]uint16, wh)
	} else {
		sc.buf = sc.buf[:wh]
		clear(sc.buf)
	}
	if needTmp {
		if cap(sc.tmp) < wh {
			sc.tmp = make([]uint16, wh)
		} else {
			sc.tmp = sc.tmp[:wh]
		}
		if cap(sc.sums) < w {
			sc.sums = make([]uint32, w)
		} else {
			sc.sums = sc.sums[:w]
		}
	}
	return sc
}

func putBlurScratch(sc *blurScratch) {
	if cap(sc.buf) > maxPooledShadowPixels {
		sc.buf = nil
	}
	if cap(sc.tmp) > maxPooledShadowPixels {
		sc.tmp = nil
	}
	if cap(sc.sums) > 64<<10 {
		sc.sums = nil
	}
	blurScratchPool.Put(sc)
}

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
	sc := getBlurScratch(w*h, w, r > 0)
	defer putBlurScratch(sc)
	buf := sc.buf
	in := ink.Intersect(area)
	for y := in.Min.Y; y < in.Max.Y; y++ {
		row := mask.Pix[mask.PixOffset(in.Min.X, y):][:in.Dx()]
		out := buf[(y-area.Min.Y)*w+in.Min.X-area.Min.X:][:len(row)]
		for x, v := range row {
			out[x] = uint16(v) * 257
		}
	}
	blur(buf, sc.tmp, sc.sums, w, h, r)

	// A channel's value is the coverage, of 65535, times the color and its
	// alpha, of 255 each: one level is 65535 × 255 of these, and all fit
	// 32 bits with the pattern's rise.
	red, green, blue, alpha := literal(c)
	red, green, blue, alpha = red*alpha, green*alpha, blue*alpha, 255*alpha
	atW, atH := at.Dx(), at.Dy()
	minX, minY := at.Min.X, at.Min.Y
	dxOff, dyOff := minX-area.Min.X, minY-area.Min.Y
	pix := make([]byte, 4*atW*atH)
	switch {
	case red == 0 && green == 0 && blue == 0:
		split(atH, atW*atH, func(from, to int) {
			for y := from; y < to; y++ {
				row := buf[(y+dyOff)*w+dxOff:][:atW]
				out := pix[4*atW*y:][:4*atW]
				rises := &shadowRise[(y+minY)&(Side-1)]
				for x, v := range row {
					if v == 0 {
						continue
					}
					out[4*x+3] = byte((uint32(v)*alpha + rises[(x+minX)&(Side-1)]) / shadowLevel)
				}
			}
		})
	case red == green && green == blue:
		split(atH, atW*atH, func(from, to int) {
			for y := from; y < to; y++ {
				row := buf[(y+dyOff)*w+dxOff:][:atW]
				out := pix[4*atW*y:][:4*atW]
				rises := &shadowRise[(y+minY)&(Side-1)]
				for x, v := range row {
					if v == 0 {
						continue
					}
					vu, up := uint32(v), rises[(x+minX)&(Side-1)]
					g := byte((vu*blue + up) / shadowLevel)
					o := out[4*x : 4*x+4 : 4*x+4]
					o[0], o[1], o[2] = g, g, g
					o[3] = byte((vu*alpha + up) / shadowLevel)
				}
			}
		})
	default:
		split(atH, atW*atH, func(from, to int) {
			for y := from; y < to; y++ {
				row := buf[(y+dyOff)*w+dxOff:][:atW]
				out := pix[4*atW*y:][:4*atW]
				rises := &shadowRise[(y+minY)&(Side-1)]
				for x, v := range row {
					if v == 0 {
						continue
					}
					vu, up := uint32(v), rises[(x+minX)&(Side-1)]
					o := out[4*x : 4*x+4 : 4*x+4]
					o[0] = byte((vu*blue + up) / shadowLevel)
					o[1] = byte((vu*green + up) / shadowLevel)
					o[2] = byte((vu*red + up) / shadowLevel)
					o[3] = byte((vu*alpha + up) / shadowLevel)
				}
			}
		})
	}
	return pix, at
}

// inked returns the bounds of what mask covers at all.
func inked(mask *image.Alpha) image.Rectangle {
	b := mask.Rect
	out := image.Rectangle{Min: b.Max, Max: b.Min}
	dx := b.Dx()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := mask.Pix[mask.PixOffset(b.Min.X, y):][:dx]
		x0 := 0
		for x0+8 <= dx && binary.LittleEndian.Uint64(row[x0:]) == 0 {
			x0 += 8
		}
		for x0 < dx && row[x0] == 0 {
			x0++
		}
		if x0 == dx {
			continue
		}
		x1 := dx
		for x1 >= 8 && binary.LittleEndian.Uint64(row[x1-8:]) == 0 {
			x1 -= 8
		}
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
func blur(buf, tmp []uint16, sums []uint32, w, h, r int) {
	if r == 0 {
		return
	}
	// A sum times mul, shifted down, is the sum over the box's width
	// rounded down, exactly for the widths maxSigma allows.
	const shift = 40
	n := 2*r + 1
	mul, half := uint64(1<<shift/n+1), uint32(n/2)
	// Align vertical column strips to 32 uint16s (64 bytes) to avoid cache-line false sharing.
	colStrips := (w + 31) / 32
	for range 3 {
		split(h, w*h, func(from, to int) {
			if 2*r < w {
				midEnd := w - r
				for y := from; y < to; y++ {
					in, out := buf[y*w:][:w], tmp[y*w:][:w]
					sum := half
					for _, v := range in[:r] {
						sum += uint32(v)
					}
					for x := range r {
						sum += uint32(in[x+r])
						out[x] = uint16(uint64(sum) * mul >> shift)
					}
					outMid := out[r:midEnd]
					inEnter := in[2*r : w][:len(outMid)]
					inLeave := in[:w-2*r][:len(outMid)]
					for i := range outMid {
						sum += uint32(inEnter[i])
						outMid[i] = uint16(uint64(sum) * mul >> shift)
						sum -= uint32(inLeave[i])
					}
					for x := midEnd; x < w; x++ {
						out[x] = uint16(uint64(sum) * mul >> shift)
						sum -= uint32(in[x-r])
					}
				}
				return
			}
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
		split(colStrips, w*h, func(sFrom, sTo int) {
			from := sFrom * 32
			to := min(sTo*32, w)
			if from >= to {
				return
			}
			colSums := sums[from:to]
			for x := range colSums {
				colSums[x] = half
			}
			for y := range min(r, h) {
				src := tmp[y*w+from : y*w+to]
				for x, v := range src {
					colSums[x] += uint32(v)
				}
			}
			if 2*r < h {
				midEnd := h - r
				nCol := len(colSums)
				for y := range r {
					out := buf[y*w+from : y*w+to][:nCol]
					enter := tmp[(y+r)*w+from : (y+r)*w+to][:nCol]
					for x, sum := range colSums {
						sum += uint32(enter[x])
						out[x] = uint16(uint64(sum) * mul >> shift)
						colSums[x] = sum
					}
				}
				for y := r; y < midEnd; y++ {
					out := buf[y*w+from : y*w+to][:nCol]
					enter := tmp[(y+r)*w+from : (y+r)*w+to][:nCol]
					leave := tmp[(y-r)*w+from : (y-r)*w+to][:nCol]
					for x, sum := range colSums {
						sum += uint32(enter[x])
						out[x] = uint16(uint64(sum) * mul >> shift)
						colSums[x] = sum - uint32(leave[x])
					}
				}
				for y := midEnd; y < h; y++ {
					out := buf[y*w+from : y*w+to][:nCol]
					leave := tmp[(y-r)*w+from : (y-r)*w+to][:nCol]
					for x, sum := range colSums {
						out[x] = uint16(uint64(sum) * mul >> shift)
						colSums[x] = sum - uint32(leave[x])
					}
				}
				return
			}
			for y := range h {
				out := buf[y*w+from : y*w+to]
				hasEnter := y+r < h
				hasLeave := y-r >= 0
				switch {
				case hasEnter && hasLeave:
					enter := tmp[(y+r)*w+from : (y+r)*w+to]
					leave := tmp[(y-r)*w+from : (y-r)*w+to]
					for x, sum := range colSums {
						sum += uint32(enter[x])
						out[x] = uint16(uint64(sum) * mul >> shift)
						colSums[x] = sum - uint32(leave[x])
					}
				case hasEnter:
					enter := tmp[(y+r)*w+from : (y+r)*w+to]
					for x, sum := range colSums {
						sum += uint32(enter[x])
						out[x] = uint16(uint64(sum) * mul >> shift)
						colSums[x] = sum
					}
				case hasLeave:
					leave := tmp[(y-r)*w+from : (y-r)*w+to]
					for x, sum := range colSums {
						out[x] = uint16(uint64(sum) * mul >> shift)
						colSums[x] = sum - uint32(leave[x])
					}
				default:
					for x, sum := range colSums {
						out[x] = uint16(uint64(sum) * mul >> shift)
					}
				}
			}
		})
	}
}
