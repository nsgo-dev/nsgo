//go:build linux && !android

package linux

import (
	"math"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// renderNodePixels draws a GskRenderNode into a fresh Cairo ARGB32 surface and
// returns its bytes copy (BGRA premultiplied) and stride.
func renderNodePixels(t *testing.T, node uintptr, width, height int) ([]byte, int) {
	t.Helper()
	surface := cairoImageSurfaceCreate(0, int32(width), int32(height))
	defer cairoSurfaceDestroy(surface)
	cr := cairoCreate(surface)
	defer cairoDestroy(cr)
	if node != 0 {
		gskRenderNodeDraw(node, cr)
	}
	cairoSurfaceFlush(surface)
	data, stride := cairoImageSurfaceGetData(surface), int(cairoImageSurfaceGetStride(surface))
	out := make([]byte, stride*height)
	for y := range height {
		for x := range width {
			p := pixelAt(data, stride, x, y)
			off := y*stride + x*4
			copy(out[off:off+4], p[:])
		}
	}
	return out, stride
}

// TestDirectTextNodeMatchesPangoLayoutPixels verifies that buildDirectNode
// (engine-shaped runs via gsk_text_node_new) renders the same glyphs, colors,
// alignment, ellipsis, attachments and custom decorations as buildLayoutNode
// (main-thread PangoLayout via gtk_snapshot_append_layout).
func TestDirectTextNodeMatchesPangoLayoutPixels(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	defer w.releaseTextContexts()

	centerStyle := textStyle
	centerStyle.Align = driver.TextAlignCenter
	endStyle := textStyle
	endStyle.Align = driver.TextAlignEnd
	decoStyle := textStyle
	decoStyle.Decoration = driver.TextDecorationUnderline
	decoStyle.DecorationColor = driver.RGB(0xff0000)
	decoStyle.DecorationThickness = 2
	decoStyle.UnderlineOffset = driver.Pt(4)

	placeholder := string(driver.AttachmentRune)
	cases := []struct {
		name  string
		text  driver.AttributedText
		width driver.Points
	}{
		{
			name:  "plain-ascii",
			text:  driver.AttributedText{Text: "1810.HK -9.27%", Style: textStyle},
			width: driver.Auto,
		},
		{
			name: "multi-span-colors",
			text: driver.AttributedText{
				Text:  "Red Green Blue",
				Style: textStyle,
				Spans: []driver.TextSpan{
					{Start: 0, End: 3, Style: driver.TextStyle{Font: textStyle.Font, Color: driver.RGB(0xcc0000)}},
					{Start: 4, End: 9, Style: driver.TextStyle{Font: textStyle.Font, Color: driver.RGB(0x008800)}},
					{Start: 10, End: 14, Style: driver.TextStyle{Font: textStyle.Font, Color: driver.RGB(0x0000cc)}},
				},
			},
			width: driver.Auto,
		},
		{
			name:  "multiline-centered",
			text:  driver.AttributedText{Text: "First line\nSecond longer line", Style: centerStyle},
			width: 220,
		},
		{
			name:  "end-aligned",
			text:  driver.AttributedText{Text: "42,180.50", Style: endStyle},
			width: 180,
		},
		{
			name:  "bidi-mixed",
			text:  driver.AttributedText{Text: "ab אבג cd", Style: textStyle},
			width: 200,
		},
		{
			name:  "tail-ellipsis",
			text:  driver.AttributedText{Text: "Lorem ipsum dolor sit amet, consectetur adipiscing elit", Style: textStyle, MaxLines: 1, Ellipsize: driver.EllipsizeTail},
			width: 120,
		},
		{
			name: "attachment-gap",
			text: driver.AttributedText{
				Text:        "ab " + placeholder + " cd",
				Style:       textStyle,
				Attachments: []driver.TextAttachment{{Offset: 3, Size: driver.Size{Width: 24, Height: 16}}},
			},
			width: driver.Auto,
		},
		{
			name:  "custom-decoration",
			text:  driver.AttributedText{Text: "Underline", Style: decoStyle},
			width: driver.Auto,
		},
		{
			name:  "color-emoji",
			text:  driver.AttributedText{Text: "Hi 🙌 🚀", Style: textStyle},
			width: driver.Auto,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := layoutText(t, w, &tc.text, tc.width)
			defer l.Release()
			if !l.runsBuilt {
				t.Fatalf("placeRuns did not populate shaped runs for %s", tc.name)
			}
			// 1. At Pango-unit resolution (scale=pangoScale), direct shaped runs
			// must match PangoLayout pixel-for-pixel (proving glyph IDs, runs,
			// reflow, colors, alignment, ellipsis, attachments and decorations).
			direct, ok := l.buildDirectNode(4, 4, pangoScale)
			if !ok {
				t.Fatalf("buildDirectNode fell back for %s", tc.name)
			}
			if direct != 0 {
				defer gskRenderNodeUnref(direct)
			}
			fallback := l.buildLayoutNode(4, 4)
			if fallback != 0 {
				defer gskRenderNodeUnref(fallback)
			}
			wPx := int(math.Ceil(float64(l.width))) + 24
			hPx := int(math.Ceil(float64(l.height))) + 24
			got, _ := renderNodePixels(t, direct, wPx, hPx)
			want, _ := renderNodePixels(t, fallback, wPx, hPx)

			inked := 0
			mismatched := 0
			for i := 0; i < len(got); i += 4 {
				if want[i+3] > 0x40 {
					inked++
				}
				diff := max(
					absInt(int(got[i])-int(want[i])),
					absInt(int(got[i+1])-int(want[i+1])),
					absInt(int(got[i+2])-int(want[i+2])),
					absInt(int(got[i+3])-int(want[i+3])),
				)
				if diff > 4 {
					mismatched++
				}
			}
			if inked == 0 {
				t.Fatalf("%s: reference layout drew zero inked pixels", tc.name)
			}
			if mismatched > max(4, inked/50) {
				t.Fatalf("%s: %d mismatched pixels out of %d inked pixels", tc.name, mismatched, inked)
			}

			// 2. At display scale=1, glyphs snap to whole device pixels while
			// preserving total alpha/color coverage and vertical row alignment.
			snapped, ok := l.buildDirectNode(4, 4, 1)
			if !ok {
				t.Fatalf("snapped buildDirectNode fell back for %s", tc.name)
			}
			if snapped != 0 {
				defer gskRenderNodeUnref(snapped)
			}
			gotSnapped, _ := renderNodePixels(t, snapped, wPx, hPx)
			var wantAlpha, snappedAlpha int64
			for i := 0; i < len(gotSnapped); i += 4 {
				wantAlpha += int64(want[i+3])
				snappedAlpha += int64(gotSnapped[i+3])
			}
			if snappedAlpha == 0 || math.Abs(float64(snappedAlpha-wantAlpha))/float64(wantAlpha) > 0.12 {
				t.Fatalf("%s: snapped alpha mass=%d want=%d", tc.name, snappedAlpha, wantAlpha)
			}
		})
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestTextNodeCacheReuseAndInvalidation checks that textLayout reuses its
// cached GskRenderNode across snapshots at the same origin, rebuilds when the
// origin changes, and releases both node and PangoLayout cleanly.
func TestTextNodeCacheReuseAndInvalidation(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	defer w.releaseTextContexts()

	l := layoutText(t, w, &driver.AttributedText{Text: "Cached glyphs", Style: textStyle}, driver.Auto)
	snap1 := gtkSnapshotNew()
	l.snapshot(snap1, 2, 3, 1)
	if n := gtkSnapshotFreeToNode(snap1); n != 0 {
		gskRenderNodeUnref(n)
	}
	if !l.nodeReady || l.node == 0 {
		t.Fatalf("expected cached node after first snapshot, got ready=%v node=%x", l.nodeReady, l.node)
	}
	if l.layout != 0 {
		t.Fatalf("direct text path unexpectedly created main-thread PangoLayout %x", l.layout)
	}
	first := l.node

	snap2 := gtkSnapshotNew()
	l.snapshot(snap2, 2, 3, 1)
	if n := gtkSnapshotFreeToNode(snap2); n != 0 {
		gskRenderNodeUnref(n)
	}
	if l.node != first {
		t.Fatalf("cached node rebuilt on identical origin: got %x, want %x", l.node, first)
	}

	snap3 := gtkSnapshotNew()
	l.snapshot(snap3, 14, 9, 1)
	if n := gtkSnapshotFreeToNode(snap3); n != 0 {
		gskRenderNodeUnref(n)
	}
	if !l.nodeReady || l.node == 0 || l.nodeX != 14 || l.nodeY != 9 {
		t.Fatalf("origin change did not update cached node: ready=%v node=%x pos=(%v,%v)", l.nodeReady, l.node, l.nodeX, l.nodeY)
	}

	snapScale := gtkSnapshotNew()
	l.snapshot(snapScale, 14, 9, 2)
	if n := gtkSnapshotFreeToNode(snapScale); n != 0 {
		gskRenderNodeUnref(n)
	}
	if !l.nodeReady || l.node == 0 || l.nodeScale != 2 {
		t.Fatalf("scale change did not update cached node: ready=%v node=%x scale=%v", l.nodeReady, l.node, l.nodeScale)
	}

	l.Release()
	if l.node != 0 || l.nodeReady || l.layout != 0 {
		t.Fatalf("Release left live state: node=%x ready=%v layout=%x", l.node, l.nodeReady, l.layout)
	}

	// Clearing the main-thread font cache reloads fonts cleanly on next draw.
	clearMainFonts()
	if len(mainFonts.fonts) != 0 || mainFonts.context != 0 {
		t.Fatal("clearMainFonts did not reset cache")
	}
	l2 := layoutText(t, w, &driver.AttributedText{Text: "After clear", Style: textStyle}, driver.Auto)
	defer l2.Release()
	if node, ok := l2.buildDirectNode(0, 0, 1); !ok || node == 0 {
		t.Fatalf("buildDirectNode after clearMainFonts failed: ok=%v node=%x", ok, node)
	} else {
		gskRenderNodeUnref(node)
	}
}

// TestContinuousPathCacheAndRectClipPixels verifies that continuous-corner
// GskPath caching reuses handles and that axis-aligned (0-radius) and rounded
// clips both clip pixels cleanly.
func TestContinuousPathCacheAndRectClipPixels(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	defer continuousPaths.clear(gskPathUnref)

	s := driver.DefaultViewStyle
	s.CornerRadius = 10
	s.ContinuousCorners = true
	sh := newShape(&s, 80, 40)
	p1 := sh.cachedPath(0)
	p2 := sh.cachedPath(0)
	if p1 == 0 || p1 != p2 {
		t.Fatalf("continuous path cache miss: p1=%x p2=%x", p1, p2)
	}

	// Zero-radius shape uses fast axis-aligned gtkSnapshotPushClip.
	plain := driver.DefaultViewStyle
	plain.Clip = true
	shRect := newShape(&plain, 20, 20)
	snap := gtkSnapshotNew()
	shRect.pushClip(snap)
	red := rgba(driver.RGB(0xff0000))
	big := grapheneRect{0, 0, 40, 40}
	gtkSnapshotAppendColor(snap, &red, &big)
	gtkSnapshotPop(snap)
	node := gtkSnapshotFreeToNode(snap)
	defer gskRenderNodeUnref(node)
	pix, stride := renderNodePixels(t, node, 40, 40)
	in := pix[10*stride+10*4 : 10*stride+10*4+4]
	out := pix[30*stride+30*4 : 30*stride+30*4+4]
	if in[2] != 0xff || in[3] != 0xff {
		t.Fatalf("inside rect clip = %v, want opaque red", in)
	}
	if out[3] != 0 {
		t.Fatalf("outside rect clip = %v, want transparent", out)
	}
}

// TestPerfHUDCachesRenderNode checks that the Linux perf HUD caches its
// GskRenderNode between 500 ms refreshes and releases it on stopPerf.
func TestPerfHUDCachesRenderNode(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{primary: true}
	h := &hud{
		monitor: engine.NewPerfMonitor(),
		text:    "FPS 60\nMAIN 1.2 ms",
		done:    make(chan struct{}),
		owner:   w,
	}
	w.hud = h
	stopped := false
	defer func() {
		if !stopped {
			w.stopPerf()
		}
	}()

	snap1 := gtkSnapshotNew()
	w.snapshotPerf(snap1, 400)
	if n := gtkSnapshotFreeToNode(snap1); n != 0 {
		gskRenderNodeUnref(n)
	}
	first := w.hud.node
	if first == 0 {
		t.Fatal("snapshotPerf did not cache HUD render node")
	}

	snap2 := gtkSnapshotNew()
	w.snapshotPerf(snap2, 400)
	if n := gtkSnapshotFreeToNode(snap2); n != 0 {
		gskRenderNodeUnref(n)
	}
	if w.hud.node != first {
		t.Fatalf("HUD node rebuilt unchanged: got %x, want %x", w.hud.node, first)
	}

	// Width change invalidates and rebuilds cached HUD node.
	snap3 := gtkSnapshotNew()
	w.snapshotPerf(snap3, 520)
	if n := gtkSnapshotFreeToNode(snap3); n != 0 {
		gskRenderNodeUnref(n)
	}
	if w.hud.node == 0 || w.hud.nodeWidth != 520 {
		t.Fatalf("HUD node did not update for width 520: node=%x width=%v", w.hud.node, w.hud.nodeWidth)
	}
	// The panel's node covers the panel alone at the top right, not the
	// window's width: a software renderer composites a Cairo node's whole
	// bounds every frame.
	var getBounds func(uintptr, *grapheneRect)
	purego.RegisterLibFunc(&getBounds, gtkLib, "gsk_render_node_get_bounds")
	var b grapheneRect
	getBounds(w.hud.node, &b)
	if b.w > float32(engine.PerfWidth)+1 || b.x+b.w > 520-float32(engine.PerfMargin)+0.5 || b.x+b.w < 520-float32(engine.PerfMargin)-0.5 || b.y != float32(engine.PerfMargin) {
		t.Fatalf("HUD node bounds %+v, want a panel at most %v wide at the top right of 520", b, engine.PerfWidth)
	}

	w.stopPerf()
	stopped = true
	if h.node != 0 {
		t.Fatalf("stopPerf leaked HUD node %x", h.node)
	}
}

// TestPerfHUDAdoptionLifecycle checks that adopting a hidden primary's HUD
// transfers drawing ownership to the child, detaches cleanly when the child
// closes without stopping sampling, allows re-adoption, and stops sampling
// when the primary closes.
func TestPerfHUDAdoptionLifecycle(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	primary := &window{primary: true}
	h := &hud{
		monitor: engine.NewPerfMonitor(),
		text:    "FPS 60\nMAIN 1.2 ms",
		done:    make(chan struct{}),
		owner:   primary,
	}
	primary.hud = h

	// Cache a node on primary first so adoptPerf must release it.
	snap := gtkSnapshotNew()
	primary.snapshotPerf(snap, 400)
	if n := gtkSnapshotFreeToNode(snap); n != 0 {
		gskRenderNodeUnref(n)
	}
	if h.node == 0 {
		t.Fatal("primary snapshotPerf did not cache HUD render node")
	}

	child := &window{}
	child.adoptPerf(primary)
	if h.owner != child || child.hud != h || h.node != 0 {
		t.Fatalf("adoptPerf left unexpected state: owner=%p child=%p child.hud=%p node=%x", h.owner, child, child.hud, h.node)
	}

	// Primary no longer owns the HUD and must not rebuild its node.
	snap = gtkSnapshotNew()
	primary.snapshotPerf(snap, 400)
	if n := gtkSnapshotFreeToNode(snap); n != 0 {
		gskRenderNodeUnref(n)
	}
	if h.node != 0 {
		t.Fatalf("non-owner primary built HUD node %x", h.node)
	}

	// Child owns the HUD and builds its cached node.
	snap = gtkSnapshotNew()
	child.snapshotPerf(snap, 400)
	if n := gtkSnapshotFreeToNode(snap); n != 0 {
		gskRenderNodeUnref(n)
	}
	if h.node == 0 {
		t.Fatal("child snapshotPerf did not cache HUD render node")
	}

	// Closing child drops the node and clears ownership without closing done.
	child.stopPerf()
	if h.node != 0 || h.owner != nil || child.hud != nil {
		t.Fatalf("child stopPerf left live state: node=%x owner=%p child.hud=%p", h.node, h.owner, child.hud)
	}
	select {
	case <-h.done:
		t.Fatal("child stopPerf closed sampling channel")
	default:
	}
	// update with nil owner must be a safe no-op.
	h.update()

	// Re-adopting into a second child and closing primary first must close done
	// once and still let the child release its node cleanly.
	child2 := &window{}
	child2.adoptPerf(primary)
	snap = gtkSnapshotNew()
	child2.snapshotPerf(snap, 400)
	if n := gtkSnapshotFreeToNode(snap); n != 0 {
		gskRenderNodeUnref(n)
	}
	if h.node == 0 {
		t.Fatal("child2 snapshotPerf did not cache HUD render node")
	}

	primary.stopPerf()
	select {
	case <-h.done:
	default:
		t.Fatal("primary stopPerf did not close sampling channel")
	}
	if primary.hud != nil {
		t.Fatal("primary stopPerf did not clear primary.hud")
	}
	child2.stopPerf()
	if h.node != 0 || h.owner != nil || child2.hud != nil {
		t.Fatalf("child2 stopPerf left live state: node=%x owner=%p child2.hud=%p", h.node, h.owner, child2.hud)
	}
}

// TestPerfHUDHiddenPrimaryAdoptsMainWindow verifies that an app whose primary
// window is hidden adopts the performance HUD onto the main window opened by
// SetMainView.
func TestPerfHUDHiddenPrimaryAdoptsMainWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetMainView(func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(120)}}
		})
	})
	w := startTestWindow(t, app, Options{Title: "nsgo-perf-hidden-primary", Width: 200, Height: 120, Hidden: true, Perf: true})
	defer w.onLoop(t, w.close)
	var mainWin *window
	for deadline := time.Now().Add(10 * time.Second); mainWin == nil; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the main window did not open")
		}
		w.onLoop(t, func() {
			windowHandles.Range(func(_, v any) bool {
				if o := v.(*window); o.opener == w && o.win != 0 && o.kind == driver.SurfaceWindow {
					mainWin = o
				}
				return mainWin == nil
			})
		})
	}
	w.onLoop(t, func() {
		if w.hud == nil {
			t.Fatal("hidden primary has no perf HUD")
		}
		if mainWin.hud != w.hud {
			t.Fatalf("main window did not share primary perf HUD: got %p, want %p", mainWin.hud, w.hud)
		}
		if w.hud.owner != mainWin {
			t.Fatalf("perf HUD owner = %p, want main window %p", w.hud.owner, mainWin)
		}
	})
}

// TestPerfStandalonePangoTextWork verifies on a real windowed GTK surface that
// off-thread Pango measure/layout work attributes GTK execution time to the
// window's PerfMonitor without marking a frame dirty on its own, and that
// preparedText.Measure cache hits add zero work.
func TestPerfStandalonePangoTextWork(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	app := func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(240)}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-perf-standalone-text", Width: 320, Height: 240, Perf: true})
	w.engine.Sync()

	const period = time.Second / 60
	m := engine.NewPerfMonitor()
	now := time.Now()
	m.Vsync(now, period)
	m.Mark("standalone-pango")

	var prevWork *perfWork
	w.onLoop(t, func() {
		if w.hud == nil {
			t.Fatal("window started with Perf:true has nil hud")
		}
		prevWork = w.textGate.perfWork()
		if prevWork != w.hud.tracker() {
			t.Fatalf("textGate.perfWork = %p, want hud tracker %p", prevWork, w.hud.tracker())
		}
		// Route only w.textGate's Pango ops to m so live window batches/ticks
		// keep recording on w.hud without racing with the Vsync checks below.
		w.textGate.setPerfWork(&perfWork{monitor: m})
	})
	defer w.onLoop(t, func() {
		w.textGate.setPerfWork(prevWork)
	})

	// 1. Standalone measure + layout without dirty work must NOT present a frame.
	p1 := w.Prepare(&driver.AttributedText{
		Text:  "Standalone GTK Pango measurement and layout accounting check.",
		Style: textStyle,
	})
	defer p1.Release()
	s1 := p1.Measure(240)
	l1 := p1.Layout(s1)
	defer l1.Release()

	now = now.Add(period)
	m.Vsync(now, period)
	if got := len(m.Snapshot().Frames); got != 0 {
		t.Fatalf("standalone text work presented %d frames, want 0", got)
	}

	// 2. Standalone measure + layout followed by a 1 ns dirty batch records
	// positive GTK-thread Pango work in the presented frame.
	p2 := w.Prepare(&driver.AttributedText{
		Text:  "Second standalone GTK Pango paragraph to verify positive attributed execution time.",
		Style: textStyle,
	})
	defer p2.Release()
	s2 := p2.Measure(240)
	l2 := p2.Layout(s2)
	defer l2.Release()

	m.RecordWork(time.Nanosecond, true)
	now = now.Add(period)
	m.Vsync(now, period)
	snap := m.Snapshot()
	if len(snap.Frames) != 1 {
		t.Fatalf("len(Frames) = %d, want 1", len(snap.Frames))
	}
	if snap.Frames[0] <= time.Nanosecond {
		t.Fatalf("frame cost = %v, want > 1ns from standalone GTK Pango execution", snap.Frames[0])
	}

	// 3. Measure cache hit at the last measured width (s2.Width, set by Layout)
	// skips runPangoOp and adds 0 work.
	dispatchedBefore := pangoDispatcher.stats().Dispatched
	_ = p2.Measure(s2.Width)
	if got := pangoDispatcher.stats().Dispatched; got != dispatchedBefore {
		t.Fatalf("cache-hit Measure dispatched %d ops, want 0", got-dispatchedBefore)
	}
	m.RecordWork(time.Millisecond, true)
	now = now.Add(period)
	m.Vsync(now, period)
	snap = m.Snapshot()
	if len(snap.Frames) != 2 || snap.Frames[1] != time.Millisecond {
		t.Fatalf("cache-hit frame = %v, want second frame 1ms", snap.Frames)
	}
}

// TestPrepareRolesReusesMaps verifies that ticking batches without ItemCreate
// incur zero allocations in prepareRoles.
func TestPrepareRolesReusesMaps(t *testing.T) {
	w := &window{}
	batch := &driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemText, ID: 1},
		{Kind: driver.ItemFrame, ID: 1},
	}}
	allocs := testing.AllocsPerRun(100, func() {
		w.prepareRoles(batch)
	})
	if allocs != 0 {
		t.Fatalf("prepareRoles on non-create batch allocated %.1f times, want 0", allocs)
	}
}

func BenchmarkSnapshotTextDirectCached(b *testing.B) {
	if err := openLibs(); err != nil {
		b.Skip(err)
	}
	w := &window{}
	defer w.releaseTextContexts()
	p := w.Prepare(&driver.AttributedText{Text: "1810.HK  24.85  +3.42%", Style: textStyle})
	defer p.Release()
	size := p.Measure(driver.Auto)
	l := p.Layout(size).(*textLayout)
	defer l.Release()
	// Warm the cached node once.
	warm := gtkSnapshotNew()
	l.snapshot(warm, 0, 0, 1)
	if n := gtkSnapshotFreeToNode(warm); n != 0 {
		gskRenderNodeUnref(n)
	}
	b.ReportAllocs()
	for b.Loop() {
		snap := gtkSnapshotNew()
		l.snapshot(snap, 0, 0, 1)
		if n := gtkSnapshotFreeToNode(snap); n != 0 {
			gskRenderNodeUnref(n)
		}
	}
}

func BenchmarkBuildTextDirectVsLayout(b *testing.B) {
	if err := openLibs(); err != nil {
		b.Skip(err)
	}
	w := &window{}
	defer w.releaseTextContexts()
	p := w.Prepare(&driver.AttributedText{Text: "1810.HK  24.85  +3.42%", Style: textStyle})
	defer p.Release()
	size := p.Measure(driver.Auto)
	l := p.Layout(size).(*textLayout)
	defer l.Release()

	b.Run("direct-gsk-text-node", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			node, ok := l.buildDirectNode(0, 0, 1)
			if !ok {
				b.Fatal("direct build fell back")
			}
			if node != 0 {
				gskRenderNodeUnref(node)
			}
		}
	})
	b.Run("pango-layout-fallback", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			node := l.buildLayoutNode(0, 0)
			if node != 0 {
				gskRenderNodeUnref(node)
			}
		}
	})
}

// TestPerfCountsPaintOnlyFrames redraws a window's views every frame
// without laying them out, as a view that only changes color does, so the
// frame clock emits no layout signal: the performance monitor still records
// each frame's snapshot and render (#4994).
func TestPerfCountsPaintOnlyFrames(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	app := func(cx *core.Scope) core.Node {
		var cells []core.Node
		for i := range 40 {
			cells = append(cells, core.View{Style: core.Style{Width: driver.Pt(30), Height: driver.Pt(30),
				Background: driver.RGB(uint32(0x101010 * (i%15 + 1)))}})
		}
		return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(200), Direction: core.Row, Wrap: core.Wrap,
			Background: driver.RGB(0xffffff)}, Children: cells}
	}
	w := startTestWindow(t, app, Options{Title: "paint-only", Width: 320, Height: 200, Perf: true})
	if w.hud == nil {
		t.Fatal("the window started no performance monitor")
	}
	m := w.hud.monitor
	// Let the mount's frames pass, then count only what follows.
	time.Sleep(300 * time.Millisecond)
	w.onLoop(t, func() { m.Mark("paint-only") })
	var frames []time.Duration
	for deadline := time.Now().Add(5 * time.Second); len(frames) < 10; time.Sleep(15 * time.Millisecond) {
		// Not onLoop, whose batch application would mark the frame's work.
		if !runOnThread(postLoopCall, 10*time.Second, "panic on the GTK thread", func() {
			for _, v := range w.views {
				if v != nil && v.widget != 0 {
					gtkWidgetQueueDraw(v.widget)
				}
			}
		}) {
			t.Fatal("the GTK thread did not run the step")
		}
		frames = m.Snapshot().Frames
		if time.Now().After(deadline) {
			t.Fatalf("the monitor recorded %d of the redrawn frames, want 10", len(frames))
		}
	}
	for i, d := range frames {
		if d <= 0 {
			t.Errorf("frame %d cost %v", i, d)
		}
	}
}

// TestPerfCountsABatchWithItsPaint applies main-thread work that changes
// what shows, as a batch does, once every few refreshes: the frame that
// paints it closes with it, so the monitor records one frame for each,
// rather than the work in one frame and its paint in the next (#4994).
func TestPerfCountsABatchWithItsPaint(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	app := func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(200), Background: driver.RGB(0xffffff)}}
	}
	w := startTestWindow(t, app, Options{Title: "batch-paint", Width: 320, Height: 200, Perf: true})
	if w.hud == nil {
		t.Fatal("the window started no performance monitor")
	}
	m := w.hud.monitor
	time.Sleep(300 * time.Millisecond)
	w.onLoop(t, func() { m.Mark("batch-paint") })
	const steps = 20
	for range steps {
		// Not onLoop, whose batch application would time work of its own.
		if !runOnThread(postLoopCall, 10*time.Second, "panic on the GTK thread", func() {
			done := w.measuring(true)
			for start := time.Now(); time.Since(start) < time.Millisecond; {
			}
			gtkWidgetQueueDraw(w.surface)
			done()
		}) {
			t.Fatal("the GTK thread did not run the step")
		}
		time.Sleep(60 * time.Millisecond)
	}
	frames := m.Snapshot().Frames
	// The panel's own redraws, twice a second, add a frame or two more.
	if len(frames) < steps-2 || len(frames) > steps+4 {
		t.Fatalf("the monitor recorded %d frames for %d batches: %v", len(frames), steps, frames)
	}
	short := 0
	for _, d := range frames {
		if d < time.Millisecond {
			short++
		}
	}
	if short > 4 {
		t.Errorf("%d of %d frames cost less than the batch they painted: %v", short, len(frames), frames)
	}
}
