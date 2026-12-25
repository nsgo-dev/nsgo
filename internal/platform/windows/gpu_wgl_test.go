//go:build windows

package windows

import (
	"encoding/binary"
	"errors"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWGLComputeCorrectnessAndPipelineCache exercises the Windows WGL OpenGL 4.3+
// hardware compute path end-to-end, covering:
// - consecutive helper calls with integer add/sub immediates (regression for NVIDIA Blackwell CAL bug)
// - dynamically indexed struct array assignments (regression for NVIDIA error C5025)
// - zero-initialized storage buffers without explicit initial data
// - persistent PipelineCache save and warm reload across hardware renderers.
func TestWGLComputeCorrectnessAndPipelineCache(t *testing.T) {
	const src = `
struct Cell {
	i: i32,
	f: f32,
}

struct Entry {
	key: u32,
	val: vec3<f32>,
}

@group(0) @binding(0) var<storage, read_write> out: array<u32>;
@group(0) @binding(1) var<storage, read_write> zeroCheck: array<u32>;

var<private> scratch: array<Entry, 8>;

fn cell(x: f32) -> Cell {
	if (!(abs(x) < 2147483648.0)) {
		return Cell(0, 0.0);
	}
	let f = floor(x);
	return Cell(i32(f), x - f);
}

fn makeEntry(k: u32) -> Entry {
	return Entry(k, vec3<f32>(f32(k), f32(k) * 2.0, 1.0));
}

fn evalCells(p: vec3<f32>, idx: u32) -> u32 {
	let lx = cell(p.x);
	let ly = cell(p.y);
	let lz = cell(p.z);
	scratch[idx & 7u] = makeEntry(u32(lx.i + 1));
	return scratch[idx & 7u].key + u32(ly.i - 1) * 100u + u32(lz.i) * 10000u;
}

@compute @workgroup_size(1)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let prev = zeroCheck[gid.x];
	zeroCheck[gid.x] = prev + 7u;
	out[gid.x] = evalCells(vec3<f32>(5.3, 7.2, 9.1), gid.x) + prev * 1000000u;
}
`
	mod, err := gpu.CompileWGSL(src)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	cacheDir := t.TempDir()

	runOnce := func(phase string) {
		r, err := gpu.NewHardwareRenderer(1, 1, gpu.FormatUndefined)
		if errors.Is(err, gpu.ErrUnsupported) {
			t.Skipf("no hardware GPU available: %v", err)
		}
		if err != nil {
			t.Fatalf("%s: NewHardwareRenderer: %v", phase, err)
		}
		defer r.Close()
		dev := r.Device()
		if dev.Adapter().API != gpu.APIOpenGL {
			t.Skipf("host selected %s instead of OpenGL", dev.Adapter().API)
		}
		cache, err := gpu.NewPipelineCache(cacheDir)
		if err != nil {
			t.Fatalf("%s: NewPipelineCache: %v", phase, err)
		}
		dev.SetPipelineCache(cache)

		bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingStorage},
			{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingStorage},
		})
		if err != nil {
			t.Fatalf("%s: CreateBindGroupLayout: %v", phase, err)
		}
		pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
			Compute: gpu.ShaderStage{Module: mod, EntryPoint: "main"},
			Layouts: []*gpu.BindGroupLayout{bgl},
		})
		if err != nil {
			t.Fatalf("%s: CreateComputePipeline: %v", phase, err)
		}
		outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Size:  16,
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
		})
		if err != nil {
			t.Fatalf("%s: CreateBuffer out: %v", phase, err)
		}
		zeroBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Size:  16,
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
		})
		if err != nil {
			t.Fatalf("%s: CreateBuffer zeroCheck: %v", phase, err)
		}
		bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
			{Binding: 0, Buffer: outBuf},
			{Binding: 1, Buffer: zeroBuf},
		})
		if err != nil {
			t.Fatalf("%s: CreateBindGroup: %v", phase, err)
		}
		enc := dev.BeginEncoder()
		pass := enc.BeginComputePass()
		pass.SetPipeline(pipe)
		pass.SetBindGroup(0, bg)
		pass.Dispatch(4, 1, 1)
		pass.End()
		dev.Submit(enc.Finish())

		var outData, zeroData []byte
		var outErr, zeroErr error
		dev.ReadBuffer(outBuf, 0, 16, func(data []byte, err error) {
			outData = append([]byte(nil), data...)
			outErr = err
		})
		dev.ReadBuffer(zeroBuf, 0, 16, func(data []byte, err error) {
			zeroData = append([]byte(nil), data...)
			zeroErr = err
		})
		r.WaitIdle()
		if err := r.LastError(); err != nil {
			t.Fatalf("%s: LastError: %v", phase, err)
		}
		if outErr != nil || zeroErr != nil {
			t.Fatalf("%s: ReadBuffer errors: out=%v zero=%v", phase, outErr, zeroErr)
		}
		// lx.i=5 -> lx.i+1=6; ly.i=7 -> ly.i-1=6; lz.i=9 -> 90606; prev must be 0.
		const want = uint32(90606)
		for i := range 4 {
			got := binary.LittleEndian.Uint32(outData[i*4:])
			if got != want {
				t.Errorf("%s: out[%d] = %d, want %d", phase, i, got, want)
			}
			gotZ := binary.LittleEndian.Uint32(zeroData[i*4:])
			if gotZ != 7 {
				t.Errorf("%s: zeroCheck[%d] = %d, want 7 (uninitialized buffer not zeroed)", phase, i, gotZ)
			}
		}
	}

	runOnce("cold")
	runOnce("warm")
}

// TestWGLRunnerOffscreenPresentAndResize verifies that wglRunner creates a hardware
// OpenGL 4.3+ context, clears and presents BGRA8 pixels via the swapchain callback,
// and handles resize cleanly.
func TestWGLRunnerOffscreenPresentAndResize(t *testing.T) {
	var mu sync.Mutex
	var lastFrame wglSurfaceFrame
	var presentCount int
	cfg := driver.GPUViewConfig{
		ColorFormat:    driver.GPUFormatBGRA8Unorm,
		SampleCount:    1,
		FramesInFlight: 2,
	}
	runner, err := newWGLRunner(cfg, 8, 8, func(*driver.GPUEvent) {}, func(f wglSurfaceFrame) {
		mu.Lock()
		lastFrame = wglSurfaceFrame{
			width:  f.width,
			height: f.height,
			bgra:   append([]byte(nil), f.bgra...),
		}
		presentCount++
		mu.Unlock()
	})
	if err != nil {
		t.Skipf("hardware WGL OpenGL 4.3+ unavailable: %v", err)
	}
	defer runner.Release()

	ev := runner.Ready()
	if ev == nil || ev.Adapter.API != "opengl" {
		t.Fatalf("Ready = %+v, want Adapter.API opengl", ev)
	}

	// Frame 1: clear to solid red (RGBA = 1,0,0,1 -> BGRA = 0,0,255,255).
	runner.Submit(driver.GPUFrame{
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{
				LoadOp:     driver.GPULoadClear,
				StoreOp:    driver.GPUStoreStore,
				ClearColor: driver.RGBA(0xFF0000, 1),
			}},
		}},
		Present: true,
	})
	runner.Wait()

	mu.Lock()
	f1 := lastFrame
	c1 := presentCount
	mu.Unlock()
	if c1 != 1 || f1.width != 8 || f1.height != 8 || len(f1.bgra) != 8*8*4 {
		t.Fatalf("frame 1 present = (count=%d, %dx%d, %d bytes), want (1, 8x8, 256)", c1, f1.width, f1.height, len(f1.bgra))
	}
	if f1.bgra[0] != 0 || f1.bgra[1] != 0 || f1.bgra[2] != 255 || f1.bgra[3] != 255 {
		t.Fatalf("frame 1 BGRA[0] = (%d,%d,%d,%d), want (0,0,255,255)", f1.bgra[0], f1.bgra[1], f1.bgra[2], f1.bgra[3])
	}

	// Resize to 16x12 and clear to solid blue (RGBA = 0,0,1,1 -> BGRA = 255,0,0,255).
	runner.Resize(16, 12)
	runner.Submit(driver.GPUFrame{
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{
				LoadOp:     driver.GPULoadClear,
				StoreOp:    driver.GPUStoreStore,
				ClearColor: driver.RGBA(0x0000FF, 1),
			}},
		}},
		Present: true,
	})
	runner.Wait()

	mu.Lock()
	f2 := lastFrame
	c2 := presentCount
	mu.Unlock()
	if c2 != 2 || f2.width != 16 || f2.height != 12 || len(f2.bgra) != 16*12*4 {
		t.Fatalf("frame 2 present = (count=%d, %dx%d, %d bytes), want (2, 16x12, 768)", c2, f2.width, f2.height, len(f2.bgra))
	}
	if f2.bgra[0] != 255 || f2.bgra[1] != 0 || f2.bgra[2] != 0 || f2.bgra[3] != 255 {
		t.Fatalf("frame 2 BGRA[0] = (%d,%d,%d,%d), want (255,0,0,255)", f2.bgra[0], f2.bgra[1], f2.bgra[2], f2.bgra[3])
	}
}
