//go:build android || nsgoandroidhost

package android

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWriteWebSnapshotCommand writes a WebSnapshot command's request, its count, flags and optional width after the command's value, where WebNode.snapshot reads them. Older runtimes without capWebSnapshotWidth receive no width bytes so they still answer with the full size. writeWebCommand is built only with the web view feature, so this test is too.
func TestWriteWebSnapshotCommand(t *testing.T) {
	// Legacy runtime (webSnapshotWidth == false): omits bit 1 and width even when Width is set.
	legacy := driver.MountItem{Kind: driver.ItemWebCommand, ID: 3, WebCommand: driver.WebSnapshotPage, Count: 9, Payload: &driver.WebSnapshot{FullPage: true, Width: 248}}
	var w writer
	writeWebCommand(&w, &legacy)
	r := reader{w.buf}
	if c, value, count, flags := r.byte(), r.str(), r.u32(), r.byte(); c != byte(driver.WebSnapshotPage) || value != "" || count != 9 || flags != 1 || len(r.buf) != 0 {
		t.Fatalf("legacy wrote command %d, value %q, count %d, flags %d with %d bytes left", c, value, count, flags, len(r.buf))
	}

	// Capable runtime with positive finite Width: sets bit 1 and writes width in points.
	sized := driver.MountItem{Kind: driver.ItemWebCommand, ID: 3, WebCommand: driver.WebSnapshotPage, Count: 11, Payload: &driver.WebSnapshot{Width: 248}}
	w = writer{webSnapshotWidth: true}
	writeWebCommand(&w, &sized)
	r = reader{w.buf}
	if c, value, count, flags, width := r.byte(), r.str(), r.u32(), r.byte(), r.points(); c != byte(driver.WebSnapshotPage) || value != "" || count != 11 || flags != 2 || width != 248 || len(r.buf) != 0 {
		t.Fatalf("sized wrote command %d, value %q, count %d, flags %d, width %v with %d bytes left", c, value, count, flags, width, len(r.buf))
	}

	// Capable runtime with non-positive or non-finite Width: leaves bit 1 clear and omits width.
	for _, bad := range []driver.Points{0, -10, driver.Points(math.NaN()), driver.Points(math.Inf(1))} {
		item := driver.MountItem{Kind: driver.ItemWebCommand, ID: 3, WebCommand: driver.WebSnapshotPage, Count: 12, Payload: &driver.WebSnapshot{Width: bad}}
		w = writer{webSnapshotWidth: true}
		writeWebCommand(&w, &item)
		r = reader{w.buf}
		if c, value, count, flags := r.byte(), r.str(), r.u32(), r.byte(); c != byte(driver.WebSnapshotPage) || value != "" || count != 12 || flags != 0 || len(r.buf) != 0 {
			t.Fatalf("width %v wrote command %d, value %q, count %d, flags %d with %d bytes left", bad, c, value, count, flags, len(r.buf))
		}
	}
}
