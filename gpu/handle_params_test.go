package gpu_test

import (
	"image/color"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// handleParamsWGSL samples two depth textures and two color textures through helper functions that take the texture, and the sampler, as parameters, one of them through a second helper.
const handleParamsWGSL = `
@group(0) @binding(0) var depth_a: texture_depth_2d;
@group(0) @binding(1) var depth_b: texture_depth_2d;
@group(0) @binding(2) var samp: sampler;
@group(0) @binding(3) var color_a: texture_2d<f32>;
@group(0) @binding(4) var color_b: texture_2d<f32>;
@group(0) @binding(5) var shadow_samp: sampler_comparison;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	out.uv = pos * vec2<f32>(0.5, -0.5) + vec2<f32>(0.5, 0.5);
	return out;
}

fn read_depth(tex: texture_depth_2d, uv: vec2<f32>) -> f32 {
	return textureSampleLevel(tex, samp, uv, 0);
}

fn lit(tex: texture_depth_2d, s: sampler_comparison, uv: vec2<f32>, ref: f32) -> f32 {
	return textureSampleCompareLevel(tex, s, uv, ref);
}

fn read_color(tex: texture_2d<f32>, s: sampler, uv: vec2<f32>) -> vec4<f32> {
	return textureSampleLevel(tex, s, uv, 0.0);
}

fn read_color_twice_removed(tex: texture_2d<f32>, s: sampler, uv: vec2<f32>) -> vec4<f32> {
	return read_color(tex, s, uv);
}

fn width_of(tex: texture_2d<f32>) -> f32 {
	return f32(textureDimensions(tex).x);
}

fn texel(tex: texture_2d<f32>) -> vec4<f32> {
	return textureLoad(tex, vec2<i32>(0, 0), 0);
}

@fragment
fn fs_depth(in: VOut) -> @location(0) vec4<f32> {
	let a = read_depth(depth_a, in.uv);
	let b = read_depth(depth_b, in.uv);
	return vec4<f32>(a, b, lit(depth_a, shadow_samp, in.uv, 0.5), lit(depth_b, shadow_samp, in.uv, 0.5));
}

@fragment
fn fs_color(in: VOut) -> @location(0) vec4<f32> {
	let a = read_color(color_a, samp, in.uv);
	let b = read_color_twice_removed(color_b, samp, in.uv);
	return vec4<f32>(a.r, b.r, width_of(color_b) / 8.0, texel(color_b).g);
}
`

// A helper function that takes a texture or a sampler as a parameter samples, loads and measures the one each call passes, on the software device and the host's hardware one (#5335).
func TestTextureAndSamplerParameters(t *testing.T) {
	devices := []struct {
		name string
		dev  func(t *testing.T) (*gpu.Device, func())
	}{
		{"software", func(t *testing.T) (*gpu.Device, func()) {
			r := gpu.NewSoftwareRenderer(4, 4, gpu.FormatUndefined)
			t.Cleanup(r.Close)
			return r.Device(), func() {}
		}},
		{"hardware", func(t *testing.T) (*gpu.Device, func()) {
			r := newHardwareRenderer(t, 4, 4)
			return r.Device(), r.WaitIdle
		}},
	}
	for _, d := range devices {
		t.Run(d.name, func(t *testing.T) {
			dev, wait := d.dev(t)
			got := drawHandleParams(t, dev, wait)
			// depth_a holds 0.25 and depth_b 0.75, so only depth_a is nearer than the 0.5 the comparisons take; color_a's red is 0.2, and color_b, 4 texels wide, has red 0.6 and green 0.4.
			want := map[string][4]float32{
				"fs_depth": {0.25, 0.75, 0, 1},
				"fs_color": {0.2, 0.6, 0.5, 0.4},
			}
			for entry, px := range got {
				if !near4(px, want[entry], 0.01) {
					t.Errorf("%s drew %v, want %v", entry, px, want[entry])
				}
			}
		})
	}
}

// drawHandleParams draws a full target with each of handleParamsWGSL's fragment entry points on an RGBA16Float target and returns the center pixel each drew.
func drawHandleParams(t *testing.T, dev *gpu.Device, wait func()) map[string][4]float32 {
	t.Helper()
	mod, err := gpu.CompileWGSL(handleParamsWGSL)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	depthTex := func(clear float32) *gpu.Texture {
		tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 4, Height: 4, Format: gpu.FormatDepth32Float, Usage: gpu.TextureRenderAttachment | gpu.TextureSampled})
		if err != nil {
			t.Skipf("CreateTexture(Depth32Float): %v", err)
		}
		t.Cleanup(func() { tex.Close() })
		enc := dev.BeginEncoder()
		enc.BeginRenderPass(gpu.RenderPassDesc{DepthStencil: &gpu.DepthStencilAttachment{Texture: tex, DepthLoadOp: gpu.LoadClear, DepthStoreOp: gpu.StoreStore, ClearDepth: clear}}).End()
		dev.Submit(enc.Finish())
		return tex
	}
	colorTex := func(size int, c color.RGBA) *gpu.Texture {
		tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: uint32(size), Height: uint32(size), Format: gpu.FormatRGBA8Unorm, Usage: gpu.TextureSampled | gpu.TextureCopyDst})
		if err != nil {
			t.Fatalf("CreateTexture: %v", err)
		}
		t.Cleanup(func() { tex.Close() })
		dev.WriteTextureMip(tex, 0, 0, solidRGBA(size, size, c).Pix, 0)
		return tex
	}
	samp, err := dev.CreateSampler(nil, gpu.SamplerDesc{MinFilter: gpu.FilterNearest, MagFilter: gpu.FilterNearest, AddressU: gpu.AddressClampToEdge, AddressV: gpu.AddressClampToEdge})
	if err != nil {
		t.Fatalf("CreateSampler: %v", err)
	}
	t.Cleanup(func() { samp.Close() })
	shadowSamp, err := dev.CreateSampler(nil, gpu.SamplerDesc{MinFilter: gpu.FilterNearest, MagFilter: gpu.FilterNearest, AddressU: gpu.AddressClampToEdge, AddressV: gpu.AddressClampToEdge, Compare: gpu.CompareLess})
	if err != nil {
		t.Fatalf("CreateSampler(comparison): %v", err)
	}
	t.Cleanup(func() { shadowSamp.Close() })
	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
		{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
		{Binding: 2, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
		{Binding: 3, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
		{Binding: 4, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
		{Binding: 5, Visibility: gpu.StageFragment, Type: gpu.BindingComparisonSampler},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	t.Cleanup(func() { bgl.Close() })
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
		{Binding: 0, Texture: depthTex(0.25)},
		{Binding: 1, Texture: depthTex(0.75)},
		{Binding: 2, Sampler: samp},
		{Binding: 3, Texture: colorTex(2, color.RGBA{51, 0, 0, 255})},
		{Binding: 4, Texture: colorTex(4, color.RGBA{153, 102, 0, 255})},
		{Binding: 5, Sampler: shadowSamp},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	t.Cleanup(func() { bg.Close() })
	vb, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(fullTarget...)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	t.Cleanup(func() { vb.Close() })
	out := map[string][4]float32{}
	for _, entry := range []string{"fs_depth", "fs_color"} {
		target, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 4, Height: 4, Format: gpu.FormatRGBA16Float, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
		if err != nil {
			t.Skipf("CreateTexture(RGBA16Float): %v", err)
		}
		t.Cleanup(func() { target.Close() })
		pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: entry},
			Layouts:       []*gpu.BindGroupLayout{bgl},
			VertexBuffers: []gpu.VertexBufferLayout{{Stride: 8, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}}}},
			Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA16Float}},
		})
		if err != nil {
			t.Fatalf("CreatePipeline(%s): %v", entry, err)
		}
		t.Cleanup(func() { pipe.Close() })
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: target}}})
		pass.ClearColor(core.RGBA(0x000000, 0))
		pass.SetPipeline(pipe)
		pass.SetBindGroup(0, bg)
		pass.SetVertexBuffer(0, vb, 0)
		pass.Draw(uint32(len(fullTarget)/2), 0)
		pass.End()
		dev.Submit(enc.Finish())
		var (
			px      []byte
			readErr error
		)
		dev.ReadTexture(target, gpu.TextureRegion{}, func(b []byte, err error) { px, readErr = b, err })
		wait()
		if readErr != nil {
			t.Fatalf("ReadTexture: %v", readErr)
		}
		if len(px) != 4*4*8 {
			t.Fatalf("ReadTexture read %d bytes, want %d", len(px), 4*4*8)
		}
		out[entry] = decodePixel(gpu.FormatRGBA16Float, px, 2*4+2)
	}
	return out
}
