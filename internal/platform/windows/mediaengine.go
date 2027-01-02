//go:build windows

package windows

import (
	"math"
	"runtime"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/videoplay"
)

// mediaEngine is an IMFMediaEngine whose calls all run on an OS thread of its own in COM's multithreaded apartment, never on the window's thread (#4862).
//
// The engine is free-threaded, but what it calls is not: its network source queries Windows.Networking.Connectivity, whose objects live in the multithreaded apartment, so a call made on the window's single-threaded apartment is marshaled, and COM pumps the window's messages while it waits. The window procedure that runs then enters the engine, Direct3D or Direct2D again while the outer call and Media Foundation's work queues hold their locks, and the app deadlocks for good. On a thread of the multithreaded apartment the query is a direct call and nothing is pumped.
//
// The window's thread waits for each call at most mediaCallWait. An engine that has not answered by then is stuck: the call reports failure, every later call fails at once without reaching it, and stuck runs once so its owner drops it; a stuck engine costs one player, never the window. Shutdown and Release run on the engine's thread without being waited for, and end it.
type mediaEngine struct {
	obj  *comObject // IMFMediaEngine, used only on the engine's thread
	jobs chan func()
	done chan struct{}
	// wait bounds each call; mediaCallWait outside tests.
	wait time.Duration
	// stuck is set once a call outlived wait; onStuck then runs, once, on the window's thread.
	stuck   bool
	onStuck func()
}

// mediaCallWait is how long the window's thread waits for one call of a media engine before it gives the engine up.
const mediaCallWait = 2 * time.Second

// mediaEngineHung is what a call of a stuck engine returns: E_FAIL, which is also nonzero for the engine's BOOL getters.
const mediaEngineHung = uintptr(0x80004005)

// startMediaThread starts the thread an engine runs on, in the multithreaded apartment.
func startMediaThread(wait time.Duration) (*mediaEngine, error) {
	e := &mediaEngine{jobs: make(chan func()), done: make(chan struct{}, 1), wait: wait}
	// A thread Go reuses may still be in another apartment, left by code that unlocked it; such a thread ends with its goroutine, and the next try gets another.
	var err error
	for range 4 {
		started := make(chan error, 1)
		go e.run(started)
		if err = <-started; err == nil {
			return e, nil
		}
	}
	return nil, err
}

// run runs the engine's calls on the goroutine's thread, which it keeps locked so the thread ends with it.
func (e *mediaEngine) run(started chan<- error) {
	runtime.LockOSThread()
	const coinitMultithreaded = 0
	if hr, _, _ := coInitializeEx.Call(0, coinitMultithreaded); failed(hr) {
		started <- hresultError("cannot start the media engine's thread", hr)
		return
	}
	defer coUninitialize.Call()
	started <- nil
	for job := range e.jobs {
		job()
	}
}

// newMediaEngineOn makes an engine with flags and attributes on a thread of its own.
func newMediaEngineOn(flags uintptr, attributes *comObject, wait time.Duration) (*mediaEngine, error) {
	e, err := startMediaThread(wait)
	if err != nil {
		return nil, err
	}
	var obj *comObject
	// The thread may outlive a timed-out wait, so it holds the attributes itself.
	attributes.addRef()
	if !e.do(func(*comObject) { obj, err = createMediaEngine(flags, attributes); attributes.release() }) {
		e.close()
		return nil, hresultError("the media engine did not start", mediaEngineHung)
	}
	if err != nil {
		e.close()
		return nil, err
	}
	e.obj = obj
	return e, nil
}

// do runs fn with the engine on its thread and waits for it, at most e.wait. It reports false, without running fn, for a stuck engine, and false when fn did not finish in time: then the engine is stuck, and fn's results must not be read. fn must hold whatever it hands the engine, as it may run after do returns.
func (e *mediaEngine) do(fn func(engine *comObject)) bool {
	if e == nil || e.stuck {
		return false
	}
	timer := time.NewTimer(e.wait)
	defer timer.Stop()
	obj := e.obj
	job := func() {
		fn(obj)
		e.done <- struct{}{}
	}
	select {
	case e.jobs <- job:
	case <-timer.C:
		e.giveUp()
		return false
	}
	select {
	case <-e.done:
		return true
	case <-timer.C:
		e.giveUp()
		return false
	}
}

func (e *mediaEngine) giveUp() {
	e.stuck = true
	if e.onStuck != nil {
		e.onStuck()
	}
}

// call calls method with plain values, never Go pointers, as the call may outlive the wait.
func (e *mediaEngine) call(method int, args ...uintptr) uintptr {
	r := mediaEngineHung
	if !e.do(func(o *comObject) { r = o.call(method, args...) }) {
		return mediaEngineHung
	}
	return r
}

func (e *mediaEngine) callDouble(method int, v float64) uintptr {
	r := mediaEngineHung
	if !e.do(func(o *comObject) { r = o.callDouble(method, v) }) {
		return mediaEngineHung
	}
	return r
}

// getDouble returns NaN for a stuck engine, which finite reads as unknown.
func (e *mediaEngine) getDouble(method int) float64 {
	var r float64
	if !e.do(func(o *comObject) { r = o.getDouble(method) }) {
		return math.NaN()
	}
	return r
}

// isTrue reports whether a BOOL getter returned TRUE; a stuck engine's is false.
func (e *mediaEngine) isTrue(method int) bool {
	r := e.call(method)
	return r != mediaEngineHung && uint32(r) != 0
}

// nativeSize returns the video's size in pixels, zero while unknown.
func (e *mediaEngine) nativeSize() (width, height uint32) {
	var w, h uint32
	if !e.do(func(o *comObject) {
		o.call(meGetNativeVideoSize, uintptr(unsafe.Pointer(&w)), uintptr(unsafe.Pointer(&h)))
	}) {
		return 0, 0
	}
	return w, h
}

// bufferedSnapshot reads the engine's current buffered time ranges, position
// and duration on the media thread.
func (e *mediaEngine) bufferedSnapshot() (ranges []videoplay.TimeRange, pos, dur time.Duration, ok bool) {
	ok = e.do(func(o *comObject) {
		pos = seconds(finite(o.getDouble(meGetCurrentTime)))
		dur = seconds(finite(o.getDouble(meGetDuration)))
		var tr *comObject
		if failed(o.call(meGetBuffered, uintptr(unsafe.Pointer(&tr)))) || tr == nil {
			return
		}
		defer tr.release()
		n := uint32(tr.call(trGetLength))
		if n == 0 {
			return
		}
		ranges = make([]videoplay.TimeRange, 0, n)
		for i := range n {
			var start, end float64
			if failed(tr.call(trGetStart, uintptr(i), uintptr(unsafe.Pointer(&start)))) ||
				failed(tr.call(trGetEnd, uintptr(i), uintptr(unsafe.Pointer(&end)))) {
				continue
			}
			if r, valid := videoplay.SecondsRange(start, end); valid {
				ranges = append(ranges, r)
			}
		}
	})
	return ranges, pos, dur, ok
}

// streamTick reports whether the engine has a new frame (OnVideoStreamTick returned S_OK).
func (e *mediaEngine) streamTick() bool {
	var hr uintptr
	if !e.do(func(o *comObject) {
		var pts int64
		hr = o.call(meOnVideoStreamTick, uintptr(unsafe.Pointer(&pts)))
	}) {
		return false
	}
	return uint32(hr) == 0
}

// close pauses and shuts the engine down, releases it and ends its thread, without waiting: a network source may take its time to shut down, and a stuck engine never does.
func (e *mediaEngine) close() {
	if e == nil {
		return
	}
	obj := e.obj
	e.obj = nil
	last := func() {
		if obj != nil {
			obj.call(mePause)
			obj.call(meShutdown)
			obj.release()
		}
	}
	if !e.stuck {
		select {
		case e.jobs <- last:
			close(e.jobs)
			return
		default:
		}
	}
	// The thread is busy with a call that timed out: hand it the last job when it is free.
	go func() {
		e.jobs <- last
		close(e.jobs)
	}()
}
