package gpu

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestViewOnDemandWakerAndFrameOnDone(t *testing.T) {
	var (
		mu             sync.Mutex
		posted         []func()
		frameRequests  int
		framesRendered int
		readyDev       *Device
		pendingComplet []func()
	)
	drainPosted := func() {
		for {
			mu.Lock()
			if len(posted) == 0 {
				mu.Unlock()
				return
			}
			batch := posted
			posted = nil
			mu.Unlock()
			for _, fn := range batch {
				fn()
			}
		}
	}

	cx := core.NewRoot(core.RootOptions{
		Post: func(fn func()) {
			mu.Lock()
			posted = append(posted, fn)
			mu.Unlock()
		},
		RequestFrame: func() {
			frameRequests++
		},
	})
	defer cx.Dispose()

	tree := core.NewTree(cx, nil)
	tree.SetEnvironment(core.Environment{GPU: true, Lifecycle: core.LifecycleActive})
	tree.SetGPUSubmitter(func(f driver.GPUFrame) {
		mu.Lock()
		pendingComplet = append(pendingComplet, f.OnComplete)
		mu.Unlock()
	})

	var doneOrder []int
	var doneMu sync.Mutex

	node := View(cx, ViewProps{
		OnDemand: true,
		OnReady: func(dev *Device) {
			readyDev = dev
		},
		OnFrame: func(f *Frame) {
			framesRendered++
			idx := framesRendered
			f.OnDone(func() {
				doneMu.Lock()
				doneOrder = append(doneOrder, idx*10+1)
				doneMu.Unlock()
			})
			f.OnDone(func() {
				doneMu.Lock()
				doneOrder = append(doneOrder, idx*10+2)
				doneMu.Unlock()
			})
			// Record a minimal clear pass so the frame actually submits to the backend.
			pass := f.BeginRenderPass(RenderPassDesc{
				ColorAttachments: []ColorAttachment{{
					LoadOp:     LoadClear,
					StoreOp:    StoreStore,
					ClearColor: core.RGB(0x112233),
				}},
			})
			pass.End()
		},
	})
	gv, ok := node.(core.GPUView)
	if !ok {
		t.Fatalf("View returned %T, want core.GPUView", node)
	}
	tree.Mount(func(*core.Scope) core.Node { return gv })
	tree.Commit()

	gv.OnEvent(&driver.GPUEvent{
		Kind:              driver.GPUEventDeviceReady,
		Generation:        1,
		Width:             64,
		Height:            64,
		SurfaceFormat:     driver.GPUFormatRGBA8Unorm,
		SurfaceColorSpace: driver.GPUColorSpaceSRGB,
		Limits:            driver.DefaultGPULimits(),
		Features:          driver.GPUFeatures{},
	})
	if readyDev == nil {
		t.Fatal("OnReady did not run")
	}
	waker := readyDev.Waker()
	if waker == nil {
		t.Fatal("Device.Waker() returned nil")
	}

	// Ready schedules exactly ONE initial frame, then stops spinning.
	if frameRequests != 1 {
		t.Fatalf("initial frameRequests = %d, want 1", frameRequests)
	}
	cx.RunFrameAt(time.Unix(1, 0))
	if framesRendered != 1 {
		t.Fatalf("initial framesRendered = %d, want 1", framesRendered)
	}
	// Running another display frame does not render again when idle.
	cx.RunFrameAt(time.Unix(1, 16_000_000))
	if framesRendered != 1 || frameRequests != 1 {
		t.Fatalf("idle OnDemand view kept spinning: rendered=%d requests=%d", framesRendered, frameRequests)
	}

	// Frame.OnDone callbacks have not run yet until backend invokes GPUFrame.OnComplete.
	doneMu.Lock()
	if len(doneOrder) != 0 {
		t.Fatalf("OnDone ran before GPU completion: %v", doneOrder)
	}
	doneMu.Unlock()

	mu.Lock()
	if len(pendingComplet) != 1 || pendingComplet[0] == nil {
		t.Fatalf("expected 1 pending GPUFrame.OnComplete, got %d", len(pendingComplet))
	}
	cb0 := pendingComplet[0]
	pendingComplet = pendingComplet[1:]
	mu.Unlock()
	cb0()

	doneMu.Lock()
	if len(doneOrder) != 2 || doneOrder[0] != 11 || doneOrder[1] != 12 {
		t.Fatalf("OnDone order = %v, want [11 12]", doneOrder)
	}
	doneMu.Unlock()

	// Concurrent burst of 64 wakes from background goroutines coalesces into ONE frame request.
	var wg sync.WaitGroup
	for range 64 {
		wg.Go(func() {
			waker.Wake()
		})
	}
	wg.Wait()
	drainPosted()
	if frameRequests != 2 {
		t.Fatalf("coalesced burst frameRequests = %d, want 2", frameRequests)
	}
	cx.RunFrameAt(time.Unix(1, 32_000_000))
	if framesRendered != 2 {
		t.Fatalf("after coalesced wake framesRendered = %d, want 2", framesRendered)
	}

	// Complete frame 2.
	mu.Lock()
	cb1 := pendingComplet[0]
	pendingComplet = pendingComplet[1:]
	mu.Unlock()
	cb1()

	// Waking while suspended holds until resume, then renders once.
	tree.SetEnvironment(core.Environment{GPU: true, Lifecycle: core.LifecycleBackground})
	tree.Commit()
	waker.Wake()
	drainPosted()
	if frameRequests != 2 {
		t.Fatalf("wake while suspended requested frame: frameRequests = %d", frameRequests)
	}
	tree.SetEnvironment(core.Environment{GPU: true, Lifecycle: core.LifecycleActive})
	tree.Commit()
	if frameRequests != 3 {
		t.Fatalf("resume did not request pending frame: frameRequests = %d", frameRequests)
	}
	cx.RunFrameAt(time.Unix(1, 48_000_000))
	if framesRendered != 3 {
		t.Fatalf("resume framesRendered = %d, want 3", framesRendered)
	}

	// Complete frame 3.
	mu.Lock()
	cb2 := pendingComplet[0]
	pendingComplet = pendingComplet[1:]
	mu.Unlock()
	cb2()

	// Stale waker after device loss becomes a no-op and requests no frames.
	gv.OnEvent(&driver.GPUEvent{
		Kind:       driver.GPUEventDeviceLost,
		Generation: 1,
		LostReason: driver.GPULostReset,
		Message:    "reset",
	})
	waker.Wake()
	drainPosted()
	if frameRequests != 3 {
		t.Fatalf("stale waker after device loss requested frame: %d", frameRequests)
	}
}

func TestFrameFenceOnDoneImmediateAndOnLoss(t *testing.T) {
	// Nil fence runs OnDone immediately.
	var ran atomic.Int32
	var nilFence *FrameFence
	nilFence.OnDone(func() { ran.Add(1) })
	if ran.Load() != 1 {
		t.Fatalf("nil fence OnDone ran %d times, want 1", ran.Load())
	}

	// Signaled fence runs registered callbacks once and late callbacks immediately.
	f := newFrameFence(1, 0, 0)
	var seq []int
	f.OnDone(func() { seq = append(seq, 1) })
	f.OnDone(func() { seq = append(seq, 2) })
	f.signal()
	f.signal() // idempotent
	f.OnDone(func() { seq = append(seq, 3) })
	if len(seq) != 3 || seq[0] != 1 || seq[1] != 2 || seq[2] != 3 {
		t.Fatalf("fence OnDone sequence = %v, want [1 2 3]", seq)
	}
}
