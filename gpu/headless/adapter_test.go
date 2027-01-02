package headless_test

import (
	"encoding/binary"
	"errors"
	"math"
	"runtime"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// adapterWGSL fills the target with a color computed from the pixel, so that a constant cannot pass for it.
const adapterWGSL = `
@vertex fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	let x = f32(i & 1u) * 4.0 - 1.0;
	let y = f32(i >> 1u) * 4.0 - 1.0;
	return vec4<f32>(x, y, 0.0, 1.0);
}
@fragment fn fs(@builtin(position) p: vec4<f32>) -> @location(0) vec4<f32> {
	let cell = floor(p.xy);
	return vec4<f32>(cell.x * 16.0 / 255.0, cell.y * 32.0 / 255.0, fract(cell.x * 0.5) * 2.0, 1.0);
}
`

// adapters are the choices the tests below make a renderer with.
var adapters = []struct {
	name   string
	choice gpu.AdapterChoice
}{{"hardware", gpu.AdapterHardware}, {"hardware first", gpu.AdapterHardwareFirst}, {"software", gpu.AdapterSoftware}}

// checkAdapter skips the test where the machine lacks the adapter asked for, and fails it when the renderer has another. The kinds of adapter it finds go to found.
func checkAdapter(t *testing.T, choice gpu.AdapterChoice, r *gpu.HardwareRenderer, err error, found map[gpu.AdapterChoice]bool) {
	t.Helper()
	if errors.Is(err, gpu.ErrUnsupported) {
		if choice == gpu.AdapterHardwareFirst && (found[gpu.AdapterHardware] || found[gpu.AdapterSoftware]) {
			t.Fatalf("no adapter beside those found before: %v", err)
		}
		if choice != gpu.AdapterHardware && runtime.GOOS == "windows" {
			t.Fatalf("Windows always has WARP: %v", err)
		}
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	a := r.Device().Adapter()
	t.Logf("%+v", a)
	want := choice == gpu.AdapterSoftware || choice == gpu.AdapterHardwareFirst && !found[gpu.AdapterHardware]
	if a.Software != want {
		t.Fatalf("Adapter() = %+v, want Software %v", a, want)
	}
	found[choice] = true
}

// TestAdaptersDraw draws with a translated shader on every adapter the machine has and reads the pixels back (#5360).
func TestAdaptersDraw(t *testing.T) {
	found := map[gpu.AdapterChoice]bool{}
	for _, tc := range adapters {
		t.Run(tc.name, func(t *testing.T) {
			r, err := gpu.NewHardwareRendererFromConfig(8, 4, gpu.HardwareRendererConfig{DepthFormat: gpu.FormatDepth24Plus, Adapter: tc.choice})
			checkAdapter(t, tc.choice, r, err, found)
			dev := r.Device()
			mod := gpu.MustCompileWGSL(adapterWGSL)
			pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
				Vertex:       gpu.ShaderStage{Module: mod, EntryPoint: "vs"},
				Fragment:     gpu.ShaderStage{Module: mod, EntryPoint: "fs"},
				DepthStencil: &gpu.DepthStencilState{Format: gpu.FormatDepth24Plus, DepthWrite: true, DepthCompare: gpu.CompareLess},
				Targets:      []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
			})
			if err != nil {
				t.Fatal(err)
			}
			enc := dev.BeginEncoder()
			p := enc.BeginRenderPass(gpu.RenderPassDesc{})
			p.ClearColor(core.RGB(0x336699))
			p.ClearDepth(1)
			p.SetPipeline(pipe)
			p.Draw(3, 0)
			p.End()
			dev.Submit(enc.Finish())
			img, err := r.Image()
			if err != nil {
				t.Fatal(err)
			}
			if err := r.LastError(); err != nil {
				t.Fatal(err)
			}
			for y := range 4 {
				for x := range 8 {
					got := img.RGBAAt(x, y)
					if want := [4]uint8{uint8(x * 16), uint8(y * 32), uint8(x % 2 * 255), 255}; [4]uint8{got.R, got.G, got.B, got.A} != want {
						t.Fatalf("pixel (%d, %d) = %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}

// TestAdaptersCompute runs a translated compute shader on every adapter the machine has and reads its buffer back (#5360).
func TestAdaptersCompute(t *testing.T) {
	found := map[gpu.AdapterChoice]bool{}
	for _, tc := range adapters {
		t.Run(tc.name, func(t *testing.T) {
			r, err := gpu.NewComputeRendererFromConfig(gpu.ComputeRendererConfig{Adapter: tc.choice})
			checkAdapter(t, tc.choice, r, err, found)
			dev := r.Device()
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingStorage}})
			if err != nil {
				t.Fatal(err)
			}
			pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
				Compute: gpu.ShaderStage{EntryPoint: "main", Module: gpu.MustCompileWGSL(`
@group(0) @binding(0) var<storage, read_write> data: array<u32>;
@compute @workgroup_size(4) fn main(@builtin(global_invocation_id) id: vec3<u32>) { data[id.x] = id.x * id.x + 7u; }
`)},
				Layouts: []*gpu.BindGroupLayout{layout},
			})
			if err != nil {
				t.Fatal(err)
			}
			buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Size: 16 * 4, Usage: gpu.UsageStorage | gpu.UsageCopySrc})
			if err != nil {
				t.Fatal(err)
			}
			group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: buf}})
			if err != nil {
				t.Fatal(err)
			}
			enc := dev.BeginEncoder()
			p := enc.BeginComputePass()
			p.SetPipeline(pipe)
			p.SetBindGroup(0, group)
			if err := p.Dispatch(4, 1, 1); err != nil {
				t.Fatal(err)
			}
			p.End()
			dev.Submit(enc.Finish())
			var data []byte
			dev.ReadBuffer(buf, 0, 16*4, func(b []byte, e error) { data, err = b, e })
			r.WaitIdle()
			if err := errors.Join(err, r.LastError()); err != nil {
				t.Fatal(err)
			}
			if len(data) != 16*4 {
				t.Fatalf("read %d bytes, want 64", len(data))
			}
			for i := range uint32(16) {
				if got := binary.LittleEndian.Uint32(data[i*4:]); got != i*i+7 {
					t.Fatalf("data[%d] = %d, want %d", i, got, i*i+7)
				}
			}
		})
	}
}

const adapterUniformLayoutsWGSL = `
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

func packF32(vals ...float32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(v))
	}
	return out
}

func renderUniformLayoutsOn(t *testing.T, dev *gpu.Device, wait func()) []byte {
	t.Helper()
	mod := gpu.MustCompileWGSL(adapterUniformLayoutsWGSL)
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
	align := max(uint64(dev.Limits().MinUniformBufferAlignment), 256)
	dynRing := make([]byte, align+8)
	copy(dynRing[align:], packF32(0.5, 0.4))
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
		{Binding: 0, Buffer: makeUBO(packF32(0.5, 0.2, 0.25, 0.4))},
		{Binding: 1, Buffer: makeUBO(packF32(0.4, 0.2))},
		{Binding: 2, Buffer: makeUBO(packF32(
			0.5, 0.5,
			0.4, 0.2, 0.6, 0.8,
			0.2, 0.1, 0.4, 0.5, 0.1, 0.2,
			0.75, 0.0,
		))},
		{Binding: 3, Buffer: makeUBO(dynRing), Offset: 0, Size: 8},
		{Binding: 4, Buffer: makeUBO(packF32(
			0.1, 0.2, 0.3, 0.8,
			0.4, 0.6, 0.8, 0.4,
		))},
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

// TestAdaptersWGSLUniformLayouts verifies that real GPU adapters (OpenGL/GLES, D3D11, Metal) match the software renderer on exact-size WGSL uniform buffers containing mat2x2, mat3x2, array<mat2x2>, structs with trailing scalars, sub-16-byte structs, and dynamic 8-byte ranges.
func TestAdaptersWGSLUniformLayouts(t *testing.T) {
	soft := gpu.NewSoftwareRenderer(16, 16, gpu.FormatUndefined)
	defer soft.Close()
	want := renderUniformLayoutsOn(t, soft.Device(), soft.WaitIdle)

	found := map[gpu.AdapterChoice]bool{}
	for _, tc := range adapters {
		t.Run(tc.name, func(t *testing.T) {
			r, err := gpu.NewHardwareRendererFromConfig(16, 16, gpu.HardwareRendererConfig{Adapter: tc.choice})
			checkAdapter(t, tc.choice, r, err, found)
			got := renderUniformLayoutsOn(t, r.Device(), r.WaitIdle)
			if err := r.LastError(); err != nil {
				t.Fatalf("adapter error: %v", err)
			}
			for _, pt := range [][2]int{{4, 4}, {12, 4}, {4, 12}, {12, 12}} {
				off := (pt[1]*16 + pt[0]) * 4
				for c := range 4 {
					d := int(got[off+c]) - int(want[off+c])
					if d < -2 || d > 2 {
						t.Errorf("pixel (%d,%d) = %v, want %v (software)", pt[0], pt[1], got[off:off+4], want[off:off+4])
						break
					}
				}
			}
		})
	}
}
