//go:build windows

package windows

import (
	"encoding/binary"
	"math"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
)

func packF32(vals ...float32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(v))
	}
	return out
}

func packU16(vals ...uint16) []byte {
	out := make([]byte, len(vals)*2)
	for i, v := range vals {
		binary.LittleEndian.PutUint16(out[i*2:], v)
	}
	return out
}

func testPerspectiveRH(fovYRad, aspect, near, far float32) [16]float32 {
	f := float32(1.0 / math.Tan(float64(fovYRad)/2.0))
	return [16]float32{
		f / aspect, 0, 0, 0,
		0, f, 0, 0,
		0, 0, far / (near - far), -1,
		0, 0, (far * near) / (near - far), 0,
	}
}

func testTranslateMat4(tx, ty, tz float32) [16]float32 {
	return [16]float32{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		tx, ty, tz, 1,
	}
}

func testMulMat4(a, b [16]float32) [16]float32 {
	var out [16]float32
	for c := range 4 {
		for r := range 4 {
			var sum float32
			for k := range 4 {
				sum += a[k*4+r] * b[c*4+k]
			}
			out[c*4+r] = sum
		}
	}
	return out
}

// TestD3D11GPULitTexturedDepthMeshAndD2DComposite renders a textured, directional-lit, depth-tested 3D scene on Direct3D 11 (hardware or WARP), verifies CPU readback pixels (BGRA->RGBA swizzle, depth rejection, lighting, texture sampling), verifies Direct2D compositing via painter.drawGPU, and verifies clean COM release on unmount.
func TestD3D11GPULitTexturedDepthMeshAndD2DComposite(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}

	const litTexturedWGSL = `
struct Uniforms {
	mvp: mat4x4<f32>,
	lightDir: vec4<f32>,
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var albedoTex: texture_2d<f32>;
@group(0) @binding(2) var albedoSamp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) normal: vec3<f32>,
	@location(1) uv: vec2<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = u.mvp * vec4<f32>(in.pos, 1.0);
	out.normal = in.normal;
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let n = normalize(in.normal);
	let l = normalize(u.lightDir.xyz);
	let ndl = max(dot(n, l), 0.0);
	let albedo = textureSample(albedoTex, albedoSamp, in.uv);
	let lit = vec3<f32>(0.2) + vec3<f32>(0.8) * ndl;
	return vec4<f32>(albedo.rgb * lit, albedo.a);
}
`
	prog, err := wgsl.CompilePipeline(litTexturedWGSL)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	const pw, ph = 64, 64
	var events []*driver.GPUEvent
	ops := &d3d11NativeOps{scaleFn: func() float32 { return 1 }}
	ctrl := newD3DGPUController(ops, func(ev *driver.GPUEvent) {
		events = append(events, ev)
	})
	defer ctrl.Release()

	ctrl.Configure(driver.GPUViewConfig{
		ColorFormat: driver.GPUFormatBGRA8Unorm,
		DepthFormat: driver.GPUFormatDepth32Float,
		SampleCount: 1,
	})
	if !ctrl.MountOrResize(pw, ph) {
		t.Fatalf("MountOrResize failed; events=%+v", events)
	}

	// Near quad at z = +0.5 (CCW, normal +Z -> full light = 1.0, textured red/green). Far quad at z = -0.5 (CCW, normal +Z, larger rim, textured blue).
	nearVerts := packF32(
		-0.5, -0.5, 0.5, 0, 0, 1, 0, 1,
		0.5, -0.5, 0.5, 0, 0, 1, 1, 1,
		0.5, 0.5, 0.5, 0, 0, 1, 1, 0,
		-0.5, 0.5, 0.5, 0, 0, 1, 0, 0,
	)
	farVerts := packF32(
		-1.0, -1.0, -0.5, 0, 0, 1, 0, 1,
		1.0, -1.0, -0.5, 0, 0, 1, 1, 1,
		1.0, 1.0, -0.5, 0, 0, 1, 1, 0,
		-1.0, 1.0, -0.5, 0, 0, 1, 0, 0,
	)
	indices := packU16(0, 1, 2, 0, 2, 3)

	mvp := testMulMat4(testPerspectiveRH(math.Pi/3, 1.0, 0.1, 20.0), testTranslateMat4(0, 0, -3.0))
	uniformData := append(packF32(mvp[:]...), packF32(0, 0, 1, 0)...)

	// 2x2 near texture: left=red (255,0,0,255), right=green (0,255,0,255).
	nearTexPix := []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		255, 0, 0, 255, 0, 255, 0, 255,
	}
	// 2x2 far texture: solid blue (0,0,255,255).
	farTexPix := []byte{
		0, 0, 255, 255, 0, 0, 255, 255,
		0, 0, 255, 255, 0, 0, 255, 255,
	}

	frame := driver.GPUFrame{
		Generation: 1,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: uint64(len(nearVerts)), Usage: driver.GPUBufferVertex, Data: nearVerts}},
			{Kind: driver.GPUOpCreateBuffer, ID: 2, Buffer: &driver.GPUBufferDesc{Size: uint64(len(farVerts)), Usage: driver.GPUBufferVertex, Data: farVerts}},
			{Kind: driver.GPUOpCreateBuffer, ID: 3, Buffer: &driver.GPUBufferDesc{Size: uint64(len(indices)), Usage: driver.GPUBufferIndex, Data: indices}},
			{Kind: driver.GPUOpCreateBuffer, ID: 4, Buffer: &driver.GPUBufferDesc{Size: uint64(len(uniformData)), Usage: driver.GPUBufferUniform | driver.GPUBufferCopyDst, Data: uniformData}},
			{Kind: driver.GPUOpCreateTexture, ID: 5, Texture: &driver.GPUTextureDesc{Width: 2, Height: 2, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureSampled | driver.GPUTextureCopyDst}},
			{Kind: driver.GPUOpWriteTexture, ID: 5, Data: nearTexPix, TextureDst: driver.GPUTextureCopy{Texture: 5}, DataLayout: driver.GPUDataLayout{BytesPerRow: 8, RowsPerImage: 2}},
			{Kind: driver.GPUOpCreateTexture, ID: 6, Texture: &driver.GPUTextureDesc{Width: 2, Height: 2, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureSampled | driver.GPUTextureCopyDst}},
			{Kind: driver.GPUOpWriteTexture, ID: 6, Data: farTexPix, TextureDst: driver.GPUTextureCopy{Texture: 6}, DataLayout: driver.GPUDataLayout{BytesPerRow: 8, RowsPerImage: 2}},
			{Kind: driver.GPUOpCreateSampler, ID: 7, Sampler: &driver.GPUSamplerDesc{MinFilter: driver.GPUFilterNearest, MagFilter: driver.GPUFilterNearest, AddressU: driver.GPUAddressClampToEdge, AddressV: driver.GPUAddressClampToEdge}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 8, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 9, BindGroup: &driver.GPUBindGroupDesc{Layout: 8, Entries: []driver.GPUBindGroupEntry{
				{Binding: 0, Buffer: 4}, {Binding: 1, Texture: 5}, {Binding: 2, Sampler: 7},
			}}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 10, BindGroup: &driver.GPUBindGroupDesc{Layout: 8, Entries: []driver.GPUBindGroupEntry{
				{Binding: 0, Buffer: 4}, {Binding: 1, Texture: 6}, {Binding: 2, Sampler: 7},
			}}},
			{Kind: driver.GPUOpCreatePipeline, ID: 11, Pipeline: &driver.GPUPipelineDesc{
				Vertex:   driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				Layouts:  []driver.GPUID{8},
				VertexBuffers: []driver.GPUVertexBufferLayout{{
					Stride: 8 * 4,
					Attributes: []driver.GPUVertexAttribute{
						{Location: 0, Offset: 0, Format: driver.GPUVertexFloat32x3},
						{Location: 1, Offset: 3 * 4, Format: driver.GPUVertexFloat32x3},
						{Location: 2, Offset: 6 * 4, Format: driver.GPUVertexFloat32x2},
					},
				}},
				Primitive: driver.GPUPrimitiveState{
					Topology:  driver.GPUTopologyTriangleList,
					FrontFace: driver.GPUFrontCCW,
					CullMode:  driver.GPUCullBack,
				},
				DepthStencil: &driver.GPUDepthStencilState{
					Format:       driver.GPUFormatDepth32Float,
					DepthWrite:   true,
					DepthCompare: driver.GPUCompareLess,
				},
				Targets: []driver.GPUColorTargetState{{Format: driver.GPUFormatBGRA8Unorm}},
			}},
			{Kind: driver.GPUOpReadTexture, ReadbackID: 42, ReadbackSurface: true},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{
				LoadOp:     driver.GPULoadClear,
				StoreOp:    driver.GPUStoreStore,
				ClearColor: driver.RGB(0x10141c),
			}},
			DepthStencil: &driver.GPUDepthStencilAttachment{
				DepthLoadOp:  driver.GPULoadClear,
				DepthStoreOp: driver.GPUStoreDiscard,
				ClearDepth:   1.0,
			},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 11},
				{Kind: driver.GPUCmdSetIndexBuffer, ID: 3, IndexFormat: driver.GPUIndexUint16},
				// Draw near textured quad first.
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 9},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: driver.GPUCmdDrawIndexed, U0: 6},
				// Draw far larger blue quad second: depth test must reject pixels behind near quad.
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 10},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 2},
				{Kind: driver.GPUCmdDrawIndexed, U0: 6},
			},
		}},
		Present: true,
	}

	if !ctrl.Submit(frame) {
		t.Fatalf("Submit did not draw swapchain; events=%+v", events)
	}

	var pixels []byte
	for _, ev := range events {
		if ev.Kind == driver.GPUEventError {
			t.Fatalf("unexpected GPUEventError: code=%d msg=%s", ev.ErrorCode, ev.Message)
		}
		if ev.Kind == driver.GPUEventReadback && ev.ReadbackID == 42 {
			if ev.Message != "" {
				t.Fatalf("ReadSurface failed: %s", ev.Message)
			}
			pixels = ev.Pixels
		}
	}
	if len(pixels) != pw*ph*4 {
		t.Fatalf("readback len = %d, want %d", len(pixels), pw*ph*4)
	}
	pxAt := func(x, y int) [4]byte {
		i := (y*pw + x) * 4
		return [4]byte{pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]}
	}

	// Corner (2, 2): clear color (16, 20, 28, 255).
	if c := pxAt(2, 2); c[0] < 14 || c[0] > 18 || c[1] < 18 || c[1] > 22 || c[2] < 26 || c[2] > 30 || c[3] != 255 {
		t.Errorf("corner pixel = %v, want clear color ~[16 20 28 255]", c)
	}
	// Near quad left half (26, 32): lit red (~255, 0, 0, 255).
	if c := pxAt(26, 32); c[0] < 245 || c[1] > 10 || c[2] > 10 || c[3] != 255 {
		t.Errorf("near-left pixel (26,32) = %v, want lit red (depth test should keep near quad over far blue)", c)
	}
	// Near quad right half (38, 32): lit green (~0, 255, 0, 255).
	if c := pxAt(38, 32); c[1] < 245 || c[0] > 10 || c[2] > 10 || c[3] != 255 {
		t.Errorf("near-right pixel (38,32) = %v, want lit green", c)
	}
	// Far quad outer rim (19, 32): lit blue (~0, 0, 255, 255).
	if c := pxAt(19, 32); c[2] < 245 || c[0] > 10 || c[1] > 10 || c[3] != 255 {
		t.Errorf("far-rim pixel (19,32) = %v, want lit blue", c)
	}

	// Verify Direct2D compositing via painter.drawGPU into an offscreen D2D bitmap.
	w := &window{scale: 1, animator: driver.NewAnimator(nil)}
	v := &view{id: 1, kind: driver.KindGPU, gpuView: &gpuView{w: w, v: nil, ctrl: ctrl}}
	v.gpuView.v = v

	props := bitmapProperties1{format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied, dpiX: 96, dpiY: 96, options: d2dBitmapTarget}
	var target, readable *comObject
	if failed(g.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&target)))) {
		t.Fatal("failed to create D2D target bitmap")
	}
	defer target.release()
	props.options = d2dBitmapCPURead | d2dBitmapCannotDraw
	if failed(g.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&readable)))) {
		t.Fatal("failed to create D2D readable bitmap")
	}
	defer readable.release()

	g.dc.call(dcSetTarget, target.ptr())
	g.dc.callF(rtSetDpi, 0b11, f32(96), f32(96))
	g.dc.call(rtBeginDraw)
	clearCol := colorF{}
	g.dc.call(rtClear, uintptr(unsafe.Pointer(&clearCol)))
	p := newPainter(w, g)
	p.setTransform(identity)
	p.drawGPU(v, identity, pw, ph, 0, false)
	p.release()
	if hr := g.dc.call(rtEndDraw, 0, 0); failed(hr) {
		t.Fatal(hresultError("D2D EndDraw", hr))
	}
	g.dc.call(dcSetTarget, 0)

	readable.call(bitmapCopyFromBitmap, 0, target.ptr(), 0)
	var mapped struct {
		pitch uint32
		bits  *byte
	}
	if failed(readable.call(bitmapMap, d2dMapRead, uintptr(unsafe.Pointer(&mapped)))) {
		t.Fatal("cannot map D2D readable bitmap")
	}
	pix := unsafe.Slice(mapped.bits, int(mapped.pitch)*ph)
	// BGRA order in D2D bitmap: (26, 32) is red -> B<10, G<10, R>245.
	off := 32*int(mapped.pitch) + 26*4
	b0, g0, r0, a0 := pix[off], pix[off+1], pix[off+2], pix[off+3]
	readable.call(bitmapUnmap)
	if r0 < 245 || g0 > 10 || b0 > 10 || a0 != 255 {
		t.Errorf("D2D composited pixel (26,32) BGRA = (%d,%d,%d,%d), want red", b0, g0, r0, a0)
	}

	// Verify full COM Release on unmount clears all retained resource maps.
	v.gpuView.release()
	if len(ctrl.buffers) != 0 || len(ctrl.textures) != 0 || len(ctrl.samplers) != 0 || len(ctrl.pipelines) != 0 || ctrl.swap != nil {
		t.Errorf("unmount release left live resources")
	}
}

// TestD3D11GPUOffscreenTargetBlendInstancedAndScissor verifies offscreen render-to-texture sampling, alpha blending, per-instance vertex buffers with DrawIndexedInstanced, and SetScissor clipping on Direct3D 11.
func TestD3D11GPUOffscreenTargetBlendInstancedAndScissor(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	const texWGSL = `
@group(0) @binding(0) var tex: texture_2d<f32>;
@group(0) @binding(1) var samp: sampler;
struct VIn { @location(0) pos: vec2<f32>, @location(1) uv: vec2<f32>, }
struct VOut { @builtin(position) pos: vec4<f32>, @location(0) uv: vec2<f32>, }
@vertex fn vs_main(in: VIn) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(in.pos, 0.0, 1.0);
	out.uv = in.uv;
	return out;
}
@fragment fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	return textureSample(tex, samp, in.uv);
}
`
	const instWGSL = `
struct VIn {
	@location(0) pos: vec2<f32>,
	@location(1) offset: vec2<f32>,
	@location(2) color: vec4<f32>,
}
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}
@vertex fn vs_main(in: VIn) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(in.pos + in.offset, 0.0, 1.0);
	out.color = in.color;
	return out;
}
@fragment fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	return in.color;
}
`
	texProg, err := wgsl.CompilePipeline(texWGSL)
	if err != nil {
		t.Fatalf("compile texWGSL: %v", err)
	}
	instProg, err := wgsl.CompilePipeline(instWGSL)
	if err != nil {
		t.Fatalf("compile instWGSL: %v", err)
	}

	const pw, ph = 32, 32
	var events []*driver.GPUEvent
	ctrl := newD3DGPUController(&d3d11NativeOps{scaleFn: func() float32 { return 1 }}, func(ev *driver.GPUEvent) {
		events = append(events, ev)
	})
	defer ctrl.Release()
	ctrl.Configure(driver.GPUViewConfig{ColorFormat: driver.GPUFormatBGRA8Unorm, SampleCount: 1})
	if !ctrl.MountOrResize(pw, ph) {
		t.Fatal("MountOrResize failed")
	}

	quadVerts := packF32(
		-1, -1, 0, 1,
		1, -1, 1, 1,
		1, 1, 1, 0,
		-1, 1, 0, 0,
	)
	unitQuad := packF32(
		-1, -1,
		1, -1,
		1, 1,
		-1, 1,
	)
	// Two instances: first shifted left (off-screen/clipped), second centered at (0,0) with 50% red.
	instData := packF32(
		-4, 0, 0, 1, 0, 1,
		0, 0, 1, 0, 0, 0.5,
	)
	indices := packU16(0, 1, 2, 0, 2, 3)

	ctrl.Submit(driver.GPUFrame{
		Generation: 1,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: 1, Texture: &driver.GPUTextureDesc{
				Width: 16, Height: 16, Format: driver.GPUFormatRGBA8Unorm,
				Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureSampled | driver.GPUTextureCopySrc,
			}},
			{Kind: driver.GPUOpCreateSampler, ID: 2, Sampler: &driver.GPUSamplerDesc{MinFilter: driver.GPUFilterNearest, MagFilter: driver.GPUFilterNearest}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 3, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 4, BindGroup: &driver.GPUBindGroupDesc{Layout: 3, Entries: []driver.GPUBindGroupEntry{
				{Binding: 0, Texture: 1}, {Binding: 1, Sampler: 2},
			}}},
			{Kind: driver.GPUOpCreateBuffer, ID: 5, Buffer: &driver.GPUBufferDesc{Size: uint64(len(quadVerts)), Usage: driver.GPUBufferVertex, Data: quadVerts}},
			{Kind: driver.GPUOpCreateBuffer, ID: 6, Buffer: &driver.GPUBufferDesc{Size: uint64(len(unitQuad)), Usage: driver.GPUBufferVertex, Data: unitQuad}},
			{Kind: driver.GPUOpCreateBuffer, ID: 7, Buffer: &driver.GPUBufferDesc{Size: uint64(len(instData)), Usage: driver.GPUBufferVertex, Data: instData}},
			{Kind: driver.GPUOpCreateBuffer, ID: 8, Buffer: &driver.GPUBufferDesc{Size: uint64(len(indices)), Usage: driver.GPUBufferIndex, Data: indices}},
			{Kind: driver.GPUOpCreatePipeline, ID: 9, Pipeline: &driver.GPUPipelineDesc{
				Vertex:   driver.GPUShaderStage{IR: texProg.IR, EntryPoint: "vs_main"},
				Fragment: driver.GPUShaderStage{IR: texProg.IR, EntryPoint: "fs_main"},
				Layouts:  []driver.GPUID{3},
				VertexBuffers: []driver.GPUVertexBufferLayout{{
					Stride: 16,
					Attributes: []driver.GPUVertexAttribute{
						{Location: 0, Offset: 0, Format: driver.GPUVertexFloat32x2},
						{Location: 1, Offset: 8, Format: driver.GPUVertexFloat32x2},
					},
				}},
				Targets: []driver.GPUColorTargetState{{Format: driver.GPUFormatBGRA8Unorm}},
			}},
			{Kind: driver.GPUOpCreatePipeline, ID: 10, Pipeline: &driver.GPUPipelineDesc{
				Vertex:   driver.GPUShaderStage{IR: instProg.IR, EntryPoint: "vs_main"},
				Fragment: driver.GPUShaderStage{IR: instProg.IR, EntryPoint: "fs_main"},
				VertexBuffers: []driver.GPUVertexBufferLayout{
					{
						Stride:   8,
						StepMode: driver.GPUStepVertex,
						Attributes: []driver.GPUVertexAttribute{
							{Location: 0, Offset: 0, Format: driver.GPUVertexFloat32x2},
						},
					},
					{
						Stride:   24,
						StepMode: driver.GPUStepInstance,
						Attributes: []driver.GPUVertexAttribute{
							{Location: 1, Offset: 0, Format: driver.GPUVertexFloat32x2},
							{Location: 2, Offset: 8, Format: driver.GPUVertexFloat32x4},
						},
					},
				},
				Targets: []driver.GPUColorTargetState{{
					Format: driver.GPUFormatBGRA8Unorm,
					Blend: &driver.GPUBlendState{
						Color: driver.GPUBlendComponent{SrcFactor: driver.GPUBlendSrcAlpha, DstFactor: driver.GPUBlendOneMinusSrcAlpha, Operation: driver.GPUBlendAdd},
						Alpha: driver.GPUBlendComponent{SrcFactor: driver.GPUBlendOne, DstFactor: driver.GPUBlendOneMinusSrcAlpha, Operation: driver.GPUBlendAdd},
					},
				}},
			}},
			{Kind: driver.GPUOpReadTexture, ID: 1, ReadbackID: 1, ReadbackRegion: driver.GPUTextureRegion{Width: 16, Height: 16}},
			{Kind: driver.GPUOpReadTexture, ReadbackID: 2, ReadbackSurface: true},
		},
		Passes: []driver.GPUPass{
			// Pass 1: Clear offscreen render target to green (0, 200, 0, 255).
			{
				ColorAttachments: []driver.GPUColorAttachment{{
					Texture:    1,
					LoadOp:     driver.GPULoadClear,
					StoreOp:    driver.GPUStoreStore,
					ClearColor: driver.RGB(0x00c800),
				}},
			},
			// Pass 2: Sample offscreen RT onto swapchain, then blend 50% red ONLY inside right half via SetScissor.
			{
				ColorAttachments: []driver.GPUColorAttachment{{
					LoadOp:     driver.GPULoadClear,
					StoreOp:    driver.GPUStoreStore,
					ClearColor: driver.RGB(0x000000),
				}},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetIndexBuffer, ID: 8, IndexFormat: driver.GPUIndexUint16},
					{Kind: driver.GPUCmdSetPipeline, ID: 9},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 4},
					{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 5},
					{Kind: driver.GPUCmdDrawIndexed, U0: 6},
					{Kind: driver.GPUCmdSetScissor, I0: 16, I1: 0, I2: 16, I3: 32},
					{Kind: driver.GPUCmdSetPipeline, ID: 10},
					{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 6},
					{Kind: driver.GPUCmdSetVertexBuffer, Slot: 1, ID: 7},
					{Kind: driver.GPUCmdDrawIndexedInstanced, U0: 6, U1: 2},
				},
			},
		},
		Present: true,
	})

	var rtPix, swapPix []byte
	for _, ev := range events {
		if ev.Kind == driver.GPUEventError {
			t.Fatalf("unexpected GPUEventError: %+v", ev)
		}
		if ev.Kind == driver.GPUEventReadback {
			if ev.Message != "" {
				t.Fatalf("readback %d error: %s", ev.ReadbackID, ev.Message)
			}
			if ev.ReadbackID == 1 {
				rtPix = ev.Pixels
			} else if ev.ReadbackID == 2 {
				swapPix = ev.Pixels
			}
		}
	}
	if len(rtPix) != 16*16*4 || rtPix[0] > 4 || rtPix[1] < 196 || rtPix[1] > 204 || rtPix[2] > 4 {
		t.Fatalf("offscreen RT first pixel = %v, want ~[0 200 0 255]", rtPix[:min(4, len(rtPix))])
	}
	if len(swapPix) != pw*ph*4 {
		t.Fatalf("swapPix len = %d, want %d", len(swapPix), pw*ph*4)
	}
	// Left half (8, 16) outside scissor: pure offscreen green (~0, 200, 0).
	li := (16*pw + 8) * 4
	if swapPix[li] > 6 || swapPix[li+1] < 194 || swapPix[li+1] > 206 {
		t.Errorf("left unblended pixel = %v, want ~[0 200 0 255]", swapPix[li:li+4])
	}
	// Right half (24, 16) inside scissor: 50% red blended over (0, 200, 0) -> (~128, ~100, 0).
	ri := (16*pw + 24) * 4
	if swapPix[ri] < 120 || swapPix[ri] > 136 || swapPix[ri+1] < 92 || swapPix[ri+1] > 108 {
		t.Errorf("right blended pixel = %v, want ~[128 100 0 255]", swapPix[ri:ri+4])
	}
}

// TestD3D11GPUDeviceRemovedAndRecovery verifies device-removed reporting, resource release, and clean generation-2 recovery on Direct3D 11.
func TestD3D11GPUDeviceRemovedAndRecovery(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	var events []*driver.GPUEvent
	ctrl := newD3DGPUController(&d3d11NativeOps{scaleFn: func() float32 { return 1 }}, func(ev *driver.GPUEvent) {
		events = append(events, ev)
	})
	defer ctrl.Release()

	ctrl.Configure(driver.GPUViewConfig{DepthFormat: driver.GPUFormatDepth32Float, SampleCount: 1})
	if !ctrl.MountOrResize(16, 16) {
		t.Fatal("initial mount failed")
	}
	ctrl.NotifyDeviceLost(dxgiHRErrDeviceRemoved, "simulated DXGI_ERROR_DEVICE_REMOVED")
	if ctrl.swap != nil || !ctrl.lost {
		t.Fatalf("expected swap released and lost=true after NotifyDeviceLost")
	}
	if !ctrl.Recover() {
		t.Fatal("Recover failed")
	}
	if ctrl.generation != 2 || !ctrl.ready || ctrl.lost {
		t.Fatalf("post-recovery state: gen=%d ready=%v lost=%v", ctrl.generation, ctrl.ready, ctrl.lost)
	}
	// Clear + readback on generation 2 must succeed cleanly.
	ctrl.Submit(driver.GPUFrame{
		Generation: 2,
		Ops:        []driver.GPUResourceOp{{Kind: driver.GPUOpReadTexture, ReadbackID: 7, ReadbackSurface: true}},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGB(0x112233)}},
		}},
		Present: true,
	})
	var got []byte
	for _, ev := range events {
		if ev.Kind == driver.GPUEventReadback && ev.ReadbackID == 7 {
			got = ev.Pixels
		}
	}
	if len(got) != 16*16*4 || got[0] != 0x11 || got[1] != 0x22 || got[2] != 0x33 || got[3] != 0xff {
		t.Fatalf("post-recovery pixel = %v, want [17 34 51 255]", got[:min(4, len(got))])
	}
}

func TestD3D11GPUWGSLBufferLayout(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	const src = `
struct P { s: f32, d: vec3f }
@group(0) @binding(0) var<uniform> u: P;
@group(0) @binding(1) var<storage, read> b: array<P>;
@group(0) @binding(2) var<storage, read> q: array<vec3f>;

@vertex fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	if (i == 0u) { return vec4f(-1.0, -1.0, 0.0, 1.0); }
	if (i == 1u) { return vec4f( 3.0, -1.0, 0.0, 1.0); }
	return vec4f(-1.0, 3.0, 0.0, 1.0);
}
@fragment fn fs_main() -> @location(0) vec4f {
	if (arrayLength(&b) != 2u || arrayLength(&q) != 2u) { return vec4f(1.0); }
	let p = b[1];
	return vec4f(u.d + p.d + q[1], u.s + p.s);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}

	const width, height = 8, 8
	var events []*driver.GPUEvent
	ctrl := newD3DGPUController(&d3d11NativeOps{}, func(ev *driver.GPUEvent) {
		events = append(events, ev)
	})
	defer ctrl.Release()
	ctrl.Configure(driver.GPUViewConfig{ColorFormat: driver.GPUFormatBGRA8Unorm, SampleCount: 1})
	if !ctrl.MountOrResize(width, height) {
		t.Fatalf("MountOrResize failed: %+v", events)
	}

	// P.s is at byte 0 and P.d at byte 16, with a stride of 32.
	// The vec3 array has a stride of 16, not 12. Use nonzero padding and
	// distinct unused first elements so a shifted read changes the pixel.
	u := packF32(.25, 1, 1, 1, .125, .25, .5, 1)
	b := packF32(1, 1, 1, 1, 1, 1, 1, 1, .75, 1, 1, 1, .125, .125, .125, 1)
	q := packF32(1, 1, 1, 1, 0, .125, .125, 1)
	frame := driver.GPUFrame{
		Generation: 1,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: uint64(len(u)), Usage: driver.GPUBufferUniform, Data: u}},
			{Kind: driver.GPUOpCreateBuffer, ID: 2, Buffer: &driver.GPUBufferDesc{Size: uint64(len(b)), Usage: driver.GPUBufferStorage, Data: b}},
			{Kind: driver.GPUOpCreateBuffer, ID: 3, Buffer: &driver.GPUBufferDesc{Size: uint64(len(q)), Usage: driver.GPUBufferStorage, Data: q}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 4, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 5, BindGroup: &driver.GPUBindGroupDesc{Layout: 4, Entries: []driver.GPUBindGroupEntry{
				{Binding: 0, Buffer: 1}, {Binding: 1, Buffer: 2}, {Binding: 2, Buffer: 3},
			}}},
			{Kind: driver.GPUOpCreatePipeline, ID: 6, Pipeline: &driver.GPUPipelineDesc{
				Vertex:    driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment:  driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				Layouts:   []driver.GPUID{4},
				Primitive: driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleList},
				Targets:   []driver.GPUColorTargetState{{Format: driver.GPUFormatBGRA8Unorm}},
			}},
			{Kind: driver.GPUOpReadTexture, ReadbackID: 7, ReadbackSurface: true},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 6},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 5},
				{Kind: driver.GPUCmdDraw, U0: 3},
			},
		}},
		Present: true,
	}

	drew := ctrl.Submit(frame)
	var pixels []byte
	for _, ev := range events {
		if ev.Kind == driver.GPUEventError || (ev.Kind == driver.GPUEventReadback && ev.Message != "") {
			t.Fatalf("D3D11 error: %s", ev.Message)
		}
		if ev.Kind == driver.GPUEventReadback && ev.ReadbackID == 7 {
			pixels = ev.Pixels
		}
	}
	if !drew || len(pixels) != width*height*4 {
		t.Fatalf("drew=%t, readback length=%d, want %d", drew, len(pixels), width*height*4)
	}
	center := ((height/2)*width + width/2) * 4
	if got, want := [4]byte(pixels[center:center+4]), [4]byte{64, 128, 191, 255}; got != want {
		t.Errorf("center pixel = %v, want %v", got, want)
	}
}

func TestD3D11DrawIndirect(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 unavailable")
	}
	const src = `
struct Out {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>, @location(1) col: vec4<f32>, @builtin(instance_index) inst: u32) -> Out {
	var out: Out;
	let cx = -0.5 + f32(inst) * 1.0;
	out.pos = vec4<f32>(pos.x + cx, pos.y, 0.0, 1.0);
	out.color = col;
	return out;
}

@fragment
fn fs_main(in: Out) -> @location(0) vec4<f32> {
	return in.color;
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	const width, height = 16, 8
	var events []*driver.GPUEvent
	ctrl := newD3DGPUController(&d3d11NativeOps{}, func(ev *driver.GPUEvent) {
		events = append(events, ev)
	})
	defer ctrl.Release()
	ctrl.Configure(driver.GPUViewConfig{ColorFormat: driver.GPUFormatBGRA8Unorm, SampleCount: 1})
	if !ctrl.MountOrResize(width, height) {
		t.Fatalf("MountOrResize failed: %+v", events)
	}

	packU32 := func(vals ...uint32) []byte {
		out := make([]byte, len(vals)*4)
		for i, v := range vals {
			binary.LittleEndian.PutUint32(out[i*4:], v)
		}
		return out
	}

	verts := packF32(-0.4, -0.8, 0.4, -0.8, 0.4, 0.8, -0.4, -0.8, 0.4, 0.8, -0.4, 0.8)
	idxVerts := packF32(-0.4, -0.8, 0.4, -0.8, 0.4, 0.8, -0.4, 0.8)
	indices := packU16(1, 2, 3, 1, 3, 4) // baseVertex = -1 -> [0, 1, 2, 0, 2, 3]
	colors := packF32(1, 0, 0, 1, 0, 1, 0, 1)
	neg1 := int32(-1)
	indData := packU32(6, 1, 0, 0, 6, 1, 0, uint32(neg1), 1)

	drew := ctrl.Submit(driver.GPUFrame{
		Generation: 1,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: uint64(len(verts)), Usage: driver.GPUBufferVertex, Data: verts}},
			{Kind: driver.GPUOpCreateBuffer, ID: 2, Buffer: &driver.GPUBufferDesc{Size: uint64(len(idxVerts)), Usage: driver.GPUBufferVertex, Data: idxVerts}},
			{Kind: driver.GPUOpCreateBuffer, ID: 3, Buffer: &driver.GPUBufferDesc{Size: uint64(len(indices)), Usage: driver.GPUBufferIndex, Data: indices}},
			{Kind: driver.GPUOpCreateBuffer, ID: 4, Buffer: &driver.GPUBufferDesc{Size: uint64(len(colors)), Usage: driver.GPUBufferVertex, Data: colors}},
			{Kind: driver.GPUOpCreateBuffer, ID: 5, Buffer: &driver.GPUBufferDesc{Size: uint64(len(indData)), Usage: driver.GPUBufferIndirect, Data: indData}},
			{Kind: driver.GPUOpCreatePipeline, ID: 6, Pipeline: &driver.GPUPipelineDesc{
				Vertex:   driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				VertexBuffers: []driver.GPUVertexBufferLayout{
					{Stride: 8, Attributes: []driver.GPUVertexAttribute{{Location: 0, Format: driver.GPUVertexFloat32x2}}},
					{Stride: 16, StepMode: driver.GPUStepInstance, Attributes: []driver.GPUVertexAttribute{{Location: 1, Format: driver.GPUVertexFloat32x4}}},
				},
				Primitive: driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleList},
				Targets:   []driver.GPUColorTargetState{{Format: driver.GPUFormatBGRA8Unorm, WriteMask: driver.GPUColorWriteAll}},
			}},
			{Kind: driver.GPUOpReadTexture, ReadbackID: 7, ReadbackSurface: true},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 6},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 1, ID: 4},
				{Kind: driver.GPUCmdDrawIndirect, ID: 5, Offset: 0},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 2},
				{Kind: driver.GPUCmdSetIndexBuffer, ID: 3, IndexFormat: driver.GPUIndexUint16},
				{Kind: driver.GPUCmdDrawIndexedIndirect, ID: 5, Offset: 16},
			},
		}},
		Present: true,
	})
	var pixels []byte
	for _, ev := range events {
		if ev.Kind == driver.GPUEventError || (ev.Kind == driver.GPUEventReadback && ev.Message != "") {
			t.Fatalf("D3D11 error: %s", ev.Message)
		}
		if ev.Kind == driver.GPUEventReadback && ev.ReadbackID == 7 {
			pixels = ev.Pixels
		}
	}
	if !drew || len(pixels) != width*height*4 {
		t.Fatalf("drew=%t, readback length=%d, want %d", drew, len(pixels), width*height*4)
	}
	left := (4*width + 4) * 4
	right := (4*width + 12) * 4
	if got := [4]byte(pixels[left : left+4]); got != [4]byte{255, 0, 0, 255} {
		t.Errorf("D3D11 DrawIndirect left pixel = %v, want red", got)
	}
	if got := [4]byte(pixels[right : right+4]); got != [4]byte{0, 255, 0, 255} {
		t.Errorf("D3D11 DrawIndexedIndirect right pixel = %v, want green", got)
	}
}

func TestD3D11NativeTimestampQueries(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	const timingWGSL = `
@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	let x = f32((vid & 1u) * 4u) - 1.0;
	let y = f32(((vid >> 1u) & 1u) * 4u) - 1.0;
	return vec4<f32>(x, y, 0.0, 1.0);
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	var acc = pos.xy * 0.001;
	for (var i = 0; i < 64; i = i + 1) {
		acc = vec2<f32>(sin(acc.x + 0.1), cos(acc.y + 0.2));
	}
	return vec4<f32>(acc.x * 0.5 + 0.5, acc.y * 0.5 + 0.5, 0.25, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(timingWGSL)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	var events []*driver.GPUEvent
	ctrl := newD3DGPUController(&d3d11NativeOps{}, func(ev *driver.GPUEvent) { events = append(events, ev) })
	defer ctrl.Release()
	if !ctrl.MountOrResize(256, 256) {
		t.Fatalf("MountOrResize failed: %+v", events)
	}
	var ready *driver.GPUEvent
	for _, ev := range events {
		if ev.Kind == driver.GPUEventDeviceReady {
			ready = ev
		}
	}
	if ready == nil || !ready.Features.TimestampQueries {
		t.Skipf("D3D11 device does not report TimestampQueries: %+v", ready)
	}

	const (
		pipeID  driver.GPUID = 1
		queryID driver.GPUID = 42
	)
	// Warm up pipeline creation on frame 1 (untimed).
	ctrl.Submit(driver.GPUFrame{
		Generation: ready.Generation,
		Ops: []driver.GPUResourceOp{{
			Kind: driver.GPUOpCreatePipeline,
			ID:   pipeID,
			Pipeline: &driver.GPUPipelineDesc{
				Label:     "timing-pipe",
				Vertex:    driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment:  driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				Primitive: driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleList},
				Targets: []driver.GPUColorTargetState{{
					Format: ready.SurfaceFormat,
					Blend: &driver.GPUBlendState{
						Color: driver.GPUBlendComponent{SrcFactor: driver.GPUBlendOne, DstFactor: driver.GPUBlendOne, Operation: driver.GPUBlendAdd},
						Alpha: driver.GPUBlendComponent{SrcFactor: driver.GPUBlendOne, DstFactor: driver.GPUBlendOne, Operation: driver.GPUBlendAdd},
					},
					WriteMask: driver.GPUColorWriteAll,
				}},
			},
		}},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: pipeID},
				{Kind: driver.GPUCmdDraw, U0: 3},
			},
		}},
	})
	events = nil

	heavyCmds := make([]driver.GPUCommand, 0, 201)
	heavyCmds = append(heavyCmds, driver.GPUCommand{Kind: driver.GPUCmdSetPipeline, ID: pipeID})
	for range 200 {
		heavyCmds = append(heavyCmds, driver.GPUCommand{Kind: driver.GPUCmdDraw, U0: 3})
	}
	ctrl.Submit(driver.GPUFrame{
		Generation: ready.Generation,
		Passes: []driver.GPUPass{
			{
				TimingLabel:      "light-pass",
				ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetPipeline, ID: pipeID},
					{Kind: driver.GPUCmdDraw, U0: 3},
				},
			},
			{
				ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadLoad, StoreOp: driver.GPUStoreStore}},
			},
			{
				TimingLabel:      "heavy-pass",
				TimestampQueryID: queryID,
				ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
				Commands:         heavyCmds,
			},
		},
	})
	ctrl.FlushTimings()

	var got []driver.GPUPassTiming
	for _, ev := range events {
		if ev.Kind == driver.GPUEventError {
			t.Fatalf("D3D11 error: %s", ev.Message)
		}
		if ev.Kind == driver.GPUEventPassTimings {
			got = ev.PassTimings
		}
	}
	if len(got) != 2 {
		t.Fatalf("PassTimings len = %d (%+v), want 2", len(got), got)
	}
	if got[0].Label != "light-pass" || got[0].PassIndex != 0 || got[0].QueryID != 0 {
		t.Errorf("got[0] = %+v, want light-pass index 0 query 0", got[0])
	}
	if got[1].Label != "heavy-pass" || got[1].PassIndex != 2 || got[1].QueryID != queryID {
		t.Errorf("got[1] = %+v, want heavy-pass index 2 query %d", got[1], queryID)
	}
	if got[0].Duration <= 0 {
		t.Errorf("light-pass duration = %v, want > 0", got[0].Duration)
	}
	if got[1].Duration <= got[0].Duration {
		t.Errorf("heavy-pass duration (%v) should exceed light-pass duration (%v)", got[1].Duration, got[0].Duration)
	}
}

// TestD3DCompilesCalleeAfterCaller compiles a module that calls functions before declaring them, as WGSL allows and HLSL does not (#4252).
func TestD3DCompilesCalleeAfterCaller(t *testing.T) {
	if err := d3dCompile.Find(); err != nil {
		t.Skip(err)
	}
	const src = `
@group(0) @binding(0) var<uniform> gain: vec4<f32>;

@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(corner(i), 0.0, 1.0);
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	return vec4<f32>(tint(pos.xyz), 1.0);
}

fn tint(c: vec3<f32>) -> vec3<f32> {
	return c * gain.xyz * half();
}

fn corner(i: u32) -> vec2<f32> {
	return vec2<f32>(f32(i & 1u), f32(i >> 1u)) * half();
}

fn half() -> f32 {
	return 0.5;
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	if _, diag := d3dCompileHLSLRaw(out.VertexSource, out.VertexEntry, "vs_5_0", d3dCompileFlagsDefault); diag != "" {
		t.Errorf("vertex: %s\n%s", diag, out.VertexSource)
	}
	if _, diag := d3dCompileHLSLRaw(out.PixelSource, out.PixelEntry, "ps_5_0", d3dCompileFlagsDefault); diag != "" {
		t.Errorf("pixel: %s\n%s", diag, out.PixelSource)
	}
}

// TestD3DCompilesLoopReturnInCallerLoop verifies that FXC accepts functions
// ending in non-breaking loops (left only by return) when called inside a
// caller's loop across scalar, vector, matrix, struct and array return types,
// as well as fragment entry points and view shaders (#4736).
func TestD3DCompilesLoopReturnInCallerLoop(t *testing.T) {
	if err := d3dCompile.Find(); err != nil {
		t.Skip(err)
	}

	t.Run("issue4736_repro", func(t *testing.T) {
		const src = `
@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> output: array<u32>;

fn find(x: u32) -> bool {
	var n = x;
	loop {
		if (n == 0u) {
			return false;
		}
		if (input[n] > 5u) {
			return true;
		}
		n = input[n + 1u];
	}
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	var hits = 0u;
	for (var i = 0u; i < input[0]; i++) {
		if (find(id.x + i)) {
			hits++;
		}
	}
	output[id.x] = hits;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		if _, diag := d3dCompileHLSLRaw(out.ComputeSource, out.ComputeEntry, "cs_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("compute: %s\n%s", diag, out.ComputeSource)
		}
	})

	t.Run("return_types_and_nested_control_flow", func(t *testing.T) {
		const src = `
struct Hit {
	pos: vec3<f32>,
	idx: u32,
	weights: array<f32, 2>,
}

@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> output: array<u32>;

fn retScalar(x: u32) -> u32 {
	for (var n = x; ; n++) {
		for (var j = 0u; j < input[1]; j++) {
			if (input[n + j] > 1u) {
				return n + j;
			}
		}
	}
}

fn retVec(x: u32) -> vec3<f32> {
	var n = x;
	loop {
		if (n == 0u) {
			return vec3<f32>(1.0, 2.0, 3.0);
		}
		n = input[n];
	}
}

fn retMat(x: u32) -> mat2x3<f32> {
	var n = x;
	loop {
		if (n == 0u) {
			return mat2x3<f32>(vec3<f32>(1.0, 0.0, 0.0), vec3<f32>(0.0, 1.0, 0.0));
		}
		n = input[n];
	}
}

fn retStruct(x: u32) -> Hit {
	var n = x;
	if (n == 0u) {
		return Hit(vec3<f32>(0.0), 0u, array<f32, 2>(1.0, 0.0));
	} else {
		loop {
			if (input[n] > 3u) {
				return Hit(vec3<f32>(f32(n)), n, array<f32, 2>(0.5, 0.5));
			}
			n = input[n];
		}
	}
}

fn retArray(x: u32) -> array<u32, 3> {
	switch (x) {
		case 0u: {
			var n = x;
			loop {
				if (input[n] > 0u) {
					return array<u32, 3>(n, n + 1u, n + 2u);
				}
				n = n + 1u;
			}
		}
		default: {
			return array<u32, 3>(x, x, x);
		}
	}
}

fn retIfElse(x: u32) -> u32 {
	if (x > 5u) {
		return 1u;
	} else {
		return 2u;
	}
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	var acc = 0u;
	for (var i = 0u; i < input[0]; i++) {
		acc += retScalar(id.x + i);
		let v = retVec(i);
		let m = retMat(i);
		let h = retStruct(i);
		let a = retArray(i);
		acc += retIfElse(i) + h.idx + a[0] + u32(v.x + m[0].x + h.weights[0]);
	}
	output[id.x] = acc;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		if _, diag := d3dCompileHLSLRaw(out.ComputeSource, out.ComputeEntry, "cs_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("compute: %s\n%s", diag, out.ComputeSource)
		}
	})

	t.Run("fragment_and_view_shader", func(t *testing.T) {
		const pipeSrc = `
@group(0) @binding(0) var<uniform> limit: vec4<f32>;

fn stepLoop(x: f32) -> f32 {
	var v = x;
	loop {
		if (v > limit.x) {
			return v;
		}
		v = v + 0.25;
	}
}

fn maybeDiscard(x: f32) -> f32 {
	if (x < 0.0) {
		discard;
	} else {
		return x;
	}
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	var acc = 0.0;
	for (var i = 0; i < 4; i++) {
		acc += stepLoop(pos.x + f32(i)) + maybeDiscard(pos.y);
	}
	loop {
		if (acc >= 0.0) {
			return vec4<f32>(acc, 0.0, 0.0, 1.0);
		}
		acc = acc + 1.0;
	}
}
`
		prog, err := wgsl.CompilePipeline(pipeSrc)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		if _, diag := d3dCompileHLSLRaw(out.PixelSource, out.PixelEntry, "ps_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("pixel: %s\n%s", diag, out.PixelSource)
		}

		const viewSrc = `
fn pick(x: f32) -> f32 {
	var v = x;
	loop {
		if (v > 0.5) {
			return v;
		}
		v = v + 0.25;
	}
}

fn shade(uv: vec2f) -> vec4f {
	var acc = 0.0;
	let limit = i32(uv.x * 8.0) + 1;
	for (var i = 0; i < limit; i++) {
		acc += pick(uv.x + f32(i) * 0.1);
	}
	loop {
		if (acc >= 0.0) {
			return vec4f(acc, uv.y, 0.0, 1.0);
		}
		acc = acc + 1.0;
	}
}
`
		vprog, err := wgsl.Compile(viewSrc)
		if err != nil {
			t.Fatalf("wgsl.Compile: %v", err)
		}
		_, ps, _, _ := hlsl.Compile(vprog.IR)
		if _, diag := d3dCompileHLSLRaw(ps, "PSMain", "ps_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("view PSMain: %s\n%s", diag, ps)
		}
		frag := hlsl.Fragment(vprog.IR, "ViewFrag", 0, 0) + "\nfloat4 Main(float4 pos : SV_POSITION, float2 uv : TEXCOORD0) : SV_TARGET { return ViewFrag(pos, uv); }\n"
		if _, diag := d3dCompileHLSLRaw(frag, "Main", "ps_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("view Fragment: %s\n%s", diag, frag)
		}
	})
}

// TestD3DCompilesPrivateStructArrayInLoop verifies that FXC compiles compute,
// fragment, and view shaders that dynamically index arrays inside var<private>
// structs in loops without failing with X3511 (#4735).
func TestD3DCompilesPrivateStructArrayInLoop(t *testing.T) {
	if err := d3dCompile.Find(); err != nil {
		t.Skip(err)
	}

	t.Run("issue4735_repro", func(t *testing.T) {
		const src = `
struct Stack {
	items: array<i32, 8>,
	n: u32,
}

@group(0) @binding(0) var<storage, read> input: array<i32>;
@group(0) @binding(1) var<storage, read_write> output: array<i32>;

var<private> stk: Stack;

fn push(v: i32) {
	if (stk.n < 8u) {
		stk.items[stk.n] = v;
		stk.n++;
	}
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	stk.n = 0u;
	for (var i = 0u; i < u32(input[0]); i++) {
		push(input[i + 1u]);
	}
	var s = 0;
	for (var i = 0u; i < stk.n; i++) {
		s += stk.items[i];
	}
	output[id.x] = s;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		if _, diag := d3dCompileHLSLRaw(out.ComputeSource, out.ComputeEntry, "cs_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("compute: %s\n%s", diag, out.ComputeSource)
		}
	})

	t.Run("nested_structs_multiple_arrays_copy_and_ptr", func(t *testing.T) {
		const src = `
struct Meta {
	tag: u32,
	weight: f32,
}

struct Stack {
	items: array<i32, 4>,
	weights: array<f32, 4>,
	n: u32,
}

struct State {
	meta: Meta,
	stack: Stack,
	basis: mat2x3<f32>,
	extra: u32,
}

@group(0) @binding(0) var<storage, read> input: array<i32>;
@group(0) @binding(1) var<storage, read_write> output: array<i32>;

var<private> st: State;
var<private> backup: State;

fn push_pair(v: i32, w: f32) {
	if (st.stack.n < 4u) {
		st.stack.items[st.stack.n] = v;
		st.stack.weights[st.stack.n] = w;
		st.stack.n++;
	}
}

fn sum_state(v: State) -> i32 {
	var acc = i32(v.meta.tag + v.extra) + i32(v.basis[0].x);
	for (var i = 0u; i < v.stack.n; i++) {
		acc += v.stack.items[i] + i32(v.stack.weights[i]);
	}
	return acc;
}

fn reset_state(p: ptr<private, State>) -> u32 {
	p.extra = 3u;
	p.stack.items[0] = 7;
	p.stack.n = 1u;
	return p.extra;
}

fn write_arr(a: ptr<private, array<i32, 4>>, idx: u32, v: i32) {
	(*a)[idx] = v;
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	var total = 0;
	for (var pass = 0u; pass < u32(input[0]); pass++) {
		st = State();
		st.meta = Meta(pass, 1.0);
		st.basis[0] = vec3<f32>(1.0, 2.0, 3.0);
		for (var i = 0u; i < u32(input[1]); i++) {
			push_pair(input[i + 2u], f32(i));
			write_arr(&st.stack.items, i & 3u, input[i + 2u]);
		}
		backup = st;
		let r = reset_state(&backup);
		total += sum_state(st) + sum_state(backup) + i32(r);
	}
	output[id.x] = total;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		if _, diag := d3dCompileHLSLRaw(out.ComputeSource, out.ComputeEntry, "cs_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("compute: %s\n%s", diag, out.ComputeSource)
		}
	})

	t.Run("fragment_and_view_shader", func(t *testing.T) {
		const pipeSrc = `
struct Stack {
	items: array<i32, 8>,
	n: u32,
}

@group(0) @binding(0) var<uniform> limit: vec4<f32>;

var<private> stk: Stack;

fn push(v: i32) {
	if (stk.n < 8u) {
		stk.items[stk.n] = v;
		stk.n++;
	}
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	stk.n = 0u;
	let count = u32(limit.x + pos.x);
	for (var i = 0u; i < count; i++) {
		push(i32(i));
	}
	var s = 0;
	for (var i = 0u; i < stk.n; i++) {
		s += stk.items[i];
	}
	return vec4<f32>(f32(s), 0.0, 0.0, 1.0);
}
`
		prog, err := wgsl.CompilePipeline(pipeSrc)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		if _, diag := d3dCompileHLSLRaw(out.PixelSource, out.PixelEntry, "ps_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("pixel: %s\n%s", diag, out.PixelSource)
		}

		const viewSrc = `
struct Stack {
	items: array<i32, 8>,
	n: u32,
}

var<private> stk: Stack;

fn push(v: i32) {
	if (stk.n < 8u) {
		stk.items[stk.n] = v;
		stk.n++;
	}
}

fn tweak(s: ptr<private, Stack>) -> i32 {
	s.items[0] = s.items[0] + 1;
	return s.items[0];
}

fn shade(uv: vec2f) -> vec4f {
	stk.n = 0u;
	let count = u32(uv.x * 6.0);
	for (var i = 0u; i < count; i++) {
		push(i32(i) + 1);
	}
	let first = tweak(&stk);
	let snap = stk;
	var acc = first + snap.items[0];
	for (var i = 0u; i < stk.n; i++) {
		acc += stk.items[i];
	}
	return vec4f(f32(acc), uv.y, 0.0, 1.0);
}
`
		vprog, err := wgsl.Compile(viewSrc)
		if err != nil {
			t.Fatalf("wgsl.Compile: %v", err)
		}
		_, ps, _, _ := hlsl.Compile(vprog.IR)
		if _, diag := d3dCompileHLSLRaw(ps, "PSMain", "ps_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("view PSMain: %s\n%s", diag, ps)
		}
		frag := hlsl.Fragment(vprog.IR, "ViewFrag", 0, 0) + "\nfloat4 Main(float4 pos : SV_POSITION, float2 uv : TEXCOORD0) : SV_TARGET { return ViewFrag(pos, uv); }\n"
		if _, diag := d3dCompileHLSLRaw(frag, "Main", "ps_5_0", d3dCompileFlagsDefault); diag != "" {
			t.Errorf("view Fragment: %s\n%s", diag, frag)
		}
	})
}

func TestD3D11GPUUniformCbufferExactWGSLOffsets(t *testing.T) {
	t.Run("compute_nested_structs_arrays_matrices_and_small_cbuffer", func(t *testing.T) {
		const src = `
struct Inner1 {
	x: f32,
}

struct Inner2 {
	a: f32,
	b: f32,
}

struct Inner5 {
	a: f32,
	b: f32,
	c: f32,
	d: f32,
	e: f32,
}

struct Elem {
	p: vec3<f32>,
	s: f32,
}

struct Uniforms {
	head: vec4<f32>,           // 0
	in1: Inner1,               // 16
	after1: vec4<f32>,         // 32
	in2: Inner2,               // 48
	after2: vec4<f32>,         // 64
	in5: Inner5,               // 80
	after5: vec4<f32>,         // 112
	v3: vec3<f32>,             // 128
	sAfterV3: f32,             // 140
	padScalar: f32,            // 144
	v2Aligned: vec2<f32>,      // 152
	v2A: vec2<f32>,            // 160
	sMid: f32,                 // 168
	v2B: vec2<f32>,            // 176
	si: i32,                   // 184
	su: u32,                   // 188
	arr3: array<vec3<f32>, 3>, // 192..239
	afterArr3: f32,            // 240
	elems: array<Elem, 2>,     // 256..287
	afterElems: vec4<f32>,     // 288
	m23: mat2x3<f32>,          // 304..335
	afterM23: f32,             // 336
	m33: mat3x3<f32>,          // 352..399
	afterM33: f32,             // 400
	m44: mat4x4<f32>,          // 416..479
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var<uniform> small: Inner2;
@group(0) @binding(2) var<storage, read_write> out: array<f32>;

fn sumInner2(v: Inner2) -> f32 {
	return v.a * 10.0 + v.b;
}

@compute @workgroup_size(2)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let idx = gid.x;
	if (idx == 0u) {
		let arrCopy = u.arr3;
		let m23v = u.m23 * vec2<f32>(2.0, 3.0);
		let m33v = u.m33 * vec3<f32>(1.0, 2.0, 3.0);
		let m44v = u.m44 * vec4<f32>(1.0, 2.0, 3.0, 4.0);
		out[0] = u.head.w;
		out[1] = u.in1.x;
		out[2] = u.after1.x;
		out[3] = sumInner2(u.in2);
		out[4] = u.after2.y;
		out[5] = u.in5.e;
		out[6] = u.after5.z;
		out[7] = u.v3.y;
		out[8] = u.sAfterV3;
		out[9] = u.padScalar;
		out[10] = u.v2Aligned.x + u.v2Aligned.y * 10.0;
		out[11] = u.v2A.x + u.sMid * 10.0 + u.v2B.y * 100.0;
		out[12] = f32(u.si) + f32(u.su) * 100.0;
		out[13] = arrCopy[2].z;
		out[14] = u.afterArr3;
		out[15] = u.afterElems.w;
		out[16] = m23v.x + m23v.y * 10.0 + m23v.z * 100.0;
		out[17] = u.afterM23;
		out[18] = m33v.x + m33v.y * 10.0 + m33v.z * 100.0;
		out[19] = u.afterM33;
		out[20] = m44v.x + m44v.y * 10.0 + m44v.z * 100.0 + m44v.w * 1000.0;
		out[21] = sumInner2(small) + small.b * 100.0;
	}
	let e = u.elems[idx];
	out[22u + idx] = e.p.x + e.p.z * 10.0 + u.elems[idx].s * 100.0;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		uTyp := prog.IR.Bindings[0].Type
		uSize := uTyp.StorageSizeBytes()
		if uSize != 480 {
			t.Fatalf("Uniforms size = %d, want 480", uSize)
		}

		// Fill every word with poison 999.0 so any misaligned or double-padded read fails.
		buf := make([]byte, uSize)
		poison := math.Float32bits(999.0)
		for off := 0; off < uSize; off += 4 {
			binary.LittleEndian.PutUint32(buf[off:], poison)
		}
		putF32 := func(off int, vals ...float32) {
			for i, v := range vals {
				binary.LittleEndian.PutUint32(buf[off+i*4:], math.Float32bits(v))
			}
		}
		putI32 := func(off int, v int32) {
			binary.LittleEndian.PutUint32(buf[off:], uint32(v))
		}
		putU32 := func(off int, v uint32) {
			binary.LittleEndian.PutUint32(buf[off:], v)
		}

		putF32(0, 1, 2, 3, 4)          // head
		putF32(16, 11)                 // in1.x
		putF32(32, 12, 13, 14, 15)     // after1
		putF32(48, 2, 5)               // in2
		putF32(64, 21, 22, 23, 24)     // after2
		putF32(80, 31, 32, 33, 34, 35) // in5
		putF32(112, 41, 42, 43, 44)    // after5
		putF32(128, 51, 52, 53)        // v3
		putF32(140, 54)                // sAfterV3
		putF32(144, 55)                // padScalar
		putF32(152, 3, 6)              // v2Aligned
		putF32(160, 1, 2)              // v2A
		putF32(168, 4)                 // sMid
		putF32(176, 5, 7)              // v2B
		putI32(184, -3)                // si
		putU32(188, 9)                 // su
		putF32(192, 1, 2, 3)           // arr3[0]
		putF32(208, 4, 5, 6)           // arr3[1]
		putF32(224, 7, 8, 9)           // arr3[2]
		putF32(240, 77)                // afterArr3
		putF32(256, 1, 0, 2, 3)        // elems[0]
		putF32(272, 4, 0, 5, 6)        // elems[1]
		putF32(288, 81, 82, 83, 84)    // afterElems
		putF32(304, 1, 2, 3)           // m23 col 0
		putF32(320, 4, 5, 6)           // m23 col 1
		putF32(336, 88)                // afterM23
		putF32(352, 1, 0, 0)           // m33 col 0
		putF32(368, 0, 2, 0)           // m33 col 1
		putF32(384, 0, 0, 3)           // m33 col 2
		putF32(400, 91)                // afterM33
		putF32(416, 1, 0, 0, 0)        // m44 col 0
		putF32(432, 0, 2, 0, 0)        // m44 col 1
		putF32(448, 0, 0, 3, 0)        // m44 col 2
		putF32(464, 0, 0, 0, 4)        // m44 col 3

		// Exact 8-byte WGSL uniform slice (not a multiple of 16).
		smallBuf := packF32(3, 7)

		r := newD3DTestRunner(t, 4, 4)
		uID, sID, outID, bglID, bgID, pipeID := r.id(), r.id(), r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: uID, Buffer: &driver.GPUBufferDesc{Size: uint64(len(buf)), Usage: driver.GPUBufferUniform, Data: buf}},
				{Kind: driver.GPUOpCreateBuffer, ID: sID, Buffer: &driver.GPUBufferDesc{Size: uint64(len(smallBuf)), Usage: driver.GPUBufferUniform, Data: smallBuf}},
				{Kind: driver.GPUOpCreateBuffer, ID: outID, Buffer: &driver.GPUBufferDesc{Size: 24 * 4, Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bglID, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bgID, BindGroup: &driver.GPUBindGroupDesc{Layout: bglID, Entries: []driver.GPUBindGroupEntry{
					{Binding: 0, Buffer: uID},
					{Binding: 1, Buffer: sID},
					{Binding: 2, Buffer: outID},
				}}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipeID, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "cs_main"},
					Layouts: []driver.GPUID{bglID},
				}},
			},
			Passes: []driver.GPUPass{{
				IsCompute: true,
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipeID},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bgID},
					{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
				},
			}},
		})

		raw := r.readBuffer(outID, 0, 24*4)
		want := []float32{
			4,     // head.w
			11,    // in1.x
			12,    // after1.x
			25,    // sumInner2(in2) = 2*10 + 5
			22,    // after2.y
			35,    // in5.e
			43,    // after5.z
			52,    // v3.y
			54,    // sAfterV3
			55,    // padScalar
			63,    // v2Aligned: 3 + 6*10
			741,   // v2A.x(1) + sMid(4)*10 + v2B.y(7)*100
			897,   // -3 + 9*100
			9,     // arrCopy[2].z
			77,    // afterArr3
			84,    // afterElems.w
			2604,  // m23*(2,3) = (14,19,24) -> 14 + 190 + 2400
			88,    // afterM23
			941,   // m33*(1,2,3) = (1,4,9) -> 1 + 40 + 900
			91,    // afterM33
			16941, // m44*(1,2,3,4) = (1,4,9,16) -> 1 + 40 + 900 + 16000
			737,   // sumInner2(small)(37) + 7*100
			321,   // elems[0]: 1 + 2*10 + 3*100
			654,   // elems[1]: 4 + 5*10 + 6*100
		}
		for i, w := range want {
			got := math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
			if got != w {
				t.Errorf("out[%d] = %g, want %g", i, got, w)
			}
		}
	})

	t.Run("render_nested_struct_trailing_fields", func(t *testing.T) {
		const src = `
struct Inner { x: f32 }
struct U {
	a: vec4<f32>,
	s: Inner,
	color: vec3<f32>,
	alpha: f32,
}
@group(0) @binding(0) var<uniform> u: U;

@vertex fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	if (i == 0u) { return vec4<f32>(-1.0, -1.0, 0.0, 1.0); }
	if (i == 1u) { return vec4<f32>( 3.0, -1.0, 0.0, 1.0); }
	return vec4<f32>(-1.0, 3.0, 0.0, 1.0);
}
@fragment fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(u.color + vec3<f32>(u.s.x, 0.0, 0.0), u.alpha);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		// a@0 (16B), s.x@16 (4B + 12B poison), color@32 (12B), alpha@44 (4B) -> 48 bytes.
		uBytes := packF32(
			0, 0, 0, 0,
			0.25, 1, 1, 1,
			0.25, 0.5, 0.75, 1.0,
		)
		r := newD3DTestRunner(t, 8, 8)
		uID, bglID, bgID, pipeID := r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: uID, Buffer: &driver.GPUBufferDesc{Size: uint64(len(uBytes)), Usage: driver.GPUBufferUniform, Data: uBytes}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bglID, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bgID, BindGroup: &driver.GPUBindGroupDesc{Layout: bglID, Entries: []driver.GPUBindGroupEntry{
					{Binding: 0, Buffer: uID},
				}}},
				{Kind: driver.GPUOpCreatePipeline, ID: pipeID, Pipeline: &driver.GPUPipelineDesc{
					Vertex:    driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
					Fragment:  driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
					Layouts:   []driver.GPUID{bglID},
					Primitive: driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleList},
					Targets:   []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
				}},
			},
			Passes: []driver.GPUPass{{
				ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetPipeline, ID: pipeID},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bgID},
					{Kind: driver.GPUCmdDraw, U0: 3},
				},
			}},
		})
		pixels := r.readTexture(0, true, 8, 8)
		center := (4*8 + 4) * 4
		if got, want := [4]byte(pixels[center:center+4]), [4]byte{128, 128, 191, 255}; got != want {
			t.Errorf("center pixel = %v, want %v", got, want)
		}
	})

	t.Run("compute_matCx2_and_sub16_struct_direct_ir", func(t *testing.T) {
		inner := shaderir.Type{
			Main: shaderir.Struct,
			Sub:  []shaderir.Type{{Main: shaderir.Float}, {Main: shaderir.Float}},
		}
		uType := shaderir.Type{
			Main: shaderir.Struct,
			Sub: []shaderir.Type{
				{Main: shaderir.Mat2},   // 0..15
				{Main: shaderir.Float},  // 16..19
				{Main: shaderir.Mat3x2}, // 24..47
				{Main: shaderir.Float},  // 48..51
				{Main: shaderir.Mat4x2}, // 56..87
				{Main: shaderir.Float},  // 88..91
				inner,                   // 92..99
				{Main: shaderir.Float},  // 100..103
			},
		}
		uVar := shaderir.Expr{Type: shaderir.BindingVariable, Index: 0}
		outVar := shaderir.Expr{Type: shaderir.BindingVariable, Index: 1}
		field := func(idx int) shaderir.Expr {
			return shaderir.Expr{
				Type:  shaderir.FieldSelector,
				Exprs: []shaderir.Expr{uVar, {Type: shaderir.StructMember, Index: idx}},
			}
		}
		num := func(n int64) shaderir.Expr {
			return shaderir.Expr{Type: shaderir.NumberExpr, Const: shaderir.MakeInt64(n)}
		}
		fnum := func(v float64) shaderir.Expr {
			return shaderir.Expr{Type: shaderir.NumberExpr, Const: shaderir.MakeFloat64(v)}
		}
		storeOut := func(idx int64, val shaderir.Expr) shaderir.Stmt {
			return shaderir.Stmt{
				Type: shaderir.Assign,
				Exprs: []shaderir.Expr{
					{Type: shaderir.Index, Exprs: []shaderir.Expr{outVar, num(idx)}},
					val,
				},
			}
		}
		gidX := shaderir.Expr{
			Type: shaderir.FieldSelector,
			Exprs: []shaderir.Expr{
				{Type: shaderir.BuiltinInput, Index: int(shaderir.BuiltinGlobalInvocationID)},
				{Type: shaderir.SwizzlingExpr, Swizzling: "x"},
			},
		}
		prog := &shaderir.Program{
			ComputeEntry: "cs_main",
			Bindings: []shaderir.Binding{
				{Group: 0, Binding: 0, Name: "u", Kind: shaderir.BindingUniformBuffer, Type: uType},
				{Group: 0, Binding: 1, Name: "out", Kind: shaderir.BindingStorageBufferReadWrite, Type: shaderir.Type{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}}},
			},
			ComputeFunc: shaderir.ComputeFunc{
				WorkgroupSize: [3]uint32{1, 1, 1},
				Block: &shaderir.Block{
					LocalVars: []shaderir.Type{
						{Main: shaderir.Vec2}, // l0 = m22 * (2, 3)
						{Main: shaderir.Vec2}, // l1 = m32 * (1, 2, 3)
						{Main: shaderir.Vec2}, // l2 = m42 * (1, 2, 3, 4)
						inner,                 // l3 = u.inner
						{Main: shaderir.Vec2}, // l4 = m22[gid.x + 1]
					},
					Stmts: []shaderir.Stmt{
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 0},
								{
									Type: shaderir.Binary, Op: shaderir.MatrixMul,
									Exprs: []shaderir.Expr{
										field(0),
										{Type: shaderir.Call, Exprs: []shaderir.Expr{{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec2F}, fnum(2), fnum(3)}},
									},
								},
							},
						},
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 1},
								{
									Type: shaderir.Binary, Op: shaderir.MatrixMul,
									Exprs: []shaderir.Expr{
										field(2),
										{Type: shaderir.Call, Exprs: []shaderir.Expr{{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec3F}, fnum(1), fnum(2), fnum(3)}},
									},
								},
							},
						},
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 2},
								{
									Type: shaderir.Binary, Op: shaderir.MatrixMul,
									Exprs: []shaderir.Expr{
										field(4),
										{Type: shaderir.Call, Exprs: []shaderir.Expr{{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec4F}, fnum(1), fnum(2), fnum(3), fnum(4)}},
									},
								},
							},
						},
						{
							Type:  shaderir.Assign,
							Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 3}, field(6)},
						},
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 4},
								{Type: shaderir.Index, Exprs: []shaderir.Expr{field(0), {Type: shaderir.Binary, Op: shaderir.Add, Exprs: []shaderir.Expr{gidX, {Type: shaderir.NumberExpr, Const: shaderir.MakeUint64(1), Unsigned: true}}}}},
							},
						},
						storeOut(0, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 0}, {Type: shaderir.SwizzlingExpr, Swizzling: "x"}}}),
						storeOut(1, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 0}, {Type: shaderir.SwizzlingExpr, Swizzling: "y"}}}),
						storeOut(2, field(1)),
						storeOut(3, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 1}, {Type: shaderir.SwizzlingExpr, Swizzling: "x"}}}),
						storeOut(4, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 1}, {Type: shaderir.SwizzlingExpr, Swizzling: "y"}}}),
						storeOut(5, field(3)),
						storeOut(6, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 2}, {Type: shaderir.SwizzlingExpr, Swizzling: "x"}}}),
						storeOut(7, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 2}, {Type: shaderir.SwizzlingExpr, Swizzling: "y"}}}),
						storeOut(8, field(5)),
						storeOut(9, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 3}, {Type: shaderir.StructMember, Index: 0}}}),
						storeOut(10, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 3}, {Type: shaderir.StructMember, Index: 1}}}),
						storeOut(11, field(7)),
						storeOut(12, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 4}, {Type: shaderir.SwizzlingExpr, Swizzling: "x"}}}),
						storeOut(13, shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 4}, {Type: shaderir.SwizzlingExpr, Swizzling: "y"}}}),
					},
				},
			},
		}

		buf := make([]byte, 104)
		poison := math.Float32bits(999.0)
		for off := 0; off < len(buf); off += 4 {
			binary.LittleEndian.PutUint32(buf[off:], poison)
		}
		putF32 := func(off int, vals ...float32) {
			for i, v := range vals {
				binary.LittleEndian.PutUint32(buf[off+i*4:], math.Float32bits(v))
			}
		}
		putF32(0, 1, 2, 3, 4)              // m22: col0=(1,2), col1=(3,4)
		putF32(16, 17)                     // s1
		putF32(24, 1, 2, 3, 4, 5, 6)       // m32: col0=(1,2), col1=(3,4), col2=(5,6)
		putF32(48, 29)                     // s2
		putF32(56, 1, 2, 3, 4, 5, 6, 7, 8) // m42: col0..col3
		putF32(88, 37)                     // s3
		putF32(92, 41, 43)                 // inner
		putF32(100, 47)                    // s4

		r := newD3DTestRunner(t, 4, 4)
		uID, outID, bglID, bgID, pipeID := r.id(), r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: uID, Buffer: &driver.GPUBufferDesc{Size: uint64(len(buf)), Usage: driver.GPUBufferUniform, Data: buf}},
				{Kind: driver.GPUOpCreateBuffer, ID: outID, Buffer: &driver.GPUBufferDesc{Size: 14 * 4, Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bglID, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bgID, BindGroup: &driver.GPUBindGroupDesc{Layout: bglID, Entries: []driver.GPUBindGroupEntry{
					{Binding: 0, Buffer: uID},
					{Binding: 1, Buffer: outID},
				}}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipeID, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog, EntryPoint: "cs_main"},
					Layouts: []driver.GPUID{bglID},
				}},
			},
			Passes: []driver.GPUPass{{
				IsCompute: true,
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipeID},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bgID},
					{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
				},
			}},
		})

		raw := r.readBuffer(outID, 0, 14*4)
		want := []float32{
			11, // m22*(2,3).x = 1*2 + 3*3
			16, // m22*(2,3).y = 2*2 + 4*3
			17, // s1
			22, // m32*(1,2,3).x = 1*1 + 3*2 + 5*3
			28, // m32*(1,2,3).y = 2*1 + 4*2 + 6*3
			29, // s2
			50, // m42*(1,2,3,4).x = 1*1 + 3*2 + 5*3 + 7*4
			60, // m42*(1,2,3,4).y = 2*1 + 4*2 + 6*3 + 8*4
			37, // s3
			41, // inner.a
			43, // inner.b
			47, // s4
			3,  // m22[1].x
			4,  // m22[1].y
		}
		for i, w := range want {
			got := math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
			if got != w {
				t.Errorf("out[%d] = %g, want %g", i, got, w)
			}
		}
	})
}
