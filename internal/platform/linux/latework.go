//go:build linux && !android

package linux

import (
	"slices"
	"sync"
	"time"
)

// lateAfter is how long queued work may wait before the end of a frame runs it.
const lateAfter = 50 * time.Millisecond

// loopTask is a main loop callback that waits below GDK's redraw.
type loopTask struct {
	cb, data uintptr
	run      func(data uintptr) int32
	since    time.Time
	ran      bool // runLate ran it, and its source is still to fire
}

// loopQueue holds the callbacks waiting below GDK's redraw, first queued first. While drawing a frame takes longer than the display shows one, the redraw is always ready and GLib never reaches a source below it: a window whose spinner turns would show its last tree for good (#5863). The end of a frame then runs what has waited lateAfter (checkLate).
type loopQueue struct {
	mu    sync.Mutex
	tasks []loopTask
	asked bool // runLate is scheduled
}

// loopWork is the process's queue: one window's redraws hold back the work of all.
var loopWork loopQueue

func (q *loopQueue) index(cb, data uintptr) int {
	return slices.IndexFunc(q.tasks, func(t loopTask) bool { return t.cb == cb && t.data == data })
}

// add queues cb(data), which run implements, at priority. Any goroutine may call it.
func (q *loopQueue) add(priority int32, cb, data uintptr, run func(uintptr) int32) {
	q.mu.Lock()
	t := loopTask{cb: cb, data: data, run: run, since: time.Now()}
	switch i := q.index(cb, data); {
	case i < 0:
		q.tasks = append(q.tasks, t)
	case q.tasks[i].ran:
		// Its source has not fired and does this work too: while redraws hold sources back, each commit would leave one more behind.
		q.tasks = append(slices.Delete(q.tasks, i, i+1), t)
		q.mu.Unlock()
		return
	}
	q.mu.Unlock()
	if priority == gPriorityDefaultIdle || gIdleAddFull == nil {
		gIdleAdd(cb, data)
		return
	}
	gIdleAddFull(priority, cb, data, 0)
}

// start tells the queue that cb(data)'s source fired, and reports whether its work is still to do.
func (q *loopQueue) start(cb, data uintptr) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	i := q.index(cb, data)
	if i < 0 {
		return true
	}
	ran := q.tasks[i].ran
	q.tasks = slices.Delete(q.tasks, i, i+1)
	return !ran
}

// checkLate runs once a frame, within it, and schedules runLate for right after the frame when work has waited lateAfter. At G_PRIORITY_HIGH it comes before GDK reads its next event, so no configure stands between the frame and the work: work that opens a GtkPopover while the window has a configure to acknowledge never returns (gIdleApply).
func (q *loopQueue) checkLate(now time.Time) {
	q.mu.Lock()
	late := !q.asked && gIdleAddFull != nil && slices.ContainsFunc(q.tasks, func(t loopTask) bool { return !t.ran && now.Sub(t.since) >= lateAfter })
	q.asked = q.asked || late
	q.mu.Unlock()
	if late {
		gIdleAddFull(gPriorityHigh, cbRunLate, 0, 0)
	}
}

// runLate runs all that waits, in the order it was queued; what that work queues waits for the next frame.
func (q *loopQueue) runLate() {
	q.mu.Lock()
	q.asked = false
	var tasks []loopTask
	for i := range q.tasks {
		if t := &q.tasks[i]; !t.ran {
			tasks = append(tasks, *t)
			t.ran = true
		}
	}
	q.mu.Unlock()
	for _, t := range tasks {
		t.run(t.data)
	}
}

func runLateCallback(uintptr) int32 {
	loopWork.runLate()
	return 0
}
