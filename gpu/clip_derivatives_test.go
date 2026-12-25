package gpu_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// clipDerivativesWGSL draws world positions through an orthographic camera centered on u.view.xy that sees u.view.z either way, with uv = world / 16, and writes the uv derivatives scaled by u.view.w, which makes the expected ones 1.
const clipDerivativesWGSL = `
struct U { view: vec4<f32> }
@group(0) @binding(0) var<uniform> u: U;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>((pos - u.view.xy) / u.view.z, 0.5, 1.0);
	out.uv = pos / 16.0;
	return out;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	return vec4<f32>(dpdx(in.uv), dpdy(in.uv)) * u.view.w;
}
`

// A 2-triangle quad on world [0, 16]^2 seen through small orthographic views centered on its diagonal, which runs through two opposite corners of each view's frustum, is clipped into pieces, some of them slivers along the diagonal; its uv derivatives stay those of the quad at every pixel, with no spikes where a 2x2 quad of pixels meets a sliver (#5338).
func TestSoftwareClippedQuadDerivativesAlongDiagonal(t *testing.T) {
	const size = 64
	for _, anti := range []bool{false, true} {
		// The quad splits along the diagonal from (0, 0) to (16, 16), or along the anti-diagonal from (16, 0) to (0, 16).
		quad := []float32{0, 0, 16, 0, 16, 16, 0, 0, 16, 16, 0, 16}
		if anti {
			quad = []float32{16, 0, 16, 16, 0, 16, 16, 0, 0, 16, 0, 0}
		}
		for k := range 12 {
			c := 0.5 + 0.61*float32(k)
			h := 0.25 + 0.0371*float32(k)
			cx, cy := c, c
			if anti {
				cy = 16 - c
			}
			t.Run(fmt.Sprintf("anti %v view %d", anti, k), func(t *testing.T) {
				// One pixel is 2h/size of the world and so moves uv by h/(8*size); v falls as screen y grows.
				got := drawClipDerivatives(t, size, quad, [4]float32{cx, cy, h, 8 * size / h})
				want := [4]float32{1, 0, 0, -1}
				bad := 0
				for i, g := range got {
					if !near4(g, want, 0.02) {
						if bad < 5 {
							t.Errorf("pixel (%d, %d) has scaled derivatives %v, want %v", i%size, i/size, g, want)
						}
						bad++
					}
				}
				if bad > 0 {
					t.Errorf("%d of %d pixels have derivatives off the quad's", bad, len(got))
				}
			})
		}
	}
}

// drawClipDerivatives draws world positions on a size by size RGBA32Float software target with clipDerivativesWGSL and view, and reads it back.
func drawClipDerivatives(t *testing.T, size int, verts []float32, view [4]float32) [][4]float32 {
	t.Helper()
	sr := gpu.NewSoftwareRenderer(size, size, gpu.FormatUndefined)
	t.Cleanup(sr.Close)
	dev := sr.Device()
	mod, err := gpu.CompileWGSL(clipDerivativesWGSL)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	target, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: uint32(size), Height: uint32(size), Format: gpu.FormatRGBA32Float, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	t.Cleanup(func() { target.Close() })
	ub, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageUniform, Data: packFloat32s(view[:]...)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	t.Cleanup(func() { ub.Close() })
	vb, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(verts...)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	t.Cleanup(func() { vb.Close() })
	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 0, Visibility: gpu.StageVertex | gpu.StageFragment, Type: gpu.BindingUniform}})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	t.Cleanup(func() { bgl.Close() })
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{{Binding: 0, Buffer: ub}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	t.Cleanup(func() { bg.Close() })
	pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{bgl},
		VertexBuffers: []gpu.VertexBufferLayout{{Stride: 8, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}}}},
		Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA32Float}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	t.Cleanup(func() { pipe.Close() })
	enc := dev.BeginEncoder()
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: target}}})
	pass.ClearColor(core.RGBA(0x000000, 0))
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, bg)
	pass.SetVertexBuffer(0, vb, 0)
	pass.Draw(uint32(len(verts)/2), 0)
	pass.End()
	dev.Submit(enc.Finish())
	var (
		px      []byte
		readErr error
	)
	dev.ReadTexture(target, gpu.TextureRegion{}, func(b []byte, err error) { px, readErr = b, err })
	if readErr != nil {
		t.Fatalf("ReadTexture: %v", readErr)
	}
	out := make([][4]float32, size*size)
	for i := range out {
		out[i] = decodePixel(gpu.FormatRGBA32Float, px, i)
		for _, v := range out[i] {
			if math.IsNaN(float64(v)) {
				t.Fatalf("pixel %d is NaN", i)
			}
		}
	}
	return out
}
