package videoplay

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSecondsRange(t *testing.T) {
	if r, ok := SecondsRange(2.5, 10.25); !ok || r.Start != 2500*time.Millisecond || r.End != 10250*time.Millisecond {
		t.Fatalf("SecondsRange(2.5, 10.25) = %+v, %v", r, ok)
	}
	if r, ok := SecondsRange(0, 0); !ok || r.Start != 0 || r.End != 0 {
		t.Fatalf("SecondsRange(0, 0) = %+v, %v", r, ok)
	}
	for _, tc := range [][2]float64{
		{math.NaN(), 1},
		{0, math.NaN()},
		{0, math.Inf(1)},
		{math.Inf(-1), 1},
		{10, 5},
		{0, 1e13},
	} {
		if r, ok := SecondsRange(tc[0], tc[1]); ok {
			t.Errorf("SecondsRange(%v, %v) = %+v, true; want false", tc[0], tc[1], r)
		}
	}
}

func TestPercentRange(t *testing.T) {
	if r, ok := PercentRange(250_000, 750_000, 1_000_000, 120*time.Second); !ok || r.Start != 30*time.Second || r.End != 90*time.Second {
		t.Fatalf("PercentRange = %+v, %v; want [30s, 90s], true", r, ok)
	}
	if r, ok := PercentRange(0, 2_000_000, 1_000_000, 10*time.Second); !ok || r.Start != 0 || r.End != 10*time.Second {
		t.Fatalf("clamped PercentRange = %+v, %v; want [0, 10s], true", r, ok)
	}
	if _, ok := PercentRange(0, 500_000, 1_000_000, 0); ok {
		t.Error("zero duration should return false")
	}
	if _, ok := PercentRange(600_000, 500_000, 1_000_000, 10*time.Second); ok {
		t.Error("inverted percent range should return false")
	}
}

func TestRangeEnd(t *testing.T) {
	if got, ok := RangeEnd(nil, 0, 100*time.Second); ok || got != 0 {
		t.Fatalf("empty ranges = %v, %v; want 0, false", got, ok)
	}
	if got, ok := RangeEnd([]TimeRange{{Start: 10 * time.Second, End: 5 * time.Second}}, 0, 100*time.Second); ok || got != 0 {
		t.Fatalf("invalid ranges = %v, %v; want 0, false", got, ok)
	}
	// Explicit [0, 0] range reports known 0 buffered, distinct from unknown.
	if got, ok := RangeEnd([]TimeRange{{Start: 0, End: 0}}, 0, 100*time.Second); !ok || got != 0 {
		t.Fatalf("zero range = %v, %v; want 0, true", got, ok)
	}

	// Disjoint ranges: select the range covering current position, and 0 in gaps.
	disjoint := []TimeRange{
		{Start: 60 * time.Second, End: 95 * time.Second},
		{Start: 0, End: 30 * time.Second},
	}
	if got, ok := RangeEnd(disjoint, 20*time.Second, 120*time.Second); !ok || got != 30*time.Second {
		t.Fatalf("first range = %v, %v; want 30s, true", got, ok)
	}
	if got, ok := RangeEnd(disjoint, 70*time.Second, 120*time.Second); !ok || got != 95*time.Second {
		t.Fatalf("second range = %v, %v; want 95s, true", got, ok)
	}
	if got, ok := RangeEnd(disjoint, 45*time.Second, 120*time.Second); !ok || got != 0 {
		t.Fatalf("unbuffered gap = %v, %v; want 0, true", got, ok)
	}

	// Overlapping and contiguous ranges merge into one contiguous span.
	overlapping := []TimeRange{
		{Start: 0, End: 20 * time.Second},
		{Start: 15 * time.Second, End: 35 * time.Second},
		{Start: 35 * time.Second, End: 50 * time.Second},
	}
	if got, ok := RangeEnd(overlapping, 10*time.Second, 120*time.Second); !ok || got != 50*time.Second {
		t.Fatalf("merged ranges = %v, %v; want 50s, true", got, ok)
	}

	// Range end is clamped to duration when duration > 0.
	if got, ok := RangeEnd([]TimeRange{{Start: 0, End: 130 * time.Second}}, 10*time.Second, 120*time.Second); !ok || got != 120*time.Second {
		t.Fatalf("clamped range = %v, %v; want 120s, true", got, ok)
	}

	// First-frame edit-list offset within tolerance matches at position 0, but far-ahead ranges do not.
	if got, ok := RangeEnd([]TimeRange{{Start: 40 * time.Millisecond, End: 30 * time.Second}}, 0, 120*time.Second); !ok || got != 30*time.Second {
		t.Fatalf("first-frame PTS offset = %v, %v; want 30s, true", got, ok)
	}
	if got, ok := RangeEnd([]TimeRange{{Start: 5 * time.Second, End: 30 * time.Second}}, 0, 120*time.Second); !ok || got != 0 {
		t.Fatalf("far-ahead range at 0 = %v, %v; want 0, true", got, ok)
	}

	// Live / unknown duration keeps buffered time unclamped.
	if got, ok := RangeEnd([]TimeRange{{Start: 0, End: 45 * time.Second}}, 20*time.Second, 0); !ok || got != 45*time.Second {
		t.Fatalf("unknown duration = %v, %v; want 45s, true", got, ok)
	}
}

func TestBufferedStateLifecycleAndDedup(t *testing.T) {
	var st BufferedState

	// Reset when already unknown emits nothing.
	if _, ok := st.Reset(); ok {
		t.Fatal("initial Reset emitted an event")
	}

	// 0% buffered is reported (distinguishable from unknown).
	ev, ok := st.UpdateRanges([]TimeRange{{Start: 0, End: 0}}, 0, 100*time.Second)
	if !ok || ev.Kind != driver.EventBuffered || !ev.HasValue || ev.Time != 0 || ev.Duration != 100*time.Second || ev.Value != 0 {
		t.Fatalf("0%% report = %+v, %v", ev, ok)
	}
	// Identical update is deduplicated.
	if _, ok := st.UpdateRanges([]TimeRange{{Start: 0, End: 0}}, 0, 100*time.Second); ok {
		t.Fatal("duplicate 0% report was not deduplicated")
	}

	// Preloading / playback advance.
	ev, ok = st.UpdateRanges([]TimeRange{{Start: 0, End: 45 * time.Second}, {Start: 60 * time.Second, End: 90 * time.Second}}, 20*time.Second, 120*time.Second)
	if !ok || !ev.HasValue || ev.Time != 45*time.Second || ev.Duration != 120*time.Second || ev.Value != 0.375 {
		t.Fatalf("range advance = %+v, %v", ev, ok)
	}

	// Seek into second buffered range refreshes immediately.
	ev, ok = st.UpdateRanges([]TimeRange{{Start: 0, End: 45 * time.Second}, {Start: 60 * time.Second, End: 90 * time.Second}}, 70*time.Second, 120*time.Second)
	if !ok || !ev.HasValue || ev.Time != 90*time.Second || ev.Value != 0.75 {
		t.Fatalf("seek to second range = %+v, %v", ev, ok)
	}

	// Seek into unbuffered gap refreshes to 0 (known).
	ev, ok = st.UpdateRanges([]TimeRange{{Start: 0, End: 45 * time.Second}, {Start: 60 * time.Second, End: 90 * time.Second}}, 50*time.Second, 120*time.Second)
	if !ok || !ev.HasValue || ev.Time != 0 || ev.Value != 0 {
		t.Fatalf("seek to unbuffered gap = %+v, %v", ev, ok)
	}

	// Empty ranges reset back to unknown once.
	ev, ok = st.UpdateRanges(nil, 50*time.Second, 120*time.Second)
	if !ok || ev.HasValue || ev.Time != 0 || ev.Duration != 0 || ev.Value != 0 {
		t.Fatalf("empty ranges reset = %+v, %v", ev, ok)
	}
	if _, ok := st.Reset(); ok {
		t.Fatal("second Reset was not deduplicated")
	}

	// Percentage mode with unknown duration, then with duration.
	ev, ok = st.UpdatePercent(40, 0)
	if !ok || !ev.HasValue || ev.Time != 0 || ev.Duration != 0 || ev.Value != 0.4 {
		t.Fatalf("percent without duration = %+v, %v", ev, ok)
	}
	ev, ok = st.UpdatePercent(40, 100*time.Second)
	if !ok || !ev.HasValue || ev.Time != 40*time.Second || ev.Duration != 100*time.Second || ev.Value != 0.4 {
		t.Fatalf("percent with duration = %+v, %v", ev, ok)
	}
	if _, ok := st.UpdatePercent(40, 100*time.Second); ok {
		t.Fatal("duplicate percent report was not deduplicated")
	}
	// Negative percent resets to unknown.
	ev, ok = st.UpdatePercent(-1, 100*time.Second)
	if !ok || ev.HasValue {
		t.Fatalf("negative percent = %+v, %v; want unknown", ev, ok)
	}
}
