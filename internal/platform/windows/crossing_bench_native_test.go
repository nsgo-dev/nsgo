//go:build windows

package windows

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// BenchmarkCrossing reads what the backend's commonest crossings between Go
// and Windows cost through its c0 bindings (performance.md), on the window's
// thread: a message the window procedure, a Go callback, answers; a leaf
// query passing a pointer; preparing, measuring and laying out a line of
// text through DirectWrite; and hit testing it.
func BenchmarkCrossing(b *testing.B) {
	if testing.Short() {
		b.Skip("opens a window")
	}
	const title = "nsgo-crossing"
	hwnd := startApp(b, title+"||0|0|0|false", fieldApp(title), 320, 200)
	style := driver.TextStyle{Font: driver.Font{Size: 14}, Color: driver.RGB(0x111111)}
	const text = "The quick brown fox jumps over the lazy dog, twice over."
	run := func(b *testing.B, loop func(w *window, n int)) {
		b.ReportAllocs()
		onMain(b, hwnd, func(w *window) {
			b.ResetTimer()
			loop(w, b.N)
			b.StopTimer()
		})
	}
	b.Run("message", func(b *testing.B) {
		run(b, func(w *window, n int) {
			for range n {
				ffi.SendMessageW(w.hwnd, wmNull, 0, 0)
			}
		})
	})
	b.Run("client-rect", func(b *testing.B) {
		run(b, func(w *window, n int) {
			var r rect
			for range n {
				ffi.GetClientRect(w.hwnd, unsafe.Pointer(&r))
			}
		})
	})
	b.Run("text-layout", func(b *testing.B) {
		run(b, func(w *window, n int) {
			for range n {
				p := w.Prepare(&driver.AttributedText{Text: text, Style: style})
				size := p.Measure(driver.Points(200))
				p.Layout(driver.Size{Width: 200, Height: size.Height}).Release()
				p.Release()
			}
		})
	})
	b.Run("hit-test", func(b *testing.B) {
		run(b, func(w *window, n int) {
			p := w.Prepare(&driver.AttributedText{Text: text, Style: style})
			size := p.Measure(driver.Points(200))
			l := p.Layout(driver.Size{Width: 200, Height: size.Height}).(*textLayout)
			p.Release()
			defer l.Release()
			b.ResetTimer()
			for i := range n {
				l.indexAt(float32(i%180)+5, 8)
			}
		})
	})
}
