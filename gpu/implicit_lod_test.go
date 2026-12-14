package gpu_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

const implicitLOD2DWGSL = `
struct Params {
	uvScale: vec2<f32>,
	bias: f32,
	useBias: f32,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	out.uv = (pos * 0.5 + vec2<f32>(0.5, 0.5)) * params.uvScale;
	return out;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	if (params.useBias > 0.5) {
		return textureSampleBias(tex, samp, in.uv, params.bias);
	}
	return textureSample(tex, samp, in.uv);
}
`

func nearColor(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		d := int(x) - int(y)
		if d < 0 {
			return -d
		}
		return d
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol && diff(a.A, b.A) <= tol
}

// makeColoredMipTexture creates a 16x16 5-level mipmapped texture whose mip levels 0..4 hold solid red, green, blue, yellow and white so every selected or blended mip level is directly observable.
func makeColoredMipTexture(t *testing.T, dev *gpu.Device) (*gpu.Texture, [5]color.RGBA) {
	t.Helper()
	colors := [5]color.RGBA{
		{255, 0, 0, 255},     // mip 0 (16x16): red
		{0, 255, 0, 255},     // mip 1 (8x8): green
		{0, 0, 255, 255},     // mip 2 (4x4): blue
		{255, 255, 0, 255},   // mip 3 (2x2): yellow
		{255, 255, 255, 255}, // mip 4 (1x1): white
	}
	tex, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Label:     "implicit-lod-mips",
		Dimension: gpu.Dim2D,
		Width:     16,
		Height:    16,
		MipLevels: 5,
		Format:    gpu.FormatRGBA8Unorm,
		Usage:     gpu.TextureSampled | gpu.TextureCopyDst,
	})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	for lvl := range uint32(5) {
		mw, mh := gpu.MipSize(16, 16, lvl)
		dev.WriteTextureMip(tex, lvl, 0, solidRGBA(int(mw), int(mh), colors[lvl]).Pix, 0)
	}
	return tex, colors
}

func renderImplicitLOD2D(t *testing.T, dev *gpu.Device, wait func(), tex *gpu.Texture, sampDesc gpu.SamplerDesc, width, height int, vertices []float32, uvScaleX, uvScaleY, bias float32, useBias bool) []byte {
	t.Helper()
	mod := gpu.MustCompileWGSL(implicitLOD2DWGSL)
	target, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Width:  uint32(width),
		Height: uint32(height),
		Format: gpu.FormatRGBA8Unorm,
		Usage:  gpu.TextureRenderAttachment | gpu.TextureCopySrc,
	})
	if err != nil {
		t.Fatalf("CreateTexture target: %v", err)
	}
	defer target.Close()
	samp, err := dev.CreateSampler(nil, sampDesc)
	if err != nil {
		t.Fatalf("CreateSampler: %v", err)
	}
	defer samp.Close()
	ub := float32(0)
	if useBias {
		ub = 1
	}
	uBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageUniform,
		Data:  packFloat32s(uvScaleX, uvScaleY, bias, ub),
	})
	if err != nil {
		t.Fatalf("CreateBuffer uniform: %v", err)
	}
	defer uBuf.Close()
	vBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageVertex,
		Data:  packFloat32s(vertices...),
	})
	if err != nil {
		t.Fatalf("CreateBuffer vertex: %v", err)
	}
	defer vBuf.Close()
	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageVertex | gpu.StageFragment, Type: gpu.BindingUniform},
		{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
		{Binding: 2, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	defer bgl.Close()
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: uBuf},
		{Binding: 1, Texture: tex},
		{Binding: 2, Sampler: samp},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	defer bg.Close()
	pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{bgl},
		VertexBuffers: []gpu.VertexBufferLayout{{Stride: 8, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}}}},
		Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	defer pipe.Close()

	enc := dev.BeginEncoder()
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: target}}})
	pass.ClearColor(core.RGBA(0x000000, 0))
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, bg)
	pass.SetVertexBuffer(0, vBuf, 0)
	pass.Draw(uint32(len(vertices)/2), 0)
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
	return px
}

// textureSample computes implicit LOD from 2x2 quad UV derivatives, selecting the expected mip level when minified, clamping to the texture's mip chain and sampler LOD limits, and blending adjacent levels when MipmapFilter is linear (#4344).
func TestSoftwareTextureSampleImplicitLOD(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()
	tex, mips := makeColoredMipTexture(t, dev)
	defer tex.Close()

	nearest := gpu.SamplerDesc{
		MinFilter:    gpu.FilterLinear,
		MagFilter:    gpu.FilterLinear,
		MipmapFilter: gpu.FilterNearest,
		AddressU:     gpu.AddressRepeat,
		AddressV:     gpu.AddressRepeat,
	}
	linear := gpu.SamplerDesc{
		MinFilter:    gpu.FilterLinear,
		MagFilter:    gpu.FilterLinear,
		MipmapFilter: gpu.FilterLinear,
		AddressU:     gpu.AddressRepeat,
		AddressV:     gpu.AddressRepeat,
	}

	// On an 8x8 target with a 16x16 texture, uvScale = s gives du/dx = s/8 and rho = 2*s, so LOD = log2(2*s).
	cases := []struct {
		name    string
		samp    gpu.SamplerDesc
		sx, sy  float32
		bias    float32
		useBias bool
		want    color.RGBA
		tol     int
	}{
		{"magnified_4x", nearest, 0.125, 0.125, 0, false, mips[0], 0},
		{"magnified_2x", nearest, 0.25, 0.25, 0, false, mips[0], 0},
		{"one_to_one", nearest, 0.5, 0.5, 0, false, mips[0], 0},
		{"minified_2x_mip1", nearest, 1.0, 1.0, 0, false, mips[1], 0},
		{"minified_4x_mip2", nearest, 2.0, 2.0, 0, false, mips[2], 0},
		{"minified_8x_mip3", nearest, 4.0, 4.0, 0, false, mips[3], 0},
		{"minified_16x_mip4", nearest, 8.0, 8.0, 0, false, mips[4], 0},
		{"minified_64x_clamped_mip4", nearest, 32.0, 32.0, 0, false, mips[4], 0},
		// Fractional LOD: nearest rounds to the closest mip; linear blends adjacent mips.
		{"fractional_lod1.25_nearest", nearest, float32(math.Pow(2, 0.25)), float32(math.Pow(2, 0.25)), 0, false, mips[1], 0},
		{"fractional_lod1.75_nearest", nearest, float32(math.Pow(2, 0.75)), float32(math.Pow(2, 0.75)), 0, false, mips[2], 0},
		{"fractional_lod1.5_linear", linear, float32(math.Sqrt2), float32(math.Sqrt2), 0, false, color.RGBA{0, 128, 128, 255}, 2},
		{"fractional_lod1.25_linear", linear, float32(math.Pow(2, 0.25)), float32(math.Pow(2, 0.25)), 0, false, color.RGBA{0, 191, 64, 255}, 2},
		{"fractional_lod1.75_linear", linear, float32(math.Pow(2, 0.75)), float32(math.Pow(2, 0.75)), 0, false, color.RGBA{0, 64, 191, 255}, 2},
		// Anisotropic stretch picks log2 of the larger screen-space footprint.
		{"aniso_y_dominant", nearest, 0.5, 4.0, 0, false, mips[3], 0},
		{"aniso_x_dominant", nearest, 4.0, 0.5, 0, false, mips[3], 0},
		// Sampler MinLOD / MaxLOD clamp the implicit LOD.
		{"sampler_min_lod_clamp", gpu.SamplerDesc{MinFilter: gpu.FilterNearest, MagFilter: gpu.FilterNearest, MipmapFilter: gpu.FilterNearest, AddressU: gpu.AddressRepeat, AddressV: gpu.AddressRepeat, MinLOD: 2, MaxLOD: 4}, 0.25, 0.25, 0, false, mips[2], 0},
		{"sampler_max_lod_clamp", gpu.SamplerDesc{MinFilter: gpu.FilterNearest, MagFilter: gpu.FilterNearest, MipmapFilter: gpu.FilterNearest, AddressU: gpu.AddressRepeat, AddressV: gpu.AddressRepeat, MinLOD: 0, MaxLOD: 1}, 8.0, 8.0, 0, false, mips[1], 0},
		// textureSampleBias adds its bias to the implicit LOD.
		{"bias_plus_1_from_mip1", nearest, 1.0, 1.0, 1.0, true, mips[2], 0},
		{"bias_minus_1_from_mip1", nearest, 1.0, 1.0, -1.0, true, mips[0], 0},
		{"bias_fractional_linear", linear, 1.0, 1.0, 2.5, true, color.RGBA{255, 255, 128, 255}, 2},
		// Constant UV (zero derivative, log2(0) = -Inf) stays on mip 0 even with positive bias.
		{"bias_plus_2_constant_uv", nearest, 0.0, 0.0, 2.0, true, mips[0], 0},
		// NaN bias falls back cleanly to mip 0 without NaN output or out-of-bounds mip access.
		{"bias_nan_linear", linear, 1.0, 1.0, float32(math.NaN()), true, mips[0], 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			px := renderImplicitLOD2D(t, dev, func() {}, tex, tc.samp, 8, 8, fullTarget, tc.sx, tc.sy, tc.bias, tc.useBias)
			for i := 0; i < len(px); i += 4 {
				got := color.RGBA{px[i], px[i+1], px[i+2], px[i+3]}
				if !nearColor(got, tc.want, tc.tol) {
					t.Fatalf("pixel (%d, %d) = %+v, want %+v (tol %d)", (i/4)%8, (i/4)/8, got, tc.want, tc.tol)
				}
			}
		})
	}
}

// Partial 2x2 quads along a diagonal triangle edge still compute the full UV derivative via helper lanes and pick the minified mip level (#4344).
func TestSoftwareTextureSampleImplicitLODAtTriangleEdge(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()
	tex, mips := makeColoredMipTexture(t, dev)
	defer tex.Close()

	samp := gpu.SamplerDesc{
		MinFilter:    gpu.FilterNearest,
		MagFilter:    gpu.FilterNearest,
		MipmapFilter: gpu.FilterNearest,
		AddressU:     gpu.AddressRepeat,
		AddressV:     gpu.AddressRepeat,
	}
	px := renderImplicitLOD2D(t, dev, func() {}, tex, samp, 8, 8, edgeTriangle, 2.0, 2.0, 0, false)
	drawn := 0
	for i := 0; i < len(px); i += 4 {
		if px[i+3] == 0 {
			continue
		}
		drawn++
		got := color.RGBA{px[i], px[i+1], px[i+2], px[i+3]}
		if got != mips[2] {
			t.Errorf("pixel (%d, %d) = %+v, want mip 2 %+v", (i/4)%8, (i/4)/8, got, mips[2])
		}
	}
	if drawn == 0 || drawn == 64 {
		t.Fatalf("triangle covered %d of 64 pixels, want partial coverage", drawn)
	}
}

// A non-mipmapped texture (MipLevels=1) stays on level 0 while still selecting MagFilter when magnified and MinFilter when minified (#4344).
func TestSoftwareTextureSampleSingleMipMinMagFilter(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(16, 16, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()

	// 4x4 high-contrast checkerboard on a single mip level.
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			if (x+y)%2 == 0 {
				img.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
			}
		}
	}
	tex, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Dimension: gpu.Dim2D,
		Width:     4,
		Height:    4,
		MipLevels: 1,
		Format:    gpu.FormatRGBA8Unorm,
		Usage:     gpu.TextureSampled | gpu.TextureCopyDst,
	})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	defer tex.Close()
	dev.WriteTextureRGBA(tex, 0, 0, img)

	// Distinct MagFilter (nearest -> crisp 0/255) and MinFilter (linear -> blended grays).
	samp := gpu.SamplerDesc{
		MagFilter: gpu.FilterNearest,
		MinFilter: gpu.FilterLinear,
		AddressU:  gpu.AddressRepeat,
		AddressV:  gpu.AddressRepeat,
	}

	// Magnified 4x (4x4 texture onto 16x16 target, scale=1 -> rho=0.25, LOD=-2): must use MagFilter (nearest), producing only 0 or 255.
	magPx := renderImplicitLOD2D(t, dev, func() {}, tex, samp, 16, 16, fullTarget, 1.0, 1.0, 0, false)
	for i := 0; i < len(magPx); i += 4 {
		r := magPx[i]
		if r != 0 && r != 255 {
			t.Fatalf("magnified pixel (%d, %d) R=%d, want 0 or 255 under MagFilter=Nearest", (i/4)%16, (i/4)/16, r)
		}
	}

	// Minified 2x (4x4 texture onto 16x16 target with scale=8 -> du/dx=0.5, rho=2.0, LOD=1): must use MinFilter (linear), sampling midpoints between checker texels and producing mid-gray.
	minPx := renderImplicitLOD2D(t, dev, func() {}, tex, samp, 16, 16, fullTarget, 8.0, 8.0, 0, false)
	blended := 0
	for i := 0; i < len(minPx); i += 4 {
		if minPx[i] > 16 && minPx[i] < 239 {
			blended++
		}
	}
	if blended == 0 {
		t.Fatalf("minified single-mip texture produced no linear-blended pixels under MinFilter=Linear")
	}
}

// Minified 3D and cubemap textures also select non-zero mip levels from implicit quad derivatives (#4344).
func TestSoftwareTextureSampleImplicitLOD3DAndCube(t *testing.T) {
	t.Run("3d", func(t *testing.T) {
		const src = `
@group(0) @binding(0) var tex: texture_3d<f32>;
@group(0) @binding(1) var samp: sampler;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uvw: vec3<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	let uv = (pos * 0.5 + vec2<f32>(0.5, 0.5)) * 2.0;
	out.uvw = vec3<f32>(uv, 0.5);
	return out;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	return textureSample(tex, samp, in.uvw);
}
`
		sr := gpu.NewSoftwareRenderer(4, 4, gpu.FormatUndefined)
		defer sr.Close()
		dev := sr.Device()
		tex, err := dev.CreateTexture(nil, gpu.TextureDesc{
			Dimension: gpu.Dim3D,
			Width:     8,
			Height:    8,
			Depth:     8,
			MipLevels: 4,
			Format:    gpu.FormatRGBA8Unorm,
			Usage:     gpu.TextureSampled | gpu.TextureCopyDst,
		})
		if err != nil {
			t.Fatalf("CreateTexture 3D: %v", err)
		}
		mipColors := [4]color.RGBA{
			{255, 0, 0, 255},
			{0, 255, 0, 255},
			{0, 0, 255, 255},
			{255, 255, 255, 255},
		}
		for lvl := range uint32(4) {
			mw, mh, md := gpu.MipSize3D(8, 8, 8, lvl)
			slice := solidRGBA(int(mw), int(mh), mipColors[lvl]).Pix
			buf := make([]byte, 0, len(slice)*int(md))
			for range md {
				buf = append(buf, slice...)
			}
			dev.WriteTextureRegion(gpu.TextureWrite{
				Texture:  tex,
				MipLevel: lvl,
				Width:    mw,
				Height:   mh,
				Depth:    md,
			}, buf, gpu.DataLayout{})
		}
		samp, _ := dev.CreateSampler(nil, gpu.SamplerDesc{
			MinFilter:    gpu.FilterNearest,
			MagFilter:    gpu.FilterNearest,
			MipmapFilter: gpu.FilterNearest,
			AddressU:     gpu.AddressRepeat,
			AddressV:     gpu.AddressRepeat,
			AddressW:     gpu.AddressRepeat,
		})
		mod := gpu.MustCompileWGSL(src)
		bgl, _ := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
		})
		bg, _ := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
			{Binding: 0, Texture: tex},
			{Binding: 1, Sampler: samp},
		})
		vb, _ := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(fullTarget...)})
		pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Layouts:       []*gpu.BindGroupLayout{bgl},
			VertexBuffers: []gpu.VertexBufferLayout{{Stride: 8, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}}}},
			Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
		})
		if err != nil {
			t.Fatalf("CreatePipeline 3D: %v", err)
		}
		enc := dev.BeginEncoder()
		p := enc.BeginRenderPass(gpu.RenderPassDesc{})
		p.ClearColor(core.RGB(0x000000))
		p.SetPipeline(pipe)
		p.SetBindGroup(0, bg)
		p.SetVertexBuffer(0, vb, 0)
		p.Draw(6, 0)
		p.End()
		dev.Submit(enc.Finish())

		// 8x8x8 texture over 4x4 target with UV scale 2 -> du/dx = 0.5, rho = 0.5*8 = 4.0 -> LOD = 2 (blue).
		got := sr.Image().RGBAAt(2, 2)
		if got != mipColors[2] {
			t.Fatalf("3D minified pixel = %+v, want mip 2 %+v", got, mipColors[2])
		}
	})

	t.Run("cube", func(t *testing.T) {
		const src = `
@group(0) @binding(0) var envCube: texture_cube<f32>;
@group(0) @binding(1) var envSamp: sampler;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) dir: vec3<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	// Sweep across the +Z face from (-1,-1,1) to (1,1,1): face UV spans [0, 1] across the 4x4 target.
	out.dir = vec3<f32>(pos.x, pos.y, 1.0);
	return out;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	return textureSample(envCube, envSamp, in.dir);
}
`
		sr := gpu.NewSoftwareRenderer(4, 4, gpu.FormatUndefined)
		defer sr.Close()
		dev := sr.Device()
		cube, err := dev.CreateTexture(nil, gpu.TextureDesc{
			Dimension: gpu.DimCube,
			Width:     16,
			Height:    16,
			Layers:    6,
			MipLevels: 5,
			Format:    gpu.FormatRGBA8Unorm,
			Usage:     gpu.TextureSampled | gpu.TextureCopyDst,
		})
		if err != nil {
			t.Fatalf("CreateTexture cube: %v", err)
		}
		mipColors := [5]color.RGBA{
			{255, 0, 0, 255},
			{0, 255, 0, 255},
			{0, 0, 255, 255},
			{255, 255, 0, 255},
			{255, 255, 255, 255},
		}
		for lvl := range uint32(5) {
			mw, mh := gpu.MipSize(16, 16, lvl)
			for face := range uint32(6) {
				dev.WriteCubeFaceRGBA(cube, face, lvl, solidRGBA(int(mw), int(mh), mipColors[lvl]))
			}
		}
		samp, _ := dev.CreateSampler(nil, gpu.SamplerDesc{
			MinFilter:    gpu.FilterNearest,
			MagFilter:    gpu.FilterNearest,
			MipmapFilter: gpu.FilterNearest,
		})
		mod := gpu.MustCompileWGSL(src)
		bgl, _ := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
		})
		bg, _ := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
			{Binding: 0, Texture: cube},
			{Binding: 1, Sampler: samp},
		})
		vb, _ := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(fullTarget...)})
		pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Layouts:       []*gpu.BindGroupLayout{bgl},
			VertexBuffers: []gpu.VertexBufferLayout{{Stride: 8, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}}}},
			Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
		})
		if err != nil {
			t.Fatalf("CreatePipeline cube: %v", err)
		}
		enc := dev.BeginEncoder()
		p := enc.BeginRenderPass(gpu.RenderPassDesc{})
		p.ClearColor(core.RGB(0x000000))
		p.SetPipeline(pipe)
		p.SetBindGroup(0, bg)
		p.SetVertexBuffer(0, vb, 0)
		p.Draw(6, 0)
		p.End()
		dev.Submit(enc.Finish())

		// 16x16 face mapped across 4x4 pixels -> du/dx = 1/4, rho = 4.0 -> LOD = 2 (blue).
		got := sr.Image().RGBAAt(2, 2)
		if got != mipColors[2] {
			t.Fatalf("cube minified pixel = %+v, want mip 2 %+v", got, mipColors[2])
		}
	})
}

// Non-power-of-two textures and odd target edges compute implicit LOD from their texel footprint and helper lanes without losing derivatives at the viewport border (#4344).
func TestSoftwareTextureSampleImplicitLODNPOTAndOddTarget(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(5, 5, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()

	mipColors := [4]color.RGBA{
		{255, 0, 0, 255},     // mip 0 (12x12)
		{0, 255, 0, 255},     // mip 1 (6x6)
		{0, 0, 255, 255},     // mip 2 (3x3)
		{255, 255, 255, 255}, // mip 3 (1x1)
	}
	tex, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Dimension: gpu.Dim2D,
		Width:     12,
		Height:    12,
		MipLevels: 4,
		Format:    gpu.FormatRGBA8Unorm,
		Usage:     gpu.TextureSampled | gpu.TextureCopyDst,
	})
	if err != nil {
		t.Fatalf("CreateTexture NPOT: %v", err)
	}
	defer tex.Close()
	for lvl := range uint32(4) {
		mw, mh := gpu.MipSize(12, 12, lvl)
		dev.WriteTextureMip(tex, lvl, 0, solidRGBA(int(mw), int(mh), mipColors[lvl]).Pix, 0)
	}

	samp := gpu.SamplerDesc{
		MinFilter:    gpu.FilterNearest,
		MagFilter:    gpu.FilterNearest,
		MipmapFilter: gpu.FilterNearest,
		AddressU:     gpu.AddressRepeat,
		AddressV:     gpu.AddressRepeat,
	}
	// On a 5x5 target with a 12x12 texture, uvScale = 2 gives du/dx = 2/5 and rho = 4.8 -> log2(4.8) ≈ 2.26 -> rounds to mip 2 (blue) on every pixel including the odd border (x=4, y=4).
	px := renderImplicitLOD2D(t, dev, func() {}, tex, samp, 5, 5, fullTarget, 2.0, 2.0, 0, false)
	for i := 0; i < len(px); i += 4 {
		got := color.RGBA{px[i], px[i+1], px[i+2], px[i+3]}
		if got != mipColors[2] {
			t.Fatalf("pixel (%d, %d) = %+v, want mip 2 %+v", (i/4)%5, (i/4)/5, got, mipColors[2])
		}
	}
}

// Minified mipmap selection on the software device matches the host's hardware device for nearest and linear mipmap filters (#4344).
func TestTextureSampleImplicitLODMatchesHardware(t *testing.T) {
	hr := newHardwareRenderer(t, 8, 8)
	sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	defer sr.Close()

	sTex, _ := makeColoredMipTexture(t, sr.Device())
	defer sTex.Close()
	hTex, _ := makeColoredMipTexture(t, hr.Device())
	defer hTex.Close()

	cases := []struct {
		name string
		samp gpu.SamplerDesc
		s    float32
	}{
		{"mip1_nearest", gpu.SamplerDesc{MinFilter: gpu.FilterLinear, MagFilter: gpu.FilterLinear, MipmapFilter: gpu.FilterNearest, AddressU: gpu.AddressRepeat, AddressV: gpu.AddressRepeat}, 1.0},
		{"mip2_nearest", gpu.SamplerDesc{MinFilter: gpu.FilterLinear, MagFilter: gpu.FilterLinear, MipmapFilter: gpu.FilterNearest, AddressU: gpu.AddressRepeat, AddressV: gpu.AddressRepeat}, 2.0},
		{"mip1.5_linear", gpu.SamplerDesc{MinFilter: gpu.FilterLinear, MagFilter: gpu.FilterLinear, MipmapFilter: gpu.FilterLinear, AddressU: gpu.AddressRepeat, AddressV: gpu.AddressRepeat}, float32(math.Sqrt2)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			soft := renderImplicitLOD2D(t, sr.Device(), func() {}, sTex, tc.samp, 8, 8, fullTarget, tc.s, tc.s, 0, false)
			hard := renderImplicitLOD2D(t, hr.Device(), hr.WaitIdle, hTex, tc.samp, 8, 8, fullTarget, tc.s, tc.s, 0, false)
			for i := 0; i < len(soft); i += 4 {
				sc := color.RGBA{soft[i], soft[i+1], soft[i+2], soft[i+3]}
				hc := color.RGBA{hard[i], hard[i+1], hard[i+2], hard[i+3]}
				if !nearColor(sc, hc, 4) {
					t.Fatalf("pixel (%d, %d): software %+v != hardware %+v", (i/4)%8, (i/4)/8, sc, hc)
				}
			}
		})
	}
}
