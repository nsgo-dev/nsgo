//go:build darwin

package ffi

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func TestLayouts(t *testing.T) {
	for _, c := range []struct {
		name       string
		size, want uintptr
	}{
		{"CGPoint", unsafe.Sizeof(CGPoint{}), 16},
		{"CGSize", unsafe.Sizeof(CGSize{}), 16},
		{"CGRect", unsafe.Sizeof(CGRect{}), 32},
		{"Transform3D", unsafe.Sizeof(Transform3D{}), 128},
		{"RunMetrics", unsafe.Sizeof(RunMetrics{}), 24},
	} {
		if c.size != c.want {
			t.Errorf("%s is %d bytes, want %d", c.name, c.size, c.want)
		}
	}
}

// TestRunMetrics reads metrics in C memory through the generated getters,
// as CoreText does, after the collector has run, and frees them through
// the delegate's dealloc.
func TestRunMetrics(t *testing.T) {
	ref := NewRunMetrics(RunMetrics{Ascent: 11.5, Descent: 3.25, Width: 42})
	runtime.GC()
	dealloc, ascent, descent, width := RunDelegateCallbacks()
	for _, c := range []struct {
		name string
		fn   uintptr
		want float64
	}{{"ascent", ascent, 11.5}, {"descent", descent, 3.25}, {"width", width, 42}} {
		var get func(uintptr) float64
		purego.RegisterFunc(&get, c.fn)
		if got := get(ref); got != c.want {
			t.Errorf("%s = %v, want %v", c.name, got, c.want)
		}
	}
	if dealloc != libcFree {
		t.Errorf("dealloc is %#x, want free's %#x", dealloc, libcFree)
	}
	purego.SyscallN(dealloc, ref)
}

func TestSendAndLeaves(t *testing.T) {
	layer := objc.ID(objc.GetClass("CALayer")).Send(objc.RegisterName("new"))
	defer Release(uintptr(layer))
	l, sel := uintptr(layer), uintptr(objc.RegisterName("setFrame:"))
	SendSetRect(l, sel, CGRect{Origin: CGPoint{X: 1, Y: 2}, Size: CGSize{Width: 30, Height: 40}})
	if got := LayerBounds(l); got.Size != (CGSize{Width: 30, Height: 40}) {
		t.Errorf("bounds after setFrame: = %+v", got)
	}
	SendSetPoint(l, uintptr(objc.RegisterName("setAnchorPoint:")), CGPoint{X: 0.25, Y: 0.75})
	if got := LayerAnchor(l); got != (CGPoint{X: 0.25, Y: 0.75}) {
		t.Errorf("anchor point = %+v", got)
	}
	SendSetFloat32(l, uintptr(objc.RegisterName("setOpacity:")), 0.5)
	if got := SendFloat64(l, uintptr(objc.RegisterName("cornerRadius"))); got != 0 {
		t.Errorf("cornerRadius = %v", got)
	}
	if Send(l, uintptr(objc.RegisterName("isHidden"))) != 0 {
		t.Error("a new layer is hidden")
	}
	if ClassOf(l) != uintptr(objc.GetClass("CALayer")) {
		t.Error("ClassOf a CALayer is not CALayer")
	}
	s := "héllo"
	str := String(unsafe.StringData(s), len(s))
	defer Release(str)
	if n := Send(str, uintptr(objc.RegisterName("length"))); n != 5 {
		t.Errorf("String(%q) has %d UTF-16 units, want 5", s, n)
	}
	if Retain(str) != str {
		t.Error("Retain returned another object")
	}
	Release(str)
	if MediaTime() <= 0 {
		t.Error("MediaTime is not positive")
	}
}

// TestCallsDoNotAllocate keeps the bindings in the interface form: a
// pointer to a local passed to a leaf, a struct message and a reentrant
// release allocate nothing.
func TestCallsDoNotAllocate(t *testing.T) {
	layer := uintptr(objc.ID(objc.GetClass("CALayer")).Send(objc.RegisterName("new")))
	defer Release(layer)
	setFrame := uintptr(objc.RegisterName("setFrame:"))
	if n := testing.AllocsPerRun(100, func() {
		var b [8]byte
		b[0] = 'x'
		Release(String(&b[0], 1))
		SendSetRect(layer, setFrame, CGRect{Size: CGSize{Width: 3, Height: 4}})
		_ = LayerBounds(layer)
	}); n != 0 {
		t.Errorf("the calls allocate %v times", n)
	}
}
