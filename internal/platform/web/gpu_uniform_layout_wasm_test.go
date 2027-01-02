//go:build js && wasm

package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

const webUniformLayoutsWGSL = `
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
		let r = directMat * vec2<f32>(tiny.x, tiny.y);
		return vec4<f32>(r.x, r.y, tiny.x + tiny.y, 1.0);
	}
	if (q == 1u) {
		let r = packed.m22 * packed.lead;
		return vec4<f32>(r.x, r.y, packed.tail, 1.0);
	}
	if (q == 2u) {
		let r = packed.m32 * vec3<f32>(dynTiny.x, dynTiny.y, 1.0);
		return vec4<f32>(r.x, r.y, dynTiny.y, 1.0);
	}
	let r = matArr[1] * vec2<f32>(0.5, 0.25);
	return vec4<f32>(r.x, r.y, matArr[0][1].y, 1.0);
}
`

func renderUniformLayoutsScene(t *testing.T, dev *gpu.Device, wait func()) []byte {
	t.Helper()
	mod := gpu.MustCompileWGSL(webUniformLayoutsWGSL)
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

	directMatBytes := packF32(0.5, 0.2, 0.25, 0.4)
	tinyBytes := packF32(0.4, 0.2)
	packedBytes := packF32(
		0.5, 0.5,
		0.4, 0.2, 0.6, 0.8,
		0.2, 0.1, 0.4, 0.5, 0.1, 0.2,
		0.75, 0.0,
	)
	align := max(uint64(dev.Limits().MinUniformBufferAlignment), 256)
	dynRing := make([]byte, align+8)
	copy(dynRing[align:], packF32(0.5, 0.4))
	arrBytes := packF32(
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
		{Binding: 0, Buffer: makeUBO(directMatBytes)},
		{Binding: 1, Buffer: makeUBO(tinyBytes)},
		{Binding: 2, Buffer: makeUBO(packedBytes)},
		{Binding: 3, Buffer: makeUBO(dynRing), Offset: 0, Size: 8},
		{Binding: 4, Buffer: makeUBO(arrBytes)},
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
	wait()
	if readErr != nil {
		t.Fatalf("ReadTexture: %v", readErr)
	}
	return pixels
}

// TestWebGPUAndWebGL2UniformLayoutsMatchSoftware verifies that exact-size WGSL uniform buffers (mat2x2, mat3x2, array<mat2x2>, structs with trailing scalars, sub-16-byte structs, and dynamic 8-byte ranges) render identical pixels on WebGL 2, WebGPU, and the software device.
func TestWebGPUAndWebGL2UniformLayoutsMatchSoftware(t *testing.T) {
	soft := gpu.NewSoftwareRenderer(16, 16, gpu.FormatUndefined)
	defer soft.Close()
	want := renderUniformLayoutsScene(t, soft.Device(), soft.WaitIdle)

	onEachGPUBackend(t, func(t *testing.T, backend webgl.BackendKind) {
		r := newTestRenderer(t, backend)
		got := renderUniformLayoutsScene(t, r.Device(), r.WaitIdle)
		if err := r.LastError(); err != nil {
			t.Fatalf("%s error: %v", backend, err)
		}
		if len(got) != len(want) {
			t.Fatalf("%s pixels len = %d, want %d", backend, len(got), len(want))
		}
		for _, pt := range [][2]int{{4, 4}, {12, 4}, {4, 12}, {12, 12}} {
			off := (pt[1]*16 + pt[0]) * 4
			for c := range 4 {
				d := int(got[off+c]) - int(want[off+c])
				if d < -2 || d > 2 {
					t.Errorf("%s pixel (%d,%d) = %v, want %v (software)", backend, pt[0], pt[1], got[off:off+4], want[off:off+4])
					break
				}
			}
		}
	})
}
