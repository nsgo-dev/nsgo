//go:build darwin

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// BenchmarkFFI measures one native call of each kind the hot paths make,
// whatever carries it: a message with integer arguments, one with
// floating-point or struct arguments, a C function and a callback.
func BenchmarkFFI(b *testing.B) {
	layer := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(layer, selRelease)
	selIsHidden, selSetHidden := sel("isHidden"), sel("setHidden:")
	selSetFrame, selSetPosition, selCornerRadius, selHitTest := sel("setFrame:"), sel("setPosition:"), sel("cornerRadius"), sel("hitTest:")
	run := func(name string, f func(i int)) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				f(i)
				i++
			}
		})
	}
	var sink uintptr
	var fsink float64
	run("Msg0", func(int) { sink = ffi.GetUintptr(layer, selIsHidden) })
	run("Msg1", func(int) { ffi.SendUintptr(layer, selSetHidden, 0) })
	run("MsgRect", func(i int) { ffi.SendRect(layer, selSetFrame, Rect(float64(i&63), 2, 30, 40)) })
	run("MsgSetFloat32", func(i int) { setLayerOpacity(layer, float32(i&1)) })
	run("MsgSetFloat64", func(i int) { ffi.SendFloat(layer, selSetCornerRadius, float64(i&7)) })
	run("MsgFloat64", func(int) { fsink = ffi.GetFloat(layer, selCornerRadius) })
	run("MsgSetPoint", func(i int) { ffi.SendPoint(layer, selSetPosition, CGPoint{X: float64(i & 63), Y: 4}) })
	run("MsgPointID", func(int) { sink = uintptr(ffi.GetIDOfPoint(layer, selHitTest, CGPoint{X: 5, Y: 5})) })
	run("SublayerTranslation", func(i int) { SetSublayerTranslation(layer, float64(i&63), 3) })
	run("RetainRelease", func(int) { Release(Retain(uintptr(layer))) })
	run("CFString", func(int) { Release(CFString("hello, world")) })
	run("CGColor", func(int) { Release(CGColor(driver.RGB(0x336699))) })
	run("MediaTime", func(int) { sink = uintptr(MediaTime()) })
	_, _ = sink, fsink
}

// BenchmarkTextAttachments measures text whose attachments CoreText asks
// the size of through a run delegate's callbacks as it lays each line out.
func BenchmarkTextAttachments(b *testing.B) {
	const pad = "\ufffc\u2060"
	st := driver.TextStyle{Font: driver.Font{Size: 13}, Color: driver.RGB(0x111111)}
	text := ""
	var atts []driver.TextAttachment
	for range 16 {
		atts = append(atts, driver.TextAttachment{Offset: len(text), Size: driver.Size{Width: 8, Height: 8}})
		text += pad + "word "
	}
	var e TextEngine
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		// A width of its own each time keeps any cache from skipping
		// CoreText's layout, and with it the delegate's callbacks.
		for k := range atts {
			atts[k].Size.Width = driver.Points(6 + (i+k)%5)
		}
		p := e.Prepare(&driver.AttributedText{Text: text, Style: st, Attachments: atts})
		l := p.Layout(driver.Size{Width: driver.Points(100 + i%40), Height: 400})
		l.Release()
		p.Release()
		i++
	}
}
