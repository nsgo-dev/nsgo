package engine

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func ms(n int64) time.Duration { return time.Duration(n) * time.Millisecond }

func TestStatOfSamples(t *testing.T) {
	samples := make([]time.Duration, 0, 100)
	for i := int64(1); i <= 100; i++ {
		samples = append(samples, ms(i))
	}
	stat := statOf(samples)
	if stat.Mean != 50500*time.Microsecond || stat.P50 != ms(50) || stat.P95 != ms(95) || stat.P99 != ms(99) || stat.Max != ms(100) {
		t.Fatalf("stat = %+v", stat)
	}
	if statOf(nil) != (Stat{}) {
		t.Fatal("empty samples have statistics")
	}
}

func TestReadingsOfEmptySnapshot(t *testing.T) {
	text := (PerfSnapshot{}).Readings()
	if !strings.HasPrefix(text, "   0 FPS   max 0 · -") {
		t.Errorf("readings = %q", text)
	}
	if !strings.Contains(text, "CPU -  GPU -  MEM -") {
		t.Errorf("readings = %q", text)
	}
}

func TestTextRoundTripReadingsUseRecentRequests(t *testing.T) {
	monitor := NewPerfMonitor()
	if got := monitor.Snapshot().TextRoundTrip; got != nil {
		t.Fatalf("unmeasured text round trip = %+v", got)
	}
	monitor.RecordTextRoundTrip(time.Second)
	for range perfCapacity {
		monitor.RecordTextRoundTrip(2 * time.Millisecond)
	}
	got := monitor.Snapshot()
	if got.TextRoundTrip == nil || got.TextRoundTrip.Mean != 2*time.Millisecond || got.TextRoundTrip.P95 != 2*time.Millisecond {
		t.Fatalf("text round trip = %+v", got.TextRoundTrip)
	}
	if !strings.Contains(got.Readings(), "TEXT   2.00  p95   2.00") ||
		!strings.Contains(got.String(), "text round trip 2.00ms p95 2.00ms") {
		t.Fatalf("text timings missing from panel or log: %q, %q", got.Readings(), got.String())
	}
}

func TestFramesAreRefreshesThatChangedSomething(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := 8333 * time.Microsecond
	for i := range perfWarmup + 10 {
		monitor.RecordWork(ms(1), true)
		// Work that changed nothing is part of the next frame's cost.
		monitor.RecordWork(ms(1), false)
		monitor.Vsync(start.Add(period*time.Duration(i)), period)
		// A refresh with nothing new is not a frame.
		monitor.Vsync(start.Add(period*time.Duration(i)+period/2), period)
	}
	snapshot := monitor.Snapshot()
	if len(snapshot.Frames) != 10 {
		t.Fatalf("frames = %d, want 10", len(snapshot.Frames))
	}
	if snapshot.Frame.Mean != ms(2) {
		t.Errorf("frame mean = %v, want 2ms", snapshot.Frame.Mean)
	}
	if snapshot.RefreshRate == nil || *(snapshot.RefreshRate)-120 > 0.5 || 120-*(snapshot.RefreshRate) > 0.5 {
		t.Errorf("refresh rate = %v, want 120", snapshot.RefreshRate)
	}
	// 2ms frames could run at 500 per second, but not on a 120 Hz display.
	if snapshot.MaxFPS-120 > 0.5 || 120-snapshot.MaxFPS > 0.5 {
		t.Errorf("max fps = %v, want 120", snapshot.MaxFPS)
	}
	if snapshot.Dropped != 0 {
		t.Errorf("dropped = %v, want 0", snapshot.Dropped)
	}
}

func TestSlowFramesAreDropped(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := ms(16)
	for i := range perfWarmup + 4 {
		if i%2 == 0 {
			monitor.RecordWork(ms(20), true)
		} else {
			monitor.RecordWork(ms(1), true)
		}
		monitor.Vsync(start.Add(period*time.Duration(i)), period)
	}
	if got := monitor.Snapshot().Dropped; got != 0.5 {
		t.Errorf("dropped = %v, want 0.5", got)
	}
}

func TestCommitsAfterWarmup(t *testing.T) {
	monitor := NewPerfMonitor()
	for range perfWarmup + 3 {
		monitor.RecordCommit(CommitTiming{App: ms(1), Core: ms(2), Items: 4})
	}
	snapshot := monitor.Snapshot()
	if snapshot.Commits != 3 {
		t.Errorf("commits = %v, want 3", snapshot.Commits)
	}
	if snapshot.App.Mean != ms(1) || snapshot.Core.P95 != ms(2) || snapshot.Items != 4 {
		t.Errorf("commit readings = %+v", snapshot)
	}
}

func TestPassesAreTheEnginesWakeUps(t *testing.T) {
	monitor := NewPerfMonitor()
	for range 4 {
		monitor.RecordBusy(ms(2))
	}
	snapshot := monitor.Snapshot()
	if snapshot.Passes != 4 {
		t.Errorf("passes = %v, want 4", snapshot.Passes)
	}
}

func TestLatencyIsKeptAfterTheColdFrames(t *testing.T) {
	monitor := NewPerfMonitor()
	monitor.RecordLatency(ms(9))
	if got := monitor.Snapshot().Latency; got != (Stat{}) {
		t.Fatalf("cold latency = %+v, want none", got)
	}
	start := time.Now()
	for i := range perfWarmup {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(start.Add(time.Duration(i)*ms(16)), ms(16))
	}
	monitor.RecordLatency(ms(3))
	if got := monitor.Snapshot().Latency.Mean; got != ms(3) {
		t.Errorf("latency = %v, want 3ms", got)
	}
}

func TestIdleRefreshesClearWork(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	monitor.RecordWork(ms(5), false)
	monitor.Vsync(start, ms(16))
	// The idle work is gone: the frames that follow cost only their own work.
	for i := range perfWarmup {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(start.Add(time.Duration(i+1)*ms(16)), ms(16))
	}
	monitor.RecordWork(ms(2), true)
	monitor.Vsync(start.Add(time.Duration(perfWarmup+1)*ms(16)), ms(16))
	if got := monitor.Snapshot().Frame.Mean; got != ms(2) {
		t.Errorf("frame mean = %v, want 2ms", got)
	}
}

func TestSamplesStayBounded(t *testing.T) {
	monitor := NewPerfMonitor()
	for range perfWarmup + perfCapacity + 20 {
		monitor.RecordCommit(CommitTiming{App: ms(1), Core: ms(1), Items: 1})
	}
	monitor.mu.Lock()
	commits := len(monitor.inner.commits)
	monitor.mu.Unlock()
	if commits != perfCapacity {
		t.Errorf("commits kept = %d, want %d", commits, perfCapacity)
	}
}

func TestProcessSampleInSnapshot(t *testing.T) {
	monitor := NewPerfMonitor()
	cpu, gpu := float32(12), float32(3)
	memory := uint64(96_000_000)
	monitor.SetProcess(ProcessSample{CPU: &cpu, GPU: &gpu, Memory: &memory})
	snapshot := monitor.Snapshot()
	if snapshot.Process.CPU == nil || *snapshot.Process.CPU != 12 {
		t.Errorf("cpu = %v", snapshot.Process.CPU)
	}
	if !strings.Contains(snapshot.Readings(), "CPU 12%  GPU 3%  MEM 96 MB") {
		t.Errorf("readings = %q", snapshot.Readings())
	}
}

func TestPerfRecordsCommitItems(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 16)}
	monitor := NewPerfMonitor()
	var count *core.Signal[int]
	e := Start(p, func(cx *core.Scope) core.Node {
		count = core.NewSignal(cx, 0)
		return core.View{OnPress: func(core.PressEvent) { count.Update(func(n int) int { return n + 1 }) }, TestID: "button", Children: []core.Node{
			core.Text{ContentFunc: func() string { return strconv.Itoa(count.Get()) }},
		}}
	}, Options{Size: driver.Size{Width: 100, Height: 100}, Perf: monitor})
	defer e.Close()
	<-p.mounted
	var button driver.NodeID
	p.mu.Lock()
	for _, b := range p.batches {
		for _, it := range b.Items {
			if it.Kind == driver.ItemViewProps && it.ViewProps.TestID == "button" {
				button = it.ID
			}
		}
	}
	p.mu.Unlock()
	if button == 0 {
		t.Fatal("button not found")
	}
	for range perfWarmup + 2 {
		e.Dispatch(driver.Event{Kind: driver.EventPress, ID: button})
		select {
		case <-p.mounted:
		case <-time.After(2 * time.Second):
			t.Fatal("no commit")
		}
	}
	if got := monitor.Snapshot().Items; got == 0 {
		t.Fatal("commits have no mount items")
	}
	p.mu.Lock()
	batches := len(p.batches)
	last := p.batches[batches-1]
	p.mu.Unlock()
	if last.Sent.IsZero() {
		t.Fatal("a measured commit was not timestamped")
	}
}

// A wake that finds the queue drained, as a push between a wake and the
// take that drained it leaves, makes no pass.
func TestAWakeWithNothingQueuedMakesNoPass(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 1)}
	monitor := NewPerfMonitor()
	e := Start(p, func(cx *core.Scope) core.Node { return core.View{} }, Options{Perf: monitor})
	defer e.Close()
	<-p.mounted
	// The second Sync waits out the first's pass, which records as it ends.
	e.Sync()
	e.Sync()
	before := monitor.Snapshot().Passes
	for range 3 {
		e.wake <- struct{}{}
		time.Sleep(10 * time.Millisecond)
	}
	e.Sync()
	e.Sync()
	if passes := monitor.Snapshot().Passes - before; passes > 2 {
		t.Errorf("three empty wakes and two syncs made %.0f passes, want the syncs' at most", passes)
	}
}

func TestPerfSnapshotIncludesP99IntervalsAndGC(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := 8333 * time.Microsecond
	for i := range perfWarmup + 100 {
		cost := ms(1)
		if i >= perfWarmup+95 {
			cost = ms(6)
		}
		if i == perfWarmup+99 {
			cost = ms(11)
		}
		monitor.RecordWork(cost, true)
		monitor.Vsync(start.Add(period*time.Duration(i)), period)
	}
	runtime.GC()
	snap := monitor.Snapshot()
	if snap.Frame.P50 != ms(1) || snap.Frame.P95 != ms(1) || snap.Frame.P99 != ms(6) || snap.Frame.Max != ms(11) {
		t.Fatalf("frame stat = %+v, want p50=1ms p95=1ms p99=6ms max=11ms", snap.Frame)
	}
	if snap.FrameInterval.P50 != period || snap.FrameInterval.P95 != period || snap.FrameInterval.P99 != period {
		t.Fatalf("frame interval stat = %+v, want %v", snap.FrameInterval, period)
	}
	if snap.GC.CyclesPerSec <= 0 {
		t.Errorf("expected positive GC cycles/s after runtime.GC(), got %v", snap.GC.CyclesPerSec)
	}
	line := snap.String()
	for _, want := range []string{"p50 1.00ms p95 1.00ms p99 6.00ms max 11.00ms", "interval p50 8.33ms p95 8.33ms p99 8.33ms jitter p95 0.00ms", "gc ", "pause p95 "} {
		if !strings.Contains(line, want) {
			t.Errorf("snapshot string missing %q: %s", want, line)
		}
	}
}

func TestPerfSnapshotFrameIntervalJitterMatchesPerFrameDeviation(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := 8333 * time.Microsecond // 120 Hz
	// Warmup frames at steady cadence.
	ts := start
	for range perfWarmup {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(ts, period)
		ts = ts.Add(period)
	}
	// 100 shown frames -> 99 intervals: 90 smooth (1 period) and 9 double-vsync stalls (2 periods).
	// 95th percentile of |interval - period| is 1 period (~8.33ms).
	for i := range 100 {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(ts, period)
		if i >= 90 {
			ts = ts.Add(2 * period)
		} else {
			ts = ts.Add(period)
		}
	}
	snap := monitor.Snapshot()
	if snap.FrameIntervalJitter.P95 < 8*time.Millisecond || snap.FrameIntervalJitter.P95 > 9*time.Millisecond {
		t.Fatalf("FrameIntervalJitter.P95 = %v, want ~8.33ms", snap.FrameIntervalJitter.P95)
	}
	if !strings.Contains(snap.String(), "jitter p95 8.33ms") {
		t.Errorf("snapshot string missing per-frame jitter p95: %s", snap.String())
	}
}

func TestPerfMonitorMarkIsolatesPhaseWindows(t *testing.T) {
	monitor := NewPerfMonitor()
	period := time.Second / 60
	now := time.Now().Add(-10 * time.Second)

	// Phase 0: 130 slow frames (40ms intervals, 20ms frame cost), slow commits,
	// slow latency, slow text RTT, busy work, and unclosed pending work.
	for range 130 {
		now = now.Add(40 * time.Millisecond)
		monitor.RecordWork(ms(20), true)
		monitor.Vsync(now, period)
		monitor.RecordCommit(CommitTiming{App: ms(10), Core: ms(12), Items: 400})
		monitor.RecordLatency(ms(9))
		monitor.RecordTextRoundTrip(ms(7))
		monitor.RecordBusy(ms(15))
	}
	// Unclosed work from phase 0 must not contaminate phase 1's first frame.
	monitor.RecordWork(ms(30), true)

	monitor.Mark("DataTable scrolling")

	// Phase 1: 60 fast 60 Hz frames with 1ms cost, fast commits/latency/busy,
	// and no text round trips.
	for range 60 {
		now = now.Add(period)
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(now, period)
	}
	for range 10 {
		monitor.RecordCommit(CommitTiming{App: 500 * time.Microsecond, Core: ms(1), Items: 20})
		monitor.RecordLatency(300 * time.Microsecond)
		monitor.RecordBusy(ms(1))
	}

	snap := monitor.Snapshot()
	if snap.Phase != 1 || snap.Mark != "DataTable scrolling" {
		t.Fatalf("phase/mark = %d/%q, want 1/\"DataTable scrolling\"", snap.Phase, snap.Mark)
	}
	if len(snap.Frames) != 60 {
		t.Fatalf("frames = %d, want 60", len(snap.Frames))
	}
	if snap.RefreshRate == nil || abs32(*snap.RefreshRate-60) > 0.5 {
		t.Errorf("refresh rate = %v, want preserved ~60 Hz", snap.RefreshRate)
	}
	if snap.FrameInterval.P50 != period || snap.FrameInterval.P95 != period || snap.FrameInterval.P99 != period {
		t.Errorf("frame interval = %+v, want %v", snap.FrameInterval, period)
	}
	if snap.FrameIntervalJitter.P95 > time.Microsecond {
		t.Errorf("frame interval jitter p95 = %v, want <= 1µs", snap.FrameIntervalJitter.P95)
	}
	if snap.TickInterval.P95 != period {
		t.Errorf("tick interval p95 = %v, want %v", snap.TickInterval.P95, period)
	}
	if snap.Frame.Mean != ms(1) || snap.Frame.P95 != ms(1) || snap.Frame.P99 != ms(1) || snap.Frame.Max != ms(1) {
		t.Errorf("frame cost = %+v, want 1ms across all stats", snap.Frame)
	}
	if snap.Dropped != 0 {
		t.Errorf("dropped = %v, want 0", snap.Dropped)
	}
	if snap.App.Mean != 500*time.Microsecond || snap.Core.Mean != ms(1) || snap.Items != 20 {
		t.Errorf("commit stats = app=%v core=%v items=%v, want 0.5ms/1ms/20", snap.App.Mean, snap.Core.Mean, snap.Items)
	}
	if snap.Latency.Mean != 300*time.Microsecond || snap.Latency.P95 != 300*time.Microsecond {
		t.Errorf("latency = %+v, want 300µs", snap.Latency)
	}
	if snap.TextRoundTrip != nil {
		t.Errorf("text round trip = %+v, want nil when phase 1 recorded none", snap.TextRoundTrip)
	}
	if snap.Passes != 10 {
		t.Errorf("passes = %v, want 10", snap.Passes)
	}
	if !strings.Contains(snap.String(), " phase 1") {
		t.Errorf("snapshot string missing phase token: %s", snap.String())
	}
}

func TestPerfMonitorMarkExcludesBoundaryIntervalAndRetainsImmediateSlowFrame(t *testing.T) {
	monitor := NewPerfMonitor()
	period := time.Second / 60
	now := time.Now().Add(-10 * time.Second)

	for range 20 {
		now = now.Add(period)
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(now, period)
	}

	monitor.Mark("phase-two")

	// A 150ms gap crossing the phase boundary before phase-two's first frame
	// must be excluded from frame intervals and tick intervals, while frame 1's
	// genuine 25ms frame cost must be retained immediately (no warmup drop).
	now = now.Add(150 * time.Millisecond)
	monitor.RecordWork(ms(25), true)
	monitor.Vsync(now, period)

	// A genuine 50ms interval wholly inside phase-two (frame 1 -> frame 2) must
	// be retained.
	now = now.Add(50 * time.Millisecond)
	monitor.RecordWork(ms(1), true)
	monitor.Vsync(now, period)

	for range 8 {
		now = now.Add(period)
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(now, period)
	}

	snap := monitor.Snapshot()
	if len(snap.Frames) != 10 {
		t.Fatalf("frames = %d, want 10 (no frames dropped after mark)", len(snap.Frames))
	}
	if snap.Frame.Max != ms(25) {
		t.Errorf("frame max = %v, want 25ms (immediate slow frame retained)", snap.Frame.Max)
	}
	if snap.FrameInterval.Max != 50*time.Millisecond || snap.FrameInterval.P95 != 50*time.Millisecond {
		t.Errorf("frame interval = %+v, want 50ms (boundary 150ms excluded, in-phase 50ms retained)", snap.FrameInterval)
	}
	if snap.TickInterval.Max != 50*time.Millisecond {
		t.Errorf("tick interval max = %v, want 50ms (boundary 150ms excluded)", snap.TickInterval.Max)
	}
}

func TestEngineMarkPerfFlushesShortPhasesInOrder(t *testing.T) {
	var mu sync.Mutex
	var lines []string
	remove := logging.AddObserver(func(_ logging.Level, msg string) {
		if strings.HasPrefix(msg, "nsgo: perf ") {
			mu.Lock()
			lines = append(lines, msg)
			mu.Unlock()
		}
	})
	defer remove()

	var markFn func(string)
	var opts Options
	opts.Perf = NewPerfMonitor()
	opts.UseTest(testhost.Options{
		FPS:      true,
		PerfMark: func(fn func(string)) { markFn = fn },
	}, &TestPin{})

	p := &recorder{mounted: make(chan struct{}, 4)}
	e := Start(p, func(cx *core.Scope) core.Node { return core.View{} }, opts)
	<-p.mounted

	if markFn == nil {
		e.Close()
		t.Fatal("UseTest did not deliver PerfMark callback")
	}

	period := time.Second / 60
	now := time.Now().Add(-5 * time.Second)
	step := func(n int, iv, cost time.Duration) {
		for range n {
			now = now.Add(iv)
			opts.Perf.RecordWork(cost, true)
			opts.Perf.Vsync(now, period)
		}
	}

	// Pre-mark slow frames.
	step(20, 40*time.Millisecond, ms(18))

	// Short phase A (fewer than 1s, so no periodic ticker fires).
	markFn("short-a")
	step(8, period, ms(2))

	// Transition to short phase B must flush phase A BEFORE logging "perf mark short-b".
	markFn("short-b")
	step(6, period, ms(3))

	// Engine shutdown must flush active marked phase B before close returns.
	e.Close()

	mu.Lock()
	got := append([]string(nil), lines...)
	mu.Unlock()

	var marksAndPhases []string
	for _, line := range got {
		switch {
		case strings.HasPrefix(line, "nsgo: perf mark "):
			marksAndPhases = append(marksAndPhases, line)
		case strings.Contains(line, " phase 1"):
			marksAndPhases = append(marksAndPhases, "snap phase 1")
		case strings.Contains(line, " phase 2"):
			marksAndPhases = append(marksAndPhases, "snap phase 2")
		}
	}
	want := []string{
		"nsgo: perf mark short-a",
		"snap phase 1",
		"nsgo: perf mark short-b",
		"snap phase 2",
	}
	if strings.Join(marksAndPhases, "\n") != strings.Join(want, "\n") {
		t.Fatalf("perf log sequence =\n%s\nwant:\n%s\nfull lines:\n%s",
			strings.Join(marksAndPhases, "\n"), strings.Join(want, "\n"), strings.Join(got, "\n"))
	}
}

func TestPerfMonitorMarkIsolatesGCAndBoundsShortPhaseRate(t *testing.T) {
	monitor := NewPerfMonitor()
	runtime.GC()
	if before := monitor.Snapshot(); before.GC.CyclesPerSec <= 0 {
		t.Fatalf("pre-mark GC cycles/s = %v, want > 0 after runtime.GC()", before.GC.CyclesPerSec)
	}

	// Starting a new phase clears prior GC pauses and cycles even if the
	// snapshot is taken immediately on the same wall-clock tick.
	monitor.Mark("gc-clean")
	clean := monitor.Snapshot()
	if clean.GC.CyclesPerSec != 0 || clean.GC.Pause != (Stat{}) {
		t.Fatalf("post-mark GC stats = %+v, want zeroed after Mark", clean.GC)
	}

	// A single GC cycle inside a sub-second short phase flush must not inflate
	// CyclesPerSec by dividing by a millisecond tail duration.
	monitor.RecordWork(ms(1), true)
	monitor.Vsync(time.Now(), time.Second/60)
	runtime.GC()
	snap, flushed := monitor.markAndFlush("-")
	if !flushed {
		t.Fatal("expected markAndFlush to flush marked phase")
	}
	if snap.GC.CyclesPerSec < 1 || snap.GC.CyclesPerSec > 5 {
		t.Errorf("short-phase flushed GC cycles/s = %v, want in [1, 5] (bounded by perfRateWindow)", snap.GC.CyclesPerSec)
	}
}

func TestPerfMonitorCommitPhasesAndWorkOverWindow(t *testing.T) {
	monitor := NewPerfMonitor()
	for i := range perfWarmup + 4 {
		ph := driver.CommitPhases{
			Apply:      time.Duration(i+1) * 100 * time.Microsecond,
			Components: 200 * time.Microsecond,
			Flush:      150 * time.Microsecond,
			Layout:     400 * time.Microsecond,
			Cull:       50 * time.Microsecond,
			Lists:      80 * time.Microsecond,
			Text:       300 * time.Microsecond,
			Commands:   60 * time.Microsecond,
			Mount:      120 * time.Microsecond,
		}
		work := driver.WorkCounts{
			Commits:          1,
			MountItems:       10,
			Layouts:          4,
			LayoutCacheHits:  20,
			TextMeasures:     3,
			TextCacheHits:    9,
			TextPrepares:     2,
			TextPreparedHits: 5,
			TextLayoutShared: 7,
			StyleCacheHits:   12,
			StyleCacheMisses: 3,
			ListBinds:        2,
		}
		monitor.RecordCommit(CommitTiming{
			App:    ms(1),
			Core:   ms(2),
			Items:  10,
			Phases: ph,
			Work:   work,
		})
	}
	snap := monitor.Snapshot()
	if snap.Commits != 4 {
		t.Fatalf("Commits = %v, want 4", snap.Commits)
	}
	if snap.Phases.Layout.Mean != 400*time.Microsecond || snap.Phases.Text.P95 != 300*time.Microsecond {
		t.Fatalf("Phases = %+v", snap.Phases)
	}
	if snap.Work.Layouts != 16 || snap.Work.LayoutCacheHits != 80 ||
		snap.Work.TextMeasures != 12 || snap.Work.TextCacheHits != 36 ||
		snap.Work.TextPrepares != 8 || snap.Work.TextPreparedHits != 20 ||
		snap.Work.TextLayoutShared != 28 || snap.Work.StyleCacheHits != 48 ||
		snap.Work.StyleCacheMisses != 12 || snap.Work.ListBinds != 8 {
		t.Fatalf("Work = %+v", snap.Work)
	}
	summary := snap.String()
	if !strings.Contains(summary, "phases") || !strings.Contains(summary, "layout") || !strings.Contains(summary, "work") {
		t.Fatalf("PerfSnapshot.String() missing phases/work: %q", summary)
	}
}

func TestPerfMonitorSteadyFPSReadsWholeAcrossRefreshAndDropsAfterTwoRefreshes(t *testing.T) {
	monitor := NewPerfMonitor()
	period := time.Second / 120
	start := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	var last time.Time
	for i := range perfWarmup + 120 {
		last = start.Add(time.Duration(i) * period)
		monitor.RecordWork(time.Millisecond, true)
		monitor.Vsync(last, period)
	}

	// Sampled anywhere within two refreshes of the last frame (0, 1/4, 1/2,
	// 9/10, and 2x refresh period), the steady 120 Hz reading stays whole.
	for _, frac := range []time.Duration{0, period / 4, period / 2, period * 9 / 10, 2 * period} {
		snap := monitor.snapshotAt(last.Add(frac))
		if snap.FPS < 119 || snap.FPS > 121 {
			t.Errorf("FPS at +%v = %.2f, want ~120", frac, snap.FPS)
		}
	}

	// Past two refreshes without a new frame (e.g. 500ms stall), the reading drops.
	stalled := monitor.snapshotAt(last.Add(500 * time.Millisecond))
	if stalled.FPS >= 90 {
		t.Errorf("FPS after 500ms without a frame = %.2f, want < 90", stalled.FPS)
	}
}
