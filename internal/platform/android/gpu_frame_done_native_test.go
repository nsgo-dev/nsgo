package android

import (
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestFrameFenceWaitsForGpuView renders frames into a live GpuView and checks that each frame's gpu.FrameFence signals only after GpuView ran it and the GPU passed the fence sync placed after it, not as Submit returns, and that the fences bound the frames in flight to FramesInFlight (#6017).
func TestFrameFenceWaitsForGpuView(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("requires Android's GpuView")
	}
	const inFlight = 2
	var (
		mu              sync.Mutex
		fences          []*gpu.FrameFence
		pendingAtSubmit int
		maxPending      int
		gpuErrors       []gpu.Error
	)
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return gpu.View(cx, gpu.ViewProps{
			TestID:         "fence",
			Style:          core.Style{Width: core.Pt(64), Height: core.Pt(64)},
			FramesInFlight: inFlight,
			OnFrame: func(frame *gpu.Frame) {
				pass := frame.BeginRenderPass(gpu.RenderPassDesc{})
				pass.ClearColor(core.RGB(0x2040c0))
				pass.End()
				frame.Submit()
				fence := frame.Fence()
				mu.Lock()
				defer mu.Unlock()
				if !fence.Signaled() {
					pendingAtSubmit++
				}
				fences = append(fences, fence)
				pending := 0
				for _, f := range fences {
					if !f.Signaled() {
						pending++
					}
				}
				maxPending = max(maxPending, pending)
			},
			OnError: func(err gpu.Error) {
				mu.Lock()
				gpuErrors = append(gpuErrors, err)
				mu.Unlock()
			},
		})
	}, nsgotest.Measure())
	deadline := time.Now().Add(60 * time.Second)
	for {
		mu.Lock()
		n := len(fences)
		mu.Unlock()
		if n >= 60 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("GpuView rendered %d frames in 60s, want 60", n)
		}
		time.Sleep(50 * time.Millisecond)
	}
	mu.Lock()
	submitted := append([]*gpu.FrameFence(nil), fences...)
	pending, most, errs := pendingAtSubmit, maxPending, gpuErrors
	mu.Unlock()
	for i, f := range submitted {
		if !f.WaitTimeout(10 * time.Second) {
			t.Fatalf("frame %d's fence never signaled", i)
		}
	}
	if len(errs) > 0 {
		t.Fatalf("GPU errors: %v", errs)
	}
	t.Logf("%d frames: %d fences pending as Submit returned, at most %d pending", len(submitted), pending, most)
	if pending == 0 {
		t.Fatal("every frame's fence had signaled by the time Submit returned: it does not wait for GpuView to run the frame")
	}
	if most > inFlight {
		t.Fatalf("%d frames were in flight, want at most FramesInFlight (%d)", most, inFlight)
	}
}
