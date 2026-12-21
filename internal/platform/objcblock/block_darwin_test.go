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
	block := New(func(_ objc.Block, a objc.ID) objc.ID { return a + objc.ID(*offset) })
	retained := ffi.BlockCopy(block)
	ffi.BlockRelease(block)
	defer ffi.BlockRelease(retained)
	runtime.GC()
	debug.FreeOSMemory()
	if got := int64(ffi.Call(invokeOf(retained), uintptr(retained), 24)); got != 31 {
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
	var got objc.ID
	block := New(func(_ objc.Block, b bool, a objc.ID) {
		if b {
			got = a + 1
		}
	})
	defer ffi.BlockRelease(block)
	ffi.Call(invokeOf(block), uintptr(block), 1, 41)
	if got != 42 {
		t.Errorf("block saw %d, want 42", got)
	}
}

// TestReflectedBlock invokes an app's block of a signature adapters.go
// lacks, which only NewReflected takes.
func TestReflectedBlock(t *testing.T) {
	fn := func(_ objc.Block, a, b int64) int64 { return a + b }
	if _, _, _, ok := adapt(fn, 0); ok {
		t.Fatal("adapters.go takes the signature this test needs it to lack")
	}
	block := NewReflected(fn, nil)
	defer ffi.BlockRelease(block)
	if got := int64(ffi.Call(invokeOf(block), uintptr(block), 11, 13)); got != 24 {
		t.Errorf("reflected block returned %d, want 24", got)
	}
}

// TestMethodIMP sends messages to methods implemented in Go, with
// floating-point and struct arguments and results, and refuses one of a
// signature adapters.go lacks.
func TestMethodIMP(t *testing.T) {
	cls := ffi.AllocateClassPair(ffi.GetClass("NSObject"), "NsgoObjcblockTestMethods")
	add := func(name string, fn any) {
		imp, types, ok := NewIMP(ffi.RegisterName(name), fn)
		if !ok || !ffi.AddMethod(cls, ffi.RegisterName(name), imp, types) {
			t.Fatalf("cannot add %s", name)
		}
	}
	add("scaled:", func(_ objc.ID, _ objc.SEL, s ffi.CGSize) ffi.CGSize {
		return ffi.CGSize{Width: s.Width * 2, Height: s.Height * 2}
	})
	add("rectOf:at:", func(_ objc.ID, _ objc.SEL, r ffi.NSRange, p unsafe.Pointer) ffi.CGRect {
		return ffi.CGRect{Origin: ffi.CGPoint{X: float64(r.Location), Y: *(*float64)(p)}, Size: ffi.CGSize{Width: float64(r.Length)}}
	})
	var scale float64
	add("setScale:", func(_ objc.ID, _ objc.SEL, v float64) { scale = v })
	add("scale", func(objc.ID, objc.SEL) float64 { return 2 * scale })
	add("isEven:", func(_ objc.ID, cmd objc.SEL, v int64) bool { return v%2 == 0 && cmd == ffi.RegisterName("isEven:") })
	type pair struct{ A, B int32 }
	var unadapted any = func(_ objc.ID, _ objc.SEL, p pair) int { return int(p.A + p.B) }
	if _, _, ok := NewIMP(ffi.RegisterName("sum:"), unadapted); ok {
		t.Error("NewIMP took a signature adapters.go lacks")
	}
	ffi.RegisterClassPair(cls)
	obj := ffi.GetID(objc.ID(cls), ffi.RegisterName("new"))
	defer ffi.Send(obj, ffi.RegisterName("release"))
	if got := ffi.GetSizeOfSize(obj, ffi.RegisterName("scaled:"), ffi.CGSize{Width: 1.5, Height: -2}); got != (ffi.CGSize{Width: 3, Height: -4}) {
		t.Errorf("scaled: = %+v", got)
	}
	y := 2.5
	if got := ffi.GetRectOfRangePtr(obj, ffi.RegisterName("rectOf:at:"), ffi.NSRange{Location: 3, Length: 4}, unsafe.Pointer(&y)); got != (ffi.CGRect{Origin: ffi.CGPoint{X: 3, Y: 2.5}, Size: ffi.CGSize{Width: 4}}) {
		t.Errorf("rectOf:at: = %+v", got)
	}
	ffi.SendFloat(obj, ffi.RegisterName("setScale:"), 1.25)
	if got := ffi.GetFloat(obj, ffi.RegisterName("scale")); got != 2.5 {
		t.Errorf("scale = %v", got)
	}
	if !ffi.GetBoolOfInt(obj, ffi.RegisterName("isEven:"), 4) || ffi.GetBoolOfInt(obj, ffi.RegisterName("isEven:"), 3) {
		t.Error("isEven: answers wrong")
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
					block := New(func(_ objc.Block, value objc.ID) objc.ID { return value + objc.ID(want) })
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
	for _, callback := range []any{nil, 1, (func(objc.Block))(nil), func() {}, func(objc.Block, string) {}, func(objc.ID) {}, func(objc.Block, int64, int64) {}} {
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
