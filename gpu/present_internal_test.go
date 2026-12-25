package gpu

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestResolvePresentMode(t *testing.T) {
	none := Features{}
	immediate := Features{PresentImmediate: true}
	mailbox := Features{PresentMailbox: true}
	both := Features{PresentImmediate: true, PresentMailbox: true}
	for _, tc := range []struct {
		name string
		f    Features
		ask  PresentMode
		want PresentMode
		// unsupported is set where the request leaves the surface on VSync, which SetPresentMode reports as ErrUnsupported (#6018).
		unsupported bool
	}{
		{"vsync_everywhere", none, PresentVSync, PresentVSync, false},
		{"immediate_unsupported", none, PresentImmediate, PresentVSync, true},
		{"mailbox_unsupported", none, PresentMailbox, PresentVSync, true},
		{"immediate", immediate, PresentImmediate, PresentImmediate, false},
		{"mailbox_falls_to_immediate", immediate, PresentMailbox, PresentImmediate, false},
		{"immediate_falls_to_mailbox", mailbox, PresentImmediate, PresentMailbox, false},
		{"mailbox", mailbox, PresentMailbox, PresentMailbox, false},
		{"both_keeps_mailbox", both, PresentMailbox, PresentMailbox, false},
		{"unknown", both, PresentMode(9), PresentVSync, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &Device{features: tc.f}
			got, err := d.SetPresentMode(tc.ask)
			if got != tc.want {
				t.Fatalf("SetPresentMode(%v) = %v, want %v", tc.ask, got, tc.want)
			}
			if unsupported := errors.Is(err, ErrUnsupported); unsupported != tc.unsupported || (err != nil) != tc.unsupported {
				t.Fatalf("SetPresentMode(%v) error = %v, want ErrUnsupported: %v", tc.ask, err, tc.unsupported)
			}
			if got := d.PresentMode(); got != tc.want {
				t.Fatalf("PresentMode() = %v, want %v", got, tc.want)
			}
		})
	}
	if got := featuresFromDriver(driver.GPUFeatures{PresentMailbox: true, PresentImmediate: true}); !got.PresentMailbox || !got.PresentImmediate {
		t.Fatalf("featuresFromDriver dropped the present modes: %+v", got)
	}
	var nilDev *Device
	if got, err := nilDev.SetPresentMode(PresentImmediate); got != PresentVSync || !errors.Is(err, ErrUnsupported) {
		t.Fatalf("SetPresentMode on a renderer without a view = %v, %v; want vsync and ErrUnsupported", got, err)
	}
}

// TestViewPresentModePacesOnFrame checks that a continuous OnFrame loop follows the display under PresentVSync and, under PresentImmediate, runs as soon as the GPU frees the next frame's slot, never asking for a display frame, with each frame carrying its mode; and that a restored device keeps the mode asked for.
func TestViewPresentModePacesOnFrame(t *testing.T) {
	var (
		mu            sync.Mutex
		posted        []func()
		frameRequests int
		frames        int
		modes         []driver.GPUPresentMode
		completions   []func()
		dev           *Device
	)
	cx := core.NewRoot(core.RootOptions{
		Post: func(fn func()) {
			mu.Lock()
			posted = append(posted, fn)
			mu.Unlock()
		},
		RequestFrame: func() { frameRequests++ },
	})
	defer cx.Dispose()
	tree := core.NewTree(cx, nil)
	tree.SetEnvironment(core.Environment{GPU: true, Lifecycle: core.LifecycleActive})
	tree.SetGPUSubmitter(func(f driver.GPUFrame) {
		if f.Present {
			modes = append(modes, f.PresentMode)
		}
		completions = append(completions, f.OnComplete)
	})
	// runPosts runs what is posted now, not what that posts in turn.
	runPosts := func() int {
		mu.Lock()
		batch := posted
		posted = nil
		mu.Unlock()
		for _, fn := range batch {
			fn()
		}
		return len(batch)
	}
	complete := func() {
		batch := completions
		completions = nil
		for _, fn := range batch {
			if fn != nil {
				fn()
			}
		}
	}

	node := View(cx, ViewProps{
		OnReady: func(d *Device) { dev = d },
		OnFrame: func(f *Frame) {
			frames++
			f.BeginRenderPass(RenderPassDesc{ColorAttachments: []ColorAttachment{{LoadOp: LoadClear, StoreOp: StoreStore}}}).End()
		},
	})
	gv := node.(core.GPUView)
	tree.Mount(func(*core.Scope) core.Node { return gv })
	tree.Commit()
	ready := func(gen uint32) {
		gv.OnEvent(&driver.GPUEvent{
			Kind:          driver.GPUEventDeviceReady,
			Generation:    gen,
			Width:         64,
			Height:        64,
			SurfaceFormat: driver.GPUFormatRGBA8Unorm,
			Limits:        driver.DefaultGPULimits(),
			Features:      driver.GPUFeatures{PresentImmediate: true},
		})
	}
	ready(1)
	if dev == nil || dev.PresentMode() != PresentVSync {
		t.Fatalf("a new device presents with %v, want vsync", dev.PresentMode())
	}
	if frameRequests != 1 {
		t.Fatalf("frame requests under vsync = %d, want 1", frameRequests)
	}
	cx.RunFrameAt(time.Unix(1, 0))
	complete()
	if frames != 1 || frameRequests != 2 || runPosts() != 0 {
		t.Fatalf("after a display frame: %d frames, %d frame requests; want 1 and 2 with nothing posted", frames, frameRequests)
	}

	if got, err := dev.SetPresentMode(PresentImmediate); got != PresentImmediate || err != nil {
		t.Fatalf("SetPresentMode(immediate) = %v, %v", got, err)
	}
	// The display frame already asked for runs the next frame, which then paces itself by the GPU.
	cx.RunFrameAt(time.Unix(2, 0))
	if frames != 2 {
		t.Fatalf("frames = %d, want 2", frames)
	}
	// Frame 3 takes slot 0, which the GPU freed when frame 1 finished, so it is posted at once; frame 4 needs slot 1, which frame 2 holds until the GPU finishes it.
	if runPosts() != 1 || frames != 3 {
		t.Fatalf("frames = %d after the free slot's post, want 3", frames)
	}
	if runPosts() != 0 {
		t.Fatal("a frame was posted while its slot was still in flight")
	}
	for range 5 {
		complete()
		if runPosts() != 1 {
			t.Fatal("finishing a frame did not post the next")
		}
	}
	if frames != 8 || frameRequests != 2 {
		t.Fatalf("unsynced loop: %d frames, %d frame requests; want 8 and 2", frames, frameRequests)
	}
	for i, m := range modes {
		want := driver.GPUPresentImmediate
		if i == 0 {
			want = driver.GPUPresentVSync
		}
		if m != want {
			t.Fatalf("frame %d presented with mode %d, want %d", i+1, m, want)
		}
	}
	if len(modes) != frames {
		t.Fatalf("%d presenting frames submitted, want %d", len(modes), frames)
	}

	// Back to vsync: the frame already posted runs, and the loop waits for the display again.
	dev.SetPresentMode(PresentVSync)
	complete()
	if runPosts() != 1 || frames != 9 || frameRequests != 3 {
		t.Fatalf("back to vsync: %d frames, %d frame requests; want 9 and 3", frames, frameRequests)
	}
	complete()
	if runPosts() != 0 {
		t.Fatal("the loop kept posting frames under vsync")
	}

	// A restored device presents as the view was last asked to.
	dev.SetPresentMode(PresentImmediate)
	old := dev
	gv.OnEvent(&driver.GPUEvent{Kind: driver.GPUEventDeviceLost, Generation: 1, LostReason: driver.GPULostReset})
	ready(2)
	if dev == old || dev.PresentMode() != PresentImmediate {
		t.Fatalf("restored device presents with %v, want immediate", dev.PresentMode())
	}
	gv.OnEvent(&driver.GPUEvent{Kind: driver.GPUEventDeviceLost, Generation: 2, LostReason: driver.GPULostReset})
	old = dev
	gv.OnEvent(&driver.GPUEvent{
		Kind:          driver.GPUEventDeviceReady,
		Generation:    3,
		Width:         64,
		Height:        64,
		SurfaceFormat: driver.GPUFormatRGBA8Unorm,
		Limits:        driver.DefaultGPULimits(),
	})
	if dev == old || dev.PresentMode() != PresentVSync {
		t.Fatalf("a device without PresentImmediate presents with %v, want vsync", dev.PresentMode())
	}
}
