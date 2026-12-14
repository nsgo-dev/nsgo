package linux

import (
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Tuning for coalesced glibc malloc_trim(0) scheduling after destroy batches.
//
// A short quiet delay lets GTK paint the post-destroy frame (releasing the
// previous frame's render nodes) and lets asynchronous teardown (such as
// base/terminal's PTY reader exit and libghostty-vt Free) complete while
// coalescing bursts of tab, panel or window closes into a single trim.
//
// Max-wait bounds deferral under continuous churn so arenas are still trimmed,
// and cooldown caps trim frequency so steady-state churn never stalls frames.
const (
	heapTrimThreshold = 16
	heapTrimQuiet     = 500 * time.Millisecond
	heapTrimMaxWait   = 2 * time.Second
	heapTrimCooldown  = 2 * time.Second
)

// viewDestroyWeight returns the heap-trimming weight contributed by deleting a
// view of kind. Views backed by large C allocations (canvases, web views,
// videos, shaders, GPU surfaces, images, native widgets and modals) immediately
// qualify a destroy batch; lightweight views accumulate until heapTrimThreshold
// so isolated widget churn stays off the trim path.
func viewDestroyWeight(kind driver.ViewKind) int {
	switch kind {
	case driver.KindCanvas,
		driver.KindWeb,
		driver.KindVideo,
		driver.KindNative,
		driver.KindShader,
		driver.KindGPU,
		driver.KindImage,
		driver.KindModal:
		return heapTrimThreshold
	default:
		return 1
	}
}

type heapTrimTimer interface {
	Stop() bool
}

type realHeapTrimTimer struct {
	t *time.Timer
}

func (r realHeapTrimTimer) Stop() bool { return r.t.Stop() }

// heapTrimmer coalesces and rate-limits C heap trim calls across the process.
type heapTrimmer struct {
	mu        sync.Mutex
	now       func() time.Time
	afterFunc func(time.Duration, func()) heapTrimTimer
	trim      func() bool
	threshold int
	quiet     time.Duration
	maxWait   time.Duration
	cooldown  time.Duration

	pendingWeight int
	firstPending  time.Time
	scheduled     bool
	scheduledAt   time.Time
	timer         heapTrimTimer
	gen           uint64
	lastTrim      time.Time
}

func newHeapTrimmer(trim func() bool) *heapTrimmer {
	return &heapTrimmer{
		now: time.Now,
		afterFunc: func(d time.Duration, fn func()) heapTrimTimer {
			return realHeapTrimTimer{t: time.AfterFunc(d, fn)}
		},
		trim:      trim,
		threshold: heapTrimThreshold,
		quiet:     heapTrimQuiet,
		maxWait:   heapTrimMaxWait,
		cooldown:  heapTrimCooldown,
	}
}

// recordViews adds weight from deleted views and schedules a coalesced trim
// once accumulated weight reaches threshold.
func (h *heapTrimmer) recordViews(weight int) {
	if weight <= 0 || h.trim == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	h.pendingWeight += weight
	if h.pendingWeight < h.threshold {
		return
	}
	now := h.now()
	if h.firstPending.IsZero() {
		h.firstPending = now
	}
	target := now.Add(h.quiet)
	if h.maxWait > 0 {
		if capAt := h.firstPending.Add(h.maxWait); capAt.Before(target) {
			target = capAt
		}
	}
	if !h.lastTrim.IsZero() && h.cooldown > 0 {
		if earliest := h.lastTrim.Add(h.cooldown); earliest.After(target) {
			target = earliest
		}
	}
	if h.scheduled && !target.After(h.scheduledAt) {
		return
	}
	delay := max(target.Sub(now), 0)
	if h.timer != nil {
		h.timer.Stop()
	}
	h.gen++
	gen := h.gen
	h.scheduled = true
	h.scheduledAt = target
	h.timer = h.afterFunc(delay, func() {
		h.fire(gen)
	})
}

// recordSurfaceDestroy marks a closed window or panel as ready for a coalesced
// trim.
func (h *heapTrimmer) recordSurfaceDestroy() {
	h.recordViews(h.threshold)
}

func (h *heapTrimmer) fire(gen uint64) {
	h.mu.Lock()
	if !h.scheduled || h.gen != gen {
		h.mu.Unlock()
		return
	}
	h.scheduled = false
	h.scheduledAt = time.Time{}
	h.timer = nil
	h.pendingWeight = 0
	h.firstPending = time.Time{}
	h.lastTrim = h.now()
	trim := h.trim
	h.mu.Unlock()

	if trim != nil {
		trim()
	}
}

// trimNow runs the trim function immediately (such as under OS memory pressure),
// cancelling any pending coalesced timer and updating the cooldown timestamp.
func (h *heapTrimmer) trimNow() bool {
	if h.trim == nil {
		return false
	}
	h.mu.Lock()
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
	h.gen++
	h.scheduled = false
	h.scheduledAt = time.Time{}
	h.pendingWeight = 0
	h.firstPending = time.Time{}
	h.lastTrim = h.now()
	trim := h.trim
	h.mu.Unlock()

	return trim()
}
