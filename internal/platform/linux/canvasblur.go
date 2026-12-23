//go:build linux && !android

package linux

import (
	"math"
	"runtime"
	"sync"
)

// boxBlur blurs an alpha mask with three box blurs each way, close to a
// Gaussian of deviation sigma. Each blur rounds down to 8 bits. Sides past
// the mask repeat its edge.
//
// It goes down the rows for both directions, summing a row of columns at a
// time, and splits large masks among the processors.
func boxBlur(buf []byte, w, h, stride int, sigma float64) {
	if sigma < 0.5 {
		return
	}
	// Three boxes of width sqrt(12σ²/3 + 1) make a Gaussian of σ.
	r := max(int(math.Round((math.Sqrt(4*sigma*sigma+1)-1)/2)), 1)
	// A sum times mul, shifted down, is the sum over the box's width rounded
	// down, exactly for widths below 65,536: the largest mask, 1<<24 pixels
	// with six deviations a side, keeps them below 1,400.
	const shift = 40
	mul := uint64(1<<shift/(2*r+1) + 1)
	tmp := make([]byte, w*h)
	for range 3 {
		split(h, w*h, func(y0, y1 int) {
			for y := y0; y < y1; y++ {
				in, out := buf[y*stride:][:w], tmp[y*w:][:w]
				sum := uint32(in[0]) * uint32(r)
				for i := range r + 1 {
					sum += uint32(in[min(i, w-1)])
				}
				for x := range out {
					out[x] = byte(uint64(sum) * mul >> shift)
					sum += uint32(in[min(x+r+1, w-1)]) - uint32(in[max(x-r, 0)])
				}
			}
		})
		split(w, w*h, func(x0, x1 int) {
			row := func(y int) []byte { return tmp[min(max(y, 0), h-1)*w:][x0:x1] }
			sums := make([]uint32, x1-x0)
			for y := -r; y <= r; y++ {
				for x, v := range row(y) {
					sums[x] += uint32(v)
				}
			}
			for y := range h {
				out := buf[y*stride:][x0:x1]
				enter, leave := row(y + r + 1)[:len(out)], row(y - r)[:len(out)]
				for x, sum := range sums[:len(out)] {
					out[x] = byte(uint64(sum) * mul >> shift)
					sums[x] = sum + uint32(enter[x]) - uint32(leave[x])
				}
			}
		})
	}
}

// split runs fn over ranges that make up 0 to n, on more processors the
// more pixels there are.
func split(n, pixels int, fn func(from, to int)) {
	workers := min(runtime.GOMAXPROCS(0), n, max(1, pixels/(64<<10)))
	var wg sync.WaitGroup
	for i := 1; i < workers; i++ {
		wg.Go(func() { fn(n*i/workers, n*(i+1)/workers) })
	}
	fn(0, n/workers)
	wg.Wait()
}
