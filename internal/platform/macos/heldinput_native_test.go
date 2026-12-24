//go:build darwin && !ios && nsgotest

package macos

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// While something animates, an update waits for the next display frame, but a test already sees it in the model. An input step has to bring the window up to date first, or it acts on what was there before.
func TestInputStepsApplyHeldUpdates(t *testing.T) {
	onMain(func() { inputStepsApplyHeldUpdates(t) })
}

func inputStepsApplyHeldUpdates(t *testing.T) {
	loadAppKit()
	pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
	defer pool.Send(sel("drain"))
	window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
		apple.Rect(100, 100, 300, 200), uint(0), uint(2), false)
	window.Send(sel("setReleasedWhenClosed:"), false)
	defer func() {
		window.Send(sel("close"))
		window.Send(selRelease)
	}()

	var scope *core.Scope
	var label *core.Signal[string]
	ev := NewView(func(cx *core.Scope) core.Node {
		scope, label = cx, core.NewSignal(cx, "before")
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.Text{ContentFunc: label.Get},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	ev.s.testPointer = &apple.CGPoint{X: -1e6, Y: -1e6}
	window.Send(sel("setContentView:"), objc.ID(ev.Handle()))
	window.Send(sel("orderFrontRegardless"))

	pump := func(cond func() bool) bool {
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			if cond() {
				return true
			}
			objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(
				sel("runUntilDate:"), objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.01))
		}
		return cond()
	}
	// Without a turn of the run loop nothing applies an update, as while one waits for a frame.
	wait := func(cond func() bool) bool {
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
			if cond() {
				return true
			}
		}
		return cond()
	}
	if !pump(func() bool { return len(ev.s.views) > 1 && !ev.s.held() }) {
		t.Fatal("the view did not mount")
	}

	ts := &testSurface{s: ev.s, fixed: true}
	at := driver.Point{X: 20, Y: 20}
	for _, step := range []struct {
		name string
		do   func() error
	}{
		{"Press", func() error { return ts.Press(at, 0, driver.Modifiers{}) }},
		{"RightClick", func() error { return ts.RightClick(at) }},
		{"Drag", func() error { return ts.Drag([]driver.Point{at, {X: 40, Y: 20}}) }},
		{"Pinch", func() error { return ts.Pinch(at, []float32{1.1}) }},
		{"Scroll", func() error { return ts.Scroll(at, driver.Point{Y: 10}) }},
		{"Wheel", func() error { return ts.Wheel(at, driver.Point{Y: 10}, driver.Modifiers{}) }},
		{"Hover", func() error { return ts.Hover(at) }},
		{"Type", func() error { return ts.Type("a") }},
		{"Key", func() error { return ts.Key("a") }},
	} {
		scope.Post(func() { label.Set("before " + step.name) })
		if !wait(func() bool { return ev.s.batches.Len() > 0 }) {
			t.Fatalf("%s: no update came", step.name)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			_ = step.do() // whether this bare window takes the input does not matter here
		}()
		var first []func()
		if !wait(func() bool {
			callsMu.Lock()
			defer callsMu.Unlock()
			first, calls = calls, nil
			return len(first) > 0
		}) {
			t.Fatalf("%s: the step did not come to the main thread", step.name)
		}
		for _, fn := range first {
			fn()
		}
		if ev.s.held() {
			t.Errorf("%s began on a window without the update the test had seen", step.name)
		}
		if !pump(func() bool {
			select {
			case <-done:
				return true
			default:
				return false
			}
		}) {
			t.Fatalf("%s did not return", step.name)
		}
	}
}
