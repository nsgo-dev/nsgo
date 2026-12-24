//go:build linux && !android

package linux

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// xtest types and clicks with the X server's XTest extension, so GDK, GTK's editors and their input method context hear real events, which a test host's do not reach.
type xtest struct {
	t                *testing.T
	w                *window
	dpy              uintptr
	key              func(dpy uintptr, keycode uint32, down int32, delay uint) int32
	button           func(dpy uintptr, button uint32, down int32, delay uint) int32
	motion           func(dpy uintptr, screen, x, y int32, delay uint) int32
	sync             func(dpy uintptr, discard int32) int32
	keycode          func(dpy uintptr, sym uint) uint8
	originX, originY int32
	scale            float64 // device pixels a point
	translate        func(dpy, src, dst uintptr, x, y int32, dx, dy *int32, child *uintptr) int32
	setFocus         func(dpy, w uintptr, revert int32, time uint) int32
	root             func(dpy uintptr) uintptr
	gdkX11SurfaceXID func(uintptr) uintptr
}

func newXTest(t *testing.T, w *window) *xtest {
	t.Helper()
	canSend := false
	w.onLoop(t, func() { canSend = w.canSendWebInput() })
	if !canSend {
		t.Skip("needs an X display with XTest")
	}
	lib, err := purego.Dlopen("libXtst.so.6", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("needs libXtst")
	}
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("needs libX11")
	}
	x := &xtest{t: t, w: w}
	var open func(*byte) uintptr
	purego.RegisterLibFunc(&open, x11, "XOpenDisplay")
	purego.RegisterLibFunc(&x.sync, x11, "XSync")
	purego.RegisterLibFunc(&x.keycode, x11, "XKeysymToKeycode")
	purego.RegisterLibFunc(&x.translate, x11, "XTranslateCoordinates")
	purego.RegisterLibFunc(&x.setFocus, x11, "XSetInputFocus")
	purego.RegisterLibFunc(&x.root, x11, "XDefaultRootWindow")
	purego.RegisterLibFunc(&x.key, lib, "XTestFakeKeyEvent")
	purego.RegisterLibFunc(&x.button, lib, "XTestFakeButtonEvent")
	purego.RegisterLibFunc(&x.motion, lib, "XTestFakeMotionEvent")
	purego.RegisterLibFunc(&x.gdkX11SurfaceXID, gtkLib, "gdk_x11_surface_get_xid")
	if x.dpy = open(nil); x.dpy == 0 {
		t.Skip("needs an X display")
	}
	var queryPointer func(dpy, w uintptr, root, child *uintptr, rootX, rootY, winX, winY *int32, mask *uint32) int32
	purego.RegisterLibFunc(&queryPointer, x11, "XQueryPointer")
	var root, under uintptr
	var pointerX, pointerY, winX, winY int32
	var mask uint32
	if queryPointer(x.dpy, x.root(x.dpy), &root, &under, &pointerX, &pointerY, &winX, &winY, &mask) != 0 {
		// A pointer left over the window would move in the next test's, which opens at the same place.
		t.Cleanup(func() {
			x.motion(x.dpy, -1, pointerX, pointerY, 0)
			x.sync(x.dpy, 0)
		})
	}
	var xid uintptr
	waitFrameCondition(t, "the window is mapped", func() bool {
		ok := false
		w.onLoop(t, func() {
			s := gtkNativeGetSurface(w.win)
			if s != 0 && gtkWidgetGetWidth(w.surface) > 0 {
				xid = x.gdkX11SurfaceXID(s)
				ok = xid != 0
			}
		})
		return ok
	})
	// Asked again until the window has it, as the server ignores it for a window it does not show yet.
	for deadline := time.Now().Add(5 * time.Second); !x.active(); {
		if time.Now().After(deadline) {
			t.Skip("another window keeps the keyboard")
		}
		x.setFocus(x.dpy, xid, 2, 0)
		x.settle()
	}
	var child uintptr
	x.translate(x.dpy, xid, x.root(x.dpy), 0, 0, &x.originX, &x.originY, &child)
	var sx, sy float64
	var out graphenePoint
	w.onLoop(t, func() {
		gtkNativeGetSurfaceTransform(w.win, &sx, &sy)
		gtkWidgetComputePoint(w.surface, w.win, &graphenePoint{}, &out)
	})
	w.onLoop(t, func() { x.scale = float64(gtkWidgetGetScaleFactor(w.surface)) })
	x.originX += int32((sx + float64(out.x)) * x.scale)
	x.originY += int32((sy + float64(out.y)) * x.scale)
	return x
}

// active reports whether the window has the keyboard, which another test's window on the same display may take.
func (x *xtest) active() (active bool) {
	x.w.onLoop(x.t, func() { active = windowActive(x.w.win) })
	return active
}

// settle waits until the window has handled what was sent: the server has once XSync returns, and posted tasks run after the events waiting.
func (x *xtest) settle() {
	x.sync(x.dpy, 0)
	for range 2 {
		done := make(chan struct{})
		if !x.w.post(func() { close(done) }) {
			return
		}
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			x.t.Fatal("the window does not answer")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// press types one key with the modifiers held.
func (x *xtest) press(sym uint, mods ...uint) {
	for _, m := range mods {
		x.key(x.dpy, uint32(x.keycode(x.dpy, m)), 1, 0)
	}
	code := uint32(x.keycode(x.dpy, sym))
	x.key(x.dpy, code, 1, 0)
	x.key(x.dpy, code, 0, 0)
	for _, m := range mods {
		x.key(x.dpy, uint32(x.keycode(x.dpy, m)), 0, 0)
	}
	x.settle()
}

func (x *xtest) typeText(s string) {
	for _, r := range s {
		x.press(uint(r))
	}
}

func (x *xtest) move(px, py int) {
	x.motion(x.dpy, -1, x.originX+int32(float64(px)*x.scale), x.originY+int32(float64(py)*x.scale), 0)
	x.settle()
}

func (x *xtest) down(b uint32) { x.button(x.dpy, b, 1, 0); x.settle() }
func (x *xtest) up(b uint32)   { x.button(x.dpy, b, 0, 0); x.settle() }
func (x *xtest) click(px, py, n int) {
	x.move(px, py)
	for range n {
		x.button(x.dpy, 1, 1, 0)
		x.button(x.dpy, 1, 0, 0)
	}
	x.settle()
}

const (
	xkShift, xkControl            = 0xffe1, 0xffe3
	xkBack, xkEsc, xkRet, xkTab   = 0xff08, 0xff1b, 0xff0d, 0xff09
	xkDel, xkLeft, xkRight, xkEnd = 0xffff, 0xff51, 0xff53, 0xff57
	xkHome                        = 0xff50
)

// eventLog is what the inputs reported.
type eventLog struct {
	mu  sync.Mutex
	all []string
}

func (l *eventLog) add(format string, args ...any) {
	l.mu.Lock()
	l.all = append(l.all, fmt.Sprintf(format, args...))
	l.mu.Unlock()
}

// take returns what was reported since the last take, once it is want or stays something else.
func (l *eventLog) take(want string) string {
	for deadline := time.Now().Add(3 * time.Second); want != "" && want != "-" && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		l.mu.Lock()
		done := strings.Join(l.all, " ") == want
		l.mu.Unlock()
		if done {
			break
		}
	}
	// What comes too much comes soon.
	time.Sleep(80 * time.Millisecond)
	l.mu.Lock()
	defer l.mu.Unlock()
	s := strings.Join(l.all, " ")
	l.all = nil
	return s
}

// loggedInput has in report its events to l as name.
func loggedInput(l *eventLog, name string, in core.Input) core.Input {
	in.TestID = name
	if in.OnChange == nil {
		in.OnChange = func(s string) { l.add("%s:change(%q)", name, s) }
	}
	in.OnSubmit = func(s string) { l.add("%s:submit(%q)", name, s) }
	in.OnFocus = func() { l.add("%s:focus", name) }
	in.OnBlur = func() { l.add("%s:blur", name) }
	in.OnSelectionChange = func(r core.TextRange) { l.add("%s:sel(%d-%d)", name, r.Start, r.End) }
	in.OnKeyPress = func(k string) { l.add("%s:key(%q)", name, k) }
	in.OnCompositionChange = func(c core.Composition) { l.add("%s:comp(%v,%q)", name, c.Composing, c.Text) }
	in.OnPaste = func(p core.PasteEvent) { l.add("%s:paste(%q)", name, p.Text) }
	if in.Style.Height == (core.Length{}) {
		in.Style.Height = driver.Pt(30)
	}
	in.Style.Width, in.Style.FontSize = driver.Pt(300), 16
	return in
}

// inputWindow opens a window with app's views down it and a real keyboard and pointer in it.
func inputWindow(t *testing.T, title string, app func(cx *core.Scope) []core.Node) (*window, *xtest) {
	t.Helper()
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		cx.SetTitle(title)
		return core.View{Style: core.Style{Width: driver.Pt(340), Height: driver.Pt(300), Background: driver.RGB(0xffffff)}, Children: app(cx)}
	}, Options{Title: title, Width: 340, Height: 300})
	waitForTitle(t, w, title)
	return w, newXTest(t, w)
}

// textStep is something the user or the app does and what the inputs report for it, "-" for anything.
type textStep struct {
	name string
	do   func(w *window, x *xtest)
	want string
}

// runTextSteps runs steps on the inputs app mounts and compares what each reported.
func runTextSteps(t *testing.T, title string, app func(l *eventLog, cx *core.Scope) []core.Node, steps ...textStep) {
	t.Helper()
	l := &eventLog{}
	w, x := inputWindow(t, title, func(cx *core.Scope) []core.Node { return app(l, cx) })
	for _, s := range steps {
		s.do(w, x)
		x.settle()
		if got := l.take(s.want); s.want != "-" && got != s.want {
			if !x.active() {
				t.Skip("another window took the keyboard")
			}
			t.Errorf("%s reported\n  %s\nwant\n  %s", s.name, got, s.want)
		}
	}
}

func clicks(px, py, n int) func(*window, *xtest) {
	return func(_ *window, x *xtest) { x.click(px, py, n) }
}

func types(s string) func(*window, *xtest) { return func(_ *window, x *xtest) { x.typeText(s) } }

func presses(sym uint, mods ...uint) func(*window, *xtest) {
	return func(_ *window, x *xtest) { x.press(sym, mods...) }
}

// clipboardThenPaste puts text on the clipboard and pastes it with Ctrl+V.
func clipboardThenPaste(text string) func(*window, *xtest) {
	return func(w *window, x *xtest) {
		w.onLoop(x.t, func() { w.setClipboard(text) })
		x.press('v', xkControl)
	}
}
