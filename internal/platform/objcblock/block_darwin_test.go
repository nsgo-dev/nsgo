//go:build darwin

package objcblock

import (
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// invokeOf returns a block's invoke function.
func invokeOf(block objc.Block) uintptr {
	return *(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&block)), 16))
}

func TestBlockCopyRetainsItsCallbackAcrossGC(t *testing.T) {
	offset := new(int64)
	*offset = 7
	block := New(func(_ objc.Block, a, b int64) int64 { return a + b + *offset })
	retained := ffi.BlockCopy(block)
	ffi.BlockRelease(block)
	defer ffi.BlockRelease(retained)
	runtime.GC()
	debug.FreeOSMemory()
	if got := int64(ffi.Call(invokeOf(retained), uintptr(retained), 11, 13)); got != 31 {
		t.Fatalf("native block invocation = %d, want 31", got)
	}
}

func TestBlockReleaseRunsItsCleanupOnce(t *testing.T) {
	cleaned := 0
	block := NewWithCleanup(func(objc.Block) {}, func() { cleaned++ })
	retained := ffi.BlockCopy(block)
	ffi.BlockRelease(block)
	if cleaned != 0 {
		t.Fatal("releasing the first reference dropped a retained callback")
	}
	ffi.BlockRelease(retained)
	if cleaned != 1 {
		t.Fatalf("last native release ran the cleanup %d times, want once", cleaned)
	}
}

// TestBlockArguments invokes a block of a signature adapters.go knows
// through its native invoke function.
func TestBlockArguments(t *testing.T) {
	block := New(func(_ objc.Block, a objc.ID, b bool) objc.ID {
		if b {
			return a + 1
		}
		return a
	})
	defer ffi.BlockRelease(block)
	if got := ffi.Call(invokeOf(block), uintptr(block), 41, 1); got != 42 {
		t.Errorf("block returned %d, want 42", got)
	}
}

// TestMethodIMP sends messages to methods implemented in Go, with
// floating-point and struct arguments and results, one of a signature
// only reflection takes.
func TestMethodIMP(t *testing.T) {
	cls := ffi.AllocateClassPair(ffi.GetClass("NSObject"), "NsgoObjcblockTestMethods")
	add := func(name string, fn any) {
		imp, types, ok := NewIMP(ffi.RegisterName(name), fn)
		if !ok || !ffi.AddMethod(cls, ffi.RegisterName(name), imp, types) {
			t.Fatalf("cannot add %s", name)
		}
	}
	add("scale:by:", func(_ objc.ID, _ objc.SEL, p ffi.CGPoint, by float64) ffi.CGPoint {
		return ffi.CGPoint{X: p.X * by, Y: p.Y * by}
	})
	add("frameOf:", func(_ objc.ID, _ objc.SEL, r ffi.CGRect) ffi.CGRect {
		r.Origin.X++
		return r
	})
	add("double:", func(_ objc.ID, _ objc.SEL, v float64) float64 { return 2 * v })
	add("isYes:", func(_ objc.ID, cmd objc.SEL, b bool) bool { return b && cmd == ffi.RegisterName("isYes:") })
	type pair struct{ A, B int32 }
	add("sum:scale:frame:", func(_ objc.ID, _ objc.SEL, p pair, f float64, r ffi.CGRect) int {
		return int(float64(p.A+p.B)*f + r.Size.Width)
	})
	ffi.RegisterClassPair(cls)
	obj := ffi.GetID(objc.ID(cls), ffi.RegisterName("new"))
	defer ffi.Send(obj, ffi.RegisterName("release"))
	if got := ffi.GetPointOfPointFloat(obj, ffi.RegisterName("scale:by:"), ffi.CGPoint{X: 1.5, Y: -2}, 2); got != (ffi.CGPoint{X: 3, Y: -4}) {
		t.Errorf("scale:by: = %+v", got)
	}
	r := ffi.CGRect{Origin: ffi.CGPoint{X: 1, Y: 2}, Size: ffi.CGSize{Width: 3, Height: 4}}
	if got := ffi.GetRectOfRect(obj, ffi.RegisterName("frameOf:"), r); got.Origin.X != 2 || got.Size != r.Size {
		t.Errorf("frameOf: = %+v", got)
	}
	if got := ffi.GetFloatOfFloat(obj, ffi.RegisterName("double:"), 1.25); got != 2.5 {
		t.Errorf("double: = %v", got)
	}
	if !ffi.GetBoolOfBool(obj, ffi.RegisterName("isYes:"), true) || ffi.GetBoolOfBool(obj, ffi.RegisterName("isYes:"), false) {
		t.Error("isYes: answers wrong")
	}
	if got := ffi.GetIntOfShapeIIFloatRect(obj, ffi.RegisterName("sum:scale:frame:"), ffi.ShapeII{F0: 2, F1: 3}, 2, r); got != 13 {
		t.Errorf("sum:scale:frame: = %d, want 13", got)
	}
}

func TestFoundationInvokesTheBlockWithAnObjectAndStopPointer(t *testing.T) {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Fatal(err)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.GetID(objc.ID(ffi.GetClass("NSAutoreleasePool")), ffi.RegisterName("new"))
	defer ffi.Send(pool, ffi.RegisterName("drain"))
	text := ffi.GetIDOfPtr(ffi.GetID(objc.ID(ffi.GetClass("NSString")), ffi.RegisterName("alloc")), ffi.RegisterName("initWithUTF8String:"), unsafe.Pointer(unsafe.StringData("first\nsecond\n\x00")))
	defer ffi.Send(text, ffi.RegisterName("release"))
	heard := 0
	block := New(func(_ objc.Block, line objc.ID, stop *bool) {
		if line == 0 {
			t.Error("Foundation passed no line")
		}
		heard++
		*stop = true
	})
	defer ffi.BlockRelease(block)
	runtime.GC()
	ffi.SendBlock(text, ffi.RegisterName("enumerateLinesUsingBlock:"), block)
	if heard != 1 {
		t.Errorf("Foundation invoked the block %d times, want one before stop", heard)
	}
}

func TestBlockConcurrentCreationUnderGC(t *testing.T) {
	previous := debug.SetGCPercent(1)
	defer debug.SetGCPercent(previous)
	var workers sync.WaitGroup
	for worker := range 8 {
		workers.Go(func() {
			for i := range 256 {
				done := make(chan struct{})
				go func() {
					defer close(done)
					want := int64(worker*256 + i)
					// Start each creation on a fresh small stack, while the other workers allocate, collect and reuse old stacks.
					block := New(func(_ objc.Block, value int64) int64 { return value + want })
					if i%64 == 0 {
						runtime.GC()
					}
					if got := int64(ffi.Call(invokeOf(block), uintptr(block), 5)); got != want+5 {
						t.Errorf("worker %d iteration %d: got %d, want %d", worker, i, got, want+5)
					}
					ffi.BlockRelease(block)
				}()
				<-done
			}
		})
	}
	workers.Wait()
}

func TestBlockRejectsInvalidCallbacks(t *testing.T) {
	for _, callback := range []any{nil, 1, (func(objc.Block))(nil), func() {}, func(objc.Block, string) {}, func(objc.ID) {}} {
		t.Run("invalid", func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("invalid callback was accepted")
				}
			}()
			New(callback)
		})
	}
}
