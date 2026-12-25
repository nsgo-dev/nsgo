package gpu_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// fragDepthWGSL draws three full-screen triangles at the same interpolated depth, 0.5: red writes depth 0.6, green 0.4 on the left half and 0.8 on the right, and blue 0.5.
const fragDepthWGSL = `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) @interpolate(flat) which: u32,
}

@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> VOut {
	let c = i % 3u;
	var out: VOut;
	out.pos = vec4<f32>(f32((c << 1u) & 2u) * 2.0 - 1.0, f32(c & 2u) * 2.0 - 1.0, 0.5, 1.0);
	out.which = i / 3u;
	return out;
}

struct FOut {
	@location(0) color: vec4<f32>,
	@builtin(frag_depth) depth: f32,
}

@fragment
fn fs_main(in: VOut) -> FOut {
	var out: FOut;
	if (in.which == 0u) {
		out.color = vec4<f32>(1.0, 0.0, 0.0, 1.0);
		out.depth = 0.6;
	} else if (in.which == 1u) {
		out.color = vec4<f32>(0.0, 1.0, 0.0, 1.0);
		out.depth = select(0.8, 0.4, in.pos.x < 2.0);
	} else {
		out.color = vec4<f32>(0.0, 0.0, 1.0, 1.0);
		out.depth = 0.5;
	}
	return out;
}
`

// A fragment's @builtin(frag_depth) replaces its rasterized depth in the depth test and the depth buffer on every backend (#5097).
func TestFragDepthResolvesDepthTest(t *testing.T) {
	mod, err := gpu.CompileWGSL(fragDepthWGSL)
	if err != nil {
		t.Fatalf("gpu.CompileWGSL: %v", err)
	}
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		color, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 4, Height: 4, Format: gpu.FormatRGBA8Unorm, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
		if err != nil {
			t.Fatalf("CreateTexture color: %v", err)
		}
		depth, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 4, Height: 4, Format: gpu.FormatDepth32Float, Usage: gpu.TextureRenderAttachment})
		if err != nil {
			t.Fatalf("CreateTexture depth: %v", err)
		}
		pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:       gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment:     gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Targets:      []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
			DepthStencil: &gpu.DepthStencilState{Format: gpu.FormatDepth32Float, DepthWrite: true, DepthCompare: gpu.CompareLess},
		})
		if err != nil {
			t.Fatalf("CreatePipeline: %v", err)
		}
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{Texture: color}},
			DepthStencil:     &gpu.DepthStencilAttachment{Texture: depth, DepthLoadOp: gpu.LoadClear, DepthStoreOp: gpu.StoreStore, ClearDepth: 1},
		})
		pass.ClearColor(core.RGB(0x000000))
		pass.ClearDepth(1)
		pass.SetPipeline(pipe)
		pass.Draw(9, 0)
		pass.End()
		ct.submit(t, enc)

		px := ct.readTexture(t, color, gpu.TextureRegion{Width: 4, Height: 4})
		for y := range 4 {
			for x := range 4 {
				// Green's 0.4 beats red's 0.6 and blue's 0.5 on the left; on the right green's 0.8 loses to red's 0.6, which blue's 0.5 beats.
				want := [4]byte{0, 255, 0, 255}
				if x >= 2 {
					want = [4]byte{0, 0, 255, 255}
				}
				off := (y*4 + x) * 4
				if got := [4]byte(px[off : off+4]); got != want {
					t.Errorf("%s pixel (%d, %d) = %v, want %v", ct.name, x, y, got, want)
				}
			}
		}
	})
}
