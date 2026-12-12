//go:build windows && nsgotest

package windows

import (
	"errors"
	"os"
	"runtime"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// The test host: nsgo test -target windows runs each test in a window of
// its own. The mouse is the window's own messages, posted as the system
// posts them; keys go in at the backend's key entry points, with the
// thread's keyboard state holding the modifiers, as GetKeyState reads
// them.

// TestHost returns the Windows test host. internal/backend registers it so
// packages that import windows through nsgotest for windowless rendering stay
// headless unless they also link github.com/nsgo-dev/nsgo.
func TestHost() testhost.Host { return host{} }

type host struct{}

// Main runs the tests here: each window runs its message loop on a
// thread of its own.
func (host) Main(run func() int) { os.Exit(run()) }

func (host) OpensWindows(app bool) bool { return app }

func (host) Open(app func(cx *core.Scope) core.Node, o testhost.Options) (testhost.Surface, error) {
	test := &testOpen{options: o, ready: make(chan *window, 1), windows: map[uint32]*window{}}
	ended := make(chan struct{})
	var opened *window
	if o.Cleanup != nil {
		// Registered before Run registers the engine's teardown, so it runs after the engine has stopped.
		o.Cleanup(func() { closeTestApp(opened, ended) })
	}
	go func() {
		defer close(ended)
		runtime.LockOSThread()
		Run(app, Options{Title: "NSGo test", Width: o.Size.Width, Height: o.Size.Height, Hidden: o.Windows, test: test})
	}()
	select {
	case w := <-test.ready:
		opened = w
		return &testSurface{w: w, test: test}, nil
	case <-time.After(20 * time.Second):
		return nil, errors.New("the window did not open")
	}
}

// closeTestApp destroys the windows of a test's app, its root and with it every window the app opened, and waits for its thread to end. Each app runs on a thread of its own, but the graphics devices (mainGfx, with its single-threaded Direct2D factory and the device context every frame draws with) and the window registry belong to one thread at a time: an earlier test's window left showing would paint with them from its thread while the next test's windows paint from theirs, which corrupts the heap.
func closeTestApp(w *window, ended <-chan struct{}) {
	if w != nil {
		select {
		case <-w.closed:
		default:
			w.post(func() {
				if hwnd := w.hwnd; !w.destroyed && hwnd != 0 {
					w.destroying = true
					destroyWindowFn(hwnd)
					if !w.destroyed {
						w.onDestroy(hwnd)
					}
				}
			})
		}
	}
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
	}
}

// Several implements testhost.Host: a desktop shows several windows.
func (host) Several() bool { return true }
