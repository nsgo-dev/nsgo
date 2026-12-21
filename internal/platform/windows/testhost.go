//go:build windows && nsgotest

package windows

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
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

// Main runs the tests here. The apps they open all run on one thread of their own (testThread), as the backend's windows share its state: the window registry, the graphics devices and what is made on them.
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
	onTestThread(func() {
		w, end := startRun(app, Options{Title: "NSGo test", Width: o.Size.Width, Height: o.Size.Height, Hidden: o.Windows, test: test})
		if w == nil {
			end()
			close(ended)
			return
		}
		testThread.apps = append(testThread.apps, testApp{w: w, end: end, ended: ended})
	})
	select {
	case w := <-test.ready:
		opened = w
		return &testSurface{w: w, test: test}, nil
	case <-time.After(20 * time.Second):
		return nil, errors.New("the window did not open")
	}
}

// testThread is the thread the test host's apps run on, as one app's windows do in Run: every app a test opens, a second beside the first too, shares it. The backend keeps its windows, the graphics devices (mainGfx: a single-threaded Direct2D factory and the device context every frame draws with) and what is made on them in package state that one thread owns; two apps on threads of their own painted with them at once and corrupted the heap.
var testThread struct {
	start sync.Once
	// wake is a message-only window that wakes the thread's loop for tasks.
	wake  uintptr
	mu    sync.Mutex
	tasks []func()
	// apps are the apps running on the thread, on the thread.
	apps []testApp
}

// testApp is an app running on testThread: its root window, what ends it (startRun's end), and ended, closed once it has.
type testApp struct {
	w     *window
	end   func()
	ended chan struct{}
}

// onTestThread runs fn on testThread, starting the thread the first time.
func onTestThread(fn func()) {
	testThread.start.Do(func() {
		started := make(chan struct{})
		go func() {
			runtime.LockOSThread()
			instance, className := registerClass()
			const hwndMessage = ^uintptr(2) // HWND_MESSAGE (-3)
			testThread.wake, _ = ffi.CreateWindowExW(0, className, nil, 0, 0, 0, 0, 0, hwndMessage, 0, instance, 0)
			close(started)
			serveTestThread()
		}()
		<-started
	})
	testThread.mu.Lock()
	wake := len(testThread.tasks) == 0
	testThread.tasks = append(testThread.tasks, fn)
	testThread.mu.Unlock()
	if wake {
		ffi.PostMessageW(testThread.wake, wmRun, 0, 0)
	}
}

// serveTestThread serves the messages of every app on testThread, as serveMessages does one app's. An app whose root window is destroyed posts WM_QUIT (onDestroy), which here ends that app alone. The wake window, which wndProc does not know, takes the thread's tasks; they also run after each message, as a modal loop, such as a menu's, hands the wake to the window procedure, which drops it.
func serveTestThread() {
	var m msg
	serveLoop(func() bool {
		r := ffi.GetMessageW(unsafe.Pointer(&m), 0, 0, 0)
		switch {
		case int32(r) <= 0:
			endTestApps()
		case m.Hwnd == testThread.wake && m.Message == wmRun:
		default:
			serveMessage(&m, func(*window) bool { return true })
		}
		runTestThreadTasks()
		return true
	})
}

func runTestThreadTasks() {
	testThread.mu.Lock()
	tasks := testThread.tasks
	testThread.tasks = nil
	testThread.mu.Unlock()
	for _, fn := range tasks {
		fn()
	}
}

// endTestApps ends the apps whose root window is gone, as Run does once its loop ends.
func endTestApps() {
	live := testThread.apps[:0]
	for _, a := range testThread.apps {
		if !a.w.destroyed {
			live = append(live, a)
			continue
		}
		a.w.endMessages()
		a.end()
		close(a.ended)
	}
	clear(testThread.apps[len(live):])
	testThread.apps = live
}

// closeTestApp destroys the windows of a test's app, its root and with it every window the app opened, and waits for the app to end, so no window of a finished test stays behind the next test's.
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
