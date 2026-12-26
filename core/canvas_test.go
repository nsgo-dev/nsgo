package core

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScopeTextMeasurementsFollowFontChanges(t *testing.T) {
	registered := false
	h := newHost(t, Size{Width: 400, Height: 100}, nil)
	h.tree = NewTree(h.root, fontEngine{&registered})
	h.tree.Resize(Size{Width: 400, Height: 100}, Geometry{})
	measurements := 0
	h.tree.Mount(func(cx *Scope) Node {
		width := NewMemo(cx, func() float32 {
			measurements++
			return cx.MeasureText("hello", Font{Size: 20}).Width
		})
		return Canvas{TestID: "measured", EmFunc: func() EmBox {
			return EmBox{Width: width.Get() / 20, Ascent: .8, Descent: .2}
		}, Style: Style{FontSize: 20, AlignSelf: AlignStart}}
	})
	h.commit()
	before := h.find("measured").frame.Size.Width
	registered = true
	h.tree.FontsChanged()
	h.commit()
	if got := h.find("measured").frame.Size.Width; got != before*2 || measurements != 2 {
		t.Fatalf("font change left stale measurements: width=%v, before=%v, measurements=%d", got, before, measurements)
	}
	h.commit()
	if measurements != 2 {
		t.Fatal("idle commit measured the text again")
	}
}

func TestScopeNewDrawingAlignsTextAsACanvas(t *testing.T) {
	// The tree's engine lays text out twice as wide as the approximation, so a drawing that approximated would place centered text elsewhere.
	registered := true
	font := Font{Size: 32}
	// record draws the label and returns its text op, the last.
	record := func(d *Drawing) driver.DrawOp {
		d.SetTextAlign(TextAlignCenter).SetTextBaseline(BaselineMiddle).FillText("WIiiiil 1200", 300, 50, font)
		return d.Ops[len(d.Ops)-1]
	}
	var scope *Scope
	h := newHost(t, Size{Width: 600, Height: 100}, nil)
	h.tree = NewTree(h.root, fontEngine{&registered})
	h.tree.Resize(Size{Width: 600, Height: 100}, Geometry{})
	h.tree.Mount(func(cx *Scope) Node {
		scope = cx
		return Canvas{TestID: "c", Style: Style{Width: Pt(600), Height: Pt(100)}, Draw: func(d *Drawing, _ Size) { record(d) }}
	})
	h.commit()
	ops := h.find("c").canvas.drawing.Ops
	want := ops[len(ops)-1]
	got := record(scope.NewDrawing())
	if got.X1 != want.X1 || got.Y1 != want.Y1 {
		t.Fatalf("Scope.NewDrawing placed the text at (%v, %v), want the canvas's (%v, %v)", got.X1, got.Y1, want.X1, want.Y1)
	}
	if approx := record(NewDrawing(nil)); approx.X1 == want.X1 {
		t.Fatalf("the approximation's X1 %v equals the engine's, so the test cannot tell them apart", approx.X1)
	}
	if got := record(NewRoot(RootOptions{}).NewDrawing()); got.X1 != record(NewDrawing(nil)).X1 {
		t.Fatalf("Scope.NewDrawing outside a tree placed the text at %v, want the approximation's", got.X1)
	}
}

func TestCanvasDrawsAgainWhenFontsChange(t *testing.T) {
	for _, async := range []bool{false, true} {
		name := "RegisterFont"
		if async {
			name = "FontsChanged"
		}
		t.Run(name, func(t *testing.T) {
			registered := false
			var scope *Scope
			var scale *Signal[float32]
			draws := 0
			h := newHost(t, Size{Width: 300, Height: 100}, nil)
			h.tree = NewTree(h.root, fontEngine{&registered})
			h.tree.Resize(Size{Width: 300, Height: 100}, Geometry{})
			h.tree.Mount(func(cx *Scope) Node {
				scope = cx
				scale = NewSignal(cx, float32(1))
				return Group{Icon{SVG: MustParseSVG([]byte(`<svg width="10" height="10"><path d="M0 0L10 10"/></svg>`))}, Canvas{TestID: "measured", Style: Style{Height: Pt(60)}, Draw: func(d *Drawing, _ Size) {
					draws++
					// Measuring text can affect geometry without recording a text op.
					width := d.TextMetrics("hello", Font{Family: "late font", Size: 20}).Width
					d.FillRect(0, 0, width*scale.Get(), 20)
				}}}
			})
			h.commit()
			width := func() float32 {
				for _, op := range h.find("measured").canvas.drawing.Ops {
					if op.Kind == DrawRect {
						return op.W
					}
				}
				t.Fatal("the canvas recorded no rectangle")
				return 0
			}
			before := width()
			if async {
				registered = true
				h.tree.FontsChanged()
			} else if _, err := scope.RegisterFont([]byte("font")); err != nil {
				t.Fatal(err)
			}
			batch := h.commit()
			if draws != 2 || h.drawings(batch, "measured") != 1 || width() != before*2 {
				t.Fatalf("after font change: draws=%d, width=%v (before %v), canvas updates=%d", draws, width(), before, h.drawings(batch, "measured"))
			}
			scale.Set(2)
			h.commit()
			if draws != 3 || width() != before*4 {
				t.Fatalf("drawing lost its signal dependency: draws=%d, width=%v", draws, width())
			}
			if h.drawings(h.commit(), "measured") != 0 || draws != 3 {
				t.Fatal("an idle commit drew the canvas again")
			}
		})
	}
}

func TestFontChangeDoesNotDrawDisposedCanvases(t *testing.T) {
	var shown *Signal[bool]
	draws := 0
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		shown = NewSignal(cx, true)
		return Show{When: shown.Get, Then: func(*Scope) Node {
			return Canvas{Style: Style{Height: Pt(40)}, Draw: func(d *Drawing, _ Size) {
				draws++
				d.FillText("hello", 0, 20, Font{Size: 20})
			}}
		}}
	})
	h.commit()
	shown.Set(false)
	h.commit()
	h.tree.FontsChanged()
	batch := h.commit()
	if draws != 1 || kinds(batch)[driver.ItemCanvas] != 0 {
		t.Fatalf("disposed canvas drew again: draws=%d, items=%v", draws, kinds(batch))
	}
}

func TestCanvasSteadyStateRedrawAllocatesNothing(t *testing.T) {
	atlas := Src("asset:sprites.png")
	sprites := make([]AtlasSprite, 100)
	for i := range sprites {
		xform := AtlasTransform{A: 1, D: 1, TX: float32((i % 10) * 16), TY: float32((i / 10) * 16)}
		if i%2 == 1 {
			xform.A = -1
			xform.TX += 32
		}
		var col Color
		if i%4 == 0 {
			col = RGBA(0xff4040, 0.8)
		}
		sprites[i] = AtlasSprite{
			Rect:      Bounds{Origin: Point{X: Points((i % 8) * 32), Y: Points((i / 8) * 32)}, Size: Size{Width: 32, Height: 32}},
			Transform: xform,
			Color:     col,
		}
	}
	verts := []CanvasVertex{
		{Position: Point{X: 0, Y: 0}, TexCoord: Point{X: 0, Y: 0}},
		{Position: Point{X: 32, Y: 0}, TexCoord: Point{X: 32, Y: 0}},
		{Position: Point{X: 0, Y: 32}, TexCoord: Point{X: 0, Y: 32}},
	}
	var frame *Signal[int]
	root := NewRoot(RootOptions{Post: func(func()) {}, RequestFrame: func() {}})
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 800, Height: 600}, Geometry{})
	tree.Mount(func(cx *Scope) Node {
		frame = NewSignal(cx, 0)
		return Canvas{
			Style:           Style{Width: Pt(800), Height: Pt(600)},
			ResolutionScale: 0.5,
			Draw: func(d *Drawing, _ Size) {
				f := frame.Get()
				shift := float32(f % 32)
				for range 3 {
					d.DrawAtlas(atlas, sprites)
				}
				d.DrawVertices(atlas, verts)
				for i := range 200 {
					d.DrawImageFrom(atlas, 0, 0, 32, 32, float32(i%25)*16+shift, float32(i/25)*16, 16, 16)
				}
			},
		}
	})
	// Warm up initial commit and both double-buffered drawings.
	for i := range 4 {
		frame.Set(i)
		if b := tree.CommitShared(); b == nil {
			t.Fatalf("warmup commit %d returned nil", i)
		}
	}
	step := 4
	allocs := testing.AllocsPerRun(20, func() {
		frame.Set(step)
		step++
		if b := tree.CommitShared(); b == nil {
			t.Fatal("steady commit returned nil")
		}
	})
	if allocs != 0 {
		t.Fatalf("steady-state canvas redraw allocated %.2f times per frame, want 0", allocs)
	}
}

func TestCanvasBufferReuseRespectsPlatformRetain(t *testing.T) {
	atlas := Src("asset:sprites.png")
	var frame *Signal[int]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		frame = NewSignal(cx, 1)
		return Canvas{
			TestID: "c",
			Style:  Style{Width: Pt(200), Height: Pt(100)},
			Draw: func(d *Drawing, _ Size) {
				d.DrawImageFrom(atlas, 0, 0, 16, 16, float32(frame.Get()), 0, 16, 16)
			},
		}
	})
	canvasDrawing := func(b *driver.MountBatch) *Drawing {
		for _, it := range b.Items {
			if it.Kind == driver.ItemCanvas {
				return it.Drawing
			}
		}
		return nil
	}
	d1 := canvasDrawing(h.commit())
	if d1 == nil || d1.Ops[0].X != 1 {
		t.Fatalf("frame 1 drawing = %+v", d1)
	}
	// Platform retains frame 1 while frames 2 and 3 commit.
	d1.Retain()
	frame.Set(2)
	d2 := canvasDrawing(h.commit())
	frame.Set(3)
	d3 := canvasDrawing(h.commit())
	if d3 == d1 || d1.Ops[0].X != 1 {
		t.Fatalf("retained frame 1 was overwritten: d1=%p d3=%p d1.X=%v", d1, d3, d1.Ops[0].X)
	}
	if d2 == d1 || d3 == d2 || d3.Ops[0].X != 3 {
		t.Fatalf("unexpected drawings: d2=%p d3=%p d3.X=%v", d2, d3, d3.Ops[0].X)
	}
	// Once the platform releases frame 1, a subsequent frame reuses it.
	d1.Release()
	frame.Set(4)
	d4 := canvasDrawing(h.commit())
	if d4 != d1 || d4.Ops[0].X != 4 {
		t.Fatalf("released drawing was not reused: d1=%p d4=%p d4.X=%v", d1, d4, d4.Ops[0].X)
	}
}

func TestNewDrawingWrapsWithItsEngine(t *testing.T) {
	d := NewDrawing(ApproxTextEngine{})
	lines := d.WrapText("aaaa bb", 30, Font{Size: 10})
	if len(lines) != 2 || lines[0].Text != "aaaa" || lines[1].Text != "bb" {
		t.Fatalf("lines = %+v, want the engine's two", lines)
	}
	if lines[1].Bounds.Origin.Y <= lines[0].Bounds.Origin.Y {
		t.Fatalf("second line should sit below the first: %+v", lines)
	}
}

func TestDrawingTextMetricsApproxZeroAlloc(t *testing.T) {
	font := Font{Family: "HUD", Size: 14, Variant: FontTabularNums}
	d := NewDrawing(ApproxTextEngine{})
	// Warm up cached path.
	want := d.TextMetrics("WEAPON 1", font)
	if want.Width <= 0 || want.LineHeight <= 0 {
		t.Fatalf("unexpected metrics: %+v", want)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		if got := d.TextMetrics("WEAPON 1", font); got != want {
			t.Fatalf("metrics = %+v, want %+v", got, want)
		}
	}); allocs != 0 {
		t.Fatalf("repeated Drawing.TextMetrics allocated %.2f times per run, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(100, func() {
		d.Reset()
		if got := d.TextMetrics("WEAPON 1", font); got != want {
			t.Fatalf("metrics after Reset = %+v, want %+v", got, want)
		}
	}); allocs != 0 {
		t.Fatalf("Drawing.TextMetrics across Reset allocated %.2f times per run, want 0", allocs)
	}
}

func TestCanvasSteadyStateTextMetricsAllocatesNothing(t *testing.T) {
	hudFont := Font{Family: "HUD", Size: 14, Variant: FontTabularNums}
	labels := []string{"RIFLE", "SHOTGUN", "PISTOL", "AMMO 30/90", "WAVE 4"}
	var frame *Signal[int]
	root := NewRoot(RootOptions{Post: func(func()) {}, RequestFrame: func() {}})
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 800, Height: 600}, Geometry{})
	tree.Mount(func(cx *Scope) Node {
		frame = NewSignal(cx, 0)
		return Canvas{
			Style: Style{Width: Pt(800), Height: Pt(600)},
			Draw: func(d *Drawing, _ Size) {
				f := frame.Get()
				d.SetTextAlign(TextAlignCenter).SetTextBaseline(BaselineMiddle)
				for i, label := range labels {
					m := d.TextMetrics(label, hudFont)
					x := float32(80+i*120) + float32(f%8)
					d.FillText(label, x-m.Width/2, 24, hudFont)
				}
			},
		}
	})
	for i := range 4 {
		frame.Set(i)
		if b := tree.CommitShared(); b == nil {
			t.Fatalf("warmup commit %d returned nil", i)
		}
	}
	step := 4
	allocs := testing.AllocsPerRun(20, func() {
		frame.Set(step)
		step++
		if b := tree.CommitShared(); b == nil {
			t.Fatal("steady commit returned nil")
		}
	})
	if allocs != 0 {
		t.Fatalf("steady-state canvas with TextMetrics allocated %.2f times per frame, want 0", allocs)
	}
}

func BenchmarkDrawingTextMetrics(b *testing.B) {
	font := Font{Family: "HUD", Size: 14, Variant: FontTabularNums}
	b.Run("Repeated", func(b *testing.B) {
		d := NewDrawing(ApproxTextEngine{})
		_ = d.TextMetrics("AMMO 30/90", font)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			_ = d.TextMetrics("AMMO 30/90", font)
		}
	})
	b.Run("AfterReset", func(b *testing.B) {
		d := NewDrawing(ApproxTextEngine{})
		_ = d.TextMetrics("AMMO 30/90", font)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			d.Reset()
			_ = d.TextMetrics("AMMO 30/90", font)
		}
	})
	b.Run("UncachedApprox", func(b *testing.B) {
		var cache driver.TextMetricsCache
		labels := make([]string, 32)
		for i := range labels {
			labels[i] = fmt.Sprintf("HP %03d", i)
		}
		_ = cache.Measure(ApproxTextEngine{}, labels[0], font)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			cache.Reset()
			_ = cache.Measure(ApproxTextEngine{}, labels[i%len(labels)], font)
		}
	})
}

func TestCanvasSemanticColorsFollowThemeAndInkWithoutRedraw(t *testing.T) {
	img := Src("asset:sprite.png")
	var subScope *Scope
	var inkSig *Signal[Color]
	var useSem *Signal[bool]
	rootDraws, subDraws, inkDraws := 0, 0, 0

	drawSemantic := func(d *Drawing) {
		grad := CanvasLinear(0, 0, 20, 20,
			GradientStop{Offset: 0, Color: ColorAccent},
			GradientStop{Offset: 1, Color: CurrentColor},
		)
		d.SetFillColor(ColorAccent)
		d.SetStrokeColor(ThemeColor("inset"))
		d.SetShadow(ColorText.Faded(0.25), 0, 2, 4)
		d.SetFillGradient(grad)
		d.DrawTintedImage(img, ColorDanger, 0, 0)
		d.DrawAtlas(img, []AtlasSprite{{
			Rect:      Bounds{Size: Size{Width: 4, Height: 4}},
			Transform: AtlasTransform{A: 1, D: 1},
			Color:     ColorSuccess,
		}})
		d.DrawVertices(img, []CanvasVertex{
			{Position: Point{X: 0, Y: 0}, TexCoord: Point{X: 0, Y: 0}, Color: CurrentColor},
			{Position: Point{X: 10, Y: 0}, TexCoord: Point{X: 10, Y: 0}},
			{Position: Point{X: 0, Y: 10}, TexCoord: Point{X: 0, Y: 10}},
		})
	}

	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		inkSig = NewSignal(cx, RGB(0x112233))
		useSem = NewSignal(cx, true)
		return View{Children: []Node{
			Canvas{TestID: "root-canvas", Style: Style{Width: Pt(40), Height: Pt(40)}, Draw: func(d *Drawing, _ Size) {
				rootDraws++
				if useSem.Get() {
					drawSemantic(d)
				} else {
					d.SetFillColor(RGB(0xabcdef)).FillRect(0, 0, 10, 10)
				}
			}},
			Func(func(cx *Scope) Node {
				subScope = cx
				cx.SetTheme(nil)
				return Canvas{TestID: "sub-canvas", Style: Style{Width: Pt(40), Height: Pt(40)}, Draw: func(d *Drawing, _ Size) {
					subDraws++
					drawSemantic(d)
				}}
			}),
			View{StyleFunc: func() Style { return Style{Color: inkSig.Get()} }, Children: []Node{
				Canvas{TestID: "ink-canvas", Style: Style{Width: Pt(40), Height: Pt(40)}, Draw: func(d *Drawing, _ Size) {
					inkDraws++
					d.SetFillColor(CurrentColor).FillRect(0, 0, 10, 10)
				}},
			}},
		}}
	})

	emitted := func(b *driver.MountBatch, testID string) *Drawing {
		if b == nil {
			return nil
		}
		id := h.find(testID).id
		var last *Drawing
		for _, it := range b.Items {
			if it.Kind == driver.ItemCanvas && it.ID == id {
				last = it.Drawing
			}
		}
		return last
	}
	checkSemantic := func(label string, d *Drawing, pal Palette, current Color) {
		t.Helper()
		if d == nil {
			t.Fatalf("%s: no ItemCanvas emitted", label)
		}
		if driver.DrawingHasDeferredColors(d) {
			t.Fatalf("%s: emitted drawing still has deferred colors", label)
		}
		inset, _ := pal.Color("inset")
		if d.Ops[0].Color != pal.Accent {
			t.Errorf("%s: fill = %#x, want %#x", label, d.Ops[0].Color, pal.Accent)
		}
		if d.Ops[1].Color != inset {
			t.Errorf("%s: stroke = %#x, want %#x", label, d.Ops[1].Color, inset)
		}
		if want := pal.Text.Faded(0.25); d.Ops[2].Color != want {
			t.Errorf("%s: shadow = %#x, want %#x", label, d.Ops[2].Color, want)
		}
		if g := d.OpGradient(&d.Ops[4]); g.Stops[0].Color != pal.Accent || g.Stops[1].Color != current {
			t.Errorf("%s: gradient stops = (%#x, %#x), want (%#x, %#x)", label, g.Stops[0].Color, g.Stops[1].Color, pal.Accent, current)
		}
		if d.Ops[5].Color != pal.Danger {
			t.Errorf("%s: tint = %#x, want %#x", label, d.Ops[5].Color, pal.Danger)
		}
		if d.Sprites[0].Color != pal.Success {
			t.Errorf("%s: sprite = %#x, want %#x", label, d.Sprites[0].Color, pal.Success)
		}
		if d.Vertices[0].Color != current {
			t.Errorf("%s: vertex = %#x, want %#x", label, d.Vertices[0].Color, current)
		}
	}

	def := DefaultTheme()
	b := h.commit()
	checkSemantic("light-root", emitted(b, "root-canvas"), def.Light, def.Light.Text)
	checkSemantic("light-sub", emitted(b, "sub-canvas"), def.Light, def.Light.Text)
	if d := emitted(b, "ink-canvas"); d == nil || d.Ops[0].Color != RGB(0x112233) {
		t.Fatalf("initial ink-canvas = %+v", d)
	}
	if rootDraws != 1 || subDraws != 1 || inkDraws != 1 {
		t.Fatalf("initial draws = (%d, %d, %d), want (1, 1, 1)", rootDraws, subDraws, inkDraws)
	}

	// Switch Light -> Dark: re-emits resolved drawings with 0 extra Draw callbacks.
	h.tree.SetEnvironment(Environment{Dark: true})
	b = h.commit()
	checkSemantic("dark-root", emitted(b, "root-canvas"), def.Dark, def.Dark.Text)
	checkSemantic("dark-sub", emitted(b, "sub-canvas"), def.Dark, def.Dark.Text)
	if emitted(b, "ink-canvas") != nil {
		t.Fatal("explicit-ink CurrentColor canvas needlessly re-emitted on appearance change")
	}
	if rootDraws != 1 || subDraws != 1 || inkDraws != 1 {
		t.Fatalf("after Dark switch draws = (%d, %d, %d), want (1, 1, 1)", rootDraws, subDraws, inkDraws)
	}

	// Switch Dark -> Light.
	h.tree.SetEnvironment(Environment{Dark: false})
	b = h.commit()
	checkSemantic("light2-root", emitted(b, "root-canvas"), def.Light, def.Light.Text)
	checkSemantic("light2-sub", emitted(b, "sub-canvas"), def.Light, def.Light.Text)
	if rootDraws != 1 || subDraws != 1 || inkDraws != 1 {
		t.Fatalf("after Light switch draws = (%d, %d, %d), want (1, 1, 1)", rootDraws, subDraws, inkDraws)
	}

	// Subtree SetTheme changing only palette roles (keeping Light.Text identical).
	custom := DefaultTheme()
	custom.Light.Accent = RGB(0x9900ff)
	custom.Light.Danger = RGB(0xaa1122)
	custom.Light.Success = RGB(0x22aa44)
	custom.Light.SetColor("inset", RGB(0xe0e0f0))
	subScope.SetTheme(custom)
	b = h.commit()
	checkSemantic("custom-sub", emitted(b, "sub-canvas"), custom.Light, custom.Light.Text)
	if emitted(b, "root-canvas") != nil {
		t.Fatal("root-canvas needlessly re-emitted on subtree SetTheme")
	}
	if rootDraws != 1 || subDraws != 1 {
		t.Fatalf("after subtree SetTheme draws = (%d, %d), want (1, 1)", rootDraws, subDraws)
	}

	// Inherited ink change updates CurrentColor-only canvas without redrawing.
	inkSig.Set(RGB(0x445566))
	b = h.commit()
	if d := emitted(b, "ink-canvas"); d == nil || d.Ops[0].Color != RGB(0x445566) {
		t.Fatalf("after ink change ink-canvas = %+v", d)
	}
	if inkDraws != 1 {
		t.Fatalf("ink-canvas redrew %d times, want 1", inkDraws)
	}

	// Switching a canvas back to literal-only colors drops its palette subscription.
	useSem.Set(false)
	b = h.commit()
	if d := emitted(b, "root-canvas"); d == nil || d.Ops[0].Color != RGB(0xabcdef) {
		t.Fatalf("literal root-canvas = %+v", d)
	}
	if h.find("root-canvas").hasFlag(flagPaletteSub) {
		t.Fatal("literal-only canvas retained flagPaletteSub")
	}
	h.tree.SetEnvironment(Environment{Dark: true})
	b = h.commit()
	if emitted(b, "root-canvas") != nil {
		t.Fatal("literal-only canvas re-emitted on appearance switch")
	}
}
