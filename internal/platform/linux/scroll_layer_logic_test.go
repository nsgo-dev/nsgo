package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPlanScrollLayer(t *testing.T) {
	base := scrollLayerEligibility{kind: driver.KindScroll}
	ids := func(vals ...driver.NodeID) (int, func(int) driver.NodeID, func(driver.NodeID) bool) {
		set := make(map[driver.NodeID]bool, len(vals))
		for _, id := range vals {
			set[id] = true
		}
		return len(vals), func(i int) driver.NodeID { return vals[i] }, func(id driver.NodeID) bool { return set[id] }
	}

	t.Run("plain scroll with direct children", func(t *testing.T) {
		n, at, direct := ids(10, 11, 12, 13)
		use, split := planScrollLayer(base, n, at, nil, direct)
		if !use || split != 4 {
			t.Fatalf("got (%v, %d), want (true, 4)", use, split)
		}
	})

	t.Run("empty scroll needs no layer", func(t *testing.T) {
		n, at, direct := ids()
		use, split := planScrollLayer(base, n, at, nil, direct)
		if use || split != 0 {
			t.Fatalf("got (%v, %d), want (false, 0)", use, split)
		}
	})

	t.Run("non-scroll view ineligible", func(t *testing.T) {
		n, at, direct := ids(10, 11)
		el := base
		el.kind = driver.KindView
		if use, _ := planScrollLayer(el, n, at, nil, direct); use {
			t.Fatal("KindView should not use scroll layer")
		}
	})

	t.Run("disqualifiers disable scroll layer", func(t *testing.T) {
		n, at, direct := ids(10, 11)
		cases := []struct {
			name string
			mod  func(*scrollLayerEligibility)
		}{
			{"child perspective", func(e *scrollLayerEligibility) { e.hasChildPersp = true }},
			{"shader effect", func(e *scrollLayerEligibility) { e.hasEffect = true }},
			{"hosted native or parts", func(e *scrollLayerEligibility) { e.hasHostedOrParts = true }},
			{"overlay popups on root", func(e *scrollLayerEligibility) { e.hasOverlayPopups = true }},
			{"blending child", func(e *scrollLayerEligibility) { e.blendingChildren = 1 }},
		}
		for _, tc := range cases {
			el := base
			tc.mod(&el)
			if use, split := planScrollLayer(el, n, at, nil, direct); use || split != 0 {
				t.Errorf("%s: got (%v, %d), want (false, 0)", tc.name, use, split)
			}
		}
	})

	t.Run("nested sticky cell keeps all direct children in layer", func(t *testing.T) {
		n, at, direct := ids(10, 11, 12)
		sticky := []driver.StickyCell{{Cell: 99}}
		use, split := planScrollLayer(base, n, at, sticky, direct)
		if !use || split != 3 {
			t.Fatalf("got (%v, %d), want (true, 3)", use, split)
		}
	})

	t.Run("trailing sticky scrollbar host stays above layer", func(t *testing.T) {
		n, at, direct := ids(10, 11, 12, 20)
		sticky := []driver.StickyCell{{Cell: 20}}
		use, split := planScrollLayer(base, n, at, sticky, direct)
		if !use || split != 3 {
			t.Fatalf("got (%v, %d), want (true, 3)", use, split)
		}
	})

	t.Run("multiple trailing sticky headers and nested sticky cell", func(t *testing.T) {
		n, at, direct := ids(10, 11, 12, 20, 21)
		sticky := []driver.StickyCell{{Cell: 99}, {Cell: 21}, {Cell: 20}, {Cell: 20}}
		use, split := planScrollLayer(base, n, at, sticky, direct)
		if !use || split != 3 {
			t.Fatalf("got (%v, %d), want (true, 3)", use, split)
		}
	})

	t.Run("non-trailing direct sticky child falls back to direct mode", func(t *testing.T) {
		n, at, direct := ids(10, 20, 11, 12)
		sticky := []driver.StickyCell{{Cell: 20}}
		use, split := planScrollLayer(base, n, at, sticky, direct)
		if use || split != 0 {
			t.Fatalf("got (%v, %d), want (false, 0)", use, split)
		}
	})

	t.Run("only sticky direct children needs no layer", func(t *testing.T) {
		n, at, direct := ids(20, 21)
		sticky := []driver.StickyCell{{Cell: 20}, {Cell: 21}}
		use, split := planScrollLayer(base, n, at, sticky, direct)
		if use || split != 0 {
			t.Fatalf("got (%v, %d), want (false, 0)", use, split)
		}
	})
}

func TestScrollLayerSize(t *testing.T) {
	cases := []struct {
		name              string
		viewport, content driver.Size
		wantW, wantH      int32
	}{
		{"zero clamps to 1x1", driver.Size{}, driver.Size{}, 1, 1},
		{"content taller than viewport", driver.Size{Width: 320, Height: 240}, driver.Size{Width: 320, Height: 24576}, 320, 24576},
		{"viewport larger than content", driver.Size{Width: 320, Height: 240}, driver.Size{Width: 100, Height: 80}, 320, 240},
		{"fractional rounds up", driver.Size{Width: 100.2, Height: 50.1}, driver.Size{Width: 99.9, Height: 50.4}, 101, 51},
		{"huge content clamps safely", driver.Size{Width: 320, Height: 240}, driver.Size{Width: 320, Height: 1e9}, 320, maxScrollLayerDim},
	}
	for _, tc := range cases {
		w, h := scrollLayerSize(tc.viewport, tc.content)
		if w != tc.wantW || h != tc.wantH {
			t.Errorf("%s: got (%d, %d), want (%d, %d)", tc.name, w, h, tc.wantW, tc.wantH)
		}
	}
}
