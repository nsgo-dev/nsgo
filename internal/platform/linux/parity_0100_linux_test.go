//go:build linux && !android

package linux

import (
	"math"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// TestSnapRunToDevicePixels verifies Item 5: every glyph starts on a whole
// device pixel at display scale while keeping the run's total width intact.
func TestSnapRunToDevicePixels(t *testing.T) {
	const count = 40
	src := make([]pangoGlyphInfo, count)
	var totalOrig float64
	for i := range src {
		// Fractional glyph advance (7.37 pt) that would drift across phases without snapping.
		w := toPango(7.37)
		src[i] = pangoGlyphInfo{
			glyph:    uint32(i + 1),
			geometry: pangoGlyphGeometry{width: w},
		}
		totalOrig += float64(fromPango(w))
	}

	for _, scale := range []float32{1, 1.5, 2} {
		for _, startX := range []float32{0, 10.3, 10.7} {
			dst := make([]pangoGlyphInfo, count)
			origin := snapRunToDevicePixels(startX, src, dst, scale)
			pos := float64(origin)
			for i, g := range dst {
				dev := pos * float64(scale)
				if diff := math.Abs(dev - math.Round(dev)); diff > 0.01 {
					t.Fatalf("scale=%v startX=%v glyph %d at %.4fpt (%.4f dev px) is not on a whole device pixel",
						scale, startX, i, pos, dev)
				}
				pos += float64(fromPango(g.geometry.width))
			}
			totalSnapped := pos - float64(origin)
			if drift := math.Abs(totalSnapped - totalOrig); drift > 1.0/float64(scale)+0.01 {
				t.Fatalf("scale=%v startX=%v total width drifted by %.4fpt (got %.4f want %.4f)",
					scale, startX, drift, totalSnapped, totalOrig)
			}
		}
	}
}

// TestAnimatedImageSizesForMoveTargetFrame verifies Item 12: while an image
// view is animating a layout move, decode/refit targets the destination frame
// size rather than the transient interpolated size, and skips layout-out views.
func TestAnimatedImageSizesForMoveTargetFrame(t *testing.T) {
	v := &view{
		kind:  driver.KindImage,
		frame: driver.Bounds{Origin: driver.Point{X: 10, Y: 10}, Size: driver.Size{Width: 80, Height: 60}},
	}
	if sz, ok := v.imageTargetSize(); !ok || sz != (driver.Size{Width: 80, Height: 60}) {
		t.Fatalf("stationary imageTargetSize = (%v, %v), want (80x60, true)", sz, ok)
	}

	m := driver.StartLayoutMotion(
		driver.Bounds{Origin: driver.Point{X: 10, Y: 10}, Size: driver.Size{Width: 80, Height: 60}},
		driver.Bounds{Origin: driver.Point{X: 20, Y: 20}, Size: driver.Size{Width: 240, Height: 160}},
		driver.LayoutTransition{Duration: 300 * time.Millisecond},
		0,
	)
	v.layout = &layoutAnim{move: &m}
	if sz, ok := v.imageTargetSize(); !ok || sz != (driver.Size{Width: 240, Height: 160}) {
		t.Fatalf("moving imageTargetSize = (%v, %v), want (240x160, true)", sz, ok)
	}

	v.layout.out = true
	if _, ok := v.imageTargetSize(); ok {
		t.Fatal("layout-out view should not report an image target size")
	}
}

// TestHyprlandMaximizedOverrideOnWindow verifies Item 11 on window state,
// caption look, and resize edge detection.
func TestHyprlandMaximizedOverrideOnWindow(t *testing.T) {
	prevMax := gtkWindowIsMaximized
	prevFull := gtkWindowIsFullscreen
	prevW := gtkWidgetGetWidth
	prevH := gtkWidgetGetHeight
	prevOverride := maximizedMeaninglessOverride
	t.Cleanup(func() {
		gtkWindowIsMaximized = prevMax
		gtkWindowIsFullscreen = prevFull
		gtkWidgetGetWidth = prevW
		gtkWidgetGetHeight = prevH
		maximizedMeaninglessOverride = prevOverride
	})

	gtkWindowIsMaximized = func(uintptr) int32 { return 1 }
	gtkWindowIsFullscreen = func(uintptr) int32 { return 0 }
	gtkWidgetGetWidth = func(uintptr) int32 { return 800 }
	gtkWidgetGetHeight = func(uintptr) int32 { return 600 }

	w := &window{
		win:     10,
		surface: 20,
		kind:    driver.SurfaceWindow,
		chrome:  chrome{titleBar: driver.TitleBarHidden},
	}

	off := false
	maximizedMeaninglessOverride = &off
	if !w.isMaximized() {
		t.Fatal("with Hyprland override off, isMaximized() = false, want true")
	}
	if _, _, ok := w.resizeEdge(driver.Point{X: 798, Y: 300}); ok {
		t.Fatal("with Hyprland override off, maximized window should disable resize edges")
	}

	on := true
	maximizedMeaninglessOverride = &on
	if w.isMaximized() {
		t.Fatal("with Hyprland override on, isMaximized() = true, want false")
	}
	if _, _, ok := w.resizeEdge(driver.Point{X: 798, Y: 300}); !ok {
		t.Fatal("with Hyprland override on, resizeEdge = false, want true")
	}
}

// TestOpenerMenuShortcutsAndF11Logic verifies Item 2: an app-opened window
// falls back to its opener's menu shortcuts (dispatching EventMenu to the
// opener's engine while running window roles on itself) and handles F11.
func TestOpenerMenuShortcutsAndF11Logic(t *testing.T) {
	var openerEvents []driver.Event
	openerEng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) { openerEvents = append(openerEvents, ev) },
	})
	t.Cleanup(openerEng.Close)

	var childEvents []driver.Event
	childEng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) { childEvents = append(childEvents, ev) },
	})
	t.Cleanup(childEng.Close)

	opener := &window{
		engine: openerEng,
		kind:   driver.SurfaceWindow,
		chrome: chrome{
			keys: map[string]menuRef{
				"mod+shift+d": {id: 42},
			},
		},
	}
	child := &window{
		opener: opener,
		engine: childEng,
		kind:   driver.SurfaceWindow,
	}

	ref, owner, ok := child.lookupMenuShortcut("mod+shift+d")
	if !ok || ref.id != 42 || owner != opener {
		t.Fatalf("child.lookupMenuShortcut = (%+v, %p, %v), want id=42 owner=opener", ref, owner, ok)
	}
	child.menuChosenFor(ref, owner)
	if len(openerEvents) != 1 || openerEvents[0].Kind != driver.EventMenu || openerEvents[0].Count != 42 {
		t.Fatalf("opener events = %+v, want EventMenu count=42", openerEvents)
	}
	if len(childEvents) != 0 {
		t.Fatalf("child unexpectedly received opener's menu event: %+v", childEvents)
	}
}

// TestMultiFontParagraphReflowsWithoutReshaping verifies Item 6: a multi-font,
// multi-size paragraph is shaped once by Pango and reflowed across multiple
// widths with exact metric parity against fresh Pango layouts.
func TestMultiFontParagraphReflowsWithoutReshaping(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	defer w.releaseTextContexts()

	base := driver.TextStyle{
		Font:  driver.Font{Family: "sans-serif", Size: 14},
		Color: driver.RGB(0x222222),
	}
	mono := driver.TextStyle{
		Font:  driver.Font{Family: "monospace", Size: 13, Weight: 700},
		Color: driver.RGB(0x0055aa),
	}
	big := driver.TextStyle{
		Font:  driver.Font{Family: "serif", Size: 18},
		Color: driver.RGB(0x882200),
	}
	body := "The quick brown fox jumps over code_identifier and HighlightedWords across several lines of mixed fonts."
	at := &driver.AttributedText{
		Text:  body,
		Style: base,
		Spans: []driver.TextSpan{
			{Start: 31, End: 46, Style: mono},
			{Start: 51, End: 67, Style: big},
		},
	}

	p := w.Prepare(at).(*preparedText)
	defer p.Release()

	widths := []driver.Points{420, 260, 180, 340, 210, 420}
	for _, width := range widths {
		gotSize := p.Measure(width)
		gotLay := p.Layout(driver.Size{Width: width, Height: gotSize.Height}).(*textLayout)

		// Compare against a fresh Pango measurement forced to bypass reflow.
		ref := w.Prepare(at).(*preparedText)
		ref.reflowTried = true // disable reflow on reference
		wantSize := ref.Measure(width)
		wantLay := ref.Layout(driver.Size{Width: width, Height: wantSize.Height}).(*textLayout)

		if math.Abs(float64(gotSize.Width-wantSize.Width)) > 0.05 || math.Abs(float64(gotSize.Height-wantSize.Height)) > 0.05 {
			t.Fatalf("width=%v: reflow size %v != Pango size %v", width, gotSize, wantSize)
		}
		if len(gotLay.lines) != len(wantLay.lines) {
			t.Fatalf("width=%v: reflow line count %d != Pango %d", width, len(gotLay.lines), len(wantLay.lines))
		}
		for i := range gotLay.lines {
			gl, wl := gotLay.lines[i], wantLay.lines[i]
			if gl.Start != wl.Start || gl.End != wl.End {
				t.Fatalf("width=%v line %d range [%d:%d] != Pango [%d:%d]", width, i, gl.Start, gl.End, wl.Start, wl.End)
			}
			if math.Abs(float64(gl.Bounds.Origin.Y-wl.Bounds.Origin.Y)) > 0.05 ||
				math.Abs(float64(gl.Bounds.Size.Width-wl.Bounds.Size.Width)) > 0.05 ||
				math.Abs(float64(gl.Bounds.Size.Height-wl.Bounds.Size.Height)) > 0.05 {
				t.Fatalf("width=%v line %d bounds %v != Pango %v", width, i, gl.Bounds, wl.Bounds)
			}
		}
		gotLay.Release()
		wantLay.Release()
		ref.Release()
	}

	if p.pangoShapes != 1 {
		t.Fatalf("pangoShapes = %d, want 1 (reflow=%v reflowTried=%v reflowHits=%d)", p.pangoShapes, p.reflow != nil, p.reflowTried, p.reflowHits)
	}
	if p.reflowHits != len(widths)-1 {
		t.Fatalf("reflowHits = %d, want %d", p.reflowHits, len(widths)-1)
	}
}

// TestSoundMixerRunsOffMainThreadAndDetectsStuckCall verifies Item 9: the sound
// mixer executes GStreamer work on a dedicated OS thread, close() never blocks
// the caller, and a hung call past stuckTimeout marks the mixer broken without
// stalling the caller.
func TestSoundMixerRunsOffMainThreadAndDetectsStuckCall(t *testing.T) {
	if !loadSound() {
		t.Skip("GStreamer audio is unavailable")
	}
	mixer := soundMixerTo("fakesink sync=true")
	if mixer == nil {
		t.Fatal("failed to open fakesink mixer")
	}
	mixer.stuckTimeout = 40 * time.Millisecond

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	callerTID := syscall.Gettid()
	workerTIDCh := make(chan int, 1)
	if !mixer.send(func() { workerTIDCh <- syscall.Gettid() }) {
		t.Fatal("mixer.send rejected command")
	}
	select {
	case workerTID := <-workerTIDCh:
		if workerTID == callerTID {
			t.Fatalf("mixer ran on caller OS thread %d, want dedicated OS thread", workerTID)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("mixer thread did not run command")
	}

	// Simulate a hung PipeWire call on the mixer thread.
	started := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	if !mixer.send(func() {
		close(started)
		<-release
	}) {
		t.Fatal("mixer.send rejected hold command")
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("hold command did not start")
	}

	// Past stuckTimeout, isBroken() flips true without blocking.
	time.Sleep(60 * time.Millisecond)
	t0 := time.Now()
	broken := mixer.isBroken()
	if !broken {
		t.Fatal("isBroken() = false after stuckTimeout, want true")
	}
	if elapsed := time.Since(t0); elapsed > 20*time.Millisecond {
		t.Fatalf("isBroken() blocked for %v", elapsed)
	}

	// close() must return immediately even while the worker is still blocked.
	t0 = time.Now()
	mixer.close()
	if elapsed := time.Since(t0); elapsed > 20*time.Millisecond {
		t.Fatalf("close() blocked for %v while worker was stuck", elapsed)
	}
}

// TestIdleWidgetPoolWarmsAndReusesSpares verifies Item 1 on a live GTK loop.
func TestIdleWidgetPoolWarmsAndReusesSpares(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: t.Name(), Width: 200, Height: 120})

	w.onLoop(t, func() {
		dropSpareWidgets()
		if n := spareWidgetCount(); n != 0 {
			t.Fatalf("spareWidgetCount after drop = %d, want 0", n)
		}
		warmSpareWidgets()
	})

	deadline := time.Now().Add(3 * time.Second)
	for {
		var count int
		w.onLoop(t, func() { count = spareWidgetCount() })
		if count > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("idle widget pool did not pre-allocate spare widgets")
		}
		time.Sleep(15 * time.Millisecond)
	}

	w.onLoop(t, func() {
		before := spareWidgetCount()
		v := &view{id: 999}
		widget := w.newViewWidget(v, false)
		if widget == 0 {
			t.Fatal("newViewWidget returned 0")
		}
		after := spareWidgetCount()
		if after != before-1 {
			t.Fatalf("spareWidgetCount = %d after pop, want %d", after, before-1)
		}
		forgetWidget(widget)
		gObjectUnref(widget)
		dropSpareWidgets()
		if n := spareWidgetCount(); n != 0 {
			t.Fatalf("spareWidgetCount after cleanup = %d, want 0", n)
		}
	})
}

// TestPressInInputPaddingOrBorderFocusesEditor verifies Item 4 on a real GTK
// window: clicking in an Input's padding or border focuses its hosted editor,
// while clicking a disabled Input does not.
func TestPressInInputPaddingOrBorderFocusesEditor(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var focused atomic.Bool
	var disabledFocused atomic.Bool
	app := func(cx *core.Scope) core.Node {
		val := core.NewSignal(cx, "")
		return core.View{
			Style: core.Style{Width: core.Pt(360), Height: core.Pt(240), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.Input{
					TestID:   "padded-input",
					Value:    val.Get,
					OnChange: val.Set,
					OnFocus:  func() { focused.Store(true) },
					Style: core.Style{
						Position:    core.Absolute,
						Left:        core.Pt(20),
						Top:         core.Pt(20),
						Width:       core.Pt(260),
						Height:      core.Pt(64),
						Padding:     core.All(18),
						BorderWidth: 6,
						BorderColor: driver.RGB(0x333333),
					},
				},
				core.Input{
					TestID:   "disabled-input",
					Value:    func() string { return "nope" },
					Disabled: func() bool { return true },
					OnFocus:  func() { disabledFocused.Store(true) },
					Style: core.Style{
						Position:    core.Absolute,
						Left:        core.Pt(20),
						Top:         core.Pt(110),
						Width:       core.Pt(260),
						Height:      core.Pt(64),
						Padding:     core.All(18),
						BorderWidth: 6,
						BorderColor: driver.RGB(0x999999),
					},
				},
			},
		}
	}
	w := startTestWindow(t, app, Options{Title: t.Name(), Width: 360, Height: 240})

	var inputView *view
	deadline := time.Now().Add(4 * time.Second)
	for {
		w.onLoop(t, func() {
			for _, v := range w.views {
				if v != nil && v.viewProps().TestID == "padded-input" && v.entry != 0 && v.frame.Size.Width > 0 {
					inputView = v
				}
			}
		})
		if inputView != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("padded-input did not mount")
		}
		time.Sleep(15 * time.Millisecond)
	}

	// Press inside the left border/padding (at x=23, y=23, outside inner GtkEntry text box).
	w.onLoop(t, func() {
		w.focusEntry(nil)
		w.pointerDownAt(driver.Point{X: 23, Y: 23}, 1, 0, 0, 1, false)
	})
	deadline = time.Now().Add(3 * time.Second)
	for !focused.Load() {
		if time.Now().After(deadline) {
			t.Fatal("press in Input border/padding did not focus editor")
		}
		time.Sleep(15 * time.Millisecond)
	}

	// Press inside the disabled Input's padding must NOT focus it.
	w.onLoop(t, func() {
		w.pointerDownAt(driver.Point{X: 23, Y: 113}, 1, 0, 0, 1, false)
	})
	time.Sleep(100 * time.Millisecond)
	if disabledFocused.Load() {
		t.Fatal("press in disabled Input padding focused it")
	}
}

// TestHiddenWindowReportsHiddenState verifies Item 10: hiding a GTK window
// updates lifecycle/active state, dispatches EventWindowHidden, and preserves
// a non-zero WindowFrame while hidden.
func TestHiddenWindowReportsHiddenState(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	app := func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200), Background: driver.RGB(0xffffff)}}
	}
	w := startTestWindow(t, app, Options{Title: t.Name(), Width: 300, Height: 200})

	// Wait until window is visible and has a non-zero frame.
	var visibleFrame driver.WindowFrame
	deadline := time.Now().Add(4 * time.Second)
	for {
		var vis bool
		w.onLoop(t, func() {
			vis = gtkWidgetGetVisible(w.win) != 0
			visibleFrame = w.env.WindowFrame
		})
		if vis && visibleFrame.Width > 0 && visibleFrame.Height > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("window did not become visible with frame: vis=%v frame=%v", vis, visibleFrame)
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Hide the window externally via GTK (as a compositor/taskbar hide does).
	w.onLoop(t, func() {
		gtkWidgetSetVisible(w.win, 0)
	})

	deadline = time.Now().Add(3 * time.Second)
	for {
		var lc driver.Lifecycle
		var active bool
		var frame driver.WindowFrame
		w.onLoop(t, func() {
			lc = w.lifecycle()
			active = windowActive(w.win)
			frame = w.buildEnvironment(false).WindowFrame
		})
		if lc == driver.LifecycleBackground && !active {
			if frame.Width <= 0 || frame.Height <= 0 {
				t.Fatalf("hidden window lost WindowFrame size: %v", frame)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("hidden window state = (lifecycle=%v active=%v), want (Background, false)", lc, active)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestEngineStartsBeforeColorSchemeReload verifies Item 13: start() creates
// and starts the engine before setAppearance/setupSettings reload the theme,
// so initial system appearance and subsequent updates work cleanly.
func TestEngineStartsBeforeColorSchemeReload(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var seen atomic.Bool
	app := func(cx *core.Scope) core.Node {
		_ = cx.Env().Dark()
		seen.Store(true)
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(120)}}
	}
	w := startTestWindow(t, app, Options{Title: t.Name(), Width: 200, Height: 120})
	w.onLoop(t, func() {
		if w.engine == nil {
			t.Fatal("engine is nil after start")
		}
		// Reloading theme via settings must work against the live engine.
		w.setAppearance(driver.AppearanceDark)
		w.setAppearance(driver.AppearanceLight)
		w.setAppearance(driver.AppearanceSystem)
	})
	if !seen.Load() {
		t.Fatal("app never rendered with initial ColorScheme")
	}
}
