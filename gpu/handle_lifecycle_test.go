package gpu

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// lifecycleHandle is the lifecycle surface every retained handle kind shares (#5334, #5908).
type lifecycleHandle interface {
	ID() uint64
	Valid() bool
	Epoch() uint32
	Closed() bool
	OnClose(fn func())
	Close() error
}

func lifecycleTestDevice(gen uint32, cx *core.Scope) *Device {
	return lifecycleTestDeviceFrames(gen, cx, 2)
}

// lifecycleTestDeviceFrames builds a device keeping frames frames in flight, so a restore onto it resizes a ring buffer built for another count.
func lifecycleTestDeviceFrames(gen uint32, cx *core.Scope, frames int) *Device {
	return newDevice(nil, cx, gen, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, frames, Limits{MaxBindGroups: 4}, Features{Compute: true}, nil, AdapterInfo{})
}

// lifecycleHandles creates one of each kind on d, retained or not, named for failure messages.
func lifecycleHandles(t *testing.T, d *Device, cx *core.Scope, retained bool) map[string]lifecycleHandle {
	t.Helper()
	vs, err := CompileShader(ShaderDesc{Source: "@vertex fn vs_main() -> @builtin(position) vec4<f32> { return vec4<f32>(0.0, 0.0, 0.0, 1.0); }"})
	if err != nil {
		t.Fatalf("CompileShader vert: %v", err)
	}
	fs, err := CompileShader(ShaderDesc{Source: "@fragment fn fs_main() -> @location(0) vec4<f32> { return vec4<f32>(1.0, 0.0, 0.0, 1.0); }"})
	if err != nil {
		t.Fatalf("CompileShader frag: %v", err)
	}
	cs, err := CompileShader(ShaderDesc{Source: "@compute @workgroup_size(1) fn cs_main() {}"})
	if err != nil {
		t.Fatalf("CompileShader comp: %v", err)
	}
	buf, err := d.CreateBuffer(cx, BufferDesc{Size: 16, Usage: UsageVertex, Retained: retained})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	tex, err := d.CreateTexture(cx, TextureDesc{Width: 4, Height: 4, Format: FormatRGBA8Unorm, Usage: TextureSampled, Retained: retained})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	pipe, err := d.CreatePipeline(cx, PipelineDesc{Vertex: ShaderStage{Module: vs}, Fragment: ShaderStage{Module: fs}, Retained: retained})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	cp, err := d.CreateComputePipeline(cx, ComputePipelineDesc{Compute: ShaderStage{Module: cs}, Retained: retained})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}
	samp, err := d.CreateSampler(cx, SamplerDesc{Retained: retained})
	if err != nil {
		t.Fatalf("CreateSampler: %v", err)
	}
	uniform := []BindGroupLayoutEntry{{Binding: 0, Type: BindingUniform}}
	layout, err := d.CreateBindGroupLayoutDesc(cx, BindGroupLayoutDesc{Entries: uniform, Retained: retained})
	if err != nil {
		t.Fatalf("CreateBindGroupLayoutDesc: %v", err)
	}
	// The bind group gets a layout and buffer of its own, which no subtest closes, so it stays restorable while the others close one by one.
	groupLayout, err := d.CreateBindGroupLayoutDesc(cx, BindGroupLayoutDesc{Entries: uniform, Retained: retained})
	if err != nil {
		t.Fatalf("CreateBindGroupLayoutDesc for the bind group: %v", err)
	}
	groupBuf, err := d.CreateBuffer(cx, BufferDesc{Size: 16, Usage: UsageUniform, Retained: retained})
	if err != nil {
		t.Fatalf("CreateBuffer for the bind group: %v", err)
	}
	group, err := d.CreateBindGroup(cx, groupLayout, []BindGroupEntry{{Binding: 0, Buffer: groupBuf}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	return map[string]lifecycleHandle{"Buffer": buf, "Texture": tex, "Pipeline": pipe, "ComputePipeline": cp, "Sampler": samp, "BindGroupLayout": layout, "BindGroup": group}
}

// ID, Valid, Epoch, Closed and Buffer's Size read from other goroutines while the engine goroutine loses, restores and closes retained handles of every kind; run with -race, they must not race, Closed stays false until Close, and each restore gives a handle a new ID and resizes a ring buffer's buffer to the new device's frame count.
func TestHandleLifecycleReadsAreRaceFree(t *testing.T) {
	d := lifecycleTestDeviceFrames(1, nil, 2)
	handles := lifecycleHandles(t, d, nil, true)
	ring, err := d.CreateRingBuffer(nil, RingBufferDesc{SlotSize: 256, Usage: UsageUniform, Retained: true})
	if err != nil {
		t.Fatalf("CreateRingBuffer: %v", err)
	}
	ringBuf, slot := ring.Buffer(), ring.SlotSize()

	stop := make(chan struct{})
	var readers sync.WaitGroup
	defer func() {
		close(stop)
		readers.Wait()
	}()
	for _, h := range handles {
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				_ = h.ID()
				_ = h.Valid()
				_ = h.Epoch()
				_ = h.Closed()
				if b, ok := h.(*Buffer); ok {
					_ = b.Size()
				}
			}
		})
	}
	readers.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			_ = ringBuf.ID()
			_ = ringBuf.Size()
			_ = ringBuf.Valid()
		}
	})

	for gen := uint32(2); gen <= 6; gen++ {
		d.invalidate(LostReset, "reset")
		ids := map[string]uint64{}
		ringID := ringBuf.ID()
		for name, h := range handles {
			if h.Valid() || h.Closed() {
				t.Fatalf("%s after loss: Valid=%v Closed=%v, want false, false", name, h.Valid(), h.Closed())
			}
			ids[name] = h.ID()
		}
		frames := 2 + int(gen%2)
		next := lifecycleTestDeviceFrames(gen, nil, frames)
		next.restoreRetainedFrom(d)
		d = next
		for name, h := range handles {
			if !h.Valid() || h.Closed() || h.Epoch() != gen {
				t.Fatalf("%s after restore %d: Valid=%v Closed=%v Epoch=%d", name, gen, h.Valid(), h.Closed(), h.Epoch())
			}
			if h.ID() == ids[name] {
				t.Fatalf("%s after restore %d kept ID %d", name, gen, h.ID())
			}
		}
		if got, want := ringBuf.Size(), slot*uint64(frames); got != want {
			t.Fatalf("ring buffer Size after restore onto %d frames = %d, want %d", frames, got, want)
		}
		if !ringBuf.Valid() || ringBuf.ID() == ringID {
			t.Fatalf("ring buffer after restore %d: Valid=%v, ID %d kept=%v", gen, ringBuf.Valid(), ringBuf.ID(), ringBuf.ID() == ringID)
		}
	}
	for name, h := range handles {
		if err := h.Close(); err != nil {
			t.Fatalf("%s.Close: %v", name, err)
		}
		if h.Valid() || !h.Closed() {
			t.Fatalf("%s after Close: Valid=%v Closed=%v, want false, true", name, h.Valid(), h.Closed())
		}
	}
	if err := ring.Close(); err != nil {
		t.Fatalf("RingBuffer.Close: %v", err)
	}
}

// OnClose runs once when a handle is released for good, by Close, by its scope's disposal or by a loss that does not retain it, and never for a retained handle's loss and restore.
func TestOnCloseRunsOnceWhenReleasedForGood(t *testing.T) {
	t.Run("Close", func(t *testing.T) {
		d := lifecycleTestDevice(1, nil)
		for name, h := range lifecycleHandles(t, d, nil, true) {
			var runs atomic.Int32
			h.OnClose(func() { runs.Add(1) })
			d.invalidate(LostReset, "reset")
			next := lifecycleTestDevice(d.generation+1, nil)
			next.restoreRetainedFrom(d)
			if got := runs.Load(); got != 0 {
				t.Fatalf("%s: OnClose ran %d times across a retained loss and restore", name, got)
			}
			_ = h.Close()
			_ = h.Close()
			if got := runs.Load(); got != 1 {
				t.Fatalf("%s: OnClose ran %d times after Close twice, want 1", name, got)
			}
			late := false
			h.OnClose(func() { late = true })
			if !late {
				t.Fatalf("%s: OnClose on a closed handle did not run at once", name)
			}
			d = next
		}
	})

	t.Run("loss without retention", func(t *testing.T) {
		d := lifecycleTestDevice(1, nil)
		handles := lifecycleHandles(t, d, nil, false)
		runs := map[string]*atomic.Int32{}
		for name, h := range handles {
			runs[name] = new(atomic.Int32)
			h.OnClose(func() { runs[name].Add(1) })
		}
		d.invalidate(LostReset, "reset")
		lifecycleTestDevice(2, nil).restoreRetainedFrom(d)
		for name, h := range handles {
			_ = h.Close()
			if got := runs[name].Load(); got != 1 || !h.Closed() {
				t.Fatalf("%s: OnClose ran %d times, Closed=%v after a loss that does not retain it, want 1, true", name, got, h.Closed())
			}
		}
	})

	t.Run("scope disposal", func(t *testing.T) {
		cx := core.NewRoot(core.RootOptions{})
		d := lifecycleTestDevice(1, cx)
		handles := lifecycleHandles(t, d, cx, true)
		runs := map[string]*atomic.Int32{}
		for name, h := range handles {
			runs[name] = new(atomic.Int32)
			h.OnClose(func() { runs[name].Add(1) })
		}
		cx.Dispose()
		for name, h := range handles {
			if got := runs[name].Load(); got != 1 || !h.Closed() {
				t.Fatalf("%s: OnClose ran %d times, Closed=%v after scope disposal, want 1, true", name, got, h.Closed())
			}
		}
	})

	t.Run("registered while closing", func(t *testing.T) {
		d := lifecycleTestDevice(1, nil)
		for name, h := range lifecycleHandles(t, d, nil, true) {
			const hooks = 64
			var runs atomic.Int32
			var wg sync.WaitGroup
			for range hooks {
				wg.Go(func() {
					h.OnClose(func() { runs.Add(1) })
				})
			}
			_ = h.Close()
			wg.Wait()
			if got := runs.Load(); got != hooks {
				t.Fatalf("%s: %d of %d hooks registered around Close ran", name, got, hooks)
			}
		}
	})
}

// accelHandle is the read surface TLAS and BLAS share.
type accelHandle interface {
	ID() uint64
	Valid() bool
	Epoch() uint32
	Close() error
}

// accelHandles creates a BLAS over a one-triangle vertex buffer and a TLAS on d, named for failure messages.
func accelHandles(t *testing.T, d *Device) map[string]accelHandle {
	t.Helper()
	vb, err := d.CreateBuffer(nil, BufferDesc{Usage: UsageVertex, Data: accelPackFloat32s(0, 0, 0, 1, 0, 0, 0, 1, 0)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	blas, err := d.CreateBLAS(nil, BLASDesc{Geometries: []BLASTriangleGeometry{{VertexBuffer: vb, VertexCount: 3}}})
	if err != nil {
		t.Fatalf("CreateBLAS: %v", err)
	}
	tlas, err := d.CreateTLAS(nil, TLASDesc{MaxInstances: 1})
	if err != nil {
		t.Fatalf("CreateTLAS: %v", err)
	}
	return map[string]accelHandle{"BLAS": blas, "TLAS": tlas}
}

// TLAS and BLAS ID, Valid and Epoch, and RingBuffer TotalSize, FramesInFlight and SlotOffset, read from other goroutines while the engine goroutine closes acceleration structures, loses the device and restores a retained ring buffer onto devices with other frame counts; run with -race, they must not race (#6015).
func TestAccelAndRingBufferReadsAreRaceFree(t *testing.T) {
	device := func(gen uint32, frames int) *Device {
		return newDevice(nil, nil, gen, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, frames, Limits{MaxBindGroups: 4}, Features{Compute: true, RayQuery: true}, nil, AdapterInfo{})
	}
	d := device(1, 2)
	ring, err := d.CreateRingBuffer(nil, RingBufferDesc{SlotSize: 256, Usage: UsageUniform, Retained: true})
	if err != nil {
		t.Fatalf("CreateRingBuffer: %v", err)
	}
	slot := ring.SlotSize()

	stop := make(chan struct{})
	var readers sync.WaitGroup
	defer func() {
		close(stop)
		readers.Wait()
	}()
	var reads []*atomic.Uint64
	read := func(f func()) {
		n := new(atomic.Uint64)
		reads = append(reads, n)
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				f()
				n.Add(1)
				runtime.Gosched()
			}
		})
	}
	// settle waits until every reader has made a whole pass begun after the engine goroutine's last write. It only loads the counters, so it orders no write before a read, and -race reports an unsynchronized pair however the goroutines are scheduled.
	settle := func() {
		for _, n := range reads {
			for from := n.Load(); n.Load() < from+2; {
				runtime.Gosched()
			}
		}
	}
	read(func() {
		_ = ring.TotalSize()
		_ = ring.FramesInFlight()
		_ = ring.SlotOffset(1)
	})

	for gen := uint32(2); gen <= 6; gen++ {
		closing, losing := accelHandles(t, d), accelHandles(t, d)
		for _, hs := range []map[string]accelHandle{closing, losing} {
			for _, h := range hs {
				read(func() {
					_ = h.ID()
					_ = h.Valid()
					_ = h.Epoch()
				})
			}
		}
		for name, h := range closing {
			if err := h.Close(); err != nil {
				t.Fatalf("%s.Close: %v", name, err)
			}
			if h.Valid() {
				t.Fatalf("%s is Valid after Close", name)
			}
		}
		settle()
		d.invalidate(LostReset, "reset")
		settle()
		for name, h := range losing {
			if h.Valid() || h.Epoch() != gen-1 {
				t.Fatalf("%s after loss: Valid=%v Epoch=%d, want false, %d", name, h.Valid(), h.Epoch(), gen-1)
			}
		}
		frames := 2 + int(gen%2)
		next := device(gen, frames)
		next.restoreRetainedFrom(d)
		settle()
		d = next
		if got, want := ring.TotalSize(), slot*uint64(frames); got != want || ring.FramesInFlight() != frames {
			t.Fatalf("ring buffer after restore onto %d frames: TotalSize=%d FramesInFlight=%d, want %d, %d", frames, got, ring.FramesInFlight(), want, frames)
		}
		if got, want := ring.SlotOffset(frames-1), slot*uint64(frames-1); got != want {
			t.Fatalf("ring buffer SlotOffset(%d) after restore = %d, want %d", frames-1, got, want)
		}
	}
	if err := ring.Close(); err != nil {
		t.Fatalf("RingBuffer.Close: %v", err)
	}
	settle()
}
