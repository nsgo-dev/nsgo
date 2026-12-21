//go:build darwin

package ffi

import (
	"runtime"
	"strings"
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
	layer := GetID(objc.ID(GetClass("CALayer")), RegisterName("new"))
	defer Release(uintptr(layer))
	l := uintptr(layer)
	SendRect(layer, RegisterName("setFrame:"), CGRect{Origin: CGPoint{X: 1, Y: 2}, Size: CGSize{Width: 30, Height: 40}})
	if got := LayerBounds(l); got.Size != (CGSize{Width: 30, Height: 40}) {
		t.Errorf("bounds after setFrame: = %+v", got)
	}
	if got := GetRect(layer, RegisterName("frame")); got != (CGRect{Origin: CGPoint{X: 1, Y: 2}, Size: CGSize{Width: 30, Height: 40}}) {
		t.Errorf("frame = %+v", got)
	}
	SendPoint(layer, RegisterName("setAnchorPoint:"), CGPoint{X: 0.25, Y: 0.75})
	if got := LayerAnchor(l); got != (CGPoint{X: 0.25, Y: 0.75}) {
		t.Errorf("anchor point = %+v", got)
	}
	SendFloat32(layer, RegisterName("setOpacity:"), 0.5)
	if got := GetFloat32(layer, RegisterName("opacity")); got != 0.5 {
		t.Errorf("opacity = %v", got)
	}
	SendFloat(layer, RegisterName("setCornerRadius:"), 3.5)
	if got := GetFloat(layer, RegisterName("cornerRadius")); got != 3.5 {
		t.Errorf("cornerRadius = %v", got)
	}
	if GetBool(layer, RegisterName("isHidden")) {
		t.Error("a new layer is hidden")
	}
	SendBool(layer, RegisterName("setHidden:"), true)
	if !GetBool(layer, RegisterName("isHidden")) {
		t.Error("setHidden:YES left the layer shown")
	}
	if ClassOf(layer) != GetClass("CALayer") {
		t.Error("ClassOf a CALayer is not CALayer")
	}
	s := "héllo"
	str := String(unsafe.StringData(s), len(s))
	defer Release(str)
	if n := GetUint(objc.ID(str), RegisterName("length")); n != 5 {
		t.Errorf("String(%q) has %d UTF-16 units, want 5", s, n)
	}
	if sub := GetIDOfRange(objc.ID(str), RegisterName("substringWithRange:"), NSRange{Location: 1, Length: 3}); GetUint(sub, RegisterName("length")) != 3 {
		t.Error("substringWithRange: of 3 units is not 3 units long")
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
	layer := GetID(objc.ID(GetClass("CALayer")), RegisterName("new"))
	defer Release(uintptr(layer))
	setFrame, frame := RegisterName("setFrame:"), RegisterName("frame")
	if n := testing.AllocsPerRun(100, func() {
		var b [8]byte
		b[0] = 'x'
		Release(String(&b[0], 1))
		SendRect(layer, setFrame, CGRect{Size: CGSize{Width: 3, Height: 4}})
		_ = GetRect(layer, frame)
		_ = LayerBounds(uintptr(layer))
	}); n != 0 {
		t.Errorf("the calls allocate %v times", n)
	}
}

// TestMissingOptionalSymbolPanicsNamingIt checks that an optional symbol
// the system lacks panics naming it and its Has function, rather than
// calling address zero.
func TestMissingOptionalSymbolPanicsNamingIt(t *testing.T) {
	defer func() {
		msg, _ := recover().(string)
		if !strings.Contains(msg, "no Example") || !strings.Contains(msg, "HasExample") {
			t.Fatalf("panic = %q, want one naming Example and HasExample", msg)
		}
	}()
	need(0, "Example")
}
