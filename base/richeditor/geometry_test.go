package richeditor

import "testing"

func TestRevealOffsetKeepsTheScrollMargin(t *testing.T) {
	for _, c := range []struct {
		name                     string
		y, top, h, mTop, mBottom float64
		center                   bool
		want                     float64
		ok                       bool
	}{
		{name: "in view", y: 100, top: 150, h: 20},
		{name: "above", y: 100, top: 90, h: 20, want: 86, ok: true},
		{name: "below", y: 100, top: 390, h: 20, want: 114, ok: true},
		{name: "under a header", y: 100, top: 120, h: 20, mTop: 60, want: 56, ok: true},
		{name: "below a header", y: 100, top: 170, h: 20, mTop: 60},
		{name: "over a footer", y: 100, top: 370, h: 20, mBottom: 50, want: 144, ok: true},
		{name: "centered between", y: 0, top: 500, h: 20, mTop: 60, center: true, want: 500 + 10 - 60 - 120, ok: true},
		{name: "margins shrink", y: 100, top: 50, h: 280, mTop: 30, mBottom: 10, want: 50 - 4 - 15, ok: true},
	} {
		got, ok := revealOffset(c.y, 300, c.top, c.h, c.center, c.mTop, c.mBottom)
		if ok != c.ok || ok && got != c.want {
			t.Errorf("%s: revealOffset = %v, %v, want %v, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}
