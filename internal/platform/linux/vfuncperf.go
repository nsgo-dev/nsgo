//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/logging"
)

// vfuncPerf counts what GTK's size_allocate and snapshot vfuncs of every
// NsgoView cost a frame in Go and in purego's crossing into it, for
// performance.md's Linux readings. It is off unless NSGO_GTK_VFUNC_PERF is
// set where the performance monitor runs (-fps), which then logs a line of
// it with each of the monitor's updates, which nsgo test -fps shows; tests set
// vfuncObserver themselves. GTK
// calls the vfuncs on its main thread, which is the only one touching it.
type vfuncPerf struct {
	// dispatch is the cost of one crossing from C into a no-op Go
	// callback with size_allocate's signature, beyond a C callback's.
	dispatch time.Duration
	frames   int
	// allocs and snaps count the callbacks; allocGo and snapGo are the time
	// inside their Go bodies, less the callbacks nested in them and those
	// callbacks' crossings.
	allocs, snaps   int
	allocGo, snapGo time.Duration
	// frameTime is the main thread's time from the frame clock's layout
	// signal, or a paint-only frame's first callback, to after-paint,
	// summed over frames.
	frameTime  time.Duration
	frameStart time.Time
	// nested holds, for each open callback, the time its nested callbacks
	// took, crossings included.
	nested []time.Duration
}

// vfuncObserver is the process's observer, nil when nothing measures.
var vfuncObserver *vfuncPerf

func (p *vfuncPerf) enter() time.Time {
	p.nested = append(p.nested, 0)
	now := time.Now()
	if p.frameStart.IsZero() {
		p.frameStart = now
	}
	return now
}

func (p *vfuncPerf) exit(start time.Time, snapshot bool) {
	d := time.Since(start)
	n := len(p.nested) - 1
	self := d - p.nested[n]
	p.nested = p.nested[:n]
	if n > 0 {
		p.nested[n-1] += d + p.dispatch
	}
	if snapshot {
		p.snaps++
		p.snapGo += self
	} else {
		p.allocs++
		p.allocGo += self
	}
}

// beginFrame starts a frame at the frame clock's layout signal. A frame
// that only paints emits none, so its first callback starts it instead.
func (p *vfuncPerf) beginFrame() {
	if p.frameStart.IsZero() {
		p.frameStart = time.Now()
	}
}

func (p *vfuncPerf) endFrame() {
	if !p.frameStart.IsZero() {
		p.frameTime += time.Since(p.frameStart)
		p.frames++
		p.frameStart = time.Time{}
	}
}

// reading reports the readings since the last, a frame's average, and
// starts the next.
func (p *vfuncPerf) reading() string {
	frames := max(p.frames, 1)
	ms := func(d time.Duration) float64 { return float64(d) / float64(frames) / 1e6 }
	calls := p.allocs + p.snaps
	dispatch := time.Duration(calls) * p.dispatch
	share := 0.0
	if p.frameTime > 0 {
		share = 100 * float64(dispatch) / float64(p.frameTime)
	}
	s := fmt.Sprintf("gtk vfuncs: %d frames, main thread %.2f ms a frame; size_allocate %.1f a frame, Go %.3f ms; "+
		"snapshot %.1f a frame, Go %.3f ms; dispatch %.0f ns a call, %.3f ms a frame (%.1f%%)",
		p.frames, ms(p.frameTime), float64(p.allocs)/float64(frames), ms(p.allocGo),
		float64(p.snaps)/float64(frames), ms(p.snapGo), float64(p.dispatch), ms(dispatch), share)
	*p = vfuncPerf{dispatch: p.dispatch, frameStart: p.frameStart, nested: p.nested}
	return s
}

// startVfuncPerf measures when NSGO_GTK_VFUNC_PERF asks to, from the
// performance monitor's start.
func startVfuncPerf() {
	if os.Getenv("NSGO_GTK_VFUNC_PERF") == "" || vfuncObserver != nil {
		return
	}
	vfuncObserver = &vfuncPerf{dispatch: measureDispatch()}
}

// logVfuncPerf writes the observer's reading, with each of the monitor's.
func logVfuncPerf() {
	if vfuncObserver != nil {
		logging.Infof("nsgo: perf %s", vfuncObserver.reading())
	}
}

var (
	gPtrArraySizedNew func(n uint32) uintptr
	gPtrArraySetSize  func(array uintptr, n int32)
	gPtrArrayForeach  func(array, fn, data uintptr)
	gPtrArrayUnref    func(array uintptr)
	cbVfuncNoop       uintptr
)

// vfuncNoop has size_allocate's signature, so purego's dispatch converts
// as many arguments as the vfunc's.
func vfuncNoop(widget uintptr, width, height, baseline int32) {}

// measureDispatch times GLib calling a no-op Go callback once for each of a
// large array's elements against its calling g_free(NULL), a C no-op, and
// reports the difference a call, the fastest of three rounds.
func measureDispatch() time.Duration {
	if gPtrArrayForeach == nil {
		purego.RegisterLibFunc(&gPtrArraySizedNew, glibLib, "g_ptr_array_sized_new")
		purego.RegisterLibFunc(&gPtrArraySetSize, glibLib, "g_ptr_array_set_size")
		purego.RegisterLibFunc(&gPtrArrayForeach, glibLib, "g_ptr_array_foreach")
		purego.RegisterLibFunc(&gPtrArrayUnref, glibLib, "g_ptr_array_unref")
		cbVfuncNoop = newCallback(vfuncNoop)
	}
	gFree, err := purego.Dlsym(glibLib, "g_free")
	if err != nil {
		return 0
	}
	const n = 100_000
	array := gPtrArraySizedNew(n)
	gPtrArraySetSize(array, n)
	defer gPtrArrayUnref(array)
	timed := func(fn uintptr) time.Duration {
		start := time.Now()
		gPtrArrayForeach(array, fn, 0)
		return time.Since(start)
	}
	best := time.Duration(-1)
	for range 3 {
		if d := timed(cbVfuncNoop) - timed(gFree); best < 0 || d < best {
			best = d
		}
	}
	return max(best/n, 0)
}
