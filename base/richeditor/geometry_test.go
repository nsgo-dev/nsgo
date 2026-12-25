package richeditor

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestRevealOffsetKeepsTheScrollMargin(t *testing.T) {
	for _, c := range []struct {
		name                     string
		y, top, h, mTop, mBottom float64
		align                    core.ScrollAlignment
		want                     float64
		ok                       bool
	}{
		{name: "in view", y: 100, top: 150, h: 20, align: core.ScrollAlignNearest},
		{name: "above", y: 100, top: 90, h: 20, want: 86, ok: true},
		{name: "below", y: 100, top: 390, h: 20, want: 114, ok: true},
		{name: "under a header", y: 100, top: 120, h: 20, mTop: 60, want: 56, ok: true},
		{name: "below a header", y: 100, top: 170, h: 20, mTop: 60},
		{name: "over a footer", y: 100, top: 370, h: 20, mBottom: 50, want: 144, ok: true},
		{name: "centered between", y: 0, top: 500, h: 20, mTop: 60, align: core.ScrollAlignCenter, want: 500 + 10 - 60 - 120, ok: true},
		{name: "to the start", y: 100, top: 150, h: 20, mTop: 60, align: core.ScrollAlignStart, want: 150 - 4 - 60, ok: true},
		{name: "to the end", y: 100, top: 150, h: 20, mBottom: 50, align: core.ScrollAlignEnd, want: 150 + 20 + 4 - 250, ok: true},
		{name: "at the start already", y: 146, top: 150, h: 20, align: core.ScrollAlignStart},
		{name: "margins shrink", y: 100, top: 50, h: 280, mTop: 30, mBottom: 10, want: 50 - 4 - 15, ok: true},
	} {
		got, ok := revealOffset(c.y, 300, c.top, c.h, c.align, c.mTop, c.mBottom)
		if ok != c.ok || ok && got != c.want {
			t.Errorf("%s: revealOffset = %v, %v, want %v, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}
