//go:build windows

package windows

import (
	"syscall"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/glgpu"
)

// TestSwapChainPresentsAsGPUViewsAsk checks the sync interval and flags a window's swap chain presents with for each present mode its GPU views ask for (#6018): a vertical blank under VSync, none under mailbox and immediate, with DXGI_PRESENT_ALLOW_TEARING for immediate where the chain was made to tear, and a composition chain's compositor frame whatever the mode.
func TestSwapChainPresentsAsGPUViewsAsk(t *testing.T) {
	dirty := []rect{{0, 0, 10, 10}}
	for _, tc := range []struct {
		name            string
		composed        bool
		tearing         bool
		mode            driver.GPUPresentMode
		wantSync, flags uintptr
	}{
		{"vsync", false, true, driver.GPUPresentVSync, 1, 0},
		{"mailbox", false, true, driver.GPUPresentMailbox, 0, 0},
		{"immediate_tears", false, true, driver.GPUPresentImmediate, 0, dxgiPresentAllowTearing},
		{"immediate_without_tearing", false, false, driver.GPUPresentImmediate, 0, 0},
		{"composed_vsync", true, false, driver.GPUPresentVSync, 0, 0},
		{"composed_immediate", true, false, driver.GPUPresentImmediate, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, partial := range []bool{false, true} {
				fake, obj := newFakeLostCOM(tc.name, nil)
				s := &swapChain{swap: obj, drawn: true, composed: tc.composed, tearing: tc.tearing}
				if hr := s.present(dirty, !partial, tc.mode); failed(hr) {
					t.Fatalf("present returned 0x%x", hr)
				}
				if fake.lastSync != tc.wantSync || fake.lastFlags != tc.flags {
					t.Errorf("partial=%v: presented with sync %d flags 0x%x, want %d and 0x%x", partial, fake.lastSync, fake.lastFlags, tc.wantSync, tc.flags)
				}
			}
		})
	}
}

// TestSwapChainResizeKeepsTearingFlag checks that resizing a chain made with DXGI_SWAP_CHAIN_FLAG_ALLOW_TEARING passes the flag again, as ResizeBuffers fails on flags that drop it.
func TestSwapChainResizeKeepsTearingFlag(t *testing.T) {
	for _, tearing := range []bool{false, true} {
		fake, obj := newFakeLostCOM("resize", nil)
		s := &swapChain{swap: obj, width: 10, height: 10, tearing: tearing}
		if err := s.resize(20, 20); err != nil {
			t.Fatalf("resize: %v", err)
		}
		want := uintptr(0)
		if tearing {
			want = dxgiSwapChainFlagAllowTearing
		}
		if fake.resizeFlags != want {
			t.Errorf("tearing=%v: ResizeBuffers flags 0x%x, want 0x%x", tearing, fake.resizeFlags, want)
		}
	}
}

// TestSwapChainResizeTakesThirdBufferUnsynced checks that a chain resizes to three buffers while it presents unsynced and back to two after, at the same size, and that neither happens twice.
func TestSwapChainResizeTakesThirdBufferUnsynced(t *testing.T) {
	fake, obj := newFakeLostCOM("buffers", nil)
	s := &swapChain{swap: obj, width: 10, height: 10, drawn: true}
	for _, step := range []struct {
		unsynced bool
		calls    int
		buffers  uintptr
	}{{false, 0, 0}, {true, 1, 3}, {true, 1, 3}, {false, 2, 2}, {false, 2, 2}} {
		s.unsynced = step.unsynced
		if err := s.resize(10, 10); err != nil {
			t.Fatalf("resize: %v", err)
		}
		if fake.resizeCalls != step.calls || fake.resizeBuffers != step.buffers {
			t.Fatalf("unsynced=%v: %d ResizeBuffers calls, the last to %d buffers; want %d and %d", step.unsynced, fake.resizeCalls, fake.resizeBuffers, step.calls, step.buffers)
		}
	}
}

// TestDamageCoversThirdBuffer checks that with three buffers a partial frame also draws what the frame before the last changed, as the back buffer has not drawn it, and that two buffers draw no more than before.
func TestDamageCoversThirdBuffer(t *testing.T) {
	client := rect{0, 0, 400, 300}
	for _, three := range []bool{false, true} {
		root := &view{id: 1, kind: driver.KindView, frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 300}}, style: &driver.ViewStyle{Opacity: 1}}
		w := &window{scale: 1, root: root.id, views: []*view{nil, root}, animator: driver.NewAnimator(nil)}
		for i := range 3 {
			v := &view{id: driver.NodeID(i + 2), kind: driver.KindView, parent: root, frame: driver.Bounds{Origin: driver.Point{X: driver.Points(20 + 120*i), Y: 20}, Size: driver.Size{Width: 40, Height: 40}}, style: &driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x161622)}}
			root.children = append(root.children, v)
			w.views = append(w.views, v)
		}
		w.damage.threeBuffers = three
		w.frameDamage(client, true)
		for i := range 3 {
			w.redrawView(root.children[i])
			_, drawn, changedAll, drawAll := w.frameDamage(client, false)
			if wantAll := i == 0 || i == 1 && three; changedAll || drawAll != wantAll {
				t.Fatalf("three=%v: partial frame %d: changedAll=%v drawAll=%v, want false/%v", three, i, changedAll, drawAll, wantAll)
			}
			if i < 2 {
				continue
			}
			for j := range 3 {
				area, covered := rect{int32(20 + 120*j), 20, int32(60 + 120*j), 60}, false
				for _, r := range drawn {
					covered = covered || r.contains(area)
				}
				if want := j > 0 || three; covered != want {
					t.Errorf("three=%v: frame draws view %d: %v, want %v (%v)", three, j, covered, want, drawn)
				}
			}
		}
	}
}

// TestWindowPresentModeFollowsGPUViews checks that a window presents with the least synchronized mode its GPU views' latest frames ask for, and with VSync again once those views go.
func TestWindowPresentModeFollowsGPUViews(t *testing.T) {
	w := &window{gpuViews: map[driver.NodeID]*view{}}
	views := map[driver.NodeID]*view{}
	for id := driver.NodeID(1); id <= 2; id++ {
		v := &view{id: id}
		v.gpuView = &gpuView{w: w, v: v}
		views[id] = v
		w.gpuViews[id] = v
	}
	w.updateGPUPresent()
	if w.gpuPresent != driver.GPUPresentVSync {
		t.Fatalf("no view asked: window presents with %d, want vsync", w.gpuPresent)
	}
	views[1].gpuView.presentMode = driver.GPUPresentMailbox
	w.updateGPUPresent()
	if w.gpuPresent != driver.GPUPresentMailbox {
		t.Fatalf("a mailbox view: window presents with %d, want mailbox", w.gpuPresent)
	}
	views[2].gpuView.presentMode = driver.GPUPresentImmediate
	w.updateGPUPresent()
	if w.gpuPresent != driver.GPUPresentImmediate {
		t.Fatalf("an immediate view: window presents with %d, want immediate", w.gpuPresent)
	}
	views[2].gpuView.release()
	if w.gpuPresent != driver.GPUPresentMailbox {
		t.Fatalf("after the immediate view went: window presents with %d, want mailbox", w.gpuPresent)
	}
	views[1].gpuView.release()
	if w.gpuPresent != driver.GPUPresentVSync {
		t.Fatalf("after every view went: window presents with %d, want vsync", w.gpuPresent)
	}
}

// TestWGLViewsReportUnsyncedPresentModes checks the present modes a WGL view reports: mailbox always, and immediate where the window's swap chain can tear.
func TestWGLViewsReportUnsyncedPresentModes(t *testing.T) {
	for _, tearing := range []bool{false, true} {
		f := wglPresentFeatures(driver.GPUFeatures{MSAA4x: true}, tearing)
		if !f.MSAA4x || !f.PresentMailbox || f.PresentImmediate != tearing {
			t.Errorf("tearing=%v: features %+v, want MSAA4x and PresentMailbox kept or set, PresentImmediate %v", tearing, f, tearing)
		}
	}
}

// idleGL is an OpenGL context that only restores its state between frames; any other call panics.
type idleGL struct{ glgpu.API }

func (idleGL) GetIntegerv(uint32) int32       { return 0 }
func (idleGL) GetError() uint32               { return 0 }
func (idleGL) BindVertexArray(uint32)         {}
func (idleGL) UseProgram(uint32)              {}
func (idleGL) BindFramebuffer(uint32, uint32) {}
func (idleGL) Disable(uint32)                 {}
func (idleGL) ColorMask(r, g, b, a bool)      {}
func (idleGL) DepthMask(bool)                 {}

// TestWGLUnsyncedFrameWithoutSurfacePassWaitsForGPU checks that a view's unsynchronized frame with no pass to the surface, such as one of compute and offscreen passes, completes its fence only after glFinish: nothing is read back from it to wait for the GPU, and the fence is all that bounds the OnFrame loop. A VSync frame, which the display paces, does not wait.
func TestWGLUnsyncedFrameWithoutSurfacePassWaitsForGPU(t *testing.T) {
	for _, tc := range []struct {
		mode    driver.GPUPresentMode
		present bool
		want    int
	}{
		{driver.GPUPresentVSync, true, 0},
		{driver.GPUPresentMailbox, true, 1},
		{driver.GPUPresentImmediate, true, 1},
		{driver.GPUPresentImmediate, false, 0},
	} {
		finishes, atComplete := 0, -1
		r := &wglRunner{
			api:       &wglGL{finish: syscall.NewCallback(func() uintptr { finishes++; return 0 })},
			gl:        glgpu.NewContext(idleGL{}, false, 1, driver.GPULimits{}, driver.GPUFeatures{}),
			emit:      func(ev *driver.GPUEvent) { t.Errorf("mode %d: event %+v", tc.mode, ev) },
			onPresent: func(wglSurfaceFrame) { t.Errorf("mode %d: presented a surface no pass drew", tc.mode) },
			width:     8,
			height:    8,
		}
		r.run(driver.GPUFrame{Generation: 1, Present: tc.present, PresentMode: tc.mode, OnComplete: func() { atComplete = finishes }})
		if atComplete != tc.want {
			t.Errorf("mode %d, present %v: %d glFinish calls when the frame completed, want %d", tc.mode, tc.present, atComplete, tc.want)
		}
	}
}
