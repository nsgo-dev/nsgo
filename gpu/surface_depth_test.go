package gpu_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

const surfaceDepthOrientationWGSL = `
@vertex fn vs_top_depth(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	let pts = array<vec2f, 6>(
		vec2f(-1.0, 0.0), vec2f(1.0, 0.0), vec2f(-1.0, 1.0),
		vec2f(1.0, 0.0), vec2f(1.0, 1.0), vec2f(-1.0, 1.0),
	);
	return vec4f(pts[i], 0.25, 1.0);
}

@vertex fn vs_top_green(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	let pts = array<vec2f, 6>(
		vec2f(-1.0, 0.0), vec2f(1.0, 0.0), vec2f(-1.0, 1.0),
		vec2f(1.0, 0.0), vec2f(1.0, 1.0), vec2f(-1.0, 1.0),
	);
	return vec4f(pts[i], 0.0, 1.0);
}

@vertex fn vs_full_red(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	let pts = array<vec2f, 3>(vec2f(-1.0, -1.0), vec2f(3.0, -1.0), vec2f(-1.0, 3.0));
	return vec4f(pts[i], 0.5, 1.0);
}

@vertex fn vs_right_red(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	let pts = array<vec2f, 6>(
		vec2f(0.0, -1.0), vec2f(1.0, -1.0), vec2f(0.0, 1.0),
		vec2f(1.0, -1.0), vec2f(1.0, 1.0), vec2f(0.0, 1.0),
	);
	return vec4f(pts[i], 0.5, 1.0);
}

@fragment fn fs_red() -> @location(0) vec4f { return vec4f(1.0, 0.0, 0.0, 1.0); }
@fragment fn fs_green() -> @location(0) vec4f { return vec4f(0.0, 1.0, 0.0, 1.0); }
`

// TestSurfaceColorPassWithDepthTextureOrientation verifies that a render pass
// drawing color to the surface while binding an explicit offscreen depth
// texture keeps top-row-first orientation across depth testing, LoadOp Clear,
// LoadOp Load, and StoreOp Store on both software and hardware GPUs (#5986).
func TestSurfaceColorPassWithDepthTextureOrientation(t *testing.T) {
	type target struct {
		name      string
		dev       *gpu.Device
		wait      func()
		lastError func() error
		image     func() (*image.RGBA, error)
	}
	run := func(t *testing.T, tg target) {
		dev := tg.dev
		mod := gpu.MustCompileWGSL(surfaceDepthOrientationWGSL)

		depth, err := dev.CreateTexture(nil, gpu.TextureDesc{
			Width:  8,
			Height: 8,
			Format: gpu.FormatDepth32Float,
			Usage:  gpu.TextureRenderAttachment,
		})
		if err != nil {
			t.Fatalf("%s CreateTexture depth: %v", tg.name, err)
		}
		defer depth.Close()

		depthPrepassPipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:       gpu.ShaderStage{Module: mod, EntryPoint: "vs_top_depth"},
			DepthStencil: &gpu.DepthStencilState{Format: gpu.FormatDepth32Float, DepthWrite: true, DepthCompare: gpu.CompareAlways},
		})
		if err != nil {
			t.Fatalf("%s CreatePipeline depth prepass: %v", tg.name, err)
		}
		defer depthPrepassPipe.Close()

		fullRedPipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:       gpu.ShaderStage{Module: mod, EntryPoint: "vs_full_red"},
			Fragment:     gpu.ShaderStage{Module: mod, EntryPoint: "fs_red"},
			Targets:      []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
			DepthStencil: &gpu.DepthStencilState{Format: gpu.FormatDepth32Float, DepthCompare: gpu.CompareLess},
		})
		if err != nil {
			t.Fatalf("%s CreatePipeline full red: %v", tg.name, err)
		}
		defer fullRedPipe.Close()

		topGreenSurfacePipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_top_green"},
			Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_green"},
			Targets:  []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
		})
		if err != nil {
			t.Fatalf("%s CreatePipeline top green: %v", tg.name, err)
		}
		defer topGreenSurfacePipe.Close()

		rightRedPipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:       gpu.ShaderStage{Module: mod, EntryPoint: "vs_right_red"},
			Fragment:     gpu.ShaderStage{Module: mod, EntryPoint: "fs_red"},
			Targets:      []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
			DepthStencil: &gpu.DepthStencilState{Format: gpu.FormatDepth32Float, DepthCompare: gpu.CompareLess},
		})
		if err != nil {
			t.Fatalf("%s CreatePipeline right red: %v", tg.name, err)
		}
		defer rightRedPipe.Close()

		black := color.RGBA{A: 255}
		red := color.RGBA{R: 255, A: 255}
		green := color.RGBA{G: 255, A: 255}
		blue := color.RGBA{B: 255, A: 255}

		// 1. Depth-only prepass writes 0.25 only to the top half (bottom cleared to 1.0);
		// surface-color pass clears to black, loads depth, and draws fullscreen red at z=0.5.
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{
			DepthStencil: &gpu.DepthStencilAttachment{
				Texture:      depth,
				DepthLoadOp:  gpu.LoadClear,
				DepthStoreOp: gpu.StoreStore,
				ClearDepth:   1.0,
			},
		})
		pass.SetPipeline(depthPrepassPipe)
		pass.Draw(6, 0)
		pass.End()

		pass = enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{
				LoadOp:     gpu.LoadClear,
				StoreOp:    gpu.StoreStore,
				ClearColor: core.RGB(0x000000),
			}},
			DepthStencil: &gpu.DepthStencilAttachment{
				Texture:      depth,
				DepthLoadOp:  gpu.LoadLoad,
				DepthStoreOp: gpu.StoreStore,
			},
		})
		pass.SetPipeline(fullRedPipe)
		pass.Draw(3, 0)
		pass.End()

		dev.Submit(enc.Finish())
		tg.wait()
		if err := tg.lastError(); err != nil {
			t.Fatalf("%s device error (clear+depth): %v", tg.name, err)
		}
		img, err := tg.image()
		if err != nil {
			t.Fatalf("%s image (clear+depth): %v", tg.name, err)
		}
		if got := img.RGBAAt(4, 1); got != black {
			t.Errorf("%s top pixel (4, 1) = %v, want black %v (occluded by top-half depth 0.25)", tg.name, got, black)
		}
		if got := img.RGBAAt(4, 6); got != red {
			t.Errorf("%s bottom pixel (4, 6) = %v, want red %v (depth 1.0 passes z=0.5)", tg.name, got, red)
		}

		// 2. Non-symmetric surface pattern (top half green, bottom half blue) drawn
		// directly to the surface must stay upright through LoadOp Load + StoreOp Store
		// when a subsequent surface-color pass binds the explicit depth texture.
		enc = dev.BeginEncoder()
		pass = enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{
				LoadOp:     gpu.LoadClear,
				StoreOp:    gpu.StoreStore,
				ClearColor: core.RGB(0x0000ff),
			}},
		})
		pass.SetPipeline(topGreenSurfacePipe)
		pass.Draw(6, 0)
		pass.End()

		pass = enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{
				LoadOp:  gpu.LoadLoad,
				StoreOp: gpu.StoreStore,
			}},
			DepthStencil: &gpu.DepthStencilAttachment{
				Texture:      depth,
				DepthLoadOp:  gpu.LoadLoad,
				DepthStoreOp: gpu.StoreStore,
			},
		})
		pass.SetPipeline(rightRedPipe)
		pass.Draw(6, 0)
		pass.End()

		dev.Submit(enc.Finish())
		tg.wait()
		if err := tg.lastError(); err != nil {
			t.Fatalf("%s device error (load+depth): %v", tg.name, err)
		}
		img, err = tg.image()
		if err != nil {
			t.Fatalf("%s image (load+depth): %v", tg.name, err)
		}
		for _, probe := range []struct {
			label string
			x, y  int
			want  color.RGBA
		}{
			{"top-left loaded green", 1, 1, green},
			{"top-right depth-occluded loaded green", 6, 1, green},
			{"bottom-left loaded blue", 1, 6, blue},
			{"bottom-right drawn red", 6, 6, red},
		} {
			if got := img.RGBAAt(probe.x, probe.y); got != probe.want {
				t.Errorf("%s %s pixel (%d, %d) = %v, want %v", tg.name, probe.label, probe.x, probe.y, got, probe.want)
			}
		}
	}

	t.Run("software", func(t *testing.T) {
		sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
		defer sr.Close()
		run(t, target{
			name:      "software",
			dev:       sr.Device(),
			wait:      sr.WaitIdle,
			lastError: sr.LastError,
			image:     func() (*image.RGBA, error) { return sr.Image(), nil },
		})
	})
	t.Run("hardware", func(t *testing.T) {
		hr := newHardwareRenderer(t, 8, 8)
		run(t, target{
			name:      string(hr.Device().Adapter().API),
			dev:       hr.Device(),
			wait:      hr.WaitIdle,
			lastError: hr.LastError,
			image:     hr.Image,
		})
	})
}
