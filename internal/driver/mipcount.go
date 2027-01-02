package driver

import (
	"fmt"
	"math"
	"os"
	"sync"
	"sync/atomic"
)

// mipStat counts, for one level of a texture, the texels sampled: low holds 1 + 1024*lod of the finest sample that read each.
type mipStat struct {
	mu   sync.Once
	id   int
	all  []uint32
	low  []uint32
	hits atomic.Int64
}

var (
	mipOn    = os.Getenv("MIPCOUNT") != ""
	mipLock  sync.Mutex
	mipTexes []*softTexture
	mipFrame atomic.Int64
)

func mipMark(base *softTexture, layer, mip uint32, desc *GPUSamplerDesc, u, v, lod float32) {
	if !mipOn || base.desc.Dimension != GPUDim2D || base.depth != nil || base.mips < 2 {
		return
	}
	t := base.level(layer, mip)
	if t == nil || t.color == nil {
		return
	}
	root := base.level(layer, 0)
	w, h := int(t.desc.Width), int(t.desc.Height)
	root.stat.mu.Do(func() {
		mipLock.Lock()
		mipTexes = append(mipTexes, base)
		root.stat.id = len(mipTexes)
		mipLock.Unlock()
	})
	if t != root {
		t.stat.mu.Do(func() {})
	}
	t.grow.Do(func() { t.stat.all, t.stat.low = make([]uint32, w*h), make([]uint32, w*h) })
	t.stat.hits.Add(1)
	x0 := int(math.Floor(float64(wrapCoord(u, desc.AddressU)*float32(w) - 0.5)))
	y0 := int(math.Floor(float64(wrapCoord(v, desc.AddressV)*float32(h) - 0.5)))
	val := 1 + uint32(max(lod, 0)*1024)
	for k := range 4 {
		x, y := wrapTexelIdx(x0+k&1, w, desc.AddressU), wrapTexelIdx(y0+k>>1, h, desc.AddressV)
		p := &t.stat.low[y*w+x]
		for {
			old := atomic.LoadUint32(p)
			if old != 0 && old <= val || atomic.CompareAndSwapUint32(p, old, val) {
				break
			}
		}
	}
}

func mipReport(frame int64, final bool) {
	if !mipOn {
		return
	}
	mipLock.Lock()
	defer mipLock.Unlock()
	for _, b := range mipTexes {
		line := ""
		for m := range min(b.mips, 4) {
			t := b.level(0, m)
			if t == nil || t.stat.low == nil || t.stat.hits.Load() == 0 {
				continue
			}
			n := [5]int{}
			ever := [5]int{}
			for i, v := range t.stat.low {
				put := func(c *[5]int, v uint32) {
					if v == 0 {
						return
					}
					d := int(v-1) - int(m)*1024
					c[4]++
					for k, lim := range []int{0, 256, 512, 768} {
						if d <= lim {
							c[k]++
						}
					}
				}
				put(&n, v)
				if v != 0 && (t.stat.all[i] == 0 || v < t.stat.all[i]) {
					t.stat.all[i] = v
				}
				put(&ever, t.stat.all[i])
				t.stat.low[i] = 0
			}
			pc := func(k int) float64 { return 100 * float64(k) / float64(len(t.stat.low)) }
			line += fmt.Sprintf(" | m%d hits %d frame%% %.1f %.1f %.1f %.1f %.1f ever%% %.1f %.1f %.1f %.1f %.1f", m, t.stat.hits.Swap(0), pc(n[0]), pc(n[1]), pc(n[2]), pc(n[3]), pc(n[4]), pc(ever[0]), pc(ever[1]), pc(ever[2]), pc(ever[3]), pc(ever[4]))
		}
		if line != "" {
			fmt.Fprintf(os.Stderr, "MIP f%d t%d %q %dx%d fmt%v%s\n", frame, b.level(0, 0).stat.id, b.desc.Label, b.desc.Width, b.desc.Height, b.desc.Format, line)
		}
	}
}
