package driver

import (
	"image"
	"math"
	"slices"
	"testing"
)

func TestDrawVerticesSnapshotsItsTriangles(t *testing.T) {
	src := ImageSource{Pixels: image.NewRGBA(image.Rect(0, 0, 2, 2))}
	a := CanvasVertex{Position: Point{X: 2, Y: 4}, TexCoord: Point{X: 0, Y: 0}}
	b := CanvasVertex{Position: Point{X: 8, Y: 4}, TexCoord: Point{X: 2, Y: 0}}
	c := CanvasVertex{Position: Point{X: 8, Y: 12}, TexCoord: Point{X: 2, Y: 2}}
	e := CanvasVertex{Position: Point{X: 2, Y: 12}, TexCoord: Point{X: 0, Y: 2}}
	invalid := CanvasVertex{Position: Point{X: Points(math.NaN()), Y: 0}}
	inf := CanvasVertex{Position: Point{X: Points(math.Inf(1)), Y: 0}}
	list := []CanvasVertex{a, b, c, a, c, e, a, a, a, a, b, invalid, a, b, inf, e}
	d := NewDrawing(nil).DrawVertices(src, list)
	if len(d.Ops) != 1 {
		t.Fatalf("recorded %d ops, want one", len(d.Ops))
	}
	op := d.Ops[0]
	list[0] = CanvasVertex{}
	verts := d.MeshVertices(&op)
	if op.Kind != DrawVertices || len(verts) != 6 || verts[0] != a || !op.Kind.Paints() {
		t.Fatalf("invalid mesh recording: %+v verts=%+v", op, verts)
	}
	crop, ok := d.ImageRect(&op)
	if !ok || crop.X != 2 || crop.Y != 4 || crop.W != 6 || crop.H != 8 || crop.X2 != 2 || crop.Y2 != 2 {
		t.Fatalf("rectangular mesh became %+v, ok=%v", crop, ok)
	}
	nearestDrawing := NewDrawing(nil).SetImageSmoothing(false).DrawVertices(src, []CanvasVertex{a, b, c, a, c, e})
	nearest := nearestDrawing.Ops[0]
	if crop, ok := nearestDrawing.ImageRect(&nearest); !ok || nearest.Sampling() != ImageSamplingNearest || crop.Sampling() != ImageSamplingNearest {
		t.Fatalf("a nearest mesh became %+v, ok=%v", crop, ok)
	}

	before := NewDrawing(nil).Translate(0, 0).DrawVertices(src, []CanvasVertex{a, b, c})
	after := append([]DrawOp(nil), before.Ops...)
	after[0].X = 10
	area, ok := CanvasDamage(before, before.Ops, after)
	if !ok || area != (Bounds{Origin: Point{X: 2, Y: 4}, Size: Size{Width: 16, Height: 8}}) {
		t.Fatalf("mesh damage = %+v, ok=%v", area, ok)
	}

	// Equal checks the span index.
	op2 := op
	if !op.Equal(op2) {
		t.Fatalf("identical DrawVertices ops did not compare equal")
	}
	op2.data++
	if op.Equal(op2) {
		t.Fatalf("DrawVertices ops with different span indices compared equal")
	}

	// An all-invalid batch records neither an op nor vertices.
	onlyInvalid := NewDrawing(nil).DrawVertices(src, []CanvasVertex{a, a, a, a, b, invalid, a, b, inf})
	if len(onlyInvalid.Ops) != 0 || len(onlyInvalid.Vertices) != 0 {
		t.Fatalf("all-invalid batch recorded ops=%d vertices=%d, want 0", len(onlyInvalid.Ops), len(onlyInvalid.Vertices))
	}

	// Out-of-bounds spans return nil safely.
	dBad := &Drawing{Vertices: d.Vertices, spans: []drawSpan{{image: 1, start: -1, len: 3}, {image: 1, start: 6, len: 3}}}
	if got := dBad.MeshVertices(&DrawOp{Kind: DrawVertices, data: 1}); got != nil {
		t.Fatalf("negative span start returned %+v, want nil", got)
	}
	if got := dBad.MeshVertices(&DrawOp{Kind: DrawVertices, data: 2}); got != nil {
		t.Fatalf("out-of-range span start returned %+v, want nil", got)
	}
	if got := d.MeshVertices(&DrawOp{Kind: DrawVertices, data: 99}); got != nil {
		t.Fatalf("out-of-range span index returned %+v, want nil", got)
	}
	if got := (*Drawing)(nil).MeshVertices(&op); got != nil {
		t.Fatalf("nil Drawing returned %+v, want nil", got)
	}
}

func TestDrawVerticesMultipleOpsAndCallerIsolation(t *testing.T) {
	src := ImageSource{URI: "asset:mesh.png"}
	tri1 := []CanvasVertex{
		{Position: Point{X: 0, Y: 0}, TexCoord: Point{X: 0, Y: 0}},
		{Position: Point{X: 10, Y: 0}, TexCoord: Point{X: 10, Y: 0}},
		{Position: Point{X: 0, Y: 10}, TexCoord: Point{X: 0, Y: 10}},
	}
	tri2 := []CanvasVertex{
		{Position: Point{X: 20, Y: 20}, TexCoord: Point{X: 2, Y: 2}},
		{Position: Point{X: 40, Y: 20}, TexCoord: Point{X: 4, Y: 2}},
		{Position: Point{X: 20, Y: 40}, TexCoord: Point{X: 2, Y: 4}},
	}
	want1 := slices.Clone(tri1)
	want2 := slices.Clone(tri2)

	var d Drawing
	d.DrawVertices(src, tri1)
	d.DrawVertices(src, tri2)
	// Mutating caller slices after DrawVertices must not affect recorded draws.
	tri1[0].Position.X = 999
	tri2[2].Position.Y = 888

	if len(d.Ops) != 2 || len(d.Vertices) != 6 {
		t.Fatalf("got ops=%d vertices=%d, want 2 and 6", len(d.Ops), len(d.Vertices))
	}
	if got := d.MeshVertices(&d.Ops[0]); !slices.Equal(got, want1) {
		t.Fatalf("first mesh = %+v, want %+v", got, want1)
	}
	if got := d.MeshVertices(&d.Ops[1]); !slices.Equal(got, want2) {
		t.Fatalf("second mesh = %+v, want %+v", got, want2)
	}
}

func TestDrawVerticesZeroAllocInReusedDrawing(t *testing.T) {
	img := ImageSource{URI: "asset:mesh.png"}
	verts := []CanvasVertex{
		{Position: Point{X: 0, Y: 0}, TexCoord: Point{X: 0, Y: 0}},
		{Position: Point{X: 32, Y: 0}, TexCoord: Point{X: 32, Y: 0}},
		{Position: Point{X: 0, Y: 32}, TexCoord: Point{X: 0, Y: 32}},
		{Position: Point{X: 32, Y: 0}, TexCoord: Point{X: 32, Y: 0}},
		{Position: Point{X: 32, Y: 32}, TexCoord: Point{X: 32, Y: 32}},
		{Position: Point{X: 0, Y: 32}, TexCoord: Point{X: 0, Y: 32}},
	}
	var d Drawing
	// Warm up buffers to steady-state capacity.
	d.Reset()
	d.DrawVertices(img, verts)
	d.DrawVertices(img, verts)
	if len(d.Ops) != 2 || len(d.Vertices) != 12 {
		t.Fatalf("warmup counts: ops=%d vertices=%d, want 2 and 12", len(d.Ops), len(d.Vertices))
	}
	allocs := testing.AllocsPerRun(100, func() {
		d.Reset()
		d.DrawVertices(img, verts)
		d.DrawVertices(img, verts)
	})
	if allocs != 0 {
		t.Fatalf("steady-state reused Drawing allocated %.2f times per run, want 0", allocs)
	}
}

func BenchmarkDrawVerticesReused(b *testing.B) {
	img := ImageSource{URI: "asset:mesh.png"}
	verts := make([]CanvasVertex, 0, 300)
	for i := range 100 {
		x := Points(i * 4)
		verts = append(verts,
			CanvasVertex{Position: Point{X: x, Y: 0}, TexCoord: Point{X: 0, Y: 0}},
			CanvasVertex{Position: Point{X: x + 4, Y: 0}, TexCoord: Point{X: 4, Y: 0}},
			CanvasVertex{Position: Point{X: x, Y: 4}, TexCoord: Point{X: 0, Y: 4}},
		)
	}
	var d Drawing
	d.Reset()
	d.DrawVertices(img, verts)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		d.Reset()
		d.DrawVertices(img, verts)
	}
}
