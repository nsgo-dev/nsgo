package core

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type phaseKind uint8

const (
	phaseComponents phaseKind = iota
	phaseFlush
	phaseLayout
	phaseCull
	phaseLists
	phaseText
	phaseCommands
	phaseMount
)

// phaseClock splits a commit into consecutive laps while phase timing is
// enabled. When off, every lap is a single bool check.
type phaseClock struct {
	on     bool
	active bool
	mark   time.Time
	phases driver.CommitPhases
}

// SetPhaseTiming enables or disables per-phase commit timing for t. Off by
// default; the engine turns it on while a PerfMonitor or Trace observes t.
func (t *Tree) SetPhaseTiming(on bool) {
	t.rt.check()
	t.phaseClock.on = on
	t.measures.Timing = on
	if !on {
		t.phaseClock.active = false
		t.measures.Typeset = 0
	}
}

// TakeCommitPhases returns the phases timed since the last call and resets
// them (all zero while phase timing is off).
func (t *Tree) TakeCommitPhases() driver.CommitPhases {
	t.rt.check()
	p := t.phaseClock.phases
	t.phaseClock.phases = driver.CommitPhases{}
	return p
}

// WorkCounts returns t's cumulative layout, text, class-style and list work
// and cache-hit counts.
func (t *Tree) WorkCounts() driver.WorkCounts {
	t.rt.check()
	w := t.work
	w.Layouts = t.layoutStats.Computed
	if t.layoutStats.Lookups > t.layoutStats.Computed {
		w.LayoutCacheHits = t.layoutStats.Lookups - t.layoutStats.Computed
	}
	w.TextMeasures = t.measures.Measures
	w.TextCacheHits = t.measures.Hits
	w.TextPrepares = t.measures.Prepares
	w.TextPreparedHits = t.measures.PreparedHits
	w.TextLayoutShared = t.measures.LaidShared
	return w
}

func (t *Tree) startLaps() {
	if !t.phaseClock.on {
		return
	}
	t.phaseClock.active = true
	t.phaseClock.mark = time.Now()
	t.measures.Typeset = 0
}

func (t *Tree) lap(phase phaseKind) {
	if !t.phaseClock.active {
		return
	}
	now := time.Now()
	lap := max(now.Sub(t.phaseClock.mark), 0)
	typeset := min(t.measures.TakeTypeset(), lap)
	t.phaseClock.phases.Text += typeset
	rest := lap - typeset
	switch phase {
	case phaseComponents:
		t.phaseClock.phases.Components += rest
	case phaseFlush:
		t.phaseClock.phases.Flush += rest
	case phaseLayout:
		t.phaseClock.phases.Layout += rest
	case phaseCull:
		t.phaseClock.phases.Cull += rest
	case phaseLists:
		t.phaseClock.phases.Lists += rest
	case phaseText:
		t.phaseClock.phases.Text += rest
	case phaseCommands:
		t.phaseClock.phases.Commands += rest
	case phaseMount:
		t.phaseClock.phases.Mount += rest
	}
	t.phaseClock.mark = now
}

func (t *Tree) endLaps(phase phaseKind) {
	if !t.phaseClock.active {
		return
	}
	t.lap(phase)
	t.phaseClock.active = false
}
