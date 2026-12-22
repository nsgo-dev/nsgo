//go:build js && wasm && nsgotest

package web

import (
	stdimage "image"
	"math"
	"sync"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestWebScopeNewDrawingCentersText exports centered text recorded with Scope.NewDrawing in the browser: it records the offset a canvas records, and RenderDrawing puts its ink on its x (#5384).
func TestWebScopeNewDrawingCentersText(t *testing.T) {
	if js.Global().Get("nsgoTest").Type() != js.TypeFunction {
		t.Skip("requires the browser test host: run with nsgo test -target web")
	}
	const w, h, x = 600, 100, 300
	// record draws the label and returns its text op's offset.
	record := func(d *core.Drawing) float32 {
		d.SetFillColor(core.RGB(0)).SetTextAlign(core.TextAlignCenter).FillText("WIiiiil 1200", x, 60, core.Font{Size: 32})
		return d.Ops[len(d.Ops)-1].X1
	}
	var (
		mu       sync.Mutex
		canvasX1 float32
		x1       float32
		got      stdimage.Image
		gotErr   error
		once     sync.Once
		rendered = make(chan struct{})
	)
	surf, err := (host{}).Open(func(cx *core.Scope) core.Node {
		d := cx.NewDrawing()
		mu.Lock()
		x1 = record(d)
		mu.Unlock()
		cx.RenderDrawing(d, core.Size{Width: w, Height: h}, 1, func(img stdimage.Image, err error) {
			mu.Lock()
			got, gotErr = img, err
			mu.Unlock()
			once.Do(func() { close(rendered) })
		})
		return core.Canvas{Style: core.Style{Width: core.Pt(w), Height: core.Pt(h)}, Draw: func(d *core.Drawing, _ core.Size) {
			mu.Lock()
			canvasX1 = record(d)
			mu.Unlock()
		}}
	}, testhost.Options{Size: driver.Size{Width: w, Height: h}})
	if err != nil {
		t.Fatal(err)
	}
	defer surf.(*testSurface).s.engine.Close()
	deadline := time.After(10 * time.Second)
	for waiting := true; waiting; {
		surf.Sync()
		select {
		case <-rendered:
			waiting = false
		case <-deadline:
			t.Fatal("RenderDrawing never answered")
		case <-time.After(10 * time.Millisecond):
		}
	}
	surf.Sync()
	mu.Lock()
	defer mu.Unlock()
	if canvasX1 == 0 || x1 != canvasX1 {
		t.Fatalf("Scope.NewDrawing recorded X1 %v, a canvas %v", x1, canvasX1)
	}
	if gotErr != nil || got == nil {
		t.Fatalf("RenderDrawing failed: img=%v err=%v", got, gotErr)
	}
	minX, maxX := w, -1
	for py := range h {
		for px := range w {
			if _, _, _, a := got.At(px, py).RGBA(); a != 0 {
				minX, maxX = min(minX, px), max(maxX, px)
			}
		}
	}
	if maxX < 0 {
		t.Fatal("the text drew no pixels")
	}
	if center := float64(minX+maxX+1) / 2; math.Abs(center-x) > 3 {
		t.Fatalf("ink spans x %d–%d, centered on %v, want it centered on %d", minX, maxX, center, x)
	}
}
