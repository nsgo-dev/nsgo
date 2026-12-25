//go:build android && nsgotest

package android

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func panScrollHandoffNative(t *testing.T) {
	var mu sync.Mutex
	var ended []core.PanEvent
	var scrollY float32
	var panelBounds core.Bounds
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		drag := core.NewAnimatedValue(cx, 0)
		var rows []core.Node
		for i := range 30 {
			rows = append(rows, core.View{
				Style: core.Style{Width: core.Pct(100), Height: core.Pt(56)},
				Children: []core.Node{
					core.Text{Content: fmt.Sprintf("Item %d", i)},
				},
			})
		}
		return core.View{
			Style: core.Style{
				Width:          core.Pct(100),
				Height:         core.Pct(100),
				JustifyContent: core.JustifyEnd,
			},
			Children: []core.Node{
				core.View{
					TestID:           "sheet-panel",
					PanActivation:    core.PanActivation{ActiveOffsetY: 8, FailOffsetX: 12},
					PanScrollHandoff: true,
					PanValues:        core.AnimatedXY{Y: drag},
					OnLayout: func(b core.Bounds) {
						mu.Lock()
						panelBounds = b
						mu.Unlock()
					},
					OnPan: func(e core.PanEvent) {
						if e.Phase == core.GestureEnded || e.Phase == core.GestureCancelled {
							mu.Lock()
							ended = append(ended, e)
							mu.Unlock()
							drag.Set(0)
						}
					},
					Style: core.Style{
						Width:    core.Pct(100),
						Height:   core.Pt(320),
						Animated: &core.AnimatedStyle{TranslateY: drag},
					},
					Children: []core.Node{
						core.Scroll{
							Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
							OnScroll: func(e core.ScrollEvent) {
								mu.Lock()
								scrollY = float32(e.Offset.Y)
								mu.Unlock()
							},
							Children: rows,
						},
					},
				},
			},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)

	deadline := time.Now().Add(5 * time.Second)
	var b core.Bounds
	for {
		mu.Lock()
		b = panelBounds
		mu.Unlock()
		if b.Size.Height > 0 && b.Size.Width > 0 {
			ready, err := s.ask(map[string]any{
				"op": "scroll-ready",
				"x":  b.Origin.X + b.Size.Width/2,
				"y":  b.Origin.Y + b.Size.Height/2,
			})
			if err != nil {
				t.Fatal(err)
			}
			if ready == "true" {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("the sheet's scroll view did not become scrollable")
		}
		time.Sleep(20 * time.Millisecond)
	}

	cx := b.Origin.X + b.Size.Width/2
	topY := b.Origin.Y + 24
	upStartY := b.Origin.Y + b.Size.Height*0.65
	upEndY := b.Origin.Y + b.Size.Height*0.25
	botY := b.Origin.Y + b.Size.Height - 24

	// Scroll down into the list inside the bottom sheet first.
	if err := s.do(map[string]any{"op": "drag", "path": []driver.Point{{X: cx, Y: upStartY}, {X: cx, Y: upEndY}}}); err != nil {
		t.Fatal(err)
	}
	s.Sync()
	mu.Lock()
	afterUpDragY := scrollY
	endedCount := len(ended)
	mu.Unlock()
	if afterUpDragY <= 40 {
		t.Fatalf("upward drag inside PanScrollHandoff scrollY = %v, want > 40", afterUpDragY)
	}
	if endedCount != 0 {
		t.Fatalf("upward scroll drag unexpectedly activated pan: %+v", ended)
	}

	// Pulling down only partway back toward the top keeps the pan at 0.
	if err := s.do(map[string]any{"op": "drag", "path": []driver.Point{{X: cx, Y: topY}, {X: cx, Y: topY + 32}}}); err != nil {
		t.Fatal(err)
	}
	s.Sync()
	mu.Lock()
	partialScrollY := scrollY
	partialEnded := len(ended)
	mu.Unlock()
	if partialScrollY <= 0 {
		t.Fatalf("partial downward drag reached top unexpectedly: scrollY = %v", partialScrollY)
	}
	if partialEnded != 0 {
		t.Fatalf("partial downward drag before top must not hand off to pan: %+v", ended)
	}

	// Continuing past the top scrolls to 0 first and hands off the excess to the sheet pan.
	if err := s.do(map[string]any{"op": "drag", "path": []driver.Point{{X: cx, Y: topY}, {X: cx, Y: botY}}}); err != nil {
		t.Fatal(err)
	}
	s.Sync()
	mu.Lock()
	finalScrollY := scrollY
	gotEnded := append([]core.PanEvent(nil), ended...)
	mu.Unlock()
	if finalScrollY != 0 {
		t.Fatalf("handoff downward drag left scrollY = %v, want 0", finalScrollY)
	}
	if len(gotEnded) == 0 || gotEnded[len(gotEnded)-1].Values.Y <= 0 {
		t.Fatalf("handoff downward drag did not move outer sheet pan: %+v", gotEnded)
	}
}
