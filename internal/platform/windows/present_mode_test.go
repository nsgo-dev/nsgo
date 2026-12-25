//go:build windows

package windows

import (
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWindowSwapChainAllowsTearing checks a live window's swap chain: made with DXGI_SWAP_CHAIN_FLAG_ALLOW_TEARING where the adapter's factory supports it, resizable with the flag, and presenting with DXGI_PRESENT_ALLOW_TEARING.
func TestWindowSwapChainAllowsTearing(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	title := "nsgo-native-" + t.Name()
	app := func(cx *core.Scope) core.Node {
		return core.Text{Content: "tearing", Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(200)}}
	}
	hwnd := startAppWith(t, app, Options{Title: title, Width: 200, Height: 200})
	deadline := time.Now().Add(5 * time.Second)
	for {
		var made bool
		onMain(t, hwnd, func(w *window) { made = w.swap != nil })
		if made {
			break
		}
		if time.Now().After(deadline) {
			t.Skip("the window never presented a frame")
		}
		time.Sleep(20 * time.Millisecond)
	}
	// The window thread only gathers what the test goroutine checks.
	var (
		composed, tearing, want, madeTearing bool
		descHR, presentHR                    uintptr
		resizeErr                            error
	)
	onMain(t, hwnd, func(w *window) {
		s := w.swap
		composed, tearing, want = s.composed, s.tearing, allowsTearing()
		var desc swapChainDesc1
		const swapGetDesc1 = 18
		descHR = s.swap.call(swapGetDesc1, uintptr(unsafe.Pointer(&desc)))
		madeTearing = desc.flags&dxgiSwapChainFlagAllowTearing != 0
		if composed || !want {
			return
		}
		width, height := s.width, s.height
		if resizeErr = s.resize(width+1, height+1); resizeErr == nil {
			resizeErr = s.resize(width, height)
		}
		if resizeErr == nil {
			presentHR = s.present(nil, true, driver.GPUPresentImmediate)
		}
		w.redrawAll()
	})
	if composed {
		t.Skip("the window draws through DirectComposition")
	}
	if failed(descHR) {
		t.Fatalf("GetDesc1: 0x%x", descHR)
	}
	if tearing != want || madeTearing != want {
		t.Fatalf("swap chain tearing = %v, made with ALLOW_TEARING = %v; want %v as the factory reports", tearing, madeTearing, want)
	}
	if !want {
		t.Skip("the adapter does not present with DXGI_PRESENT_ALLOW_TEARING")
	}
	if resizeErr != nil {
		t.Fatalf("resize with ALLOW_TEARING: %v", resizeErr)
	}
	if failed(presentHR) {
		t.Fatalf("present with DXGI_PRESENT_ALLOW_TEARING: 0x%x", presentHR)
	}
}

// TestWindowPresentsUnsyncedPastRefresh measures a live window's own frames, on any adapter: under mailbox and immediate they present faster than the display refreshes, and under VSync again afterwards the chain is back to two buffers.
func TestWindowPresentsUnsyncedPastRefresh(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	title := "nsgo-native-" + t.Name()
	app := func(cx *core.Scope) core.Node {
		return core.Text{Content: "unsynced", Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(200)}}
	}
	hwnd := startAppWith(t, app, Options{Title: title, Width: 200, Height: 200})
	// frames draws the whole window n times with mode, and returns how long that took and the buffers it had.
	frames := func(mode driver.GPUPresentMode, n int) (took time.Duration, buffers uint32, ok bool) {
		onMain(t, hwnd, func(w *window) {
			w.gpuPresent = mode
			// The first frame may resize the chain.
			w.redrawAll()
			w.frame()
			start := time.Now()
			for range n {
				w.redrawAll()
				w.frame()
			}
			took = time.Since(start)
			if ok = w.swap != nil && !w.swap.composed && !w.swapRetry.pending; ok {
				buffers = w.swap.buffers
			}
		})
		return took, buffers, ok
	}
	var refresh float64
	onMain(t, hwnd, func(w *window) { refresh = displayRefresh(w) })
	const n = 60
	for _, mode := range []driver.GPUPresentMode{driver.GPUPresentMailbox, driver.GPUPresentImmediate} {
		took, buffers, ok := frames(mode, n)
		if !ok {
			t.Skip("the window has no swap chain of its own to present")
		}
		rate := n / took.Seconds()
		if buffers != 3 || rate <= refresh*1.25 {
			t.Errorf("mode %d: %d frames in %v (%.0f a second) with %d buffers on a %.0f Hz display, want more than it refreshes with 3", mode, n, took, rate, buffers, refresh)
		}
		t.Logf("mode %d: %.0f frames a second on a %.0f Hz display", mode, rate, refresh)
	}
	if took, buffers, ok := frames(driver.GPUPresentVSync, 10); !ok || buffers != 2 {
		t.Errorf("back under vsync: ok=%v with %d buffers after %v, want 2 buffers", ok, buffers, took)
	}
}

// displayRefresh returns the refresh rate of w's display, 60 where the system reports none.
func displayRefresh(w *window) float64 {
	for _, d := range w.env.Displays {
		if d.ID == w.env.DisplayID && d.RefreshRate > 0 {
			return d.RefreshRate
		}
	}
	return 60
}

// TestGPUViewImmediateUncapsOnFrame is #6018's acceptance on a GPU that draws OpenGL 4.3: a view asking for PresentImmediate runs OnFrame faster than the display refreshes. Hosts without one, such as CI's WARP adapter, draw through Direct3D 11, which presents with VSync alone.
func TestGPUViewImmediateUncapsOnFrame(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var (
		mu      sync.Mutex
		frames  int
		ready   bool
		mode    gpu.PresentMode
		modeErr error
		api     gpu.GraphicsAPI
	)
	title := "nsgo-native-" + t.Name()
	app := func(cx *core.Scope) core.Node {
		return gpu.View(cx, gpu.ViewProps{
			Style: core.Style{Width: driver.Pt(160), Height: driver.Pt(120)},
			OnReady: func(dev *gpu.Device) {
				m, err := dev.SetPresentMode(gpu.PresentImmediate)
				mu.Lock()
				ready, mode, modeErr, api = true, m, err, dev.Adapter().API
				mu.Unlock()
			},
			OnFrame: func(f *gpu.Frame) {
				pass := f.BeginRenderPass(gpu.RenderPassDesc{})
				pass.ClearColor(core.RGB(0x2060a0))
				pass.End()
				f.Submit()
				mu.Lock()
				frames++
				mu.Unlock()
			},
		})
	}
	hwnd := startAppWith(t, app, Options{Title: title, Width: 200, Height: 200})
	deadline := time.Now().Add(10 * time.Second)
	for {
		mu.Lock()
		r := ready
		mu.Unlock()
		if r {
			break
		}
		if time.Now().After(deadline) {
			t.Skip("the GPU view never became ready")
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	m, err, a := mode, modeErr, api
	mu.Unlock()
	if a != gpu.APIOpenGL {
		if m != gpu.PresentVSync || err == nil {
			t.Fatalf("a %v view took %v, %v; want vsync and ErrUnsupported", a, m, err)
		}
		t.Skipf("the view draws through %v, which presents with VSync alone", a)
	}
	if m == gpu.PresentVSync || err != nil {
		t.Fatalf("SetPresentMode(immediate) on a WGL view = %v, %v; want an unsynchronized mode", m, err)
	}
	var refresh float64
	onMain(t, hwnd, func(w *window) { refresh = displayRefresh(w) })
	time.Sleep(500 * time.Millisecond)
	mu.Lock()
	from := frames
	mu.Unlock()
	time.Sleep(time.Second)
	mu.Lock()
	n := frames - from
	mu.Unlock()
	if float64(n) <= refresh*1.25 {
		t.Fatalf("OnFrame ran %d times in a second under %v on a %.0f Hz display, want it uncapped", n, m, refresh)
	}
	t.Logf("OnFrame ran %d times in a second under %v on a %.0f Hz display", n, m, refresh)
}
