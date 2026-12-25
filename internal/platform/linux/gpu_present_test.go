//go:build linux && !android

package linux

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestLinuxGPUViewRefusesUnsyncedPresent checks #6018 on Linux: a GtkGLArea view presents through GTK's frame clock and the compositor, so its features report neither unsynchronized mode, and asking for one returns ErrUnsupported with the view left on VSync rather than falling back silently.
func TestLinuxGPUViewRefusesUnsyncedPresent(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	type result struct {
		features gpu.Features
		modes    [2]gpu.PresentMode
		errs     [2]error
		after    gpu.PresentMode
	}
	var (
		gpuSupported = make(chan bool, 1)
		mu           sync.Mutex
		got          *result
	)
	title := "nsgo-native-present-mode"
	app := func(cx *core.Scope) core.Node {
		cx.SetTitle(title)
		supported := cx.Env().SupportsGPU()
		select {
		case gpuSupported <- supported:
		default:
		}
		if !supported {
			return core.View{Style: core.Style{Width: driver.Pt(120), Height: driver.Pt(120)}}
		}
		return gpu.View(cx, gpu.ViewProps{
			Style: core.Style{Width: driver.Pt(120), Height: driver.Pt(120)},
			OnReady: func(dev *gpu.Device) {
				r := &result{features: dev.Features()}
				for i, m := range []gpu.PresentMode{gpu.PresentImmediate, gpu.PresentMailbox} {
					r.modes[i], r.errs[i] = dev.SetPresentMode(m)
				}
				r.after = dev.PresentMode()
				mu.Lock()
				got = r
				mu.Unlock()
			},
			OnFrame: func(f *gpu.Frame) {
				pass := f.BeginRenderPass(gpu.RenderPassDesc{})
				pass.ClearColor(core.RGB(0x204080))
				pass.End()
				f.Submit()
			},
		})
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 120, Height: 120})
	waitForTitle(t, w, title)
	if !<-gpuSupported {
		t.Skip("OpenGL 3.3 / ES 3.0 unavailable in this Linux environment")
	}
	deadline := time.Now().Add(10 * time.Second)
	var r *result
	for r == nil {
		if time.Now().After(deadline) {
			t.Fatal("the GPU view never became ready")
		}
		time.Sleep(20 * time.Millisecond)
		mu.Lock()
		r = got
		mu.Unlock()
	}
	if r.features.PresentMailbox || r.features.PresentImmediate {
		t.Errorf("a GtkGLArea view reports PresentMailbox %v, PresentImmediate %v; want neither", r.features.PresentMailbox, r.features.PresentImmediate)
	}
	for i, ask := range []gpu.PresentMode{gpu.PresentImmediate, gpu.PresentMailbox} {
		if r.modes[i] != gpu.PresentVSync || !errors.Is(r.errs[i], gpu.ErrUnsupported) {
			t.Errorf("SetPresentMode(%v) = %v, %v; want vsync and ErrUnsupported", ask, r.modes[i], r.errs[i])
		}
	}
	if r.after != gpu.PresentVSync {
		t.Errorf("PresentMode() = %v after the refused requests, want vsync", r.after)
	}
}
