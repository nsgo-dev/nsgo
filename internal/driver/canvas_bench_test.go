package driver

import (
	"testing"
	"unsafe"
)

// recordRealisticScene records ~4,500 drawing ops modeled on a dense dashboard
// or chart canvas: mostly path/primitive geometry, colors, transforms, fills
// and strokes, with occasional text labels, gradients, and dashed rules.
func recordRealisticScene(d *Drawing, grad *CanvasGradient) {
	// 25 grid/rule strokes with a dash (~150 ops)
	d.Save().SetStrokeColor(RGB(0xcccccc)).SetLineWidth(1).SetLineDash(4, 3)
	for i := range 25 {
		y := float32(i * 20)
		d.BeginPath().MoveTo(0, y).LineTo(800, y).Stroke()
	}
	d.SetLineDash().Restore()

	// 10 gradient bars (~70 ops)
	d.SetFillGradient(grad)
	for i := range 10 {
		x := float32(i * 70)
		d.BeginPath().RoundRect(x, 100, 50, 200, 4).Fill()
	}

	// 1,000 polyline path segments across 20 series (~1,080 ops)
	for s := range 20 {
		d.SetStrokeColor(RGB(uint32(0x224466 + s*0x080402))).SetLineWidth(1.5).BeginPath()
		d.MoveTo(0, float32(50+s*10))
		for p := 1; p < 50; p++ {
			d.LineTo(float32(p*16), float32(50+s*10+(p%7)*5))
		}
		d.Stroke()
	}

	// 600 data points as arcs/rects (~3,000 ops: BeginPath + Arc/Rect + Fill/Stroke + SetFillColor)
	for i := range 600 {
		x := float32((i % 40) * 20)
		y := float32((i / 40) * 30)
		d.SetFillColor(RGB(uint32(0x112233 + i))).BeginPath()
		if i%2 == 0 {
			d.Arc(x, y, 4, 0, 6.2831855, false)
		} else {
			d.Rect(x-3, y-3, 6, 6)
		}
		d.Fill()
	}

	// 40 text labels (~120 ops)
	font := Font{Family: "Inter", Size: 12, Weight: FontWeightNormal}
	d.SetFillColor(RGB(0x111111))
	for i := range 40 {
		d.FillText("42.5%", float32(i*20), 20, font)
	}
}

func TestDrawOpSize(t *testing.T) {
	if got := unsafe.Sizeof(DrawOp{}); got > 56 {
		t.Fatalf("unsafe.Sizeof(DrawOp{}) = %d bytes, want <= 56", got)
	}
}

func BenchmarkDrawingAlloc4500Ops(b *testing.B) {
	grad := CanvasLinear(0, 0, 0, 200,
		GradientStop{Offset: 0, Color: RGB(0x2563eb)},
		GradientStop{Offset: 1, Color: RGB(0x60a5fa)},
	)
	probe := &Drawing{}
	recordRealisticScene(probe, grad)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		d := &Drawing{}
		recordRealisticScene(d, grad)
	}
	b.ReportMetric(float64(unsafe.Sizeof(DrawOp{})), "B/DrawOp")
	b.ReportMetric(float64(len(probe.Ops)), "ops/drawing")
}

func BenchmarkDrawingResetAndRecord4500Ops(b *testing.B) {
	grad := CanvasLinear(0, 0, 0, 200,
		GradientStop{Offset: 0, Color: RGB(0x2563eb)},
		GradientStop{Offset: 1, Color: RGB(0x60a5fa)},
	)
	d := &Drawing{}
	recordRealisticScene(d, grad)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		d.Reset()
		recordRealisticScene(d, grad)
	}
	b.ReportMetric(float64(unsafe.Sizeof(DrawOp{})), "B/DrawOp")
	b.ReportMetric(float64(len(d.Ops)), "ops/drawing")
}

func BenchmarkDrawingReplay4500Ops(b *testing.B) {
	grad := CanvasLinear(0, 0, 0, 200,
		GradientStop{Offset: 0, Color: RGB(0x2563eb)},
		GradientStop{Offset: 1, Color: RGB(0x60a5fa)},
	)
	d := &Drawing{}
	recordRealisticScene(d, grad)
	ops := make([]DrawOp, len(d.Ops))
	copy(ops, d.Ops)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_, _ = CanvasDamage(d, d.Ops, ops)
	}
	b.ReportMetric(float64(unsafe.Sizeof(DrawOp{})), "B/DrawOp")
	b.ReportMetric(float64(len(d.Ops)), "ops/drawing")
}

func recordPurePathScene(d *Drawing) {
	// 150 paths x 30 ops each (~4,500 pure path ops)
	for s := range 150 {
		y := float32(s * 5)
		d.BeginPath().MoveTo(0, y)
		for p := 1; p <= 25; p++ {
			d.LineTo(float32(p*10), y+float32(p%5))
		}
		d.QuadTo(260, y+4, 270, y).ClosePath().Stroke()
	}
}

func BenchmarkDrawingPurePath4500Ops(b *testing.B) {
	d := &Drawing{}
	recordPurePathScene(d)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		d.Reset()
		recordPurePathScene(d)
	}
	b.ReportMetric(float64(unsafe.Sizeof(DrawOp{})), "B/DrawOp")
	b.ReportMetric(float64(len(d.Ops)), "ops/drawing")
}

func BenchmarkDrawingRoundRectAndFillText(b *testing.B) {
	metrics := &TextMetricsCache{}
	d := NewDrawingWithMetrics(nil, metrics)
	font := Font{Family: "Inter", Size: 12, Weight: FontWeightNormal}
	draw := func() {
		d.Reset()
		d.SetTextAlign(TextAlignCenter).SetTextBaseline(BaselineMiddle)
		for i := range 50 {
			x := float32((i % 10) * 80)
			y := float32((i / 10) * 32)
			d.SetFillColor(RGB(0x1f2937)).BeginPath().RoundRect(x, y, 72, 24, 6).Fill()
			d.SetFillColor(RGB(0xffffff)).FillText("Label", x+36, y+12, font)
		}
	}
	draw()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		draw()
	}
}
