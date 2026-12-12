package gpu_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// derivativeVertexWGSL passes each vertex's clip-space position on as uv, scaled by 8, so uv is a linear ramp of 2 per pixel across an 8 by 8 target, and v falls as y grows downwards.
const derivativeVertexWGSL = `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	out.uv = pos * 8.0;
	return out;
}
`

// fullTarget covers the whole target with two triangles.
var fullTarget = []float32{-1, -1, 1, -1, 1, 1, -1, -1, 1, 1, -1, 1}

// drawDerivatives draws vertices on a width by height RGBA16Float target, cleared to zero, with a fragment shader whose body is body, and reads the target back as floats.
func drawDerivatives(t *testing.T, dev *gpu.Device, wait func(), width, height int, vertices []float32, body string) [][4]float32 {
	t.Helper()
	src := derivativeVertexWGSL + "\n@fragment\nfn fs_main(in: VOut) -> @location(0) vec4<f32> {\n\tlet p = in.pos.xy;\n\t" + body + "\n}\n"
	mod, err := gpu.CompileWGSL(src)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: uint32(width), Height: uint32(height), Format: gpu.FormatRGBA16Float, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
	if err != nil {
		t.Skipf("CreateTexture(RGBA16Float): %v", err)
	}
	defer tex.Close()
	buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(vertices...)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	defer buf.Close()
	pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		VertexBuffers: []gpu.VertexBufferLayout{{Stride: 8, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}}}},
		Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA16Float}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	defer pipe.Close()
	enc := dev.BeginEncoder()
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: tex}}})
	pass.ClearColor(core.RGBA(0x000000, 0))
	pass.SetPipeline(pipe)
	pass.SetVertexBuffer(0, buf, 0)
	pass.Draw(uint32(len(vertices)/2), 0)
	pass.End()
	dev.Submit(enc.Finish())
	var (
		px      []byte
		readErr error
	)
	dev.ReadTexture(tex, gpu.TextureRegion{}, func(b []byte, err error) { px, readErr = b, err })
	wait()
	if readErr != nil {
		t.Fatalf("ReadTexture: %v", readErr)
	}
	if len(px) != width*height*8 {
		t.Fatalf("ReadTexture read %d bytes, want %d", len(px), width*height*8)
	}
	out := make([][4]float32, width*height)
	for i := range out {
		out[i] = decodePixel(gpu.FormatRGBA16Float, px, i)
	}
	return out
}

func near4(a, b [4]float32, tol float64) bool {
	for i := range a {
		if math.Abs(float64(a[i]-b[i])) > tol {
			return false
		}
	}
	return true
}

// The derivatives of a linear ramp are its slopes at every pixel, in every variant, on the software device and the host's hardware one (#4198).
func TestDerivativesOfLinearRamp(t *testing.T) {
	ramp := "3.0 * p.x - 2.0 * p.y"
	cases := []struct {
		name, body string
		want       [4]float32
	}{
		{"default", fmt.Sprintf("let r = %s;\n\treturn vec4<f32>(dpdx(r), dpdy(r), fwidth(r), 1.0);", ramp), [4]float32{3, -2, 5, 1}},
		{"coarse", fmt.Sprintf("let r = %s;\n\treturn vec4<f32>(dpdxCoarse(r), dpdyCoarse(r), fwidthCoarse(r), 1.0);", ramp), [4]float32{3, -2, 5, 1}},
		{"fine", fmt.Sprintf("let r = %s;\n\treturn vec4<f32>(dpdxFine(r), dpdyFine(r), fwidthFine(r), 1.0);", ramp), [4]float32{3, -2, 5, 1}},
		{"vector", "return vec4<f32>(dpdx(in.uv), dpdy(in.uv));", [4]float32{2, 0, 0, -2}},
		{"fwidth vector", "return vec4<f32>(fwidth(in.uv), fwidthCoarse(in.uv * 0.5));", [4]float32{2, 2, 1, 1}},
	}
	devices := []struct {
		name string
		dev  func(t *testing.T) (*gpu.Device, func())
	}{
		{"software", func(t *testing.T) (*gpu.Device, func()) {
			r := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
			t.Cleanup(r.Close)
			return r.Device(), func() {}
		}},
		{"hardware", func(t *testing.T) (*gpu.Device, func()) {
			r := newHardwareRenderer(t, 8, 8)
			return r.Device(), r.WaitIdle
		}},
	}
	for _, d := range devices {
		t.Run(d.name, func(t *testing.T) {
			dev, wait := d.dev(t)
			for _, c := range cases {
				got := drawDerivatives(t, dev, wait, 8, 8, fullTarget, c.body)
				for i, g := range got {
					if !near4(g, c.want, 0.01) {
						t.Errorf("%s: pixel (%d, %d) = %v, want %v", c.name, i%8, i/8, g, c.want)
						break
					}
				}
			}
		})
	}
}

// Coarse derivatives take one difference for a 2x2 quad, from its first row or column, and fine ones their own row's or column's; the default ones are fine (#4198).
func TestSoftwareDerivativesCoarseAndFine(t *testing.T) {
	r := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	defer r.Close()
	const f = "let f = p.x * p.y;\n\t"
	// d(xy)/dx is y and d(xy)/dy is x, both exact across a pixel.
	fine := drawDerivatives(t, r.Device(), func() {}, 8, 8, fullTarget, f+"return vec4<f32>(dpdxFine(f), dpdyFine(f), fwidthFine(f), 0.0);")
	coarse := drawDerivatives(t, r.Device(), func() {}, 8, 8, fullTarget, f+"return vec4<f32>(dpdxCoarse(f), dpdyCoarse(f), fwidthCoarse(f), 0.0);")
	def := drawDerivatives(t, r.Device(), func() {}, 8, 8, fullTarget, f+"return vec4<f32>(dpdx(f), dpdy(f), fwidth(f), 0.0);")
	for y := range 8 {
		for x := range 8 {
			cx, cy := float32(x)+0.5, float32(y)+0.5
			qx, qy := float32(x&^1)+0.5, float32(y&^1)+0.5
			i := y*8 + x
			if want := [4]float32{cy, cx, cx + cy, 0}; !near4(fine[i], want, 1e-4) || !near4(def[i], want, 1e-4) {
				t.Errorf("fine (%d, %d) = %v, default = %v, want %v", x, y, fine[i], def[i], want)
			}
			if want := [4]float32{qy, qx, qx + qy, 0}; !near4(coarse[i], want, 1e-4) {
				t.Errorf("coarse (%d, %d) = %v, want %v", x, y, coarse[i], want)
			}
		}
	}
}

// edgeTriangle covers part of an 8 by 8 target with a diagonal edge, so many of its 2x2 quads are partly covered and shade helper lanes.
var edgeTriangle = []float32{-1, -1, 0.9, -1, -1, 0.7}

// A fragment whose quad the triangle covers only partly still gets its varyings' slopes, which the helper lanes outside the triangle carry on, on the software device and the host's hardware one (#4198).
func TestDerivativesAtTriangleEdges(t *testing.T) {
	check := func(t *testing.T, got [][4]float32) {
		t.Helper()
		drawn := 0
		for i, g := range got {
			if g[3] == 0 {
				continue
			}
			drawn++
			if want := [4]float32{2, -2, 4, 1}; !near4(g, want, 0.01) {
				t.Errorf("pixel (%d, %d) = %v, want %v", i%8, i/8, g, want)
			}
		}
		if drawn == 0 || drawn == len(got) {
			t.Fatalf("the triangle covers %d of %d pixels, want part of the target", drawn, len(got))
		}
	}
	const body = "return vec4<f32>(dpdx(in.uv.x), dpdy(in.uv.y), fwidth(in.uv.x + in.uv.y), 1.0);"
	t.Run("software", func(t *testing.T) {
		r := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
		defer r.Close()
		check(t, drawDerivatives(t, r.Device(), func() {}, 8, 8, edgeTriangle, body))
	})
	t.Run("hardware", func(t *testing.T) {
		r := newHardwareRenderer(t, 8, 8)
		check(t, drawDerivatives(t, r.Device(), r.WaitIdle, 8, 8, edgeTriangle, body))
	})
}

// Helper lanes shade only for their neighbours' derivatives: they write no storage, run no atomics and draw no pixels (#4198).
func TestSoftwareDerivativeHelpersHaveNoSideEffects(t *testing.T) {
	const src = derivativeVertexWGSL + `
@group(0) @binding(0) var<storage, read_write> count: atomic<u32>;
@group(0) @binding(1) var<storage, read_write> marks: array<u32>;

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	let d = dpdx(in.uv.x);
	atomicAdd(&count, 1u);
	marks[u32(in.pos.y) * 8u + u32(in.pos.x)] = 1u;
	return vec4<f32>(d, 0.0, 0.0, 1.0);
}
`
	r := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	defer r.Close()
	dev := r.Device()
	mod, err := gpu.CompileWGSL(src)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	counter, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Data: packUint32s(0)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	marks, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Data: packUint32s(make([]uint32, 64)...)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	vertices, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(edgeTriangle...)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTypeStorageBuffer},
		{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: counter}, {Binding: 1, Buffer: marks}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 8, Height: 8, Format: gpu.FormatRGBA32Float, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{layout},
		VertexBuffers: []gpu.VertexBufferLayout{{Stride: 8, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}}}},
		Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA32Float}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	enc := dev.BeginEncoder()
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: tex}}})
	pass.ClearColor(core.RGBA(0x000000, 0))
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, group)
	pass.SetVertexBuffer(0, vertices, 0)
	pass.Draw(3, 0)
	pass.End()
	dev.Submit(enc.Finish())
	var px []byte
	dev.ReadTexture(tex, gpu.TextureRegion{}, func(b []byte, err error) {
		if err != nil {
			t.Fatalf("ReadTexture: %v", err)
		}
		px = b
	})
	drawn := 0
	gotMarks := readUint32s(t, dev, marks, 64)
	for i, m := range gotMarks {
		c := decodePixel(gpu.FormatRGBA32Float, px, i)
		if (c[3] != 0) != (m != 0) {
			t.Errorf("pixel (%d, %d) is drawn %v but marked %d", i%8, i/8, c[3] != 0, m)
		}
		if c[3] != 0 {
			drawn++
			if math.Abs(float64(c[0]-2)) > 1e-4 {
				t.Errorf("pixel (%d, %d) dpdx = %v, want 2", i%8, i/8, c[0])
			}
		}
	}
	if got := readUint32s(t, dev, counter, 1)[0]; int(got) != drawn {
		t.Errorf("count = %d, want the %d drawn pixels", got, drawn)
	}
	if drawn == 0 || drawn == 64 {
		t.Fatalf("the triangle covers %d of 64 pixels, want part of the target", drawn)
	}
}

// An edge anti-aliased with fwidth fades over about a pixel on the software device, as on the host's hardware one, instead of the hard edge a zero derivative drew (#4198).
func TestDerivativeAntialiasedEdgeMatchesHardware(t *testing.T) {
	const body = `let d = length(p - vec2<f32>(16.0, 16.0)) - 10.0;
	let a = clamp(0.5 - d / fwidth(d), 0.0, 1.0);
	return vec4<f32>(a, a, a, 1.0);`
	sr := gpu.NewSoftwareRenderer(32, 32, gpu.FormatUndefined)
	defer sr.Close()
	soft := drawDerivatives(t, sr.Device(), func() {}, 32, 32, fullTarget, body)
	partial := 0
	for _, c := range soft {
		if c[0] > 0.05 && c[0] < 0.95 {
			partial++
		}
	}
	// A circle of radius 10 crosses about 2 * pi * 10 pixels, most of them partly.
	if partial < 40 {
		t.Errorf("%d pixels lie partly inside the circle, want an anti-aliased edge of at least 40", partial)
	}

	r := newHardwareRenderer(t, 32, 32)
	hard := drawDerivatives(t, r.Device(), r.WaitIdle, 32, 32, fullTarget, body)
	// The hardware may take coarse differences where the software takes fine ones, which moves an edge pixel by up to about a tenth.
	off := 0
	for i := range soft {
		if !near4(soft[i], hard[i], 0.12) {
			off++
			if off <= 5 {
				t.Logf("pixel (%d, %d): software %v, hardware %v", i%32, i/32, soft[i], hard[i])
			}
		}
	}
	if off > 0 {
		t.Errorf("%d pixels differ from the hardware render by more than 0.12", off)
	}
}
