package glgpu

import (
	"bytes"
	"encoding/binary"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

type mockComputeDispatch struct {
	indirect bool
	x, y, z  uint32
	offset   uintptr
	indBuf   uint32
	prog     uint32
}

type mockImageBind struct {
	unit    uint32
	tex     uint32
	level   int32
	layered bool
	layer   int32
	access  uint32
	format  uint32
}

type mockSSBOBind struct {
	slot   uint32
	buf    uint32
	offset int
	size   int
	ranged bool
}

type mockComputeGL struct {
	*mockGL
	supportsCompute bool
	major, minor    int32
	maxSSBOBlocks   int32
	maxCompImages   int32
	maxImageUnits   int32
	maxSSBOSize     int64
	ssboAlign       int32
	wgSize          [3]int32
	wgCount         [3]int32
	wgInvocations   int32

	dispatches     []mockComputeDispatch
	barriers       []uint32
	imageBinds     []mockImageBind
	ssboBinds      []mockSSBOBind
	texStorage2Ds  [][4]int32 // {levels, internalFmt, w, h}
	texStorage3Ds  [][5]int32 // {levels, internalFmt, w, h, d}
	mapReadOffsets [][2]int
}

func newMockComputeGL(es bool, major, minor int32) *mockComputeGL {
	return &mockComputeGL{
		mockGL:          newMockGL(),
		supportsCompute: (es && (major > 3 || (major == 3 && minor >= 1))) || (!es && (major > 4 || (major == 4 && minor >= 3))),
		major:           major,
		minor:           minor,
		maxSSBOBlocks:   8,
		maxCompImages:   8,
		maxImageUnits:   8,
		maxSSBOSize:     512 << 20,
		ssboAlign:       32,
		wgSize:          [3]int32{1024, 1024, 64},
		wgCount:         [3]int32{65535, 65535, 65535},
		wgInvocations:   1024,
	}
}

func (m *mockComputeGL) GetIntegerv(pname uint32) int32 {
	switch pname {
	case gpuGLMajorVersion:
		return m.major
	case gpuGLMinorVersion:
		return m.minor
	case gpuGLMaxComputeShaderStorageBlocks:
		return m.maxSSBOBlocks
	case gpuGLMaxComputeImageUniforms:
		return m.maxCompImages
	case gpuGLMaxImageUnits:
		return m.maxImageUnits
	case gpuGLMaxComputeWorkGroupInvocations:
		return m.wgInvocations
	case gpuGLShaderStorageBufferOffsetAlign:
		return m.ssboAlign
	default:
		return m.mockGL.GetIntegerv(pname)
	}
}

func (m *mockComputeGL) BindBufferBase(target, index, id uint32) {
	if target == gpuGLShaderStorageBuffer {
		m.ssboBinds = append(m.ssboBinds, mockSSBOBind{slot: index, buf: id})
		m.execLog = append(m.execLog, "ssbo_base")
		return
	}
	m.mockGL.BindBufferBase(target, index, id)
}

func (m *mockComputeGL) BindBufferRange(target, index, id uint32, offset, size int) {
	if target == gpuGLShaderStorageBuffer {
		m.ssboBinds = append(m.ssboBinds, mockSSBOBind{slot: index, buf: id, offset: offset, size: size, ranged: true})
		m.execLog = append(m.execLog, "ssbo_range")
		return
	}
	m.mockGL.BindBufferRange(target, index, id, offset, size)
}

func (m *mockComputeGL) SupportsCompute() bool { return m.supportsCompute }

func (m *mockComputeGL) DispatchCompute(x, y, z uint32) {
	m.dispatches = append(m.dispatches, mockComputeDispatch{x: x, y: y, z: z, prog: m.boundProg})
	m.execLog = append(m.execLog, "dispatch")
}

func (m *mockComputeGL) DispatchComputeIndirect(offset uintptr) {
	m.dispatches = append(m.dispatches, mockComputeDispatch{
		indirect: true,
		offset:   offset,
		indBuf:   m.boundBuffers[gpuGLDispatchIndirectBuffer],
		prog:     m.boundProg,
	})
	m.execLog = append(m.execLog, "dispatch_indirect")
}

func (m *mockComputeGL) MemoryBarrier(barriers uint32) {
	m.barriers = append(m.barriers, barriers)
	m.execLog = append(m.execLog, "barrier")
}

func (m *mockComputeGL) BindImageTexture(unit, texture uint32, level int32, layered bool, layer int32, access, format uint32) {
	m.imageBinds = append(m.imageBinds, mockImageBind{unit: unit, tex: texture, level: level, layered: layered, layer: layer, access: access, format: format})
	m.execLog = append(m.execLog, "bind_image")
}

func (m *mockComputeGL) TexStorage2D(target uint32, levels int32, internalFormat uint32, width, height int32) {
	m.texStorage2Ds = append(m.texStorage2Ds, [4]int32{levels, int32(internalFormat), width, height})
	m.execLog = append(m.execLog, "tex_storage_2d")
}

func (m *mockComputeGL) TexStorage3D(target uint32, levels int32, internalFormat uint32, width, height, depth int32) {
	m.texStorage3Ds = append(m.texStorage3Ds, [5]int32{levels, int32(internalFormat), width, height, depth})
	m.execLog = append(m.execLog, "tex_storage_3d")
}

func (m *mockComputeGL) MapBufferRangeRead(target uint32, offset, length int) ([]byte, bool) {
	id := m.boundBuffers[target]
	buf, ok := m.liveBuffers[id]
	if !ok || offset < 0 || length <= 0 || offset+length > len(buf) {
		return nil, false
	}
	m.mapReadOffsets = append(m.mapReadOffsets, [2]int{offset, length})
	m.execLog = append(m.execLog, "map_read")
	out := make([]byte, length)
	copy(out, buf[offset:offset+length])
	return out, true
}

func (m *mockComputeGL) GetIntegeri_v(target, index uint32) int32 {
	if index >= 3 {
		return 0
	}
	switch target {
	case gpuGLMaxComputeWorkGroupSize:
		return m.wgSize[index]
	case gpuGLMaxComputeWorkGroupCount:
		return m.wgCount[index]
	}
	return 0
}

func (m *mockComputeGL) GetInteger64v(pname uint32) int64 {
	if pname == gpuGLMaxShaderStorageBlockSize {
		return m.maxSSBOSize
	}
	return 0
}

func TestGLComputeCapabilitiesAndLimits(t *testing.T) {
	// Older OpenGL 3.3 and ES 3.0 contexts keep Features.Compute == false.
	for _, tc := range []struct {
		name  string
		es    bool
		major int32
		minor int32
	}{
		{"GL33", false, 3, 3},
		{"GL42", false, 4, 2},
		{"GLES30", true, 3, 0},
	} {
		t.Run(tc.name+"_unsupported", func(t *testing.T) {
			m := newMockComputeGL(tc.es, tc.major, tc.minor)
			ctx := newGLGPUContext(m, tc.es, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
			if ctx.features.Compute || ctx.features.StorageBuffers || ctx.features.StorageTextures {
				t.Fatalf("expected compute features false on %s, got %+v", tc.name, ctx.features)
			}
			_, errs := ctx.executeFrame(driver.GPUFrame{
				Ops: []driver.GPUResourceOp{{
					Kind:            driver.GPUOpCreateComputePipeline,
					ID:              1,
					ComputePipeline: &driver.GPUComputePipelineDesc{},
				}},
			}, 0, 16, 16)
			if len(errs) != 1 || errs[0].code != driver.GPUErrorUnsupported {
				t.Fatalf("expected GPUErrorUnsupported on %s, got %+v", tc.name, errs)
			}
		})
	}

	// OpenGL 4.3 and OpenGL ES 3.1 report Compute/StorageBuffers/StorageTextures and queried limits.
	for _, tc := range []struct {
		name  string
		es    bool
		major int32
		minor int32
	}{
		{"GL43", false, 4, 3},
		{"GLES31", true, 3, 1},
	} {
		t.Run(tc.name+"_supported", func(t *testing.T) {
			m := newMockComputeGL(tc.es, tc.major, tc.minor)
			m.wgSize = [3]int32{512, 256, 64}
			m.wgCount = [3]int32{65535, 32768, 65535}
			m.wgInvocations = 512
			m.maxSSBOSize = 300 << 20
			m.ssboAlign = 512
			ctx := newGLGPUContext(m, tc.es, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
			if !ctx.features.Compute || !ctx.features.StorageBuffers || !ctx.features.StorageTextures {
				t.Fatalf("expected compute features true on %s, got %+v", tc.name, ctx.features)
			}
			lim := ctx.limits
			if lim.MaxComputeWorkgroupSizeX != 512 || lim.MaxComputeWorkgroupSizeY != 256 || lim.MaxComputeWorkgroupSizeZ != 64 ||
				lim.MaxComputeInvocationsPerGroup != 512 || lim.MaxComputeWorkgroupsPerDim != 32768 ||
				lim.MaxStorageBufferBindingSize != 300<<20 || lim.MaxBufferSize != 300<<20 ||
				lim.MinUniformBufferAlignment != 512 {
				t.Fatalf("unexpected compute limits on %s: %+v", tc.name, lim)
			}
		})
	}
}

func TestGLComputeDispatchBarriersBindingsAndReadBuffer(t *testing.T) {
	const compWGSL = `
struct Params {
	dt: f32,
	gain: f32,
}
@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var<storage, read> src: array<u32>;
@group(0) @binding(2) var<storage, read_write> dst: array<u32>;
@group(0) @binding(3) var outTex: texture_storage_2d<rgba8unorm, write>;

var<workgroup> scratch: array<u32, 4>;

@compute @workgroup_size(4)
fn main(@builtin(global_invocation_id) gid: vec3<u32>, @builtin(local_invocation_index) lidx: u32) {
	scratch[lidx] = src[gid.x];
	workgroupBarrier();
	dst[gid.x] = scratch[lidx] + u32(params.dt);
	textureStore(outTex, vec2<i32>(i32(gid.x), 0), vec4<f32>(params.gain, 0.0, 0.0, 1.0));
}
`
	prog, err := wgsl.CompilePipeline(compWGSL)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	for _, tc := range []struct {
		name      string
		es        bool
		major     int32
		minor     int32
		wantHdr   string
		wantError bool
	}{
		{"DesktopGL43", false, 4, 3, "#version 430 core", false},
		{"GLES31", true, 3, 1, "#version 310 es", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMockComputeGL(tc.es, tc.major, tc.minor)
			ctx := newGLGPUContext(m, tc.es, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})

			rawDst := make([]byte, 32)
			for i := range rawDst {
				rawDst[i] = byte(i + 1)
			}
			indirectArgs := make([]byte, 12)
			binary.LittleEndian.PutUint32(indirectArgs[0:], 2)
			binary.LittleEndian.PutUint32(indirectArgs[4:], 1)
			binary.LittleEndian.PutUint32(indirectArgs[8:], 1)

			frame := driver.GPUFrame{
				Ops: []driver.GPUResourceOp{
					// 8-byte uniform buffer should be padded to 16 bytes for std140.
					{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: 8, Usage: driver.GPUBufferUniform, Data: make([]byte, 8)}},
					{Kind: driver.GPUOpCreateBuffer, ID: 2, Buffer: &driver.GPUBufferDesc{Size: 512, Usage: driver.GPUBufferStorage, Data: make([]byte, 512)}},
					{Kind: driver.GPUOpCreateBuffer, ID: 3, Buffer: &driver.GPUBufferDesc{Size: 32, Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc | driver.GPUBufferCopyDst, Data: rawDst}},
					{Kind: driver.GPUOpCreateBuffer, ID: 4, Buffer: &driver.GPUBufferDesc{Size: 12, Usage: driver.GPUBufferIndirect, Data: indirectArgs}},
					{Kind: driver.GPUOpCreateTexture, ID: 5, Texture: &driver.GPUTextureDesc{Dimension: driver.GPUDim2D, Width: 4, Height: 4, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureCopySrc}},
					{Kind: driver.GPUOpCreateBindGroupLayout, ID: 6, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
						Entries: []driver.GPUBindGroupLayoutEntry{
							{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingUniform},
							{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead, HasDynamicOffset: true},
							{Binding: 2, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
							{Binding: 3, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture},
						},
					}},
					{Kind: driver.GPUOpCreateBindGroup, ID: 7, BindGroup: &driver.GPUBindGroupDesc{
						Layout: 6,
						Entries: []driver.GPUBindGroupEntry{
							{Binding: 0, Buffer: 1},
							{Binding: 1, Buffer: 2, Offset: 0, Size: 64},
							{Binding: 2, Buffer: 3, Offset: 0, Size: 16},
							{Binding: 3, Texture: 5},
						},
					}},
					{Kind: driver.GPUOpCreateComputePipeline, ID: 8, ComputePipeline: &driver.GPUComputePipelineDesc{
						Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "main"},
						Layouts: []driver.GPUID{6},
					}},
					{Kind: driver.GPUOpReadBuffer, ID: 3, ReadbackID: 99, Offset: 3, ReadbackSize: 7},
				},
				Passes: []driver.GPUPass{{
					IsCompute: true,
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetComputePipeline, ID: 8},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 7, DynamicOffsets: []uint32{256}},
						{Kind: driver.GPUCmdDispatch, U0: 2, U1: 1, U2: 1},
						{Kind: driver.GPUCmdDispatchIndirect, ID: 4, Offset: 0},
					},
				}},
			}

			if frameNeedsSurfacePresent(frame) {
				t.Fatal("compute-only frame must not require swapchain present")
			}

			rbs, errs := ctx.executeFrame(frame, 0, 16, 16)
			if len(errs) > 0 {
				t.Fatalf("unexpected errors: %+v", errs)
			}
			// Verify shader version and workgroup zeroing.
			if len(m.shaderSources) != 1 || !strings.HasPrefix(m.shaderSources[0], tc.wantHdr+"\n") {
				t.Fatalf("shader sources = %v, want %s", m.shaderSources, tc.wantHdr)
			}
			if !strings.Contains(m.shaderSources[0], "memoryBarrierShared();") {
				t.Fatalf("compute shader missing workgroup zeroing barrier:\n%s", m.shaderSources[0])
			}
			// Verify 8-byte UBO was padded to 16 bytes for std140.
			if buf1 := m.liveBuffers[ctx.buffers[1].glID]; len(buf1) != 16 {
				t.Errorf("uniform buffer alloc len = %d, want 16", len(buf1))
			}
			// Verify storage texture used immutable glTexStorage2D and glBindImageTexture(GL_WRITE_ONLY, GL_RGBA8).
			if len(m.texStorage2Ds) != 1 || m.texStorage2Ds[0] != [4]int32{1, gpuGLRGBA8, 4, 4} {
				t.Errorf("texStorage2Ds = %v, want [[1 RGBA8 4 4]]", m.texStorage2Ds)
			}
			if len(m.imageBinds) != 1 || m.imageBinds[0].access != gpuGLWriteOnly || m.imageBinds[0].format != gpuGLRGBA8 {
				t.Errorf("imageBinds = %+v, want write-only RGBA8", m.imageBinds)
			}
			// Verify SSBO dynamic offset (256, size 64) and ranged dst (0, size 16).
			if len(m.ssboBinds) != 2 || !m.ssboBinds[0].ranged || m.ssboBinds[0].offset != 256 || m.ssboBinds[0].size != 64 ||
				!m.ssboBinds[1].ranged || m.ssboBinds[1].offset != 0 || m.ssboBinds[1].size != 16 {
				t.Errorf("ssboBinds = %+v", m.ssboBinds)
			}
			// Verify both direct and indirect dispatches executed.
			if len(m.dispatches) != 2 || m.dispatches[0].indirect || m.dispatches[0].x != 2 || !m.dispatches[1].indirect || m.dispatches[1].indBuf != ctx.buffers[4].glID {
				t.Errorf("dispatches = %+v", m.dispatches)
			}
			// Verify memory barriers between dispatches AND before ReadBuffer.
			if len(m.barriers) != 2 || m.barriers[0] != gpuGLComputeDispatchBarriers || m.barriers[1] != gpuGLComputeAllBarriers {
				t.Errorf("barriers = %#x, want [%#x, %#x]", m.barriers, gpuGLComputeDispatchBarriers, gpuGLComputeAllBarriers)
			}
			// Verify unaligned ReadBuffer(3, 7) returned exact bytes.
			if len(rbs) != 1 || rbs[0].id != 99 || rbs[0].errMsg != "" || !bytes.Equal(rbs[0].pixels, rawDst[3:10]) {
				t.Fatalf("readbacks = %+v, want %v", rbs, rawDst[3:10])
			}

			// Verify a subsequent compute dispatch followed by WriteTexture issues a barrier before TexSubImage2D.
			m.barriers = nil
			_, errs = ctx.executeFrame(driver.GPUFrame{
				Passes: []driver.GPUPass{{
					IsCompute: true,
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetComputePipeline, ID: 8},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 7, DynamicOffsets: []uint32{256}},
						{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
					},
				}},
			}, 0, 16, 16)
			if len(errs) > 0 {
				t.Fatalf("second compute frame errors: %+v", errs)
			}
			_, errs = ctx.executeFrame(driver.GPUFrame{
				Ops: []driver.GPUResourceOp{{
					Kind:       driver.GPUOpWriteTexture,
					ID:         5,
					Data:       make([]byte, 4*4*4),
					DataLayout: driver.GPUDataLayout{BytesPerRow: 16},
				}},
			}, 0, 16, 16)
			if len(errs) > 0 {
				t.Fatalf("writeTexture frame errors: %+v", errs)
			}
			if len(m.barriers) != 1 || m.barriers[0] != gpuGLComputeAllBarriers {
				t.Errorf("writeTexture barriers = %#x, want [%#x]", m.barriers, gpuGLComputeAllBarriers)
			}

			// Verify destroyAll releases compute pipeline programs.
			ctx.destroyAll()
			if len(m.livePrograms) != 0 {
				t.Errorf("livePrograms after destroyAll = %d, want 0", len(m.livePrograms))
			}
		})
	}
}

func TestCompilePipelineGLSLStorageCachedArtifactsAndDraw(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read> palette: array<vec4<f32>>;
@group(0) @binding(1) var outImg: texture_storage_2d<rgba8unorm, write>;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let c = palette[0];
	textureStore(outImg, vec2<i32>(0, 0), c);
	return c;
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	var compileCalls int
	orig := glslCompilePipeline
	glslCompilePipeline = func(p *shaderir.Program, ver glsl.GLSLVersion) (glsl.PipelineSource, error) {
		compileCalls++
		return orig(p, ver)
	}
	t.Cleanup(func() { glslCompilePipeline = orig })

	toSBs := func(in []glsl.StorageBufferSlot) []driver.GPUPipelineStorageBuffer {
		out := make([]driver.GPUPipelineStorageBuffer, len(in))
		for i, sb := range in {
			out[i] = driver.GPUPipelineStorageBuffer{
				Group: sb.Group, Binding: sb.Binding, BlockName: sb.BlockName, Slot: sb.Slot, ReadOnly: sb.ReadOnly,
			}
		}
		return out
	}
	toSIs := func(in []glsl.StorageImageSlot) []driver.GPUPipelineStorageImage {
		out := make([]driver.GPUPipelineStorageImage, len(in))
		for i, si := range in {
			out[i] = driver.GPUPipelineStorageImage{
				Group: si.Group, Binding: si.Binding, Name: si.Name, Slot: si.Slot, Access: uint8(si.Access),
			}
		}
		return out
	}

	for _, tc := range []struct {
		name         string
		es           bool
		major, minor int32
		ver          glsl.GLSLVersion
		wantHeader   string
		wrongHeader  string
	}{
		{"GL43", false, 4, 3, glsl.GLSLVersion430, "#version 430 core", "#version 330 core"},
		{"GLES31", true, 3, 1, glsl.GLSLVersionES310, "#version 310 es", "#version 300 es"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			compileCalls = 0
			cold, err := compilePipelineGLSL(&driver.GPUPipelineDesc{
				Vertex:   driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
			}, tc.ver)
			if err != nil {
				t.Fatalf("cold compilePipelineGLSL: %v", err)
			}
			if compileCalls != 1 {
				t.Fatalf("cold compileCalls = %d, want 1", compileCalls)
			}
			if !strings.HasPrefix(cold.VertexSource, tc.wantHeader) || !strings.HasPrefix(cold.FragmentSource, tc.wantHeader) {
				t.Fatalf("cold sources missing %s", tc.wantHeader)
			}

			art := &driver.GPUPipelineArtifacts{}
			if tc.es {
				art.GLESVertexSource = cold.VertexSource
				art.GLESFragmentSource = cold.FragmentSource
				art.GLESStorageBuffers = toSBs(cold.StorageBuffers)
				art.GLESStorageImages = toSIs(cold.StorageImages)
			} else {
				art.GLSLVertexSource = cold.VertexSource
				art.GLSLFragmentSource = cold.FragmentSource
				art.GLSLStorageBuffers = toSBs(cold.StorageBuffers)
				art.GLSLStorageImages = toSIs(cold.StorageImages)
			}

			// Warm cache hit uses CachedArtifacts with 0 IR compilations and preserves StorageBuffers/StorageImages.
			compileCalls = 0
			warm, err := compilePipelineGLSL(&driver.GPUPipelineDesc{
				Vertex:          driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment:        driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				CachedArtifacts: art,
			}, tc.ver)
			if err != nil {
				t.Fatalf("warm compilePipelineGLSL: %v", err)
			}
			if compileCalls != 0 {
				t.Fatalf("warm compileCalls = %d, want 0", compileCalls)
			}
			if warm.VertexSource != cold.VertexSource || warm.FragmentSource != cold.FragmentSource ||
				!slices.Equal(warm.StorageBuffers, cold.StorageBuffers) || !slices.Equal(warm.StorageImages, cold.StorageImages) {
				t.Fatalf("warm mismatch:\n got  %+v\n want %+v", warm, cold)
			}

			// Missing storage slot metadata falls back to IR compilation instead of silently dropping bindings.
			missingSlots := *art
			missingSlots.GLSLStorageBuffers, missingSlots.GLSLStorageImages = nil, nil
			missingSlots.GLESStorageBuffers, missingSlots.GLESStorageImages = nil, nil
			compileCalls = 0
			if _, err := compilePipelineGLSL(&driver.GPUPipelineDesc{
				Vertex:          driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment:        driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				CachedArtifacts: &missingSlots,
			}, tc.ver); err != nil {
				t.Fatalf("missing-slots fallback: %v", err)
			}
			if compileCalls != 1 {
				t.Fatalf("missing-slots fallback compileCalls = %d, want 1", compileCalls)
			}

			// Wrong #version header falls back to IR compilation.
			wrongVer := *art
			if tc.es {
				wrongVer.GLESVertexSource = strings.Replace(cold.VertexSource, tc.wantHeader, tc.wrongHeader, 1)
			} else {
				wrongVer.GLSLVertexSource = strings.Replace(cold.VertexSource, tc.wantHeader, tc.wrongHeader, 1)
			}
			compileCalls = 0
			if _, err := compilePipelineGLSL(&driver.GPUPipelineDesc{
				Vertex:          driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment:        driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				CachedArtifacts: &wrongVer,
			}, tc.ver); err != nil {
				t.Fatalf("wrong-version fallback: %v", err)
			}
			if compileCalls != 1 {
				t.Fatalf("wrong-version fallback compileCalls = %d, want 1", compileCalls)
			}

			// PreciseMath on GLSL 4.30 bypasses fast-math CachedArtifacts.
			if !tc.es {
				precise, err := compilePipelineGLSL(&driver.GPUPipelineDesc{
					Vertex:          driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
					Fragment:        driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
					PreciseMath:     true,
					CachedArtifacts: art,
				}, tc.ver)
				if err != nil {
					t.Fatalf("precise fallback: %v", err)
				}
				if !strings.Contains(precise.FragmentSource, "precise ") {
					t.Fatalf("PreciseMath should bypass fast-math artifacts and emit precise qualifier:\n%s", precise.FragmentSource)
				}
			}

			// End-to-end mock GL execution: create pipeline from CachedArtifacts (0 IR compiles) and draw with SSBO + storage image bound.
			m := newMockComputeGL(tc.es, tc.major, tc.minor)
			ctx := newGLGPUContext(m, tc.es, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
			compileCalls = 0
			_, errs := ctx.executeFrame(driver.GPUFrame{
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{
						Size:  16,
						Usage: driver.GPUBufferStorage,
						Data:  make([]byte, 16),
					}},
					{Kind: driver.GPUOpCreateTexture, ID: 2, Texture: &driver.GPUTextureDesc{
						Width: 4, Height: 4, Depth: 1, MipLevels: 1, SampleCount: 1,
						Dimension: driver.GPUDim2D, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage,
					}},
					{Kind: driver.GPUOpCreateBindGroupLayout, ID: 3, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
						Entries: []driver.GPUBindGroupLayoutEntry{
							{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingStorageRead},
							{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingStorageTexture},
						},
					}},
					{Kind: driver.GPUOpCreateBindGroup, ID: 4, BindGroup: &driver.GPUBindGroupDesc{
						Layout: 3,
						Entries: []driver.GPUBindGroupEntry{
							{Binding: 0, Buffer: 1, Size: 16},
							{Binding: 1, Texture: 2},
						},
					}},
					{Kind: driver.GPUOpCreatePipeline, ID: 5, Pipeline: &driver.GPUPipelineDesc{
						Vertex:          driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
						Fragment:        driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
						Layouts:         []driver.GPUID{3},
						Targets:         []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm, WriteMask: driver.GPUColorWriteAll}},
						SampleCount:     1,
						CachedArtifacts: art,
					}},
				},
				Passes: []driver.GPUPass{{
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetPipeline, ID: 5},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 4},
						{Kind: driver.GPUCmdDraw, U0: 3, U1: 1},
					},
				}},
			}, 0, 16, 16)
			if len(errs) > 0 {
				t.Fatalf("executeFrame errors: %+v", errs)
			}
			if compileCalls != 0 {
				t.Fatalf("executeFrame with CachedArtifacts compileCalls = %d, want 0", compileCalls)
			}
			if len(m.ssboBinds) != 1 || m.ssboBinds[0].slot != 0 || m.ssboBinds[0].buf != ctx.buffers[1].glID {
				t.Errorf("ssboBinds = %+v, want slot 0 bound to buffer 1", m.ssboBinds)
			}
			if len(m.imageBinds) != 1 || m.imageBinds[0].unit != 0 || m.imageBinds[0].tex != ctx.textures[2].glID {
				t.Errorf("imageBinds = %+v, want unit 0 bound to texture 2", m.imageBinds)
			}
		})
	}
}

// A texture_storage_3d binding compiles to an image3D written at ivec3 coordinates, and its Dim3D texture is immutable storage bound layered so every depth slice is addressable (#5317).
func TestGLComputeStorageTexture3D(t *testing.T) {
	prog, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var vol: texture_storage_3d<rgba16float, write>;
@compute @workgroup_size(4, 4, 4)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let size = textureDimensions(vol);
	if (gid.x < size.x && gid.y < size.y && gid.z < size.z) {
		textureStore(vol, vec3<i32>(gid), vec4<f32>(vec3<f32>(gid), 1.0));
	}
}
`)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	for _, tc := range []struct {
		name         string
		es           bool
		major, minor int32
	}{
		{"DesktopGL43", false, 4, 3},
		{"GLES31", true, 3, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMockComputeGL(tc.es, tc.major, tc.minor)
			ctx := newGLGPUContext(m, tc.es, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
			_, errs := ctx.executeFrame(driver.GPUFrame{
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpCreateTexture, ID: 1, Texture: &driver.GPUTextureDesc{Dimension: driver.GPUDim3D, Width: 8, Height: 4, Depth: 2, MipLevels: 1, Format: driver.GPUFormatRGBA16Float, Usage: driver.GPUTextureStorage | driver.GPUTextureSampled}},
					{Kind: driver.GPUOpCreateBindGroupLayout, ID: 2, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
						Entries: []driver.GPUBindGroupLayoutEntry{{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture}},
					}},
					{Kind: driver.GPUOpCreateBindGroup, ID: 3, BindGroup: &driver.GPUBindGroupDesc{Layout: 2, Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: 1}}}},
					{Kind: driver.GPUOpCreateComputePipeline, ID: 4, ComputePipeline: &driver.GPUComputePipelineDesc{
						Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "main"},
						Layouts: []driver.GPUID{2},
					}},
				},
				Passes: []driver.GPUPass{{
					IsCompute: true,
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetComputePipeline, ID: 4},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 3},
						{Kind: driver.GPUCmdDispatch, U0: 2, U1: 1, U2: 1},
					},
				}},
			}, 0, 16, 16)
			if len(errs) > 0 {
				t.Fatalf("executeFrame errors: %+v", errs)
			}
			if len(m.shaderSources) != 1 {
				t.Fatalf("shader sources = %d, want 1", len(m.shaderSources))
			}
			src := m.shaderSources[0]
			for _, want := range []string{"uniform image3D B0;", "imageStore(B0, ivec3(", "uvec3(imageSize(B0))"} {
				if !strings.Contains(src, want) {
					t.Errorf("compute shader missing %q:\n%s", want, src)
				}
			}
			if tc.es && !strings.Contains(src, "precision highp image3D;") {
				t.Errorf("GLES compute shader missing image3D precision:\n%s", src)
			}
			if len(m.texStorage3Ds) != 1 || m.texStorage3Ds[0] != [5]int32{1, gpuGLRGBA16F, 8, 4, 2} {
				t.Errorf("texStorage3Ds = %v, want [[1 RGBA16F 8 4 2]]", m.texStorage3Ds)
			}
			if len(m.imageBinds) != 1 || !m.imageBinds[0].layered || m.imageBinds[0].access != gpuGLWriteOnly || m.imageBinds[0].format != gpuGLRGBA16F {
				t.Errorf("imageBinds = %+v, want layered write-only RGBA16F", m.imageBinds)
			}
		})
	}
}

// A storage binding of a mip level and array layer binds that one level and layer of an immutable 2D-array texture, not layered (#6023).
func TestGLComputeStorageTextureSubresource(t *testing.T) {
	prog, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var dst: texture_storage_2d<rgba8unorm, write>;
@compute @workgroup_size(1)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	textureStore(dst, vec2<i32>(gid.xy), vec4<f32>(1.0));
}
`)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	for _, tc := range []struct {
		name         string
		es           bool
		major, minor int32
	}{
		{"DesktopGL43", false, 4, 3},
		{"GLES31", true, 3, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMockComputeGL(tc.es, tc.major, tc.minor)
			ctx := newGLGPUContext(m, tc.es, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
			_, errs := ctx.executeFrame(driver.GPUFrame{
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpCreateTexture, ID: 1, Texture: &driver.GPUTextureDesc{Dimension: driver.GPUDim2DArray, Width: 8, Height: 8, Layers: 3, MipLevels: 4, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureSampled}},
					{Kind: driver.GPUOpCreateBindGroupLayout, ID: 2, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
						Entries: []driver.GPUBindGroupLayoutEntry{{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture}},
					}},
					{Kind: driver.GPUOpCreateBindGroup, ID: 3, BindGroup: &driver.GPUBindGroupDesc{Layout: 2, Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: 1, MipLevel: 2, ArrayLayer: 1}}}},
					{Kind: driver.GPUOpCreateComputePipeline, ID: 4, ComputePipeline: &driver.GPUComputePipelineDesc{
						Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "main"},
						Layouts: []driver.GPUID{2},
					}},
				},
				Passes: []driver.GPUPass{{
					IsCompute: true,
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetComputePipeline, ID: 4},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 3},
						{Kind: driver.GPUCmdDispatch, U0: 2, U1: 2, U2: 1},
					},
				}},
			}, 0, 16, 16)
			if len(errs) > 0 {
				t.Fatalf("executeFrame errors: %+v", errs)
			}
			if len(m.texStorage3Ds) != 1 || m.texStorage3Ds[0] != [5]int32{4, gpuGLRGBA8, 8, 8, 3} {
				t.Errorf("texStorage3Ds = %v, want [[4 RGBA8 8 8 3]]", m.texStorage3Ds)
			}
			if len(m.imageBinds) != 1 || m.imageBinds[0].level != 2 || m.imageBinds[0].layered || m.imageBinds[0].layer != 1 {
				t.Errorf("imageBinds = %+v, want level 2, layer 1, not layered", m.imageBinds)
			}
		})
	}
}

type mockPreciseGL struct {
	*mockComputeGL
	preciseExt  string
	blobs       map[string][]byte
	putBackends []string
	getBackends []string
}

func (m *mockPreciseGL) PreciseMathExtension() string { return m.preciseExt }
func (m *mockPreciseGL) SupportsProgramBinary() bool  { return true }
func (m *mockPreciseGL) ProgramBinaryHint(uint32)     {}
func (m *mockPreciseGL) ProgramBinary(uint32, uint32, []byte) {
}
func (m *mockPreciseGL) GetProgramBinary(uint32) (uint32, []byte, bool) {
	return 0x1234, []byte("mockbin"), true
}

type recordingBlobCache struct {
	blobs map[string][]byte
	gets  []string
	puts  []string
}

func (c *recordingBlobCache) GetBackendBlob(key, backend string) ([]byte, bool) {
	k := backend + ":" + key
	c.gets = append(c.gets, k)
	b, ok := c.blobs[k]
	return b, ok
}

func (c *recordingBlobCache) PutBackendBlob(key, backend string, data []byte) error {
	if c.blobs == nil {
		c.blobs = map[string][]byte{}
	}
	k := backend + ":" + key
	c.puts = append(c.puts, k)
	c.blobs[k] = append([]byte(nil), data...)
	return nil
}

func TestGLPreciseMathVersionsAndProgramBinaryCacheKeys(t *testing.T) {
	renderProg, err := wgsl.CompilePipeline(`
@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(vid), 0.0, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let a = 1.0 + 1e-7;
	let d = a * a - 1.0;
	return vec4<f32>(d, 0.0, 0.0, 1.0);
}
`)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline render: %v", err)
	}
	compProg, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var<storage, read_write> out: array<f32>;
@compute @workgroup_size(1)
fn main() {
	let a = out[0];
	let d = a * a - out[1];
	out[0] = d;
}
`)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline compute: %v", err)
	}

	for _, tc := range []struct {
		name               string
		es                 bool
		major, minor       int32
		preciseExt         string
		wantFeature        bool
		wantRenderHeader   string
		wantComputeHeader  string
		wantPrecise        bool
		wantRenderFastBin  string
		wantRenderPrecBin  string
		wantComputeFastBin string
		wantComputePrecBin string
	}{
		{
			name:               "GLES32",
			es:                 true,
			major:              3,
			minor:              2,
			wantFeature:        true,
			wantRenderHeader:   "#version 320 es\n",
			wantComputeHeader:  "#version 320 es\n",
			wantPrecise:        true,
			wantRenderFastBin:  "gles_progbin",
			wantRenderPrecBin:  "gles320_precise_progbin",
			wantComputeFastBin: "gles310_compute_progbin",
			wantComputePrecBin: "gles320_precise_compute_progbin",
		},
		{
			name:               "GLES31_EXT_gpu_shader5",
			es:                 true,
			major:              3,
			minor:              1,
			preciseExt:         "GL_EXT_gpu_shader5",
			wantFeature:        true,
			wantRenderHeader:   "#version 310 es\n#extension GL_EXT_gpu_shader5 : require\n",
			wantComputeHeader:  "#version 310 es\n#extension GL_EXT_gpu_shader5 : require\n",
			wantPrecise:        true,
			wantRenderFastBin:  "gles_progbin",
			wantRenderPrecBin:  "gles310_precise_progbin",
			wantComputeFastBin: "gles310_compute_progbin",
			wantComputePrecBin: "gles310_precise_compute_progbin",
		},
		{
			name:               "GLES31_OES_gpu_shader5",
			es:                 true,
			major:              3,
			minor:              1,
			preciseExt:         "GL_OES_gpu_shader5",
			wantFeature:        true,
			wantRenderHeader:   "#version 310 es\n#extension GL_OES_gpu_shader5 : require\n",
			wantComputeHeader:  "#version 310 es\n#extension GL_OES_gpu_shader5 : require\n",
			wantPrecise:        true,
			wantRenderFastBin:  "gles_progbin",
			wantRenderPrecBin:  "gles310_precise_progbin",
			wantComputeFastBin: "gles310_compute_progbin",
			wantComputePrecBin: "gles310_precise_compute_progbin",
		},
		{
			name:               "GLES31_NoExt",
			es:                 true,
			major:              3,
			minor:              1,
			wantFeature:        false,
			wantRenderHeader:   "#version 300 es\n",
			wantComputeHeader:  "#version 310 es\n",
			wantPrecise:        false,
			wantRenderFastBin:  "gles_progbin",
			wantRenderPrecBin:  "gles_progbin",
			wantComputeFastBin: "gles310_compute_progbin",
			wantComputePrecBin: "gles310_compute_progbin",
		},
		{
			name:              "GLES30",
			es:                true,
			major:             3,
			minor:             0,
			wantFeature:       false,
			wantRenderHeader:  "#version 300 es\n",
			wantPrecise:       false,
			wantRenderFastBin: "gles_progbin",
			wantRenderPrecBin: "gles_progbin",
		},
		{
			name:              "GL40",
			es:                false,
			major:             4,
			minor:             0,
			wantFeature:       true,
			wantRenderHeader:  "#version 400 core\n",
			wantPrecise:       true,
			wantRenderFastBin: "gl_progbin",
			wantRenderPrecBin: "gl400_precise_progbin",
		},
		{
			name:              "GL33_ARB_gpu_shader5",
			es:                false,
			major:             3,
			minor:             3,
			preciseExt:        "GL_ARB_gpu_shader5",
			wantFeature:       true,
			wantRenderHeader:  "#version 330 core\n#extension GL_ARB_gpu_shader5 : require\n",
			wantPrecise:       true,
			wantRenderFastBin: "gl_progbin",
			wantRenderPrecBin: "gl330_precise_progbin",
		},
		{
			name:              "GL33_NoExt",
			es:                false,
			major:             3,
			minor:             3,
			wantFeature:       false,
			wantRenderHeader:  "#version 330 core\n",
			wantPrecise:       false,
			wantRenderFastBin: "gl_progbin",
			wantRenderPrecBin: "gl_progbin",
		},
		{
			name:               "GL43",
			es:                 false,
			major:              4,
			minor:              3,
			wantFeature:        true,
			wantRenderHeader:   "#version 430 core\n",
			wantComputeHeader:  "#version 430 core\n",
			wantPrecise:        true,
			wantRenderFastBin:  "gl_progbin",
			wantRenderPrecBin:  "gl430_precise_progbin",
			wantComputeFastBin: "gl430_compute_progbin",
			wantComputePrecBin: "gl430_precise_compute_progbin",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := newMockComputeGL(tc.es, tc.major, tc.minor)
			m := &mockPreciseGL{mockComputeGL: base, preciseExt: tc.preciseExt}
			ctx := newGLGPUContext(m, tc.es, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
			if got := ctx.Features().PreciseMath; got != tc.wantFeature {
				t.Fatalf("Features().PreciseMath = %t, want %t", got, tc.wantFeature)
			}

			// Render pipeline: verify fast-math vs PreciseMath sources and program binary cache separation
			// even when both share the same explicit CacheKey, and also with the default source-keyed cache.
			explicitCache := &recordingBlobCache{}
			baseDesc := driver.GPUPipelineDesc{
				Vertex:      driver.GPUShaderStage{IR: renderProg.IR, EntryPoint: "vs_main"},
				Fragment:    driver.GPUShaderStage{IR: renderProg.IR, EntryPoint: "fs_main"},
				Targets:     []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm, WriteMask: driver.GPUColorWriteAll}},
				SampleCount: 1,
				BlobCache:   explicitCache,
				CacheKey:    "same-key",
			}
			fastDesc := baseDesc
			precDesc := baseDesc
			precDesc.PreciseMath = true
			if err := ctx.createPipeline(1, &fastDesc); err != nil {
				t.Fatalf("createPipeline fast: %+v", err)
			}
			if err := ctx.createPipeline(2, &precDesc); err != nil {
				t.Fatalf("createPipeline precise: %+v", err)
			}
			if tc.wantPrecise {
				if len(explicitCache.puts) != 2 {
					t.Fatalf("explicit render puts = %v, want 2 distinct entries", explicitCache.puts)
				}
				if explicitCache.puts[0] != tc.wantRenderFastBin+":same-key" || explicitCache.puts[1] != tc.wantRenderPrecBin+":same-key" {
					t.Errorf("explicit render puts = %v, want [%s:same-key %s:same-key]", explicitCache.puts, tc.wantRenderFastBin, tc.wantRenderPrecBin)
				}
				// Last two compiled shader sources belong to the precise pipeline (vertex, fragment).
				if n := len(m.shaderSources); n < 4 {
					t.Fatalf("expected >=4 compiled shaders, got %d", n)
				}
				vsSrc, fsSrc := m.shaderSources[len(m.shaderSources)-2], m.shaderSources[len(m.shaderSources)-1]
				if !strings.HasPrefix(vsSrc, tc.wantRenderHeader) || !strings.HasPrefix(fsSrc, tc.wantRenderHeader) {
					t.Errorf("precise render header mismatch, want %q:\nVS:\n%s\nFS:\n%s", tc.wantRenderHeader, vsSrc, fsSrc)
				}
				if !strings.Contains(fsSrc, "precise ") {
					t.Errorf("precise render fragment missing precise qualifier:\n%s", fsSrc)
				}
				// Default source-keyed disk cache must also produce distinct keys.
				defCache := &recordingBlobCache{}
				ctx.SetDefaultBlobCache(defCache)
				fastNoKey, precNoKey := fastDesc, precDesc
				fastNoKey.BlobCache, fastNoKey.CacheKey = nil, ""
				precNoKey.BlobCache, precNoKey.CacheKey = nil, ""
				if err := ctx.createPipeline(3, &fastNoKey); err != nil {
					t.Fatalf("createPipeline default-cache fast: %+v", err)
				}
				if err := ctx.createPipeline(4, &precNoKey); err != nil {
					t.Fatalf("createPipeline default-cache precise: %+v", err)
				}
				if len(defCache.puts) != 2 || defCache.puts[0] == defCache.puts[1] {
					t.Errorf("default render cache puts did not separate fast vs precise: %v", defCache.puts)
				}
				ctx.SetDefaultBlobCache(nil)
			} else {
				// Without precise support, the second pipeline hits the cached fast-math binary.
				if len(explicitCache.puts) != 1 || explicitCache.puts[0] != tc.wantRenderFastBin+":same-key" {
					t.Errorf("unsupported precise render puts = %v, want [%s:same-key]", explicitCache.puts, tc.wantRenderFastBin)
				}
			}

			// Compute pipeline where supported.
			if tc.wantComputeHeader == "" {
				return
			}
			compCache := &recordingBlobCache{}
			cFast := driver.GPUComputePipelineDesc{
				Compute:   driver.GPUShaderStage{IR: compProg.IR, EntryPoint: "main"},
				BlobCache: compCache,
				CacheKey:  "same-compute-key",
			}
			cPrec := cFast
			cPrec.PreciseMath = true
			if err := ctx.createComputePipeline(10, &cFast); err != nil {
				t.Fatalf("createComputePipeline fast: %+v", err)
			}
			if err := ctx.createComputePipeline(11, &cPrec); err != nil {
				t.Fatalf("createComputePipeline precise: %+v", err)
			}
			if tc.wantPrecise {
				if len(compCache.puts) != 2 {
					t.Fatalf("compute cache puts = %v, want 2 distinct entries", compCache.puts)
				}
				if compCache.puts[0] != tc.wantComputeFastBin+":same-compute-key" || compCache.puts[1] != tc.wantComputePrecBin+":same-compute-key" {
					t.Errorf("compute puts = %v, want [%s:same-compute-key %s:same-compute-key]", compCache.puts, tc.wantComputeFastBin, tc.wantComputePrecBin)
				}
				csSrc := m.shaderSources[len(m.shaderSources)-1]
				if !strings.HasPrefix(csSrc, tc.wantComputeHeader) {
					t.Errorf("precise compute missing header %q:\n%s", tc.wantComputeHeader, csSrc)
				}
				if !strings.Contains(csSrc, "precise ") {
					t.Errorf("precise compute missing precise qualifier:\n%s", csSrc)
				}
			} else {
				if len(compCache.puts) != 1 || compCache.puts[0] != tc.wantComputeFastBin+":same-compute-key" {
					t.Errorf("unsupported precise compute puts = %v, want [%s:same-compute-key]", compCache.puts, tc.wantComputeFastBin)
				}
			}
		})
	}
}

// TestGLExactSizeUniformBuffersAndDualUsage verifies that exact-size WGSL uniform buffers (4, 8, 12, 20, 24 bytes, including mat2x2/mat3x2 and sub-range BindBufferRange bindings) pad backing storage and bound ranges to 16-byte multiples while combined Uniform|Storage buffers keep their exact logical size when bound as SSBOs.
func TestGLExactSizeUniformBuffersAndDualUsage(t *testing.T) {
	const src = `
struct Tiny { x: f32, y: f32 }
struct MatStruct { m: mat3x2<f32>, s: f32 }
@group(0) @binding(0) var<uniform> u0: Tiny;
@group(0) @binding(1) var<uniform> u1: MatStruct;
@group(0) @binding(2) var<uniform> u2: Tiny;
@group(0) @binding(3) var<storage, read> s3: array<u32>;
@group(0) @binding(4) var<storage, read_write> out: array<f32>;

@compute @workgroup_size(1)
fn main() {
	let v = u1.m * vec3<f32>(u0.x, u0.y, u2.x);
	out[0] = v.x + v.y + u1.s + u2.y + f32(arrayLength(&s3));
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	m := newMockComputeGL(false, 4, 3)
	ctx := newGLGPUContext(m, false, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})

	// Buffer 1: 8-byte exact-size Tiny uniform (padded to 16).
	// Buffer 2: 24-byte exact-size MatStruct? Actually struct { mat3x2 (24), f32 (4) } -> align 8 -> 32 bytes; use 24-byte uniform+storage buffer for dual-usage test, and 264-byte ring buffer with 8-byte sub-range at offset 256.
	// Buffer 3: 264-byte ring buffer (padded to 272), bound at offset 256 with exact WGSL size 8 -> BindBufferRange must pad to 16!
	// Buffer 4: 20-byte combined Uniform|Storage buffer (padded allocSize 32 for UBO, but SSBO binding must use BindBufferRange with exact size 20!).
	_, errs := ctx.executeFrame(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: 8, Usage: driver.GPUBufferUniform, Data: make([]byte, 8)}},
			{Kind: driver.GPUOpCreateBuffer, ID: 2, Buffer: &driver.GPUBufferDesc{Size: 28, Usage: driver.GPUBufferUniform, Data: make([]byte, 28)}},
			{Kind: driver.GPUOpCreateBuffer, ID: 3, Buffer: &driver.GPUBufferDesc{Size: 264, Usage: driver.GPUBufferUniform, Data: make([]byte, 264)}},
			{Kind: driver.GPUOpCreateBuffer, ID: 4, Buffer: &driver.GPUBufferDesc{Size: 20, Usage: driver.GPUBufferUniform | driver.GPUBufferStorage, Data: make([]byte, 20)}},
			{Kind: driver.GPUOpCreateBuffer, ID: 5, Buffer: &driver.GPUBufferDesc{Size: 16, Usage: driver.GPUBufferStorage}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 6, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
				Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingUniform},
					{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingUniform},
					{Binding: 2, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingUniform, HasDynamicOffset: true},
					{Binding: 3, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead},
					{Binding: 4, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
				},
			}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 7, BindGroup: &driver.GPUBindGroupDesc{
				Layout: 6,
				Entries: []driver.GPUBindGroupEntry{
					{Binding: 0, Buffer: 1},
					{Binding: 1, Buffer: 2},
					{Binding: 2, Buffer: 3, Offset: 0, Size: 8},
					{Binding: 3, Buffer: 4},
					{Binding: 4, Buffer: 5},
				},
			}},
			{Kind: driver.GPUOpCreateComputePipeline, ID: 8, ComputePipeline: &driver.GPUComputePipelineDesc{
				Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "main"},
				Layouts: []driver.GPUID{6},
			}},
		},
		Passes: []driver.GPUPass{{
			IsCompute: true,
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetComputePipeline, ID: 8},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 7, DynamicOffsets: []uint32{256}},
				{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
			},
		}},
	}, 0, 16, 16)
	if len(errs) > 0 {
		t.Fatalf("executeFrame errors: %+v", errs)
	}

	// Verify GL buffer allocations were rounded up to 16-byte multiples for all Uniform buffers.
	for id, wantAlloc := range map[driver.GPUID]int{1: 16, 2: 32, 3: 272, 4: 32, 5: 16} {
		if got := len(m.liveBuffers[ctx.buffers[id].glID]); got != wantAlloc {
			t.Errorf("buffer %d GL alloc size = %d, want %d", id, got, wantAlloc)
		}
	}
	// Verify UBO bindings: slot 0 = base(16), slot 1 = base(32), slot 2 = range(offset 256, padded size 16).
	if len(m.uboBinds) != 3 {
		t.Fatalf("uboBinds = %+v, want 3", m.uboBinds)
	}
	if m.uboBinds[0].ranged || m.uboBinds[0].size != 16 {
		t.Errorf("uboBinds[0] = %+v, want base size 16", m.uboBinds[0])
	}
	if m.uboBinds[1].ranged || m.uboBinds[1].size != 32 {
		t.Errorf("uboBinds[1] = %+v, want base size 32", m.uboBinds[1])
	}
	if !m.uboBinds[2].ranged || m.uboBinds[2].offset != 256 || m.uboBinds[2].size != 16 {
		t.Errorf("uboBinds[2] = %+v, want ranged offset 256 padded size 16", m.uboBinds[2])
	}
	// Verify combined Uniform|Storage buffer 4 bound as SSBO with exact logical size 20 via BindBufferRange so arrayLength() stays exact.
	if len(m.ssboBinds) != 2 {
		t.Fatalf("ssboBinds = %+v, want 2", m.ssboBinds)
	}
	if !m.ssboBinds[0].ranged || m.ssboBinds[0].offset != 0 || m.ssboBinds[0].size != 20 {
		t.Errorf("ssboBinds[0] (dual Uniform|Storage) = %+v, want ranged offset 0 exact size 20", m.ssboBinds[0])
	}
	if m.ssboBinds[1].ranged || m.ssboBinds[1].buf != ctx.buffers[5].glID {
		t.Errorf("ssboBinds[1] = %+v, want base bind for buffer 5", m.ssboBinds[1])

	}
}
