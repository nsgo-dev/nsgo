//go:build windows

package windows

import (
	"bytes"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// storageStageWGSL draws one triangle over the whole target. Its fragment entries write each pixel's coordinates to a storage texture and count the pixels in a storage buffer.
const storageStageWGSL = `
struct Counts { total: atomic<u32>, last: u32, }
@group(0) @binding(0) var dst: texture_storage_2d<rgba8unorm, write>;
@group(0) @binding(1) var<storage, read_write> counts: Counts;

@vertex
fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i & 1u) * 4.0 - 1.0, f32(i >> 1u) * 4.0 - 1.0, 0.5, 1.0);
}

fn record(at: vec4<f32>) {
	let p = vec2<i32>(at.xy);
	textureStore(dst, p, vec4<f32>(f32(p.x), f32(p.y), 200.0, 255.0) / 255.0);
	let n = atomicAdd(&counts.total, 1u);
	if (n < 100000u) { counts.last = 77u; }
}

@fragment
fn fs_color(@builtin(position) at: vec4<f32>) -> @location(0) vec4<f32> {
	record(at);
	return vec4<f32>(0.0, 1.0, 0.0, 1.0);
}

@fragment
fn fs_void(@builtin(position) at: vec4<f32>) {
	record(at);
}
`

// compileStages compiles src's vertex and fragment entries, either of which may be empty where src has none.
func compileStages(t *testing.T, src, vertex, fragment string) *shaderir.Program {
	t.Helper()
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}
	if prog.SelectEntries == nil {
		return prog.IR
	}
	ir, err := prog.SelectEntries(vertex, fragment, "")
	if err != nil {
		t.Fatal(err)
	}
	return ir
}

// A fragment shader's writes to a storage texture and a read-write storage buffer reach them, beside a color attachment and without one (#6156).
func TestD3D11FragmentStorageWrites(t *testing.T) {
	const size = 8
	level11_0 := []uint32{d3dFeatureLevel11_0}
	for _, tc := range []struct {
		name, fragment string
		color          bool
		levels         []uint32
	}{
		{"color attachment", "fs_color", true, d3dFeatureLevels[:]},
		{"depth attachment alone", "fs_void", false, d3dFeatureLevels[:]},
		{"color attachment at feature level 11_0", "fs_color", true, level11_0},
		{"depth attachment alone at feature level 11_0", "fs_void", false, level11_0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ir := compileStages(t, storageStageWGSL, "vs", tc.fragment)
			r := newD3DTestRunnerAt(t, size, size, tc.levels)
			dst, counts, color, depth, layout, group, pipe := r.id(), r.id(), r.id(), r.id(), r.id(), r.id(), r.id()
			ops := []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateTexture, ID: dst, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureCopySrc}},
				{Kind: driver.GPUOpCreateBuffer, ID: counts, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Data: packU32(0, 0)}},
				{Kind: driver.GPUOpCreateTexture, ID: depth, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: 1, Format: driver.GPUFormatDepth32Float, Usage: driver.GPUTextureRenderAttachment}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: layout, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingStorageTexture},
					{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingStorage},
				}}},
				{Kind: driver.GPUOpCreateBindGroup, ID: group, BindGroup: &driver.GPUBindGroupDesc{Layout: layout, Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: dst}, {Binding: 1, Buffer: counts, Size: 8}}}},
			}
			desc := driver.GPUPipelineDesc{
				Vertex:       driver.GPUShaderStage{IR: ir, EntryPoint: "vs"},
				Fragment:     driver.GPUShaderStage{IR: ir, EntryPoint: tc.fragment},
				Layouts:      []driver.GPUID{layout},
				Primitive:    driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleList},
				DepthStencil: &driver.GPUDepthStencilState{Format: driver.GPUFormatDepth32Float, DepthCompare: driver.GPUCompareAlways},
				SampleCount:  1,
			}
			pass := driver.GPUPass{
				DepthStencil: &driver.GPUDepthStencilAttachment{Texture: depth, DepthLoadOp: driver.GPULoadClear, ClearDepth: 1},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetPipeline, ID: pipe},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group},
					{Kind: driver.GPUCmdDraw, U0: 3},
				},
			}
			if tc.color {
				ops = append(ops, driver.GPUResourceOp{Kind: driver.GPUOpCreateTexture, ID: color, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc}})
				desc.Targets = []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm, WriteMask: driver.GPUColorWriteAll}}
				pass.ColorAttachments = []driver.GPUColorAttachment{{Texture: color, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}}
			}
			ops = append(ops, driver.GPUResourceOp{Kind: driver.GPUOpCreatePipeline, ID: pipe, Pipeline: &desc})
			r.submit(driver.GPUFrame{Ops: ops, Passes: []driver.GPUPass{pass}})

			px := r.readTexture(dst, false, size, size)
			for i := range size * size {
				if got, want := [4]byte(px[i*4:]), [4]byte{byte(i % size), byte(i / size), 200, 255}; got != want {
					t.Fatalf("storage texel (%d,%d) = %v, want %v", i%size, i/size, got, want)
				}
			}
			if got := r.readUint32s(counts, 2); got[0] != size*size || got[1] != 77 {
				t.Fatalf("storage buffer = %v, want [%d 77]", got, size*size)
			}
			if tc.color {
				if px := r.readTexture(color, false, size, size); !bytes.Equal(px, bytes.Repeat([]byte{0, 255, 0, 255}, size*size)) {
					t.Fatalf("color attachment starts %v, want green", px[:16])
				}
			}
		})
	}
}

// Two draws of one pass that make levels 1 and 2 of a texture, each sampling the level before, in the fragment stage: the first draw's UAV must be unbound before the second samples the level it wrote (#6156).
func TestD3D11FragmentStorageMipChain(t *testing.T) {
	const src = `
@group(0) @binding(0) var src: texture_2d<f32>;
@group(0) @binding(1) var dst: texture_storage_2d<rgba8unorm, write>;
@group(0) @binding(2) var<uniform> level: vec4<u32>;

@vertex
fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i & 1u) * 4.0 - 1.0, f32(i >> 1u) * 4.0 - 1.0, 0.5, 1.0);
}

@fragment
fn fs(@builtin(position) at: vec4<f32>) -> @location(0) vec4<f32> {
	let p = vec2<i32>(at.xy);
	let size = textureDimensions(dst);
	if (u32(p.x) < size.x && u32(p.y) < size.y) {
		let c = textureLoad(src, p * 2, i32(level.x) - 1);
		textureStore(dst, p, vec4<f32>(c.r + 1.0 / 255.0, c.g, c.b, 1.0));
	}
	return vec4<f32>(1.0);
}
`
	const size, levels = 8, 3
	ir := compileStages(t, src, "vs", "fs")
	r := newD3DTestRunner(t, size, size)
	tex, color, layout, pipe := r.id(), r.id(), r.id(), r.id()
	ops := []driver.GPUResourceOp{
		{Kind: driver.GPUOpCreateTexture, ID: tex, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: levels, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureSampled | driver.GPUTextureCopyDst | driver.GPUTextureCopySrc}},
		{Kind: driver.GPUOpWriteTexture, ID: tex, TextureDst: driver.GPUTextureCopy{Texture: tex}, Data: bytes.Repeat([]byte{10, 20, 30, 255}, size*size), DataLayout: driver.GPUDataLayout{BytesPerRow: size * 4, RowsPerImage: size}},
		{Kind: driver.GPUOpCreateTexture, ID: color, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureRenderAttachment}},
		{Kind: driver.GPUOpCreateBindGroupLayout, ID: layout, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{Entries: []driver.GPUBindGroupLayoutEntry{
			{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
			{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingStorageTexture},
			{Binding: 2, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingUniform},
		}}},
		{Kind: driver.GPUOpCreatePipeline, ID: pipe, Pipeline: &driver.GPUPipelineDesc{
			Vertex:      driver.GPUShaderStage{IR: ir, EntryPoint: "vs"},
			Fragment:    driver.GPUShaderStage{IR: ir, EntryPoint: "fs"},
			Layouts:     []driver.GPUID{layout},
			Primitive:   driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleList},
			Targets:     []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm, WriteMask: driver.GPUColorWriteAll}},
			SampleCount: 1,
		}},
	}
	commands := []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: pipe}}
	for level := uint32(1); level < levels; level++ {
		buf, group := r.id(), r.id()
		ops = append(ops,
			driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: buf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferUniform, Data: packU32(level, 0, 0, 0)}},
			driver.GPUResourceOp{Kind: driver.GPUOpCreateBindGroup, ID: group, BindGroup: &driver.GPUBindGroupDesc{Layout: layout, Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: tex}, {Binding: 1, Texture: tex, MipLevel: level}, {Binding: 2, Buffer: buf, Size: 16}}}},
		)
		commands = append(commands, driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group}, driver.GPUCommand{Kind: driver.GPUCmdDraw, U0: 3})
	}
	r.submit(driver.GPUFrame{Ops: ops, Passes: []driver.GPUPass{{
		ColorAttachments: []driver.GPUColorAttachment{{Texture: color, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
		Commands:         commands,
	}}})
	for level := range uint32(levels) {
		n := uint32(size) >> level
		px := r.readTextureRegion(tex, false, driver.GPUTextureRegion{MipLevel: level, Width: n, Height: n})
		if want := bytes.Repeat([]byte{byte(10 + level), 20, 30, 255}, int(n*n)); !bytes.Equal(px, want) {
			t.Fatalf("level %d starts %v, want %v", level, px[:4], want[:4])
		}
	}
}

// A vertex shader's writes reach a storage buffer at feature level 11_1, also beside a fragment shader from another module, and an older device refuses the pipeline.
func TestD3D11VertexStorageWrites(t *testing.T) {
	const vertexSrc = `
@group(0) @binding(0) var<storage, read_write> seen: array<u32>;

@vertex
fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	seen[i] = i + 40u;
	return vec4<f32>(f32(i & 1u) * 4.0 - 1.0, f32(i >> 1u) * 4.0 - 1.0, 0.5, 1.0);
}
`
	const fragmentSrc = `
@group(0) @binding(1) var dst: texture_storage_2d<rgba8unorm, write>;

@fragment
fn fs(@builtin(position) at: vec4<f32>) -> @location(0) vec4<f32> {
	textureStore(dst, vec2<i32>(at.xy), vec4<f32>(0.0, 0.0, 1.0, 1.0));
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}
`
	const size = 4
	for _, levels := range [][]uint32{d3dFeatureLevels[:], {d3dFeatureLevel11_0}} {
		r := newD3DTestRunnerAt(t, size, size, levels)
		seen, dst, color, layout, group, pipe := r.id(), r.id(), r.id(), r.id(), r.id(), r.id()
		frame := driver.GPUFrame{
			Generation: r.ready.Generation,
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: seen, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Data: packU32(0, 0, 0)}},
				{Kind: driver.GPUOpCreateTexture, ID: dst, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureCopySrc}},
				{Kind: driver.GPUOpCreateTexture, ID: color, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: layout, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageVertex, Type: driver.GPUBindingStorage},
					{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingStorageTexture},
				}}},
				{Kind: driver.GPUOpCreateBindGroup, ID: group, BindGroup: &driver.GPUBindGroupDesc{Layout: layout, Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: seen, Size: 12}, {Binding: 1, Texture: dst}}}},
				{Kind: driver.GPUOpCreatePipeline, ID: pipe, Pipeline: &driver.GPUPipelineDesc{
					Vertex:      driver.GPUShaderStage{IR: compileStages(t, vertexSrc, "vs", ""), EntryPoint: "vs"},
					Fragment:    driver.GPUShaderStage{IR: compileStages(t, fragmentSrc, "", "fs"), EntryPoint: "fs"},
					Layouts:     []driver.GPUID{layout},
					Primitive:   driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleList},
					Targets:     []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm, WriteMask: driver.GPUColorWriteAll}},
					SampleCount: 1,
				}},
			},
			Passes: []driver.GPUPass{{
				ColorAttachments: []driver.GPUColorAttachment{{Texture: color, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetPipeline, ID: pipe},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group},
					{Kind: driver.GPUCmdDraw, U0: 3},
				},
			}},
		}
		if level := r.ctrl.featureLevel(); level < d3dFeatureLevel11_1 {
			r.ctrl.Submit(frame)
			if len(r.errors) != 1 || r.errors[0].ErrorCode != driver.GPUErrorUnsupported {
				t.Fatalf("at feature level %#x the pipeline reported %+v, want one GPUErrorUnsupported", level, r.errors)
			}
			continue
		}
		r.submit(frame)
		if got := r.readUint32s(seen, 3); got[0] != 40 || got[1] != 41 || got[2] != 42 {
			t.Errorf("the vertex shader wrote %v, want [40 41 42]", got)
		}
		if px := r.readTexture(dst, false, size, size); !bytes.Equal(px, bytes.Repeat([]byte{0, 0, 255, 255}, size*size)) {
			t.Errorf("the fragment shader's storage texture starts %v, want blue", px[:4])
		}
		if px := r.readTexture(color, false, size, size); !bytes.Equal(px, bytes.Repeat([]byte{255, 0, 0, 255}, size*size)) {
			t.Errorf("the color attachment starts %v, want red", px[:4])
		}
	}
}
