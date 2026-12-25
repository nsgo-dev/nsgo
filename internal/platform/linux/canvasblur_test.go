//go:build linux && !android

package linux

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// plainBoxBlur is boxBlur a pixel at a time.
func plainBoxBlur(buf []byte, w, h, stride int, sigma float64) {
	if sigma < 0.5 {
		return
	}
	r := max(int(math.Round((math.Sqrt(4*sigma*sigma+1)-1)/2)), 1)
	line := make([]int, max(w, h))
	pass := func(at, step, n int) {
		for i := range n {
			line[i] = int(buf[at+i*step])
		}
		sum := 0
		for i := -r; i <= r; i++ {
			sum += line[min(max(i, 0), n-1)]
		}
		for i := range n {
			buf[at+i*step] = byte(sum / (2*r + 1))
			sum += line[min(i+r+1, n-1)] - line[max(i-r, 0)]
		}
	}
	for range 3 {
		for y := range h {
			pass(y*stride, 1, w)
		}
		for x := range w {
			pass(x, stride, h)
		}
	}
}

// shadowMask is a mask like a canvas shadow's: a shape amid the padding,
// with noise as text's edges have.
func shadowMask(w, h, stride int, noise bool) []byte {
	rng := rand.New(rand.NewPCG(1, 2))
	buf := make([]byte, stride*h)
	for y := range h {
		for x := range w {
			switch {
			case noise:
				buf[y*stride+x] = byte(rng.Uint32())
			case x >= w/3 && x < w*2/3 && y >= h/3 && y < h*2/3:
				buf[y*stride+x] = 255
			}
		}
	}
	return buf
}

// TestBoxBlurIsThePlainOne compares every byte, the row's padding included,
// for masks smaller than the box and large enough to split.
func TestBoxBlurIsThePlainOne(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {1, 40}, {37, 1}, {5, 7}, {130, 90}, {701, 523}} {
		w, h := size[0], size[1]
		for _, sigma := range []float64{0.4, 0.5, 1, 2.5, 6, 12, 40, 80, 600} {
			for _, noise := range []bool{false, true} {
				stride := (w + 3) &^ 3
				want := shadowMask(w, h, stride, noise)
				for y := range h {
					for x := w; x < stride; x++ {
						want[y*stride+x] = 0x5a
					}
				}
				got := bytes.Clone(want)
				plainBoxBlur(want, w, h, stride, sigma)
				boxBlur(got, w, h, stride, sigma)
				if !bytes.Equal(got, want) {
					t.Errorf("%d by %d, deviation %v, noise %v: the pixels differ", w, h, sigma, noise)
				}
			}
		}
	}
}

// BenchmarkBoxBlur blurs the masks of a card's shadow and of a large soft
// one, at 2 pixels a point.
func BenchmarkBoxBlur(b *testing.B) {
	for _, c := range []struct {
		name  string
		w, h  int
		sigma float64
	}{{"card", 712, 472, 12}, {"large", 1280, 1280, 80}} {
		stride := (c.w + 3) &^ 3
		mask := shadowMask(c.w, c.h, stride, false)
		buf := make([]byte, len(mask))
		for name, blur := range map[string]func([]byte, int, int, int, float64){"plain": plainBoxBlur, "boxBlur": boxBlur} {
			b.Run(fmt.Sprintf("%s/%s", c.name, name), func(b *testing.B) {
				b.SetBytes(int64(c.w * c.h))
				for b.Loop() {
					copy(buf, mask)
					blur(buf, c.w, c.h, stride, c.sigma)
				}
			})
		}
	}
}
