// Package gputest holds scenes that exercise a hardware GPU device, and checks what they draw against the software device, so each backend's tests hold its device to the same results.
package gputest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

// Width and Height are the pixels of the surface CheckOrientation draws into. They differ, so a wrong axis or height shows.
const (
	Width  = 16
	Height = 12
)

// Renderer is what gpu.HardwareRenderer and gpu.SoftwareRenderer share that the checks use.
type Renderer interface {
	Device() *gpu.Device
	WaitIdle()
	LastError() error
}

const orientationWGSL = `
@group(0) @binding(0) var tex: texture_2d<f32>;
@group(0) @binding(1) var samp: sampler;

struct Out {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

// full covers the target, uv running from its top left.
@vertex fn full(@builtin(vertex_index) i: u32) -> Out {
	var o: Out;
	let c = vec2<f32>(f32((i << 1u) & 2u), f32(i & 2u));
	o.pos = vec4<f32>(c.x * 2.0 - 1.0, 1.0 - c.y * 2.0, 0.25 + 0.25 * c.y, 1.0);
	o.uv = c;
	return o;
}

// corner covers the target's top left quarter, counterclockwise.
@vertex fn corner(@builtin(vertex_index) i: u32) -> Out {
	var at = array<vec2<f32>, 6>(
		vec2<f32>(0.0, 0.0), vec2<f32>(0.0, 1.0), vec2<f32>(1.0, 0.0),
		vec2<f32>(1.0, 0.0), vec2<f32>(0.0, 1.0), vec2<f32>(1.0, 1.0));
	var o: Out;
	let c = at[i];
	o.pos = vec4<f32>(c.x - 1.0, 1.0 - c.y, 0.5, 1.0);
	o.uv = c;
	return o;
}

@fragment fn paint(in: Out) -> @location(0) vec4<f32> {
	return vec4<f32>(floor(in.pos.x) * 15.0 / 255.0, floor(in.pos.y) * 20.0 / 255.0, floor(in.uv.y * 5.0) * 50.0 / 255.0, 1.0);
}

@fragment fn slope(in: Out) -> @location(0) vec4<f32> {
	return vec4<f32>(0.5 + 0.5 * sign(dpdx(in.uv.x)), 0.5 + 0.5 * sign(dpdy(in.uv.y)), 0.5 + 0.25 * dpdy(in.pos.y), 1.0);
}

@fragment fn side(in: Out, @builtin(front_facing) front: bool) -> @location(0) vec4<f32> {
	if (front) { return vec4<f32>(0.0, 1.0, in.uv.y, 1.0); }
	return vec4<f32>(1.0, 0.0, in.uv.y, 1.0);
}

@fragment fn sampled(in: Out) -> @location(0) vec4<f32> { return textureSample(tex, samp, in.uv); }

@fragment fn loaded(in: Out) -> @location(0) vec4<f32> { return textureLoad(tex, vec2<i32>(in.pos.xy), 0); }

@fragment fn measured(in: Out) -> @location(0) vec4<f32> {
	return textureLoad(tex, vec2<i32>(in.uv * vec2<f32>(textureDimensions(tex))), 0);
}
`

const orientationDepthWGSL = `
@group(0) @binding(0) var depth: texture_depth_2d;

@vertex fn full(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	let c = vec2<f32>(f32((i << 1u) & 2u), f32(i & 2u));
	return vec4<f32>(c.x * 2.0 - 1.0, 1.0 - c.y * 2.0, 0.0, 1.0);
}

@fragment fn shown(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	let d = textureLoad(depth, vec2<i32>(pos.xy), 0);
	return vec4<f32>(d, d, d, 1.0);
}
`

const orientationComputeWGSL = `
@group(0) @binding(0) var src: texture_2d<f32>;
@group(0) @binding(1) var dst: texture_storage_2d<rgba8unorm, write>;

@compute @workgroup_size(1) fn copy(@builtin(global_invocation_id) id: vec3<u32>) {
	textureStore(dst, vec2<i32>(id.xy), textureLoad(src, vec2<i32>(id.xy), 0));
}
`

// picture is a w-pixel-wide RGBA image a scene drew.
type picture struct {
	name   string
	w      int
	pixels []byte
}

// CheckOrientation holds r, whose surface is Width by Height pixels without a depth buffer, to WebGPU's orientation, the top row first: in what a pass draws into a texture and the surface, at every place that reads the texture back, and in what depends on it, such as viewports, scissors, winding, derivatives and the fragment position. The software device draws the reference.
func CheckOrientation(t *testing.T, r Renderer) {
	sr := gpu.NewSoftwareRenderer(Width, Height, gpu.FormatUndefined)
	defer sr.Close()
	withCompute := r.Device().SupportsCompute() && r.Device().Capabilities().Features.StorageTextures
	withMSAA := r.Device().Capabilities().Features.MSAA4x
	want := orientationPictures(t, sr, withCompute, withMSAA)
	got := orientationPictures(t, r, withCompute, withMSAA)
	for i, w := range want {
		t.Run(w.name, func(t *testing.T) { compare(t, got[i], w) })
	}
}

// compare fails t at the first pixel of got that is not want's.
func compare(t *testing.T, got, want picture) {
	t.Helper()
	if len(got.pixels) != len(want.pixels) {
		t.Fatalf("read %d bytes, want %d", len(got.pixels), len(want.pixels))
	}
	for i := 0; i < len(want.pixels); i += 4 {
		for c := range 4 {
			if d := int(got.pixels[i+c]) - int(want.pixels[i+c]); d < -1 || d > 1 {
				t.Fatalf("pixel (%d, %d) = %v, the software device drew %v", i/4%want.w, i/4/want.w, got.pixels[i:i+4], want.pixels[i:i+4])
			}
		}
	}
}

func orientationPictures(t *testing.T, r Renderer, withCompute, withMSAA bool) []picture {
	t.Helper()
	dev := r.Device()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", dev.Adapter().API, err)
		}
	}
	const format = gpu.FormatRGBA8Unorm
	texture := func(w, h, mips uint32, f gpu.TextureFormat, usage gpu.TextureUsage) *gpu.Texture {
		t.Helper()
		if !f.IsDepth() {
			usage |= gpu.TextureCopySrc | gpu.TextureCopyDst
		}
		tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: w, Height: h, MipLevels: mips, Format: f, Usage: usage | gpu.TextureSampled})
		check(err)
		return tex
	}
	target := func() *gpu.Texture { return texture(Width, Height, 1, format, gpu.TextureRenderAttachment) }

	mod := gpu.MustCompileWGSL(orientationWGSL)
	texLayout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
		{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
	})
	check(err)
	samp, err := dev.CreateSampler(nil, gpu.SamplerDesc{})
	check(err)
	pipeline := func(vs, fs string, edit func(*gpu.PipelineDesc)) *gpu.Pipeline {
		t.Helper()
		desc := gpu.PipelineDesc{
			Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: vs},
			Fragment: gpu.ShaderStage{Module: mod, EntryPoint: fs},
			Targets:  []gpu.ColorTargetState{{Format: format}},
		}
		if fs == "sampled" || fs == "loaded" || fs == "measured" {
			desc.Layouts = []*gpu.BindGroupLayout{texLayout}
		}
		if edit != nil {
			edit(&desc)
		}
		p, err := dev.CreatePipeline(nil, desc)
		check(err)
		return p
	}
	cull := func(front gpu.FrontFace, mode gpu.CullMode) func(*gpu.PipelineDesc) {
		return func(d *gpu.PipelineDesc) { d.Primitive = gpu.PrimitiveState{FrontFace: front, CullMode: mode} }
	}
	paint := pipeline("full", "paint", nil)
	readers := []struct {
		name string
		pipe *gpu.Pipeline
	}{
		{"textureSample", pipeline("full", "sampled", nil)},
		{"textureLoad", pipeline("full", "loaded", nil)},
		{"textureDimensions", pipeline("full", "measured", nil)},
	}
	bind := func(tex *gpu.Texture) *gpu.BindGroup {
		t.Helper()
		g, err := dev.CreateBindGroup(nil, texLayout, []gpu.BindGroupEntry{{Binding: 0, Texture: tex}, {Binding: 1, Sampler: samp}})
		check(err)
		return g
	}

	enc := dev.BeginEncoder()
	// draw runs p over a cleared to, the surface when nil, after what set does to the pass.
	draw := func(to gpu.ColorAttachment, p *gpu.Pipeline, vertices uint32, set func(*gpu.RenderPass)) {
		to.LoadOp, to.StoreOp = gpu.LoadClear, gpu.StoreStore
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{to}})
		pass.SetPipeline(p)
		if set != nil {
			set(pass)
		}
		pass.Draw(vertices, 0)
		pass.End()
	}
	into := func(tex *gpu.Texture) gpu.ColorAttachment { return gpu.ColorAttachment{Texture: tex} }

	var pictures []picture
	read := func(name string, tex *gpu.Texture, region gpu.TextureRegion, w int) {
		t.Helper()
		dev.Submit(enc.Finish())
		enc = dev.BeginEncoder()
		p := picture{name: name, w: w}
		done := false
		receive := func(rgba []byte, err error) {
			check(err)
			p.pixels, done = append([]byte(nil), rgba...), true
		}
		if tex == nil {
			dev.ReadSurface(receive)
		} else {
			dev.ReadTexture(tex, region, receive)
		}
		r.WaitIdle()
		check(r.LastError())
		if !done {
			t.Fatalf("%s: %s was not read back", dev.Adapter().API, name)
		}
		pictures = append(pictures, p)
	}
	whole := gpu.TextureRegion{}
	// show reads tex, Width by Height pixels, back and through every shader read.
	show := func(name string, tex *gpu.Texture) {
		t.Helper()
		read(name+"/read back", tex, whole, Width)
		for _, reader := range readers {
			out, g := target(), bind(tex)
			draw(into(out), reader.pipe, 3, func(p *gpu.RenderPass) { p.SetBindGroup(0, g) })
			read(name+"/"+reader.name, out, whole, Width)
		}
	}

	painted := target()
	draw(into(painted), paint, 3, nil)
	show("drawn", painted)
	read("drawn/read in part", painted, gpu.TextureRegion{X: 3, Y: 1, Width: 7, Height: 4}, 7)

	// The state a pass sets, into a texture and into the surface.
	corner, slope := pipeline("corner", "paint", nil), pipeline("full", "slope", nil)
	view := func(p *gpu.RenderPass) { p.SetViewport(2, 1, 12, 8, 0, 1) }
	clip := func(p *gpu.RenderPass) { p.SetScissor(3, 2, 9, 5) }
	for _, sc := range []struct {
		name     string
		pipe     *gpu.Pipeline
		vertices uint32
		set      func(*gpu.RenderPass)
	}{
		{"position", paint, 3, nil},
		{"corner", corner, 6, nil},
		{"viewport", corner, 6, view},
		{"scissor", paint, 3, clip},
		{"derivatives", slope, 3, nil},
		{"front counterclockwise", pipeline("corner", "side", cull(gpu.FrontCCW, gpu.CullNone)), 6, nil},
		{"front clockwise", pipeline("corner", "side", cull(gpu.FrontCW, gpu.CullNone)), 6, nil},
		{"cull back", pipeline("corner", "side", cull(gpu.FrontCCW, gpu.CullBack)), 6, nil},
		{"cull front", pipeline("corner", "side", cull(gpu.FrontCCW, gpu.CullFront)), 6, nil},
	} {
		tex := target()
		draw(into(tex), sc.pipe, sc.vertices, sc.set)
		read(sc.name+"/texture", tex, whole, Width)
		draw(gpu.ColorAttachment{}, sc.pipe, sc.vertices, sc.set)
		read(sc.name+"/surface", nil, whole, Width)
	}
	g := bind(painted)
	draw(gpu.ColorAttachment{}, readers[0].pipe, 3, func(p *gpu.RenderPass) { p.SetBindGroup(0, g) })
	read("drawn/onto the surface", nil, whole, Width)

	// Drawn and written rows in one texture, by a copy between textures and by an upload over a drawing.
	marks := make([]byte, 5*3*4)
	for i := range marks {
		marks[i] = byte(40 + i*3)
	}
	copied := target()
	draw(into(copied), corner, 6, nil)
	enc.CopyTextureToTexture(gpu.TextureCopy{Texture: painted, OriginX: 1, OriginY: 1}, gpu.TextureCopy{Texture: copied, OriginX: 6, OriginY: 5}, 8, 4, 1)
	show("copied", copied)
	dev.WriteTextureRegion(gpu.TextureWrite{Texture: copied, OriginX: 2, OriginY: 1, Width: 5, Height: 3}, marks, gpu.DataLayout{BytesPerRow: 5 * 4})
	show("written", copied)

	// A pass into a smaller level, shown by a texture whose only level it is copied to.
	mipped := texture(Width*2, Height*2, 2, format, gpu.TextureRenderAttachment)
	draw(gpu.ColorAttachment{Texture: mipped, MipLevel: 1}, paint, 3, clip)
	read("level/read from it", mipped, gpu.TextureRegion{MipLevel: 1}, Width)
	level := target()
	enc.CopyTextureToTexture(gpu.TextureCopy{Texture: mipped, MipLevel: 1}, gpu.TextureCopy{Texture: level}, Width, Height, 1)
	show("level", level)

	// A depth texture, as a shadow pass draws one.
	depthMod := gpu.MustCompileWGSL(orientationDepthWGSL)
	depthLayout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture}})
	check(err)
	depth := texture(Width, Height, 1, gpu.FormatDepth32Float, gpu.TextureRenderAttachment)
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{DepthStencil: &gpu.DepthStencilAttachment{Texture: depth, DepthLoadOp: gpu.LoadClear, DepthStoreOp: gpu.StoreStore, ClearDepth: 1}})
	pass.SetPipeline(pipeline("full", "paint", func(d *gpu.PipelineDesc) {
		d.Fragment, d.Targets = gpu.ShaderStage{}, nil
		d.DepthStencil = &gpu.DepthStencilState{Format: gpu.FormatDepth32Float, DepthWrite: true, DepthCompare: gpu.CompareLess}
	}))
	clip(pass)
	pass.Draw(3, 0)
	pass.End()
	shown, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:   gpu.ShaderStage{Module: depthMod, EntryPoint: "full"},
		Fragment: gpu.ShaderStage{Module: depthMod, EntryPoint: "shown"},
		Layouts:  []*gpu.BindGroupLayout{depthLayout},
		Targets:  []gpu.ColorTargetState{{Format: format}},
	})
	check(err)
	depthGroup, err := dev.CreateBindGroup(nil, depthLayout, []gpu.BindGroupEntry{{Binding: 0, Texture: depth}})
	check(err)
	out := target()
	draw(into(out), shown, 3, func(p *gpu.RenderPass) { p.SetBindGroup(0, depthGroup) })
	read("depth", out, whole, Width)

	if withMSAA {
		rt, err := dev.CreateRenderTarget(nil, gpu.RenderTargetDesc{Width: Width, Height: Height, ColorFormat: format, SampleCount: 4})
		check(err)
		// One triangle with a color linear over the pixel: where in a pixel on an inner edge a device shades is its own choice.
		draw(gpu.ColorAttachment{Texture: rt.Color, ResolveTarget: rt.Resolve}, pipeline("full", "side", func(d *gpu.PipelineDesc) { d.SampleCount = 4 }), 3, view)
		show("resolved", rt.Resolve)
	}
	if withCompute {
		stored := texture(Width, Height, 1, format, gpu.TextureStorageBinding)
		layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTexture},
			{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingStorageTexture},
		})
		check(err)
		pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
			Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(orientationComputeWGSL), EntryPoint: "copy"},
			Layouts: []*gpu.BindGroupLayout{layout},
		})
		check(err)
		g, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Texture: painted}, {Binding: 1, Texture: stored}})
		check(err)
		pass := enc.BeginComputePass()
		pass.SetPipeline(pipe)
		pass.SetBindGroup(0, g)
		check(pass.Dispatch(Width, Height, 1))
		pass.End()
		show("stored by compute", stored)
	}
	return pictures
}
