//go:build darwin

package apple

import (
	"bytes"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestMetalBufferStorageAndContents checks that buffers are private to a discrete GPU and shared on unified memory (#5675), and that either way a new buffer holds its initial data and zeros past it, and a write in the same frame lands over it, read back in that frame and the next.
func TestMetalBufferStorageAndContents(t *testing.T) {
	readbacks := make(chan *driver.GPUEvent, 16)
	errs := make(chan string, 16)
	var layer *GPULayer
	withPool(func() {
		layer = NewGPULayer(driver.GPUViewConfig{SampleCount: 1}, func(ev *driver.GPUEvent) {
			switch ev.Kind {
			case driver.GPUEventReadback:
				readbacks <- ev
			case driver.GPUEventError:
				errs <- ev.Message
			}
		})
		if layer != nil {
			layer.Resize(8, 8, 1)
		}
	})
	if layer == nil {
		t.Skip("Metal unavailable")
	}
	r := layer.render
	t.Cleanup(func() {
		withPool(layer.Release)
		select {
		case <-r.done:
		case <-time.After(10 * time.Second):
			t.Error("the GPU render goroutine did not stop")
		}
	})
	submit := func(ops ...driver.GPUResourceOp) {
		t.Helper()
		done := make(chan struct{})
		layer.Submit(driver.GPUFrame{Generation: r.generation.Load(), Ops: ops, OnComplete: func() { close(done) }})
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("a frame timed out")
		}
		select {
		case msg := <-errs:
			t.Fatalf("GPU error: %s", msg)
		default:
		}
	}
	create := func(id driver.GPUID, size uint64, data []byte) driver.GPUResourceOp {
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: id, Buffer: &driver.GPUBufferDesc{Size: size, Data: data, Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc | driver.GPUBufferCopyDst}}
	}
	fill := func(n int, v byte) []byte { return bytes.Repeat([]byte{v}, n) }
	seq := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*7 + 1)
		}
		return b
	}

	// Dirty memory the allocator may hand out again, so a buffer that is not zeroed shows.
	submit(create(90, 1<<16, fill(1<<16, 0xee)))
	submit(driver.GPUResourceOp{Kind: driver.GPUOpDestroyBuffer, ID: 90})

	written := seq(64)
	copy(written[12:], fill(20, 0xab))
	cases := []struct {
		id   driver.GPUID
		op   driver.GPUResourceOp
		want []byte
	}{
		{1, create(1, 1<<16, nil), make([]byte, 1<<16)},
		{2, create(2, 40, seq(7)), append(seq(7), make([]byte, 33)...)},
		{3, create(3, 0, seq(9)), seq(9)},
		{4, create(4, 64, seq(64)), written},
		{5, create(5, 3, nil), make([]byte, 4)},
	}
	ops := make([]driver.GPUResourceOp, 0, 2*len(cases)+1)
	for _, c := range cases {
		ops = append(ops, c.op)
	}
	ops = append(ops, driver.GPUResourceOp{Kind: driver.GPUOpWriteBuffer, ID: 4, Offset: 12, Data: fill(20, 0xab)})
	read := func(frame int) []driver.GPUResourceOp {
		var reads []driver.GPUResourceOp
		for i, c := range cases {
			reads = append(reads, driver.GPUResourceOp{Kind: driver.GPUOpReadBuffer, ID: c.id, ReadbackID: uint64(frame*100 + i)})
		}
		return reads
	}
	check := func(frame int) {
		t.Helper()
		for i, c := range cases {
			select {
			case ev := <-readbacks:
				if ev.ReadbackID != uint64(frame*100+i) || ev.Message != "" {
					t.Fatalf("readback = id %d, %q; want id %d", ev.ReadbackID, ev.Message, frame*100+i)
				}
				if !bytes.Equal(ev.Pixels, c.want) {
					t.Errorf("frame %d: buffer %d holds %d bytes %v...; want %d bytes %v...", frame, c.id, len(ev.Pixels), firstBytes(ev.Pixels), len(c.want), firstBytes(c.want))
				}
			case <-time.After(10 * time.Second):
				t.Fatalf("frame %d: no readback of buffer %d", frame, c.id)
			}
		}
	}
	// Created, written and read in one frame, then read again in the next.
	submit(append(ops, read(0)...)...)
	check(0)
	submit(read(1)...)
	check(1)

	modes := make(chan [2]uint, 1)
	r.enqueue(gpuWork{fn: func(run bool) {
		if !run {
			close(modes)
			return
		}
		unified := uint(0)
		if objc.Send[bool](r.device, sel("hasUnifiedMemory")) {
			unified = 1
		}
		modes <- [2]uint{unified, objc.Send[uint](r.buffers[1], sel("storageMode"))}
	}})
	got, ok := <-modes
	if !ok {
		t.Fatal("the render stopped before the storage check")
	}
	want := uint(mtlStorageModePrivate)
	if got[0] == 1 {
		want = mtlStorageModeShared
	}
	if got[1] != want {
		t.Errorf("buffer storage mode = %d on a device with unified memory %v; want %d", got[1], got[0] == 1, want)
	}
}

func firstBytes(b []byte) []byte {
	return b[:min(len(b), 16)]
}
