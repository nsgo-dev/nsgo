//go:build (darwin && !ios) || (linux && !android) || windows

package tui

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type spyScreen struct {
	tcell.Screen
	finiCalls atomic.Int32
	waitText  string
	readyOnce sync.Once
	ready     chan struct{}
}

func newSpyScreen(t *testing.T, waitText string) *spyScreen {
	t.Helper()
	mt := vt.NewMockTerm(vt.MockOptSize{X: 80, Y: 24})
	scr, err := tcell.NewTerminfoScreenFromTty(mt)
	if err != nil {
		t.Fatalf("NewTerminfoScreenFromTty: %v", err)
	}
	if err := scr.Init(); err != nil {
		scr.Fini()
		t.Fatalf("screen.Init: %v", err)
	}
	scr.EnableMouse()
	scr.EnablePaste()
	scr.EnableFocus()
	return &spyScreen{
		Screen:   scr,
		waitText: waitText,
		ready:    make(chan struct{}),
	}
}

func (s *spyScreen) Fini() {
	s.finiCalls.Add(1)
	s.Screen.Fini()
}

func (s *spyScreen) Show() {
	s.Screen.Show()
	if s.waitText == "" {
		return
	}
	w, h := s.Screen.Size()
	var line strings.Builder
	for y := range h {
		line.Reset()
		for x := range w {
			str, _, width := s.Screen.Get(x, y)
			if width > 0 {
				line.WriteString(str)
			}
		}
		if strings.Contains(line.String(), s.waitText) {
			s.readyOnce.Do(func() { close(s.ready) })
			return
		}
	}
}

func TestSurfaceWindowDestroyExitsLoopAndStopsFrameTimer(t *testing.T) {
	scr := newSpyScreen(t, "")
	w := newSurface(scr)

	// Schedule a pending RequestFrame timer before teardown so we verify stop()
	// cancels it cleanly without leaking or firing after exit.
	w.RequestFrame()
	if !w.frame.Load() {
		t.Fatal("RequestFrame did not mark frame pending")
	}

	done := make(chan error, 1)
	go func() {
		err := w.loop(nil)
		scr.Fini()
		done <- err
	}()

	destroyBatch := &driver.MountBatch{Items: []driver.MountItem{{
		Kind:    driver.ItemWindow,
		Payload: &driver.WindowCommand{Action: driver.WindowDestroy},
	}}}
	w.Mount(destroyBatch)
	// Mounting a second WindowDestroy must remain idempotent.
	w.Mount(destroyBatch)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("surface.loop returned error: %v", err)
		}
	case <-time.After(time.Second):
		w.stop()
		t.Fatal("surface.loop did not exit within 1s after WindowDestroy")
	}

	if got := scr.finiCalls.Load(); got != 1 {
		t.Fatalf("screen.Fini() called %d times, want 1", got)
	}
	w.mu.Lock()
	timerLeft := w.frameTimer
	closed := w.closed
	w.mu.Unlock()
	if !closed || timerLeft != nil || w.frame.Load() || w.frameReady.Load() {
		t.Fatalf("frame state not cleared on teardown: closed=%v timer=%v frame=%v frameReady=%v", closed, timerLeft != nil, w.frame.Load(), w.frameReady.Load())
	}

	// RequestFrame after teardown must be a no-op and must not leak a timer.
	w.RequestFrame()
	w.mu.Lock()
	timerAfter := w.frameTimer
	w.mu.Unlock()
	if timerAfter != nil || w.frame.Load() {
		t.Fatalf("RequestFrame after stop scheduled a timer: timer=%v frame=%v", timerAfter != nil, w.frame.Load())
	}
}

func TestSurfaceWindowDestroyBeforeLoopStarts(t *testing.T) {
	scr := newSpyScreen(t, "")
	defer scr.Fini()
	w := newSurface(scr)

	w.Mount(&driver.MountBatch{Items: []driver.MountItem{{
		Kind:    driver.ItemWindow,
		Payload: &driver.WindowCommand{Action: driver.WindowDestroy},
	}}})

	done := make(chan error, 1)
	go func() {
		done <- w.loop(nil)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("surface.loop returned error: %v", err)
		}
	case <-time.After(time.Second):
		w.stop()
		t.Fatal("surface.loop did not exit within 1s when WindowDestroy arrived before loop start")
	}
}

func TestRunScreenRestoresTerminalOnEnginePanic(t *testing.T) {
	t.Run("startup fault", func(t *testing.T) {
		scr := newSpyScreen(t, "")
		errCh := make(chan error, 1)
		done := make(chan error, 1)

		go func() {
			done <- runScreen(scr, func(cx *core.Scope) core.Node {
				return core.Text{Content: "never"}
			}, "test", engine.Options{
				Environment: terminalEnvironment(),
				Thread: func() {
					panic("boom during startup")
				},
				Host: engine.HostOptions{
					OnError: func(err error) {
						select {
						case errCh <- err:
						default:
						}
					},
				},
			}, nil)
		}()

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("runScreen returned error: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("runScreen did not exit within 1s after startup fault")
		}

		if got := scr.finiCalls.Load(); got != 1 {
			t.Fatalf("screen.Fini() called %d times, want 1", got)
		}
		select {
		case err := <-errCh:
			if _, ok := errors.AsType[*core.PanicError](err); !ok {
				t.Fatalf("Host.OnError got %T (%v), want *core.PanicError", err, err)
			}
		case <-time.After(time.Second):
			t.Fatal("Host.OnError did not report startup fault")
		}
	})

	t.Run("render fault", func(t *testing.T) {
		scr := newSpyScreen(t, "")
		errCh := make(chan error, 1)
		done := make(chan error, 1)

		go func() {
			done <- runScreen(scr, func(cx *core.Scope) core.Node {
				panic("boom during render")
			}, "test", engine.Options{
				Environment: terminalEnvironment(),
				Host: engine.HostOptions{
					OnError: func(err error) {
						select {
						case errCh <- err:
						default:
						}
						// Re-panic so the fault escapes core's nested guards into
						// engine.run's recovery boundary, which mounts WindowDestroy.
						panic(err)
					},
				},
			}, nil)
		}()

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("runScreen returned error: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("runScreen did not exit within 1s after render fault")
		}

		if got := scr.finiCalls.Load(); got != 1 {
			t.Fatalf("screen.Fini() called %d times, want 1", got)
		}
		select {
		case err := <-errCh:
			if _, ok := errors.AsType[*core.PanicError](err); !ok {
				t.Fatalf("Host.OnError got %T (%v), want *core.PanicError", err, err)
			}
		case <-time.After(time.Second):
			t.Fatal("Host.OnError did not report render fault")
		}
	})

	t.Run("event handler fault", func(t *testing.T) {
		scr := newSpyScreen(t, "ready")
		errCh := make(chan error, 1)
		done := make(chan error, 1)

		go func() {
			done <- runScreen(scr, func(cx *core.Scope) core.Node {
				// Bind ctrl+c too so the test proves exit comes from
				// WindowDestroy rather than falling back to Ctrl+C.
				cx.OnKey("ctrl+c", func() {})
				cx.OnKey("x", func() {
					panic("boom during event")
				})
				return core.Text{Content: "ready"}
			}, "test", engine.Options{
				Environment: terminalEnvironment(),
				Host: engine.HostOptions{
					OnError: func(err error) {
						select {
						case errCh <- err:
						default:
						}
						panic(err)
					},
				},
			}, nil)
		}()

		select {
		case <-scr.ready:
		case err := <-done:
			t.Fatalf("runScreen exited early before initial render: %v", err)
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for initial render")
		}

		scr.EventQ() <- tcell.NewEventKey(tcell.KeyRune, "x", 0)

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("runScreen returned error: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("runScreen did not exit within 1s after event handler fault")
		}

		if got := scr.finiCalls.Load(); got != 1 {
			t.Fatalf("screen.Fini() called %d times, want 1", got)
		}
		select {
		case err := <-errCh:
			if _, ok := errors.AsType[*core.PanicError](err); !ok {
				t.Fatalf("Host.OnError got %T (%v), want *core.PanicError", err, err)
			}
		case <-time.After(time.Second):
			t.Fatal("Host.OnError did not report event handler fault")
		}
	})
}

// A terminal reports no accent color, so the environment leaves it 0 and apps keep their own.
func TestTerminalEnvironmentHasNoAccent(t *testing.T) {
	if env := terminalEnvironment(); env.AccentColor != 0 {
		t.Fatalf("AccentColor = %#x, want 0", uint32(env.AccentColor))
	}
}

// A terminal's canvases play on its own Braille player.
func TestTerminalEnvironmentCanvasBackend(t *testing.T) {
	if got := terminalEnvironment().CanvasBackend; got != driver.CanvasBackendTerminal {
		t.Fatalf("CanvasBackend = %q, want %q", got, driver.CanvasBackendTerminal)
	}
}

func tcellKeyCtrlC() *tcell.EventKey {
	return tcell.NewEventKey(tcell.KeyCtrlC, "", tcell.ModCtrl)
}

func TestRunScreenWheelListenerTakesNotchBeforeScroll(t *testing.T) {
	scr := newSpyScreen(t, "inside")
	done := make(chan error, 1)
	wheelCh := make(chan core.WheelEvent, 4)

	go func() {
		done <- runScreen(scr, func(cx *core.Scope) core.Node {
			scrolled := core.NewSignal(cx, 0)
			return core.VStack(core.Style{Width: core.Pt(160), Height: core.Pt(80)},
				core.Scroll{
					Style: core.Style{Width: core.Pt(160), Height: core.Pt(32)},
					OnScroll: func(e core.ScrollEvent) {
						if e.Offset.Y > 0 {
							scrolled.Set(int(e.Offset.Y))
						}
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{Width: core.Pt(160), Height: core.Pt(16)},
							OnWheel: func(e core.WheelEvent) bool {
								wheelCh <- e
								return true
							},
							Children: []core.Node{core.Text{Content: "inside"}},
						},
						core.Text{Content: "outside", Style: core.Style{Height: core.Pt(16)}},
						core.Text{Content: "end", Style: core.Style{Height: core.Pt(16)}},
					},
				},
				core.Text{ContentFunc: func() string {
					if scrolled.Get() > 0 {
						return "scrolled"
					}
					return "still"
				}},
			)
		}, "wheel-test", engine.Options{Environment: terminalEnvironment()}, nil)
	}()

	select {
	case <-scr.ready:
	case err := <-done:
		t.Fatalf("runScreen exited early: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial render")
	}

	// Wheel down over row 0 ("inside") with Alt: OnWheel consumes it.
	scr.EventQ() <- tcell.NewEventMouse(2, 0, tcell.WheelDown, tcell.ModAlt)
	select {
	case ev := <-wheelCh:
		if ev.Delta != (core.Point{Y: -48}) || !ev.Modifiers.Alt {
			t.Fatalf("wheel event = %+v, want Delta {0,-48} Alt=true", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for OnWheel")
	}

	// Exit cleanly via bare Ctrl+C.
	scr.EventQ() <- tcellKeyCtrlC()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runScreen returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runScreen did not exit on Ctrl+C")
	}
}

type runNativeLabel struct {
	cx     *driver.NativeContext
	text   string
	closed chan struct{}
}

func (l *runNativeLabel) View() any { return l }
func (l *runNativeLabel) SetProp(name string, value any) {
	if name == "text" {
		if s, ok := value.(string); ok {
			l.text = s
		}
	}
}
func (l *runNativeLabel) Command(name string, args any) {
	if name == "hello" {
		l.cx.Emit("ack", args)
	}
}
func (l *runNativeLabel) Close() { close(l.closed) }
func (l *runNativeLabel) Render(g *driver.TerminalGrid) {
	g.Write(0, 0, l.text, driver.TerminalCell{Bold: true})
}

func TestRunScreenRendersRegisteredNativeComponent(t *testing.T) {
	scr := newSpyScreen(t, "TerminalNative")
	done := make(chan error, 1)
	closed := make(chan struct{})
	eventCh := make(chan string, 1)

	components := driver.NativeComponents{
		"example.label": func(cx *driver.NativeContext) driver.NativeComponent {
			return &runNativeLabel{cx: cx, closed: closed}
		},
	}

	go func() {
		done <- runScreenWithComponents(scr, func(cx *core.Scope) core.Node {
			ref := &core.Ref{}
			cx.Effect(func() {
				ref.Command("hello", "world")
			})
			return core.VStack(core.Style{Width: core.Pct(100), Height: core.Pct(100)},
				core.Native{
					Component: "example.label",
					Ref:       ref,
					Props:     map[string]any{"text": "TerminalNative"},
					Style:     core.Style{Width: core.Pt(160), Height: core.Pt(16)},
					OnEvent: func(name string, data any) {
						select {
						case eventCh <- name + ":" + data.(string):
						default:
						}
					},
				},
			)
		}, "native-test", components, engine.Options{Environment: terminalEnvironment()}, nil)
	}()

	select {
	case <-scr.ready:
	case err := <-done:
		t.Fatalf("runScreen exited before rendering native component: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for TerminalNative on screen")
	}

	select {
	case got := <-eventCh:
		if got != "ack:world" {
			t.Fatalf("native event = %q, want ack:world", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for native command event")
	}

	scr.EventQ() <- tcellKeyCtrlC()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runScreen returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runScreen did not exit on Ctrl+C")
	}
	select {
	case <-closed:
	default:
		t.Fatal("native component Close was not called on teardown")
	}
}

func TestRunScreenBareCtrlCCopiesSelectionBeforeAppShortcut(t *testing.T) {
	scr := newSpyScreen(t, "interrupts:0")
	done := make(chan error, 1)
	interruptCh := make(chan int, 8)
	copiedCh := make(chan string, 4)

	go func() {
		done <- runScreen(scr, func(cx *core.Scope) core.Node {
			interrupts := core.NewSignal(cx, 0)
			val := core.NewSignal(cx, "hello")
			cx.OnKeyWith("ctrl+c", core.KeyOptions{When: core.KeyAlways}, func() {
				next := interrupts.Get() + 1
				interrupts.Set(next)
				interruptCh <- next
			})
			cx.OnKeyWith("ctrl+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
			cx.OnKeyWith("ctrl+r", core.KeyOptions{When: core.KeyAlways}, func() {
				cx.ReadClipboard(func(s string) {
					copiedCh <- s
				})
			})
			return core.VStack(core.Style{Width: core.Pt(160), Height: core.Pt(64)},
				core.Text{ContentFunc: func() string {
					if interrupts.Get() == 0 {
						return "interrupts:0"
					}
					return "interrupts:1+"
				}},
				core.Input{
					Value:     val.Get,
					OnChange:  val.Set,
					AutoFocus: true,
					Style:     core.Style{Width: core.Pt(160), Height: core.Pt(16)},
				},
			)
		}, "ctrlc-test", engine.Options{Environment: terminalEnvironment()}, nil)
	}()

	select {
	case <-scr.ready:
	case err := <-done:
		t.Fatalf("runScreen exited early: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial render")
	}

	// 1. Collapsed selection in auto-focused Input: bare Ctrl+C fires app interrupt binding.
	scr.EventQ() <- tcellKeyCtrlC()
	select {
	case n := <-interruptCh:
		if n != 1 {
			t.Fatalf("first interrupt = %d, want 1", n)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first ctrl+c interrupt")
	}

	// 2. Select all (Ctrl+A), then bare Ctrl+C copies selection instead of firing interrupt.
	scr.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlA, "", tcell.ModCtrl)
	scr.EventQ() <- tcellKeyCtrlC()
	scr.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlR, "", tcell.ModCtrl)
	select {
	case got := <-copiedCh:
		if got != "hello" {
			t.Fatalf("copied clipboard = %q, want hello", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out reading clipboard after bare Ctrl+C")
	}
	select {
	case n := <-interruptCh:
		t.Fatalf("bare Ctrl+C with active selection fired interrupt %d", n)
	default:
	}

	// 3. Collapse selection (Right), then bare Ctrl+C reaches interrupt binding again.
	scr.EventQ() <- tcell.NewEventKey(tcell.KeyRight, "", 0)
	scr.EventQ() <- tcellKeyCtrlC()
	select {
	case n := <-interruptCh:
		if n != 2 {
			t.Fatalf("second interrupt = %d, want 2", n)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for second ctrl+c interrupt")
	}

	scr.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlQ, "", tcell.ModCtrl)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runScreen returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runScreen did not quit on Ctrl+Q")
	}
}
