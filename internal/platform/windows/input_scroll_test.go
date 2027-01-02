//go:build windows

package windows

import (
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

func TestInputScrollbarHitUsesPaddingBox(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		name := "ltr"
		if rtl {
			name = "rtl"
		}
		t.Run(name, func(t *testing.T) {
			w := &window{rtl: rtl}
			v := &view{kind: driver.KindInput, window: w,
				frame: driver.Bounds{Size: driver.Size{Width: 300, Height: 200}},
				style: &driver.ViewStyle{Opacity: 1}}
			in := &textInput{w: w, v: v,
				config: driver.InputConfig{Multiline: true,
					Padding: driver.Edges{Top: 18, Right: 20, Bottom: 20, Left: 12},
					Content: driver.Bounds{Origin: driver.Point{X: 14, Y: 20}, Size: driver.Size{Width: 264, Height: 158}}},
				width: 264, height: 158, contentHeight: 400}
			v.field = in
			thumb, _, ok := in.bar().Indicator()
			if !ok {
				t.Fatal("expected an overflowing input scrollbar")
			}
			box := in.paddingBox()
			at := driver.Point{
				X: driver.Points(box.left) + thumb.Origin.X + thumb.Size.Width/2,
				Y: driver.Points(box.top) + thumb.Origin.Y + thumb.Size.Height/2,
			}
			if !v.ScrollbarContains(at) {
				t.Errorf("visible input thumb did not contain %+v", at)
			}
			if got, local := barAt(v, at); got != v || local != at {
				t.Errorf("barAt(%+v) = %p, %+v; want %p, %+v", at, got, local, v, at)
			}
			border := at
			border.Y = driver.Points(box.top) / 2
			if v.ScrollbarContains(border) {
				t.Error("input border outside the padding box took a scrollbar hit")
			}
			in.config.HideIndicator = true
			if v.ScrollbarContains(at) {
				t.Error("hidden input scrollbar took a hit")
			}
			in.config.HideIndicator = false
			in.config.Multiline = false
			if v.ScrollbarContains(at) {
				t.Error("single-line input took a scrollbar hit")
			}
		})
	}
}

func TestFallbackInputAbsoluteScrollPreservesCommandCount(t *testing.T) {
	in := &textInput{config: driver.InputConfig{Multiline: true}, height: 100, contentHeight: 400, scrollApplied: 7}
	for _, tc := range []struct {
		y, want float32
		moved   bool
	}{
		{100, 100, true},
		{100, 100, false},
		{-100, 0, true},
		{1000, 300, true},
	} {
		if moved := in.setScroll(tc.y, true); moved != tc.moved || in.scroll != tc.want {
			t.Errorf("setScroll(%.1f, true) = %v, offset %.1f; want %v, %.1f", tc.y, moved, in.scroll, tc.moved, tc.want)
		}
		if in.scrollApplied != 7 {
			t.Errorf("user scrolling changed app command count to %d", in.scrollApplied)
		}
	}
	in.config.Multiline = false
	if in.setScroll(0, true) || in.scroll != 300 {
		t.Error("absolute scrolling changed a single-line input")
	}
}

func TestInputScrollToReportsOnceWithoutFlashingBar(t *testing.T) {
	var mu sync.Mutex
	var events []driver.Event
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) {
			if ev.Kind == driver.EventScroll {
				mu.Lock()
				events = append(events, ev)
				mu.Unlock()
			}
		},
	})
	t.Cleanup(eng.Close)

	w := &window{engine: eng, ticking: true}
	v := &view{
		id:     1,
		kind:   driver.KindInput,
		window: w,
		frame:  driver.Bounds{Size: driver.Size{Width: 200, Height: 100}},
		style:  &driver.ViewStyle{Opacity: 1},
		events: 1 << driver.EventScroll,
	}
	in := &textInput{
		w: w,
		v: v,
		config: driver.InputConfig{
			Multiline: true,
			Content:   driver.Bounds{Size: driver.Size{Width: 200, Height: 100}},
			Style: driver.TextStyle{
				Font:       driver.Font{Size: 16},
				LineHeight: 20,
			},
		},
		width:  200,
		height: 100,
	}
	in.model.text = strings.Repeat("line\n", 40)
	v.field = in
	t.Cleanup(in.release)

	// Moving ScrollTo and repeated no-op ScrollTo must each dispatch exactly one
	// EventScroll and leave the overlay scrollbar indicator untouched.
	wantOffsets := []driver.Points{100, 100, 0}
	for _, y := range wantOffsets {
		in.scrollTo(driver.Point{Y: y}, false)
	}
	eng.Sync()
	mu.Lock()
	got := append([]driver.Event(nil), events...)
	mu.Unlock()
	if len(got) != len(wantOffsets) {
		t.Fatalf("ScrollTo dispatched %d EventScroll events, want %d: %+v", len(got), len(wantOffsets), got)
	}
	for i, wantY := range wantOffsets {
		if got[i].Point.Y != wantY || got[i].Count != uint32(i+1) {
			t.Errorf("event %d = (Y=%v, Count=%d), want (Y=%v, Count=%d)", i, got[i].Point.Y, got[i].Count, wantY, i+1)
		}
	}
	if v.barAlpha != 0 || v.barTicking {
		t.Errorf("app ScrollTo showed the overlay indicator: barAlpha=%v, barTicking=%v", v.barAlpha, v.barTicking)
	}

	// User-driven scrolling shows the overlay indicator unless HideIndicator is set.
	if !in.setScroll(50, true) {
		t.Fatal("user setScroll(50, true) did not move")
	}
	if v.barAlpha != 1 || !v.barTicking {
		t.Errorf("user scroll did not show the overlay indicator: barAlpha=%v, barTicking=%v", v.barAlpha, v.barTicking)
	}

	in.config.HideIndicator = true
	v.barAlpha, v.barTicking = 0, false
	w.showBar(v)
	if !in.setScroll(80, true) {
		t.Fatal("setScroll(80, true) with HideIndicator did not move")
	}
	if v.barAlpha != 0 || v.barTicking {
		t.Errorf("hidden-indicator input scheduled overlay bar: barAlpha=%v, barTicking=%v", v.barAlpha, v.barTicking)
	}

	// Detached inputs without a view must not panic on scroll callbacks.
	detached := &textInput{w: w, config: driver.InputConfig{Multiline: true}}
	detached.onRichEditScroll()
	detached.reportScroll(true)
	eng.Sync()
}

func TestInputAnimatedScrollToEaseAndCancellation(t *testing.T) {
	var mu sync.Mutex
	var events []driver.Event
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) {
			if ev.Kind == driver.EventScroll {
				mu.Lock()
				events = append(events, ev)
				mu.Unlock()
			}
		},
	})
	t.Cleanup(eng.Close)

	drain := func() []driver.Event {
		eng.Sync()
		mu.Lock()
		defer mu.Unlock()
		out := append([]driver.Event(nil), events...)
		events = nil
		return out
	}

	w := &window{engine: eng, ticking: true}
	v := &view{
		id:     1,
		kind:   driver.KindInput,
		window: w,
		frame:  driver.Bounds{Size: driver.Size{Width: 200, Height: 100}},
		style:  &driver.ViewStyle{Opacity: 1},
		events: 1 << driver.EventScroll,
	}
	in := &textInput{
		w: w,
		v: v,
		config: driver.InputConfig{
			Multiline: true,
			Content:   driver.Bounds{Size: driver.Size{Width: 200, Height: 100}},
			Style: driver.TextStyle{
				Font:       driver.Font{Size: 16},
				LineHeight: 20,
			},
		},
		width:  200,
		height: 100,
	}
	in.model.text = strings.Repeat("line\n", 25)
	v.field = in
	t.Cleanup(in.release)

	// 1. Animated ScrollTo eases with cubic ease-out over scrollbar.Animation,
	// clamps target to maxScroll, and never flashes the overlay scrollbar.
	in.scrollTo(driver.Point{Y: 200}, true)
	if v.scrolling == nil || v.scrolling.From.Y != 0 || v.scrolling.To.Y != 200 {
		t.Fatalf("animated scrollTo did not start OffsetAnimation: %+v", v.scrolling)
	}
	if in.scroll != 0 {
		t.Fatalf("animated scrollTo jumped immediately to %.1f", in.scroll)
	}
	if v.barAlpha != 0 || v.barTicking {
		t.Fatalf("animated scrollTo flashed overlay bar: alpha=%v ticking=%v", v.barAlpha, v.barTicking)
	}
	start := v.scrolling.Start
	in.stepScroll(start.Add(scrollbar.Animation / 2))
	wantMid := float32(200 * scrollbar.EaseOut(0.5))
	if math.Abs(float64(in.scroll-wantMid)) > 0.5 || v.scrolling == nil {
		t.Fatalf("mid-animation offset = %.2f (scrolling=%v), want %.2f", in.scroll, v.scrolling != nil, wantMid)
	}
	if v.barAlpha != 0 || v.barTicking {
		t.Fatalf("mid-animation step flashed overlay bar: alpha=%v ticking=%v", v.barAlpha, v.barTicking)
	}
	in.stepScroll(start.Add(scrollbar.Animation))
	if v.scrolling != nil || math.Abs(float64(in.scroll-200)) > 0.5 {
		t.Fatalf("finished animation offset = %.2f (scrolling=%v), want 200 and nil", in.scroll, v.scrolling != nil)
	}
	if got := drain(); len(got) < 2 || math.Abs(float64(got[len(got)-1].Point.Y-200)) > 0.5 || got[len(got)-1].Count != 1 {
		t.Fatalf("animated scroll events = %+v, want final Y=200 Count=1", got)
	}

	// 2. Target beyond maxScroll clamps before easing; no-op animated ScrollTo reports immediately.
	maxY := in.maxScroll()
	in.scrollTo(driver.Point{Y: 99999}, true)
	if v.scrolling == nil || math.Abs(float64(v.scrolling.To.Y)-float64(maxY)) > 1 {
		t.Fatalf("clamped animated scrollTo = %+v, want To.Y=%.1f", v.scrolling, maxY)
	}
	in.stepScroll(v.scrolling.Start.Add(scrollbar.Animation))
	drain()
	in.scrollTo(driver.Point{Y: driver.Points(maxY)}, true)
	if v.scrolling != nil {
		t.Fatal("no-op animated scrollTo started an animation")
	}
	if got := drain(); len(got) != 1 || got[0].Count != in.scrollApplied {
		t.Fatalf("no-op animated scrollTo events = %+v, want 1 event with Count=%d", got, in.scrollApplied)
	}

	// 3. ReduceMotion jumps immediately without scheduling OffsetAnimation.
	w.env.ReduceMotion = true
	in.scrollTo(driver.Point{Y: 40}, true)
	if v.scrolling != nil || math.Abs(float64(in.scroll-40)) > 0.5 {
		t.Fatalf("ReduceMotion animated scrollTo: scroll=%.1f scrolling=%v, want 40 and nil", in.scroll, v.scrolling != nil)
	}
	drain()
	w.env.ReduceMotion = false

	// 4. Retargeting mid-flight starts from current offset; non-animated jumps immediately.
	in.scrollTo(driver.Point{Y: 240}, true)
	in.stepScroll(v.scrolling.Start.Add(scrollbar.Animation / 2))
	mid := in.scroll
	in.scrollTo(driver.Point{Y: 0}, true)
	if v.scrolling == nil || math.Abs(float64(v.scrolling.From.Y)-float64(mid)) > 0.5 || v.scrolling.To.Y != 0 {
		t.Fatalf("retargeted animation = %+v, want From=%.1f To=0", v.scrolling, mid)
	}
	in.scrollTo(driver.Point{Y: 100}, false)
	if v.scrolling != nil || math.Abs(float64(in.scroll-100)) > 0.5 {
		t.Fatalf("non-animated override: scroll=%.1f scrolling=%v, want 100 and nil", in.scroll, v.scrolling != nil)
	}
	drain()

	// 5. User wheel scroll (and scrollbar interrupt) cancel in-flight animation and acknowledge Count.
	in.scrollTo(driver.Point{Y: 0}, true)
	if v.scrolling == nil {
		t.Fatal("expected active animation before wheel cancel")
	}
	if !in.wheelScroll(-1) {
		t.Fatal("wheelScroll(-1) did not move")
	}
	if v.scrolling != nil {
		t.Fatal("wheelScroll did not cancel in-flight animated scrollTo")
	}
	if got := drain(); len(got) == 0 || got[len(got)-1].Count != in.scrollApplied {
		t.Fatalf("wheel cancel did not report latest Count=%d: %+v", in.scrollApplied, got)
	}

	in.scrollTo(driver.Point{Y: 0}, true)
	if v.scrolling == nil {
		t.Fatal("expected active animation before interruptScroll")
	}
	w.interruptScroll(v)
	if v.scrolling != nil {
		t.Fatal("interruptScroll did not cancel in-flight input scroll")
	}
	if got := drain(); len(got) != 1 || got[0].Count != in.scrollApplied {
		t.Fatalf("interruptScroll did not acknowledge unreported Count=%d: %+v", in.scrollApplied, got)
	}

	// 6. Typing / reveal / ReduceMotion mid-flight / mode switch / release all cancel cleanly.
	in.scrollTo(driver.Point{Y: 200}, true)
	in.insert("x")
	if v.scrolling != nil {
		t.Fatal("insert did not cancel in-flight animated scrollTo")
	}
	drain()

	in.scrollTo(driver.Point{Y: 220}, true)
	if v.scrolling == nil {
		t.Fatal("expected active animation before mid-flight ReduceMotion")
	}
	w.env.ReduceMotion = true
	in.stepScroll(v.scrolling.Start.Add(10 * time.Millisecond))
	if v.scrolling != nil || math.Abs(float64(in.scroll-220)) > 0.5 {
		t.Fatalf("mid-flight ReduceMotion: scroll=%.1f scrolling=%v, want 220 and nil", in.scroll, v.scrolling != nil)
	}
	w.env.ReduceMotion = false
	drain()

	in.scrollTo(driver.Point{Y: 160}, true)
	cfg := in.config
	cfg.Multiline = false
	in.configure(&cfg)
	if v.scrolling != nil {
		t.Fatal("switching to single-line did not cancel in-flight animated scrollTo")
	}
}
