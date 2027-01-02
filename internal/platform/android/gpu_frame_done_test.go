//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

// gpuFramePipe records the extGPUFrame payloads a surface writes, past the extended kind byte.
type gpuFramePipe struct {
	mu     sync.Mutex
	frames [][]byte
	fail   error
}

func (p *gpuFramePipe) surface(features uint64) *surface {
	s := &surface{out: folderTestPipe{write: func(b []byte) (int, error) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.fail != nil {
			return 0, p.fail
		}
		kind, payload, err := readMessage(bufio.NewReader(bytes.NewReader(b)))
		if err == nil && kind == msgExtended && len(payload) > 0 && payload[0] == extGPUFrame {
			p.frames = append(p.frames, bytes.Clone(payload[1:]))
		}
		return len(b), nil
	}}}
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(features)
	return s
}

// doneToken reads the done token after an encoded frame's flags, as GpuView.doneToken does, or 0 for none.
func (p *gpuFramePipe) doneToken(t *testing.T, i int) uint64 {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if i >= len(p.frames) {
		t.Fatalf("%d frames sent, want frame %d", len(p.frames), i)
	}
	f := p.frames[i]
	if len(f) < 13 || f[12]&2 == 0 {
		return 0
	}
	return binary.BigEndian.Uint64(f[13:21])
}

func presentFrame(completed *int) driver.GPUFrame {
	return driver.GPUFrame{SurfaceID: 0, ViewID: 7, Generation: 1, Present: true, OnComplete: func() { *completed++ }}
}

// TestSubmitGPUCompletesWhenTheRuntimeAnswers checks that, with a runtime that negotiated featGPUFrameDone, a frame completes (gpu.FrameFence) only once the runtime answers its done token after the GPU finished it, rather than once it is on the pipe (#6017).
func TestSubmitGPUCompletesWhenTheRuntimeAnswers(t *testing.T) {
	var pipe gpuFramePipe
	s := pipe.surface(featGPUFrameDone)
	var first, second int
	s.SubmitGPU(presentFrame(&first))
	s.SubmitGPU(presentFrame(&second))
	if first != 0 || second != 0 {
		t.Fatalf("frames completed on submit (%d, %d), before the runtime ran them", first, second)
	}
	t1, t2 := pipe.doneToken(t, 0), pipe.doneToken(t, 1)
	if t1 == 0 || t2 == 0 || t1 == t2 {
		t.Fatalf("done tokens %d and %d, want two distinct nonzero tokens", t1, t2)
	}
	s.gpuFrames.complete(t2)
	if first != 0 || second != 1 {
		t.Fatalf("after the second frame's answer, completions are (%d, %d), want (0, 1)", first, second)
	}
	// A repeated or unknown answer completes nothing.
	s.gpuFrames.complete(t2)
	s.gpuFrames.complete(t2 + 100)
	if first != 0 || second != 1 {
		t.Fatalf("a repeated answer completed again: (%d, %d)", first, second)
	}
	// The runtime gone, the frames it never answered complete, and later ones as they are submitted.
	s.gpuFrames.completeAll()
	if first != 1 || second != 1 {
		t.Fatalf("after the runtime went, completions are (%d, %d), want (1, 1)", first, second)
	}
	var third int
	s.SubmitGPU(presentFrame(&third))
	if third != 1 {
		t.Fatalf("a frame submitted after the runtime went completed %d times, want 1", third)
	}
}

// TestSubmitGPUCompletesAtOnceWithoutTheRuntimesAnswer checks the frames no runtime will answer: those to a runtime without featGPUFrameDone, which carry no token, those the pipe refused, and those with nothing to send.
func TestSubmitGPUCompletesAtOnceWithoutTheRuntimesAnswer(t *testing.T) {
	var legacy gpuFramePipe
	s := legacy.surface(0)
	var n int
	s.SubmitGPU(presentFrame(&n))
	if n != 1 {
		t.Fatalf("a frame to a runtime without featGPUFrameDone completed %d times, want 1", n)
	}
	if tok := legacy.doneToken(t, 0); tok != 0 {
		t.Fatalf("a runtime without featGPUFrameDone was sent done token %d", tok)
	}

	var broken gpuFramePipe
	broken.fail = errors.New("pipe closed")
	s = broken.surface(featGPUFrameDone)
	n = 0
	s.SubmitGPU(presentFrame(&n))
	if n != 1 {
		t.Fatalf("a frame the pipe refused completed %d times, want 1", n)
	}
	if left := len(s.gpuFrames.pending); left != 0 {
		t.Fatalf("a frame the pipe refused left %d completions waiting", left)
	}

	var idle gpuFramePipe
	s = idle.surface(featGPUFrameDone)
	n = 0
	s.SubmitGPU(driver.GPUFrame{ViewID: 7, OnComplete: func() { n++ }})
	if n != 1 || len(idle.frames) != 0 {
		t.Fatalf("an empty frame completed %d times and sent %d frames, want 1 and 0", n, len(idle.frames))
	}
}

// TestEncodeGPUFrameDoneToken checks the token's place after the flags, which GpuView.doneToken reads at a fixed offset.
func TestEncodeGPUFrameDoneToken(t *testing.T) {
	var w writer
	if err := encodeGPUFrame(&w, driver.GPUFrame{SurfaceID: 3, ViewID: 9, Generation: 2, Present: true}, 0x0102030405060708, supportedProtocolFeatures); err != nil {
		t.Fatal(err)
	}
	if got := w.buf[12]; got != 3 {
		t.Fatalf("flags = %#x, want present and done token bits (0x3)", got)
	}
	if got := binary.BigEndian.Uint64(w.buf[13:21]); got != 0x0102030405060708 {
		t.Fatalf("done token = %#x", got)
	}
	var plain writer
	if err := encodeGPUFrame(&plain, driver.GPUFrame{SurfaceID: 3, ViewID: 9, Generation: 2, Present: true}, 0, supportedProtocolFeatures); err != nil {
		t.Fatal(err)
	}
	if len(w.buf) != len(plain.buf)+8 || plain.buf[12] != 1 {
		t.Fatalf("a frame without a token is %d bytes with flags %#x, want %d bytes with 0x1", len(plain.buf), plain.buf[12], len(w.buf)-8)
	}
}

// TestSubmitGPUForgetsDrawBases checks that the buffer of draw bases a view's frames count on is made again whenever the runtime may not have it: after a frame that never reached it, on a new device, and in a new view of the same ID.
func TestSubmitGPUForgetsDrawBases(t *testing.T) {
	prog, err := wgsl.CompilePipeline(`@vertex fn vs(@builtin(instance_index) i: u32) -> @builtin(position) vec4<f32> { return vec4<f32>(f32(i)); }`)
	if err != nil {
		t.Fatal(err)
	}
	var pipe gpuFramePipe
	s := pipe.surface(0)
	slots := func() int {
		s.gpuDrawBases.mu.Lock()
		defer s.gpuDrawBases.mu.Unlock()
		return len(s.gpuDrawBases.views)
	}
	submit := func(create bool) (made bool) {
		t.Helper()
		pipe.frames = nil
		f := driver.GPUFrame{ViewID: 7, Generation: 1, Passes: []driver.GPUPass{{Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 1}, {Kind: driver.GPUCmdDrawInstanced, U0: 3, U1: 1, U3: 5}}}}}
		if create {
			f.Ops = []driver.GPUResourceOp{{Kind: driver.GPUOpCreatePipeline, ID: 1, Pipeline: &driver.GPUPipelineDesc{Vertex: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs"}}}}
		}
		s.SubmitGPU(f)
		return len(pipe.frames) == 1 && bytes.Contains(pipe.frames[0], binary.BigEndian.AppendUint64([]byte{byte(driver.GPUOpCreateBuffer)}, 1<<63))
	}
	if !submit(true) || submit(false) {
		t.Fatal("the first frame, and only that, must make the buffer")
	}
	pipe.fail = errors.New("broken pipe")
	submit(false)
	pipe.fail = nil
	if !submit(false) {
		t.Error("the buffer is not made again after a frame that never reached the runtime")
	}
	s.gpuDrawBases.mounted(0, &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemDelete, ID: 8}}})
	if slots() != 1 {
		t.Error("another view's deletion forgot this one")
	}
	s.gpuDrawBases.mounted(0, &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemDelete, ID: 7}}})
	if slots() != 0 {
		t.Error("a deleted view is still kept")
	}
	if !submit(true) {
		t.Error("a new view of the same ID gets no buffer")
	}
	s.gpuDrawBases.closeSurface(0)
	if slots() != 0 {
		t.Error("a closed surface's view is still kept")
	}
}

func TestSurfaceSubmitGPUPreciseMathFollowsDeviceReady(t *testing.T) {
	prog, err := wgsl.CompilePipeline(`
@vertex
fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i), 0.0, 0.0, 1.0);
}
@fragment
fn fs() -> @location(0) vec4<f32> {
	let a = 1.0;
	return vec4<f32>(a, 0.0, 0.0, 1.0);
}
`)
	if err != nil {
		t.Fatal(err)
	}
	pipe := &gpuFramePipe{}
	s := pipe.surface(supportedProtocolFeatures)

	readyEvent := func(flags byte) *reader {
		var w writer
		w.u32(0)
		w.u32(7)
		w.byte(byte(driver.GPUEventDeviceReady))
		w.u32(1)
		w.u32(16)
		w.u32(16)
		w.byte(byte(driver.GPUFormatRGBA8Unorm))
		for _, n := range []int{4, 8, 8, 4, 4, 4, 4, 1, 4} {
			w.buf = append(w.buf, make([]byte, n)...)
		}
		w.str("")
		w.str("")
		w.buf = append(w.buf, make([]byte, 1+8+5*4+4+1)...)
		w.byte(flags)
		w.byte(1)
		return &reader{buf: w.buf}
	}

	s.gpuEvent(readyEvent(gpuCapStepInstanceRate | gpuCapPreciseES320))
	s.SubmitGPU(driver.GPUFrame{
		SurfaceID:  0,
		ViewID:     7,
		Generation: 1,
		Ops: []driver.GPUResourceOp{{
			Kind: driver.GPUOpCreatePipeline,
			ID:   1,
			Pipeline: &driver.GPUPipelineDesc{
				Vertex:      driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs"},
				Fragment:    driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs"},
				PreciseMath: true,
			},
		}},
	})
	if len(pipe.frames) != 1 || !bytes.Contains(pipe.frames[0], []byte("#version 320 es\n")) || !bytes.Contains(pipe.frames[0], []byte("precise ")) {
		t.Fatalf("expected #version 320 es with precise qualifier in encoded frame")
	}

	// Deleting the view forgets its precise mode so a new view defaults to ES 3.00 until ready.
	s.gpuDrawBases.mounted(0, &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemDelete, ID: 7}}})
	if got := s.gpuDrawBases.preciseOf(0, 7); got != gpuPreciseNone {
		t.Fatalf("preciseOf after delete = %d, want gpuPreciseNone", got)
	}
}
