//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/videoplay"
)

func TestGSTBufferedEvent(t *testing.T) {
	var st videoplay.BufferedState

	// Time ranges take precedence and pick the range covering current position.
	ranges := []videoplay.TimeRange{
		{Start: 0, End: 30 * time.Second},
		{Start: 60 * time.Second, End: 90 * time.Second},
	}
	ev, ok := gstBufferedEvent(&st, ranges, nil, 15*time.Second, 120*time.Second)
	if !ok || ev.Kind != driver.EventBuffered || !ev.HasValue || ev.Time != 30*time.Second || ev.Duration != 120*time.Second || ev.Value != 0.25 {
		t.Fatalf("time range at 15s = %+v, %v", ev, ok)
	}
	// Duplicate query is deduplicated.
	if _, ok := gstBufferedEvent(&st, ranges, nil, 20*time.Second, 120*time.Second); ok {
		t.Fatal("unchanged time range was not deduplicated")
	}
	// Seeking into the second range refreshes to 90s.
	ev, ok = gstBufferedEvent(&st, ranges, nil, 70*time.Second, 120*time.Second)
	if !ok || !ev.HasValue || ev.Time != 90*time.Second || ev.Value != 0.75 {
		t.Fatalf("time range at 70s = %+v, %v", ev, ok)
	}
	// Seeking into the unbuffered gap refreshes to 0 (known).
	ev, ok = gstBufferedEvent(&st, ranges, nil, 45*time.Second, 120*time.Second)
	if !ok || !ev.HasValue || ev.Time != 0 || ev.Value != 0 {
		t.Fatalf("time range gap at 45s = %+v, %v", ev, ok)
	}

	// GST_FORMAT_PERCENT ranges scale against duration when time ranges are absent.
	ev, ok = gstBufferedEvent(&st, nil, [][2]int64{{0, 500_000}}, 10*time.Second, 100*time.Second)
	if !ok || !ev.HasValue || ev.Time != 50*time.Second || ev.Duration != 100*time.Second || ev.Value != 0.5 {
		t.Fatalf("percent range with duration = %+v, %v", ev, ok)
	}

	// GST_FORMAT_PERCENT with unknown duration reports fraction-only estimate.
	ev, ok = gstBufferedEvent(&st, nil, [][2]int64{{0, 250_000}}, 0, 0)
	if !ok || !ev.HasValue || ev.Time != 0 || ev.Duration != 0 || ev.Value != 0.25 {
		t.Fatalf("percent range without duration = %+v, %v", ev, ok)
	}

	// Empty ranges reset back to unknown once.
	ev, ok = gstBufferedEvent(&st, nil, nil, 0, 100*time.Second)
	if !ok || ev.HasValue {
		t.Fatalf("empty ranges reset = %+v, %v; want unknown", ev, ok)
	}
	if _, ok := gstBufferedEvent(&st, nil, nil, 0, 100*time.Second); ok {
		t.Fatal("second empty ranges reset was not deduplicated")
	}
}
