package gpu_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

const wgslUniformLayoutsWGSL = `
struct Tiny {
	x: f32,
	y: f32,
}

struct PackedMats {
	lead: vec2<f32>,
	m22: mat2x2<f32>,
	m32: mat3x2<f32>,
	tail: f32,
}

@group(0) @binding(0) var<uniform> directMat: mat2x2<f32>;
@group(0) @binding(1) var<uniform> tiny: Tiny;
@group(0) @binding(2) var<uniform> packed: PackedMats;
@group(0) @binding(3) var<uniform> dynTiny: Tiny;
@group(0) @binding(4) var<uniform> matArr: array<mat2x2<f32>, 2>;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	var pos = array<vec2<f32>, 3>(
		vec2<f32>(-1.0, -1.0),
		vec2<f32>(3.0, -1.0),
		vec2<f32>(-1.0, 3.0),
	);
	return vec4<f32>(pos[vid], 0.0, 1.0);
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	let q = u32(pos.x >= 8.0) + u32(pos.y >= 8.0) * 2u;
	if (q == 0u) {
		// Top-left: exact 16-byte mat2x2 * exact 8-byte Tiny struct.
		let r = directMat * vec2<f32>(tiny.x, tiny.y);
		return vec4<f32>(r.x, r.y, tiny.x + tiny.y, 1.0);
	}
	if (q == 1u) {
		// Top-right: PackedMats with vec2 at 0, mat2x2 at 8, trailing f32 at 48.
		let r = packed.m22 * packed.lead;
		return vec4<f32>(r.x, r.y, packed.tail, 1.0);
	}
	if (q == 2u) {
		// Bottom-left: mat3x2 at offset 24 inside PackedMats + dynamic 8-byte Tiny slice.
		let r = packed.m32 * vec3<f32>(dynTiny.x, dynTiny.y, 1.0);
		return vec4<f32>(r.x, r.y, dynTiny.y, 1.0);
	}
	// Bottom-right: array<mat2x2<f32>, 2> element 1 (WGSL stride 16, offset 16).
	let r = matArr[1] * vec2<f32>(0.5, 0.25);
	return vec4<f32>(r.x, r.y, matArr[0][1].y, 1.0);
}
`

// TestUniformMatCx2AndSub16ByteLayouts verifies that exact-size WGSL uniform buffers containing mat2x2, mat3x2, array<mat2x2>, structs with trailing scalars, and sub-16-byte structs render expected pixels on the software device.
func TestUniformMatCx2AndSub16ByteLayouts(t *testing.T) {
	r := gpu.NewSoftwareRenderer(16, 16, gpu.FormatUndefined)
	defer r.Close()
	dev := r.Device()

	mod := gpu.MustCompileWGSL(wgslUniformLayoutsWGSL)
	rt, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Dimension: gpu.Dim2D,
		Width:     16,
		Height:    16,
		Format:    gpu.FormatRGBA8Unorm,
		Usage:     gpu.TextureRenderAttachment | gpu.TextureCopySrc,
	})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}

	// Exact 16-byte mat2x2<f32>: col0=(0.5, 0.2), col1=(0.25, 0.4)
	// directMat * (0.4, 0.2) = (0.5*0.4 + 0.25*0.2, 0.2*0.4 + 0.4*0.2) = (0.25, 0.16)
	directMatBytes := packFloat32s(0.5, 0.2, 0.25, 0.4)
	// Exact 8-byte Tiny: x=0.4, y=0.2 -> x+y = 0.6
	tinyBytes := packFloat32s(0.4, 0.2)
	// Exact 56-byte PackedMats:
	//   lead (off 0):  (0.5, 0.5)
	//   m22  (off 8):  col0=(0.4, 0.2), col1=(0.6, 0.8) -> m22*(0.5,0.5) = (0.5, 0.5)
	//   m32  (off 24): col0=(0.2, 0.1), col1=(0.4, 0.5), col2=(0.1, 0.2)
	//   tail (off 48): 0.75, pad (off 52): 0.0
	packedBytes := packFloat32s(
		0.5, 0.5,
		0.4, 0.2, 0.6, 0.8,
		0.2, 0.1, 0.4, 0.5, 0.1, 0.2,
		0.75, 0.0,
	)
	// Exact 264-byte ring buffer holding an 8-byte Tiny at offset 256: (0.5, 0.4)
	// m32 * (0.5, 0.4, 1.0) = (0.1 + 0.16 + 0.1, 0.05 + 0.2 + 0.2) = (0.36, 0.45)
	align := max(uint64(dev.Limits().MinUniformBufferAlignment), 256)
	dynRing := make([]byte, align+8)
	copy(dynRing[align:], packFloat32s(0.5, 0.4))
	// Exact 32-byte array<mat2x2<f32>, 2>:
	//   [0]: col0=(0.1, 0.2), col1=(0.3, 0.8) -> [0][1].y = 0.8
	//   [1]: col0=(0.4, 0.6), col1=(0.8, 0.4) -> [1]*(0.5, 0.25) = (0.4, 0.4)
	arrBytes := packFloat32s(
		0.1, 0.2, 0.3, 0.8,
		0.4, 0.6, 0.8, 0.4,
	)

	makeUBO := func(data []byte) *gpu.Buffer {
		b, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageUniform, Data: data})
		if err != nil {
			t.Fatalf("CreateBuffer(len=%d): %v", len(data), err)
		}
		return b
	}
	bDirect := makeUBO(directMatBytes)
	bTiny := makeUBO(tinyBytes)
	bPacked := makeUBO(packedBytes)
	bDyn := makeUBO(dynRing)
	bArr := makeUBO(arrBytes)

	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingUniform},
		{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingUniform},
		{Binding: 2, Visibility: gpu.StageFragment, Type: gpu.BindingUniform},
		{Binding: 3, Visibility: gpu.StageFragment, Type: gpu.BindingUniform, HasDynamicOffset: true},
		{Binding: 4, Visibility: gpu.StageFragment, Type: gpu.BindingUniform},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: bDirect},
		{Binding: 1, Buffer: bTiny},
		{Binding: 2, Buffer: bPacked},
		{Binding: 3, Buffer: bDyn, Offset: 0, Size: 8},
		{Binding: 4, Buffer: bArr},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{bgl},
		Targets:  []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}

	enc := dev.BeginEncoder()
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{
		ColorAttachments: []gpu.ColorAttachment{{
			Texture: rt,
			LoadOp:  gpu.LoadClear,
			StoreOp: gpu.StoreStore,
		}},
	})
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, bg, uint32(align))
	pass.Draw(3, 0)
	pass.End()
	dev.Submit(enc.Finish())

	var pixels []byte
	var readErr error
	dev.ReadTexture(rt, gpu.TextureRegion{Width: 16, Height: 16}, func(rgba []byte, err error) {
		pixels, readErr = rgba, err
	})
	r.WaitIdle()
	if readErr != nil {
		t.Fatalf("ReadTexture: %v", readErr)
	}

	check := func(name string, x, y int, want [4]byte) {
		t.Helper()
		off := (y*16 + x) * 4
		got := [4]byte(pixels[off : off+4])
		for i := range 4 {
			if !closeByte(got[i], want[i]) {
				t.Errorf("%s (%d,%d) = %v, want ~%v", name, x, y, got, want)
				return
			}
		}
	}
	// Top-left: (0.25, 0.16, 0.60, 1.0) -> (64, 41, 153, 255)
	check("top-left directMat*tiny", 4, 4, [4]byte{64, 41, 153, 255})
	// Top-right: (0.50, 0.50, 0.75, 1.0) -> (128, 128, 191, 255)
	check("top-right packed.m22+tail", 12, 4, [4]byte{128, 128, 191, 255})
	// Bottom-left: (0.36, 0.45, 0.40, 1.0) -> (92, 115, 102, 255)
	check("bottom-left packed.m32+dynTiny", 4, 12, [4]byte{92, 115, 102, 255})
	// Bottom-right: (0.40, 0.40, 0.80, 1.0) -> (102, 102, 204, 255)
	check("bottom-right matArr[1]", 12, 12, [4]byte{102, 102, 204, 255})
}
