//go:build windows && !nsgo_noglass

package windows

import (
	"fmt"
	"math"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestLiquidGlassDamageTracking checks that frameDamage keeps partial frames
// when only strict descendants of a cached Liquid Glass view (or window
// overlays or distant views) change, and invalidates the glass cache and
// promotes to a whole frame when the glass view itself, its backdrop, or a
// nearby non-descendant within its blur margin changes. It also checks
// non-glass BackdropFilters and scroll EdgeEffects.
func TestLiquidGlassDamageTracking(t *testing.T) {
	client := rect{0, 0, 480, 220}
	root := &view{
		id: 1, kind: driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: 480, Height: 220}},
		style: driver.ViewStyle{Opacity: 1},
	}
	wall := &view{
		id: 2, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Size: driver.Size{Width: 480, Height: 220}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x336699)},
	}
	card := &view{
		id: 3, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 20, Y: 20}, Size: driver.Size{Width: 200, Height: 140}},
		style: driver.ViewStyle{Opacity: 1, Glass: driver.GlassRegular, Background: driver.RGBA(0xffffff, 0.25), CornerRadius: 16},
	}
	child := &view{
		id: 4, kind: driver.KindView, parent: card,
		frame: driver.Bounds{Origin: driver.Point{X: 24, Y: 24}, Size: driver.Size{Width: 48, Height: 24}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x2288dd)},
	}
	canvasChild := &view{
		id: 5, kind: driver.KindCanvas, parent: card,
		frame: driver.Bounds{Origin: driver.Point{X: 100, Y: 40}, Size: driver.Size{Width: 60, Height: 40}},
		style: driver.ViewStyle{Opacity: 1},
	}
	// Sibling within card's 3*blur margin (card blur ~4.9 -> 3*blur ~15pt).
	nearSibling := &view{
		id: 6, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 226, Y: 40}, Size: driver.Size{Width: 20, Height: 20}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xcc4444)},
	}
	// Distant sibling well outside card's blur margin.
	farSibling := &view{
		id: 7, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 380, Y: 40}, Size: driver.Size{Width: 40, Height: 24}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x44aa44)},
	}
	card.children = []*view{child, canvasChild}
	root.children = []*view{wall, card, nearSibling, farSibling}

	w := &window{
		scale:    1,
		root:     root.id,
		views:    []*view{nil, root, wall, card, child, canvasChild, nearSibling, farSibling},
		animator: driver.NewAnimator(nil),
	}

	// Simulate an initial whole frame populating both buffers and card's glass cache.
	m := measuring{w: w}
	m.visit(root, identity, 0, 0, rectF{0, 0, 480, 220}, true, false)
	if _, ok := w.backdrops[card]; !ok {
		t.Fatal("measure did not register Liquid Glass view in w.backdrops")
	}
	fakeBitmap := &comObject{}
	markCached := func() {
		card.glass = &glassView{
			glass: glassTexture{bitmap: fakeBitmap, generation: gfxGeneration},
			valid: true,
		}
		w.damage.lastWhole = false
		w.damage.last = nil
	}

	// 1. Uncached glass card touched by child forces a whole frame.
	card.glass = nil
	w.damage.lastWhole = false
	w.redrawView(child)
	_, _, changedAll, drawAll := w.frameDamage(client, false)
	if !changedAll || !drawAll {
		t.Fatalf("uncached glass child update: changedAll=%v drawAll=%v, want true/true", changedAll, drawAll)
	}

	// 2. Cached glass card: child redrawView stays partial.
	markCached()
	w.redrawView(child)
	changed, drawn, changedAll, drawAll := w.frameDamage(client, false)
	if changedAll || drawAll || len(changed) == 0 || len(drawn) == 0 {
		t.Fatalf("cached glass child redrawView: changedAll=%v drawAll=%v changed=%v drawn=%v, want partial", changedAll, drawAll, changed, drawn)
	}
	if !card.glass.cached() {
		t.Error("child update unexpectedly invalidated glass cache")
	}

	// 3. Cached glass card: animated canvas redrawArea stays partial.
	markCached()
	w.redrawArea(canvasChild, rectF{4, 4, 24, 24})
	changed, drawn, changedAll, drawAll = w.frameDamage(client, false)
	if changedAll || drawAll || len(changed) == 0 || len(drawn) == 0 {
		t.Fatalf("cached glass child redrawArea: changedAll=%v drawAll=%v changed=%v drawn=%v, want partial", changedAll, drawAll, changed, drawn)
	}

	// 4. Cached glass card: removing a child inside the card stays partial.
	markCached()
	w.redrawView(child)
	child.detach()
	child.deleted = true
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if changedAll || drawAll {
		t.Fatalf("removing child inside cached glass: changedAll=%v drawAll=%v, want partial", changedAll, drawAll)
	}
	// Re-attach child for subsequent checks.
	child.deleted = false
	child.parent = card
	card.children = []*view{child, canvasChild}
	m.visit(root, identity, 0, 0, rectF{0, 0, 480, 220}, true, false)

	// 5. Window overlay (e.g. perf HUD) over cached glass stays partial.
	markCached()
	w.redrawOverlay(rectF{30, 30, 80, 60})
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if changedAll || drawAll {
		t.Fatalf("overlay over cached glass: changedAll=%v drawAll=%v, want partial", changedAll, drawAll)
	}

	// 6. Distant sibling outside card's blur margin stays partial.
	markCached()
	w.redrawView(farSibling)
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if changedAll || drawAll {
		t.Fatalf("distant sibling update: changedAll=%v drawAll=%v, want partial", changedAll, drawAll)
	}

	// 7. Sibling within card's blur margin invalidates glass and forces whole.
	markCached()
	w.redrawView(nearSibling)
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if !changedAll || !drawAll {
		t.Fatalf("near sibling within blur margin: changedAll=%v drawAll=%v, want whole", changedAll, drawAll)
	}
	if card.glass.cached() {
		t.Error("near sibling update did not invalidate glass cache")
	}

	// 8. Background behind card invalidates glass and forces whole.
	markCached()
	w.redrawView(wall)
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if !changedAll || !drawAll {
		t.Fatalf("background behind glass update: changedAll=%v drawAll=%v, want whole", changedAll, drawAll)
	}
	if card.glass.cached() {
		t.Error("background update did not invalidate glass cache")
	}

	// 9. Card itself changing invalidates glass and forces whole.
	markCached()
	w.redrawView(card)
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if !changedAll || !drawAll {
		t.Fatalf("glass view self update: changedAll=%v drawAll=%v, want whole", changedAll, drawAll)
	}
	if card.glass.cached() {
		t.Error("glass self update did not invalidate glass cache")
	}

	// 10. Reparenting a view from behind the card into the card invalidates glass.
	markCached()
	mover := &view{
		id: 8, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 60, Y: 60}, Size: driver.Size{Width: 20, Height: 20}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xffaa00)},
	}
	root.children = append(root.children, mover)
	w.views = append(w.views, mover)
	m.visit(root, identity, 0, 0, rectF{0, 0, 480, 220}, true, false)
	markCached()
	w.redrawView(mover)
	mover.detach()
	mover.parent = card
	card.children = append(card.children, mover)
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if !changedAll || !drawAll {
		t.Fatalf("reparent from behind glass into glass: changedAll=%v drawAll=%v, want whole", changedAll, drawAll)
	}

	// 11. Non-glass BackdropFilters: untouched stays partial, touched forces whole.
	blurCard := &view{
		id: 9, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 240, Y: 100}, Size: driver.Size{Width: 90, Height: 80}},
		style: driver.ViewStyle{
			Opacity: 1,
			Effects: &driver.Effects{BackdropFilters: []driver.Filter{{Kind: driver.FilterBlur, Amount: 6}}},
		},
	}
	blurChild := &view{
		id: 10, kind: driver.KindView, parent: blurCard,
		frame: driver.Bounds{Origin: driver.Point{X: 16, Y: 16}, Size: driver.Size{Width: 30, Height: 20}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xffffff)},
	}
	blurCard.children = []*view{blurChild}
	root.children = append(root.children, blurCard)
	w.views = append(w.views, blurCard, blurChild)
	m.visit(root, identity, 0, 0, rectF{0, 0, 480, 220}, true, false)
	markCached()
	w.redrawView(child) // inside card, well away from blurCard
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if changedAll || drawAll {
		t.Fatalf("update away from backdrop-blur card: changedAll=%v drawAll=%v, want partial", changedAll, drawAll)
	}
	markCached()
	w.redrawView(blurChild) // inside blurCard
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if !changedAll || !drawAll {
		t.Fatalf("update inside backdrop-blur card: changedAll=%v drawAll=%v, want whole", changedAll, drawAll)
	}

	// 12. Scroll view with EdgeEffect: update far from edge band stays partial,
	// update touching edge band forces whole.
	scroller := &view{
		id: 11, kind: driver.KindScroll, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 370, Y: 100}, Size: driver.Size{Width: 100, Height: 110}},
		style: driver.ViewStyle{Opacity: 1},
		scroll: driver.ScrollConfig{
			Edges: [4]driver.ScrollEdge{{Effect: driver.EdgeEffectHard, Extent: 20}},
		},
	}
	topItem := &view{
		id: 12, kind: driver.KindView, parent: scroller,
		frame: driver.Bounds{Origin: driver.Point{X: 10, Y: 4}, Size: driver.Size{Width: 40, Height: 12}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x112233)},
	}
	bottomItem := &view{
		id: 13, kind: driver.KindView, parent: scroller,
		frame: driver.Bounds{Origin: driver.Point{X: 10, Y: 80}, Size: driver.Size{Width: 40, Height: 12}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x334455)},
	}
	scroller.children = []*view{topItem, bottomItem}
	root.children = append(root.children, scroller)
	w.views = append(w.views, scroller, topItem, bottomItem)
	m.visit(root, identity, 0, 0, rectF{0, 0, 480, 220}, true, false)
	markCached()
	w.redrawView(bottomItem)
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if changedAll || drawAll {
		t.Fatalf("scroll child away from edge band: changedAll=%v drawAll=%v, want partial", changedAll, drawAll)
	}
	markCached()
	w.redrawView(topItem)
	_, _, changedAll, drawAll = w.frameDamage(client, false)
	if !changedAll || !drawAll {
		t.Fatalf("scroll child inside edge band: changedAll=%v drawAll=%v, want whole", changedAll, drawAll)
	}
}

// TestLiquidGlassPartialFramesMatchWhole draws a transparent tree with a
// Liquid Glass card over a contrasting wallpaper into a persistent
// premultiplied Direct2D target and verifies that partial redraws inside the
// glass view match a full-frame draw in both light and dark appearance (for
// GlassRegular and GlassClear, single-rect and multi-rect updates, repeated
// updates with changing sizes, rounded-clip ancestors, and backdrop updates).
func TestLiquidGlassPartialFramesMatchWhole(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	if glassShaders.program(g) == nil {
		t.Skip("glass shaders unavailable")
	}

	const width, height = 280, 180
	scale := float32(1)
	pw, ph := uint32(width), uint32(height)
	props := bitmapProperties1{
		format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied,
		dpiX: 96 * scale, dpiY: 96 * scale, options: d2dBitmapTarget,
	}
	makeTarget := func() *comObject {
		var bmp *comObject
		if failed(g.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&bmp)))) {
			t.Fatal("no premultiplied target bitmap")
		}
		return bmp
	}

	cases := []struct {
		name       string
		appearance driver.Appearance
		glass      driver.GlassEffect
		cardBg     driver.Color
		cardAlpha  float32
		clipParent bool
	}{
		{"light_regular", driver.AppearanceLight, driver.GlassRegular, driver.RGBA(0xffffff, 0.25), 1, false},
		{"dark_regular", driver.AppearanceDark, driver.GlassRegular, driver.RGBA(0x000000, 0.25), 1, false},
		{"light_clear", driver.AppearanceLight, driver.GlassClear, driver.RGBA(0xffffff, 0.15), 1, false},
		{"dark_clipped_parent", driver.AppearanceDark, driver.GlassRegular, driver.RGBA(0x000000, 0.25), 1, true},
		{"light_translucent_card", driver.AppearanceLight, driver.GlassRegular, driver.RGBA(0xffffff, 0.25), 0.85, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			persist := makeTarget()
			defer persist.release()
			reference := makeTarget()
			defer reference.release()

			w := &window{
				scale:        float64(scale),
				animator:     driver.NewAnimator(nil),
				transparent:  true,
				baseComposed: true,
				appearance:   tc.appearance,
			}
			rootStyle := driver.ViewStyle{Opacity: 1}
			if tc.clipParent {
				rootStyle.Clip = true
				rootStyle.CornerRadius = 20
			}
			root := &view{
				id: 1, kind: driver.KindView,
				frame: driver.Bounds{Size: driver.Size{Width: width, Height: height}},
				style: rootStyle,
			}
			// Contrasting wallpaper bands behind the glass card.
			wallA := &view{
				id: 2, kind: driver.KindView, parent: root,
				frame: driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: width, Height: height / 2}},
				style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x3a6ea5)},
			}
			wallB := &view{
				id: 3, kind: driver.KindView, parent: root,
				frame: driver.Bounds{Origin: driver.Point{X: 0, Y: height / 2}, Size: driver.Size{Width: width, Height: height / 2}},
				style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x8a5a44)},
			}
			card := &view{
				id: 4, kind: driver.KindView, parent: root,
				frame: driver.Bounds{Origin: driver.Point{X: 16, Y: 16}, Size: driver.Size{Width: 248, Height: 148}},
				style: driver.ViewStyle{
					Opacity:      tc.cardAlpha,
					Glass:        tc.glass,
					Background:   tc.cardBg,
					CornerRadius: 16,
				},
			}
			badge := &view{
				id: 5, kind: driver.KindView, parent: card,
				frame: driver.Bounds{Origin: driver.Point{X: 20, Y: 24}, Size: driver.Size{Width: 44, Height: 24}},
				style: driver.ViewStyle{Opacity: 1, Background: driver.RGBA(0x2288dd, 0.35), CornerRadius: 6},
			}
			chart := &view{
				id: 6, kind: driver.KindView, parent: card,
				frame: driver.Bounds{Origin: driver.Point{X: 120, Y: 64}, Size: driver.Size{Width: 96, Height: 56}},
				style: driver.ViewStyle{Opacity: 1, Background: driver.RGBA(0x33aa66, 0.35), CornerRadius: 6},
			}
			card.children = []*view{badge, chart}
			root.children = []*view{wallA, wallB, card}
			w.root = root.id
			w.views = []*view{nil, root, wallA, wallB, card, badge, chart}
			defer card.glass.release()

			client := rect{0, 0, int32(pw), int32(ph)}
			render := func(target *comObject, areas []rect) []byte {
				t.Helper()
				g.dc.call(dcSetTarget, target.ptr())
				g.dc.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
				g.dc.call(rtBeginDraw)
				p := newPainter(w, g)
				p.targetWidth, p.targetHeight, p.targetAlpha = pw, ph, true
				clear := colorF{}
				if areas == nil {
					p.setTransform(identity)
					g.dc.call(rtClear, uintptr(unsafe.Pointer(&clear)))
				} else {
					p.pushAreas(areas, clear)
				}
				p.draw(root, identity, 0, 0)
				p.release()
				if hr := g.dc.call(rtEndDraw, 0, 0); failed(hr) {
					t.Fatal(hresultError("EndDraw", hr))
				}
				g.dc.call(dcSetTarget, 0)
				return bitmapPixels(g.dc, target, pw, ph, scale)
			}
			compare := func(label string, got, want []byte) {
				t.Helper()
				diff, maxDiff := 0, 0
				for i := 0; i < len(got); i += 4 {
					pxDiff := 0
					for ch := range 4 {
						d := int(got[i+ch]) - int(want[i+ch])
						if d < 0 {
							d = -d
						}
						if d > pxDiff {
							pxDiff = d
						}
					}
					if pxDiff > 2 {
						diff++
						if pxDiff > maxDiff {
							maxDiff = pxDiff
						}
					}
				}
				if diff > 0 {
					t.Errorf("%s: %d pixels differ from whole frame (max channel diff %d)", label, diff, maxDiff)
				}
			}

			// Initial whole frame populates persist and card.glass.
			w.frameDamage(client, true)
			render(persist, nil)
			w.damage.lastWhole = false
			w.damage.last = nil

			// Step 1: 10 repeated single-rect partial redraws of badge (changing
			// width & color each time to catch any drift across overlapping rects).
			for i := range 10 {
				w.redrawView(badge)
				badge.frame.Size.Width = driver.Points(36 + 6*(i%4))
				badge.style.Background = driver.RGBA(0x2288dd, 0.20+0.05*float32(i%4))
				_, drawn, changedAll, drawAll := w.frameDamage(client, false)
				if changedAll || drawAll || len(drawn) == 0 {
					t.Fatalf("repeat %d: expected partial frame, got changedAll=%v drawAll=%v drawn=%v", i, changedAll, drawAll, drawn)
				}
				got := render(persist, drawn)
				want := render(reference, nil)
				compare(fmt.Sprintf("repeat %d single-rect inside glass", i), got, want)
			}

			// Step 2: multi-rect partial redraws (badge + chart together).
			for i := range 4 {
				w.redrawView(badge)
				w.redrawView(chart)
				badge.style.Background = driver.RGBA(0xdd6622, 0.25+0.05*float32(i%3))
				chart.style.Background = driver.RGBA(0x33aa66, 0.25+0.05*float32(i%3))
				_, drawn, changedAll, drawAll := w.frameDamage(client, false)
				if changedAll || drawAll || len(drawn) < 2 {
					t.Fatalf("multi %d: expected multi-rect partial frame, got changedAll=%v drawAll=%v drawn=%v", i, changedAll, drawAll, drawn)
				}
				got := render(persist, drawn)
				want := render(reference, nil)
				compare(fmt.Sprintf("multi %d inside glass", i), got, want)
			}

			// Step 3: backdrop behind card changes -> frameDamage must promote
			// to a whole frame and recompute card.glass cleanly.
			w.redrawView(wallA)
			wallA.style.Background = driver.RGB(0xb84a62)
			_, _, changedAll, drawAll := w.frameDamage(client, false)
			if !changedAll || !drawAll {
				t.Fatalf("backdrop change behind glass: changedAll=%v drawAll=%v, want true/true", changedAll, drawAll)
			}
			got := render(persist, nil)
			want := render(reference, nil)
			compare("backdrop change behind glass", got, want)

			// Subsequent partial frame inside card uses the refreshed glass cache.
			w.damage.lastWhole = false
			w.damage.last = nil
			w.redrawView(badge)
			badge.style.Background = driver.RGBA(0x2288dd, 0.4)
			_, drawn, changedAll, drawAll := w.frameDamage(client, false)
			if changedAll || drawAll || len(drawn) == 0 {
				t.Fatalf("post-backdrop partial: changedAll=%v drawAll=%v drawn=%v, want partial", changedAll, drawAll, drawn)
			}
			got = render(persist, drawn)
			want = render(reference, nil)
			compare("post-backdrop partial inside glass", got, want)
		})
	}
}

// TestLiquidGlassLivePartialFrames opens a real transparent panel on Windows
// (mirroring Shelly's system widget: wallpaper backdrop, GlassRegular card with
// translucent background, and updating core.Text and core.Canvas children) in
// both light and dark appearance, and verifies that partial redraws stay
// partial via Present1, never drift across repeated updates, and match a full
// redraw pixel-for-pixel.
func TestLiquidGlassLivePartialFrames(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !compositionAvailable() {
		t.Skip("DirectComposition is unavailable")
	}
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	if glassShaders.program(g) == nil {
		t.Skip("glass shaders unavailable")
	}

	const panelW, panelH = 360, 180
	buildTree := func(step, wallStep *core.Signal[int], cardBg driver.Color, textColor driver.Color) core.Node {
		return core.View{
			Style: core.Style{Width: driver.Pt(panelW), Height: driver.Pt(panelH)},
			Children: []core.Node{
				// Wallpaper-like backdrop behind the glass cards.
				core.View{StyleFunc: func() core.Style {
					c := driver.RGB(0x3a6ea5)
					if wallStep.Get()%2 == 1 {
						c = driver.RGB(0x9a4c6e)
					}
					return core.Style{
						Position: core.Absolute, Left: driver.Pt(0), Top: driver.Pt(0),
						Width: driver.Pt(panelW), Height: driver.Pt(panelH / 2),
						Background: c,
					}
				}},
				core.View{Style: core.Style{
					Position: core.Absolute, Left: driver.Pt(0), Top: driver.Pt(panelH / 2),
					Width: driver.Pt(panelW), Height: driver.Pt(panelH / 2),
					Background: driver.RGB(0x7c5a43),
				}},
				// Updating Liquid Glass card on the left.
				core.View{
					Style: core.Style{
						Position: core.Absolute, Left: driver.Pt(12), Top: driver.Pt(12),
						Width: driver.Pt(210), Height: driver.Pt(156),
						GlassEffect:  core.GlassRegular,
						Background:   cardBg,
						CornerRadius: 16,
					},
					Children: []core.Node{
						core.Text{
							ContentFunc: func() string { return fmt.Sprintf("%d%%", 12+step.Get()*11) },
							Style: core.Style{
								Position: core.Absolute, Left: driver.Pt(16), Top: driver.Pt(16),
								FontSize: 18, Color: textColor,
							},
						},
						core.Canvas{
							Style: core.Style{
								Position: core.Absolute, Left: driver.Pt(130), Top: driver.Pt(14),
								Width: driver.Pt(44), Height: driver.Pt(44),
							},
							Draw: func(d *core.Drawing, size core.Size) {
								frac := float64(25+step.Get()*10) / 100
								cx, cy, r := float32(size.Width)/2, float32(size.Height)/2, float32(16)
								d.SetStrokeColor(driver.RGBA(0x888888, 0.35)).SetLineWidth(4).
									BeginPath().Arc(cx, cy, r, 0, 2*math.Pi, false).Stroke()
								d.SetStrokeColor(driver.RGB(0x2288ee)).SetLineWidth(4).
									BeginPath().Arc(cx, cy, r, -math.Pi/2, float32(-math.Pi/2+2*math.Pi*frac), false).Stroke()
							},
						},
						core.Canvas{
							Style: core.Style{
								Position: core.Absolute, Left: driver.Pt(16), Top: driver.Pt(78),
								Width: driver.Pt(178), Height: driver.Pt(60),
							},
							Draw: func(d *core.Drawing, size core.Size) {
								n := step.Get()
								d.SetStrokeColor(driver.RGB(0x22aa66)).SetLineWidth(2).BeginPath().MoveTo(0, 35)
								for i := 0; i <= 16; i++ {
									y := float32(30) + float32(((i*9+n*17)%24)-12)
									d.LineTo(float32(i)*float32(size.Width)/16, y)
								}
								d.Stroke()
							},
						},
					},
				},
				// Static glass card on the right (reference card that does not update).
				core.View{
					Style: core.Style{
						Position: core.Absolute, Left: driver.Pt(256), Top: driver.Pt(12),
						Width: driver.Pt(92), Height: driver.Pt(156),
						GlassEffect:  core.GlassRegular,
						Background:   cardBg,
						CornerRadius: 16,
					},
				},
			},
		}
	}

	appearances := []struct {
		name       string
		appearance driver.Appearance
		cardBg     driver.Color
		textColor  driver.Color
	}{
		{"light", driver.AppearanceLight, driver.RGBA(0xffffff, 0.25), driver.RGB(0x111111)},
		{"dark", driver.AppearanceDark, driver.RGBA(0x000000, 0.25), driver.RGB(0xf5f5f5)},
	}

	for _, tc := range appearances {
		t.Run(tc.name, func(t *testing.T) {
			type ctrl struct {
				panel   *core.Window
				scope   *core.Scope
				setStep func(int)
				setWall func(int)
			}
			ready := make(chan ctrl, 1)
			app := core.AppRoot(func(cx *core.Scope) {
				cx.SetShutdownMode(core.ShutdownOnExplicit)
				step, wallStep := core.NewSignal(cx, 0), core.NewSignal(cx, 0)
				p := cx.OpenPanel(core.PanelOptions{
					Width:       panelW,
					Height:      panelH,
					Transparent: true,
					NoActivate:  true,
				}, func(*core.Scope) core.Node {
					return buildTree(step, wallStep, tc.cardBg, tc.textColor)
				})
				ready <- ctrl{
					panel:   p,
					scope:   cx,
					setStep: func(n int) { cx.Post(func() { step.Set(n) }) },
					setWall: func(n int) { cx.Post(func() { wallStep.Set(n) }) },
				}
			})
			root := startAppWith(t, app, Options{Title: "nsgo-native-glass-panel-host-" + tc.name, Width: 100, Height: 80, Hidden: true})
			var c ctrl
			select {
			case c = <-ready:
			case <-time.After(5 * time.Second):
				t.Fatal("the glass panel host did not start")
			}
			defer c.scope.Post(c.panel.Close)

			var panel *window
			for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
				onMain(t, root, func(own *window) {
					for _, w := range windows {
						if w.hostWindow == own && w.kind == driver.SurfacePanel && w.root != 0 && !w.destroying {
							panel = w
						}
					}
				})
				if panel != nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("the transparent glass panel did not mount")
				}
			}

			readSwap := func() ([]byte, uint32, uint32) {
				t.Helper()
				var pix []byte
				var sw, sh uint32
				onMain(t, root, func(*window) {
					if panel.swap != nil && panel.swap.target != nil {
						if dev, err := devices(); err == nil {
							sw, sh = panel.swap.width, panel.swap.height
							pix = bitmapPixels(dev.dc, panel.swap.target, sw, sh, float32(panel.scale))
						}
					}
				})
				if len(pix) != int(sw*sh*4) || sw == 0 || sh == 0 {
					t.Fatalf("could not read swap chain pixels (%dx%d, got %d bytes)", sw, sh, len(pix))
				}
				return pix, sw, sh
			}
			curBatch := func() uint64 {
				var b uint64
				onMain(t, root, func(*window) { b = panel.batch })
				return b
			}
			waitFrame := func(minBatch uint64) {
				t.Helper()
				deadline := time.Now().Add(5 * time.Second)
				for {
					var done bool
					onMain(t, root, func(*window) {
						if panel.batch >= minBatch {
							panel.frame()
							done = true
						}
					})
					if done {
						return
					}
					if time.Now().After(deadline) {
						t.Fatalf("timed out waiting for batch %d", minBatch)
					}
					time.Sleep(10 * time.Millisecond)
				}
			}

			waitFrame(1)
			onMain(t, root, func(*window) {
				panel.setAppearance(tc.appearance)
				panel.redrawAll()
				panel.frame()
				panel.redrawAll()
				panel.frame()
			})

			// Drive repeated updates inside the glass card. The first step
			// consumes the post-whole drawAll frame, and steps 2..6 run pure
			// partial frames reusing the cached glass texture.
			for n := 1; n <= 6; n++ {
				b := curBatch()
				c.setStep(n)
				waitFrame(b + 1)
				if n >= 2 {
					var lastWhole, usedPresent1 bool
					var rectCount int
					onMain(t, root, func(*window) {
						lastWhole = panel.damage.lastWhole
						usedPresent1 = panel.swap.usedPresent1
						rectCount = len(panel.damage.last)
					})
					if lastWhole || rectCount == 0 {
						t.Errorf("step %d: expected partial frame inside glass, got lastWhole=%v rects=%d", n, lastWhole, rectCount)
					}
					if !usedPresent1 {
						t.Errorf("step %d: expected Present1 for partial frame inside glass", n)
					}
				}
			}

			// Step 7 renders via partial frame into the front buffer; step 8
			// then flips step 7's partial frame back to GetBuffer(0) so
			// readSwap captures step 7's exact partially-redrawn pixels.
			b := curBatch()
			c.setStep(7)
			waitFrame(b + 1)
			b = curBatch()
			c.setStep(8)
			waitFrame(b + 1)
			partialStep7, sw, sh := readSwap()

			b = curBatch()
			c.setStep(7)
			waitFrame(b + 1)
			onMain(t, root, func(*window) {
				panel.redrawAll()
				panel.frame()
				panel.redrawAll()
				panel.frame()
			})
			wholeStep7, _, _ := readSwap()

			differ, maxDiff := 0, 0
			for y := range int(sh) {
				for x := range int(sw) {
					i := (y*int(sw) + x) * 4
					pxDiff := 0
					for ch := range 4 {
						d := int(partialStep7[i+ch]) - int(wholeStep7[i+ch])
						if d < 0 {
							d = -d
						}
						if d > pxDiff {
							pxDiff = d
						}
					}
					if pxDiff > 2 {
						differ++
						if pxDiff > maxDiff {
							maxDiff = pxDiff
						}
					}
				}
			}
			if differ > 0 {
				t.Errorf("%s: %d pixels of partial redraw inside glass differ from whole frame (max channel diff %d)", tc.name, differ, maxDiff)
			}

			// Now change the backdrop behind the glass card and verify it
			// recomputes cleanly and matches a forced whole frame.
			b = curBatch()
			c.setWall(1)
			waitFrame(b + 1)
			var wallWhole bool
			onMain(t, root, func(*window) { wallWhole = panel.damage.lastWhole })
			if !wallWhole {
				t.Errorf("%s: backdrop change behind glass did not trigger whole frame", tc.name)
			}
		})
	}
}
