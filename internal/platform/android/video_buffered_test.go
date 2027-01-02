package android

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestVideoBufferedWireReadEvent(t *testing.T) {
	encode := func(surface uint32, node driver.NodeID, bufferedMs, durationMs uint64, fraction float32, known bool) []byte {
		var w writer
		w.u32(surface)
		w.byte(byte(driver.EventBuffered))
		w.u32(uint32(node))
		w.u32(0) // count
		w.points(0)
		w.points(0)
		w.str("") // text
		w.points(0)
		w.points(0)
		w.u32(0)  // index
		w.byte(0) // phase
		w.points(0)
		w.points(0)
		w.float(fraction)
		w.byte(0) // no navigation
		w.u64(bufferedMs)
		w.u64(durationMs)
		w.byte(0) // buffering
		w.str("") // data
		if known {
			w.byte(1)
		} else {
			w.byte(0)
		}
		w.points(0)
		w.points(0)
		w.points(0)
		w.points(0)
		w.byte(0) // mods
		w.byte(0) // button
		w.u64(7)  // generation
		return w.buf
	}

	// Known non-zero buffered progress.
	from, ev, data, gen := readEvent(&reader{buf: encode(0, 42, 45_000, 120_000, 0.375, true)}, nil)
	if from != 0 || gen != 7 || data != "" || ev.Kind != driver.EventBuffered || ev.ID != 42 ||
		!ev.HasValue || ev.Finished || ev.Time != 45*time.Second || ev.Duration != 120*time.Second || ev.Value != 0.375 {
		t.Fatalf("known buffered event = from=%d gen=%d data=%q ev=%+v", from, gen, data, ev)
	}

	// Known 0% buffered (distinguishable from unknown).
	_, ev, _, _ = readEvent(&reader{buf: encode(0, 42, 0, 120_000, 0, true)}, nil)
	if !ev.HasValue || ev.Finished || ev.Time != 0 || ev.Duration != 120*time.Second || ev.Value != 0 {
		t.Fatalf("zero buffered event = %+v", ev)
	}

	// Unknown / reset.
	_, ev, _, _ = readEvent(&reader{buf: encode(0, 42, 0, 0, 0, false)}, nil)
	if ev.HasValue || ev.Finished || ev.Time != 0 || ev.Duration != 0 || ev.Value != 0 {
		t.Fatalf("unknown buffered event = %+v", ev)
	}

	// Legacy 0.5 event table must not map EventBuffered to any legacy bit.
	if m := events05.mask(1 << driver.EventBuffered); m != 0 {
		t.Fatalf("events05.mask(EventBuffered) = %#x, want 0", m)
	}
}

func TestVideoNodeBuffered(t *testing.T) {
	runJavaAlgorithm(t, "videoalpha", "VideoBufferedCheck", nil, "Protocol", "VideoNode", "VideoPlayer", "NativeStateStore")
}
