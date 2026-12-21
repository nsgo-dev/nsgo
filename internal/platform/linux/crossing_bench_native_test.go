//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// BenchmarkCrossing reads what the backend's commonest crossings between Go
// and C cost through its c0 bindings (performance.md): GLib calling a Go
// callback of size_allocate's signature, a leaf getter, a reentrant call
// and a leaf call passing pointers to Go structs.
func BenchmarkCrossing(b *testing.B) {
	if err := openLibs(); err != nil {
		b.Skip(err)
	}
	if !gtkDisplayReady() {
		b.Skip("no display")
	}
	b.Run("callback", func(b *testing.B) {
		measureDispatch() // binds the array functions and the no-op callback
		const n = 1024
		array := ffi.GPtrArraySizedNew(n)
		ffi.GPtrArraySetSize(array, n)
		defer ffi.GPtrArrayUnref(array)
		b.ReportAllocs()
		for b.Loop() {
			ffi.GPtrArrayForeach(array, cbVfuncNoop, 0)
		}
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/n, "ns/callback")
	})
	window := ffi.GtkWindowNew()
	defer ffi.GtkWindowDestroy(window)
	b.Run("getter", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ffi.GtkWidgetGetWidth(window)
		}
	})
	b.Run("reentrant", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ffi.GObjectUnref(ffi.GObjectRef(window))
		}
	})
	b.Run("struct-pointers", func(b *testing.B) {
		snap := ffi.GtkSnapshotNew()
		defer func() {
			if n := ffi.GtkSnapshotFreeToNode(snap); n != 0 {
				gskRenderNodeUnref(n)
			}
		}()
		c := gdkRGBA{1, 0, 0, 1}
		b.ReportAllocs()
		for b.Loop() {
			rect := grapheneRect{0, 0, 10, 10}
			gtkSnapshotAppendColor(snap, &c, &rect)
		}
	})
}
