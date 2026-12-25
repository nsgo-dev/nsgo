package glgpu

import (
	"bytes"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

type mockProgramBinaryComputeGL struct {
	*mockComputeGL
	failProgramBinary bool
	binaryLoads       int
	binarySaves       int
	sourceCompiles    int
	programBinaryFmt  uint32
	programBinaryData []byte
	loadedBinaryProgs map[uint32]bool
}

func newMockProgramBinaryComputeGL() *mockProgramBinaryComputeGL {
	return &mockProgramBinaryComputeGL{
		mockComputeGL:     newMockComputeGL(false, 4, 3),
		programBinaryFmt:  0x8E21,
		programBinaryData: []byte("fake-driver-program-binary-blob"),
		loadedBinaryProgs: map[uint32]bool{},
	}
}

func (m *mockProgramBinaryComputeGL) CompileShader(shader uint32) {
	m.sourceCompiles++
	m.mockComputeGL.CompileShader(shader)
}

func (m *mockProgramBinaryComputeGL) GetProgramiv(prog, pname uint32) int32 {
	if pname == gpuGLLinkStatus && m.loadedBinaryProgs[prog] && m.failProgramBinary {
		return 0
	}
	return m.mockComputeGL.GetProgramiv(prog, pname)
}

var _ ProgramBinaryAPI = (*mockProgramBinaryComputeGL)(nil)

func (m *mockProgramBinaryComputeGL) ProgramBinaryHint(prog uint32) {}

func (m *mockProgramBinaryComputeGL) GetProgramBinary(prog uint32) (uint32, []byte, bool) {
	m.binarySaves++
	return m.programBinaryFmt, append([]byte(nil), m.programBinaryData...), true
}

func (m *mockProgramBinaryComputeGL) ProgramBinary(prog, format uint32, data []byte) {
	m.binaryLoads++
	m.loadedBinaryProgs[prog] = true
}

func (m *mockProgramBinaryComputeGL) SupportsProgramBinary() bool { return true }

type memBlobCache struct {
	blobs map[string][]byte
}

func (c *memBlobCache) GetBackendBlob(key, backend string) ([]byte, bool) {
	b, ok := c.blobs[backend+"\x00"+key]
	return b, ok
}

func (c *memBlobCache) PutBackendBlob(key, backend string, data []byte) error {
	if c.blobs == nil {
		c.blobs = map[string][]byte{}
	}
	c.blobs[backend+"\x00"+key] = append([]byte(nil), data...)
	return nil
}

func TestDiskProgramCacheRoundTripAndDriverScope(t *testing.T) {
	dir := t.TempDir()
	c1 := NewDiskProgramCache(dir, "NVIDIA", "RTX 5080", "4.6.0")
	c2 := NewDiskProgramCache(dir, "NVIDIA", "RTX 5080", "4.6.0")
	cOtherDriver := NewDiskProgramCache(dir, "NVIDIA", "RTX 5080", "4.6.1")
	if c1 == nil || c2 == nil || cOtherDriver == nil {
		t.Fatal("NewDiskProgramCache returned nil")
	}

	if _, ok := c1.GetBackendBlob("k1", "gl-progbin"); ok {
		t.Fatal("expected cache miss on empty cache")
	}
	want := []byte("compiled-program-binary-payload")
	if err := c1.PutBackendBlob("k1", "gl-progbin", want); err != nil {
		t.Fatalf("PutBackendBlob: %v", err)
	}
	got, ok := c2.GetBackendBlob("k1", "gl-progbin")
	if !ok || !bytes.Equal(got, want) {
		t.Fatalf("GetBackendBlob on matching driver = (%q, %v), want (%q, true)", got, ok, want)
	}
	if _, ok := cOtherDriver.GetBackendBlob("k1", "gl-progbin"); ok {
		t.Fatal("expected cache miss when driver version differs")
	}
	if _, ok := c1.GetBackendBlob("", "gl-progbin"); ok {
		t.Fatal("expected miss on empty key")
	}
	var nilCache *DiskProgramCache
	if _, ok := nilCache.GetBackendBlob("k1", "gl-progbin"); ok {
		t.Fatal("expected miss on nil cache")
	}
	if err := nilCache.PutBackendBlob("k1", "gl-progbin", want); err != nil {
		t.Fatalf("nil PutBackendBlob: %v", err)
	}
}

func TestComputePipelineProgramBinaryCache(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> out: array<u32>;
@compute @workgroup_size(1)
fn main() { out[0] = 42u; }
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	t.Run("explicit BlobCache cold then warm", func(t *testing.T) {
		m := newMockProgramBinaryComputeGL()
		ctx := NewContext(m, false, 1, driver.GPULimits{}, driver.GPUFeatures{})
		cache := &memBlobCache{}
		desc := &driver.GPUComputePipelineDesc{
			Compute:   driver.GPUShaderStage{IR: prog.IR, EntryPoint: "main"},
			CacheKey:  "compute-key-1",
			BlobCache: cache,
		}
		if err := ctx.createComputePipeline(1, desc); err != nil {
			t.Fatalf("cold createComputePipeline: %v", err)
		}
		if m.sourceCompiles != 1 || m.binarySaves != 1 || m.binaryLoads != 0 {
			t.Fatalf("after cold compile: sourceCompiles=%d binarySaves=%d binaryLoads=%d, want 1/1/0",
				m.sourceCompiles, m.binarySaves, m.binaryLoads)
		}
		if err := ctx.createComputePipeline(2, desc); err != nil {
			t.Fatalf("warm createComputePipeline: %v", err)
		}
		if m.sourceCompiles != 1 || m.binaryLoads != 1 {
			t.Fatalf("after warm compile: sourceCompiles=%d binaryLoads=%d, want 1/1",
				m.sourceCompiles, m.binaryLoads)
		}
	})

	t.Run("default DiskProgramCache without caller PipelineCache", func(t *testing.T) {
		dir := t.TempDir()
		diskCache := NewDiskProgramCache(dir, "TestVendor", "TestGPU", "4.6.0")

		m1 := newMockProgramBinaryComputeGL()
		ctx1 := NewContext(m1, false, 1, driver.GPULimits{}, driver.GPUFeatures{})
		ctx1.SetDefaultBlobCache(diskCache)
		desc := &driver.GPUComputePipelineDesc{
			Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "main"},
		}
		if err := ctx1.createComputePipeline(1, desc); err != nil {
			t.Fatalf("cold createComputePipeline: %v", err)
		}
		if m1.sourceCompiles != 1 || m1.binarySaves != 1 {
			t.Fatalf("cold default cache: sourceCompiles=%d binarySaves=%d, want 1/1", m1.sourceCompiles, m1.binarySaves)
		}

		// Second context with same DiskProgramCache loads from disk without compiling source.
		m2 := newMockProgramBinaryComputeGL()
		ctx2 := NewContext(m2, false, 1, driver.GPULimits{}, driver.GPUFeatures{})
		ctx2.SetDefaultBlobCache(NewDiskProgramCache(dir, "TestVendor", "TestGPU", "4.6.0"))
		if err := ctx2.createComputePipeline(1, desc); err != nil {
			t.Fatalf("warm createComputePipeline: %v", err)
		}
		if m2.sourceCompiles != 0 || m2.binaryLoads != 1 {
			t.Fatalf("warm default cache: sourceCompiles=%d binaryLoads=%d, want 0/1", m2.sourceCompiles, m2.binaryLoads)
		}
	})

	t.Run("stale binary falls back to source compile", func(t *testing.T) {
		m := newMockProgramBinaryComputeGL()
		ctx := NewContext(m, false, 1, driver.GPULimits{}, driver.GPUFeatures{})
		cache := &memBlobCache{}
		desc := &driver.GPUComputePipelineDesc{
			Compute:   driver.GPUShaderStage{IR: prog.IR, EntryPoint: "main"},
			CacheKey:  "stale-key",
			BlobCache: cache,
		}
		if err := ctx.createComputePipeline(1, desc); err != nil {
			t.Fatalf("cold createComputePipeline: %v", err)
		}
		m.failProgramBinary = true
		if err := ctx.createComputePipeline(2, desc); err != nil {
			t.Fatalf("fallback createComputePipeline: %v", err)
		}
		if m.binaryLoads != 1 || m.sourceCompiles != 2 {
			t.Fatalf("fallback: binaryLoads=%d sourceCompiles=%d, want 1/2", m.binaryLoads, m.sourceCompiles)
		}
	})
}

type dirtyBufferMockGL struct {
	*mockGL
}

func (m *dirtyBufferMockGL) BufferData(target uint32, size int, data []byte, usage uint32) {
	id := m.boundBuffers[target]
	buf := make([]byte, size)
	for i := range buf {
		buf[i] = 0xCD // simulate uninitialized VRAM garbage
	}
	copy(buf, data)
	m.liveBuffers[id] = buf
}

func TestCreateBufferZeroInitializesUnwrittenBytes(t *testing.T) {
	m := &dirtyBufferMockGL{mockGL: newMockGL()}
	ctx := NewContext(m, false, 1, driver.GPULimits{}, driver.GPUFeatures{})

	// 1. Empty initial data: entire buffer must be zeroed.
	ctx.createBuffer(1, &driver.GPUBufferDesc{Size: 128, Usage: driver.GPUBufferStorage})
	b1 := m.liveBuffers[ctx.buffers[1].glID]
	for i, v := range b1 {
		if v != 0 {
			t.Fatalf("buffer 1 byte %d = %#x, want 0", i, v)
		}
	}

	// 2. Partial initial data: prefix preserved, tail zeroed.
	prefix := []byte{1, 2, 3, 4}
	ctx.createBuffer(2, &driver.GPUBufferDesc{Size: 64, Usage: driver.GPUBufferStorage, Data: prefix})
	b2 := m.liveBuffers[ctx.buffers[2].glID]
	if !bytes.Equal(b2[:4], prefix) {
		t.Fatalf("buffer 2 prefix = %v, want %v", b2[:4], prefix)
	}
	for i := 4; i < len(b2); i++ {
		if b2[i] != 0 {
			t.Fatalf("buffer 2 tail byte %d = %#x, want 0", i, b2[i])
		}
	}
}
