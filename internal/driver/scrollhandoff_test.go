package driver

import "testing"

func TestScrollHandoff(t *testing.T) {
	innerRange := NewScrollRange(0, 400)
	outerRange := NewScrollRange(0, 800)

	drag := func(h *ScrollHandoff, innerAt, outerAt *Points, by Points) {
		innerNow := min(max(*innerAt+by, innerRange.Min-50), innerRange.Max+50)
		if m, ok := h.Moved(innerNow, by, by, innerRange, *outerAt, outerRange); ok {
			*innerAt, *outerAt = m.Inner, m.Outer
		} else {
			*innerAt = innerNow
		}
	}

	t.Run("inner view moves while it can", func(t *testing.T) {
		in, out := Points(100), Points(400)
		h := NewScrollHandoff(in, out)
		drag(&h, &in, &out, 150)
		if in != 250 || out != 400 || h.MovedOuter() {
			t.Fatalf("got (in=%v, out=%v, movedOuter=%v), want (250, 400, false)", in, out, h.MovedOuter())
		}
	})

	t.Run("drag reaching edge moves outer view by excess", func(t *testing.T) {
		in, out := Points(350), Points(400)
		h := NewScrollHandoff(in, out)
		drag(&h, &in, &out, 30)
		if in != 380 || out != 400 {
			t.Fatalf("before edge: (%v, %v), want (380, 400)", in, out)
		}
		m, ok := h.Moved(410, 30, 30, innerRange, out, outerRange)
		if !ok || m.Inner != 400 || m.Outer != 410 || !m.OuterBegan {
			t.Fatalf("at edge: (%+v, %v), want (Inner:400 Outer:410 OuterBegan:true, true)", m, ok)
		}
		in, out = m.Inner, m.Outer
		drag(&h, &in, &out, 100)
		if in != 400 || out != 510 || !h.HoldsOuter() {
			t.Fatalf("past edge: (in=%v, out=%v, holds=%v), want (400, 510, true)", in, out, h.HoldsOuter())
		}
	})

	t.Run("drag starting at edge moves outer view", func(t *testing.T) {
		in, out := Points(400), Points(400)
		h := NewScrollHandoff(in, out)
		drag(&h, &in, &out, 20)
		if in != 400 || out != 420 {
			t.Fatalf("got (%v, %v), want (400, 420)", in, out)
		}
	})

	t.Run("outer view ignores toolkit bleed while holding drag", func(t *testing.T) {
		h := NewScrollHandoff(400, 400)
		m, ok := h.Moved(410, 10, 10, innerRange, 400, outerRange)
		if !ok || m.Inner != 400 || m.Outer != 410 {
			t.Fatalf("step 1 = (%+v, %v), want (400, 410)", m, ok)
		}
		// Even if UIKit moved outer on by itself to 425, the handoff continues from 410 -> 420.
		m, ok = h.Moved(410, 10, 10, innerRange, 425, outerRange)
		if !ok || m.Inner != 400 || m.Outer != 420 || m.OuterBegan {
			t.Fatalf("step 2 = (%+v, %v), want (400, 420, began=false)", m, ok)
		}
	})

	t.Run("turning back returns outer view first then inner", func(t *testing.T) {
		in, out := Points(400), Points(400)
		h := NewScrollHandoff(in, out)
		drag(&h, &in, &out, 60)
		if in != 400 || out != 460 {
			t.Fatalf("forward: (%v, %v), want (400, 460)", in, out)
		}
		drag(&h, &in, &out, -40)
		if in != 400 || out != 420 {
			t.Fatalf("partial back: (%v, %v), want (400, 420)", in, out)
		}
		drag(&h, &in, &out, -50)
		if in != 370 || out != 400 || h.HoldsOuter() {
			t.Fatalf("past anchor: (%v, %v, holds=%v), want (370, 400, false)", in, out, h.HoldsOuter())
		}
		drag(&h, &in, &out, -70)
		if in != 300 || out != 400 {
			t.Fatalf("continued inner: (%v, %v), want (300, 400)", in, out)
		}
	})

	t.Run("without outer room inner keeps drag and rubber-bands", func(t *testing.T) {
		in, out := Points(0), Points(0)
		h := NewScrollHandoff(in, out)
		drag(&h, &in, &out, -30)
		drag(&h, &in, &out, -10)
		if in != -40 || out != 0 || h.MovedOuter() {
			t.Fatalf("got (%v, %v, movedOuter=%v), want (-40, 0, false)", in, out, h.MovedOuter())
		}
	})

	t.Run("drag out while rubber-banding moves outer; back stays inner", func(t *testing.T) {
		in, out := Points(430), Points(400)
		h := NewScrollHandoff(in, out)
		drag(&h, &in, &out, 20)
		if in != 400 || out != 420 {
			t.Fatalf("outward while rubber-banding: (%v, %v), want (400, 420)", in, out)
		}

		in, out = 430, 400
		h = NewScrollHandoff(in, out)
		drag(&h, &in, &out, -20)
		if in != 410 || out != 400 {
			t.Fatalf("inward while rubber-banding: (%v, %v), want (410, 400)", in, out)
		}
	})

	t.Run("mirrored outer view moves opposite direction", func(t *testing.T) {
		h := NewScrollHandoff(400, 400)
		m, ok := h.Moved(420, 20, -20, innerRange, 400, outerRange)
		if !ok || m.Inner != 400 || m.Outer != 380 {
			t.Fatalf("mirrored = (%+v, %v), want (400, 380)", m, ok)
		}
	})

	t.Run("release pages outer view", func(t *testing.T) {
		h := NewScrollHandoff(400, 0)
		paging := &ScrollBehavior{Paging: true}
		r := NewScrollRange(0, 804)
		release := func(at Points, v float32) Points {
			return h.Release(at, v, r, paging, 402, 1206)
		}
		if got := release(40, 1.0); got != 402 {
			t.Errorf("flick forward = %v, want 402", got)
		}
		if got := release(40, 0.0); got != 0 {
			t.Errorf("slow release short = %v, want 0", got)
		}
		if got := release(300, 0.0); got != 402 {
			t.Errorf("slow release past half = %v, want 402", got)
		}
	})
}
