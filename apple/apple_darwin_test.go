//go:build darwin && !ios

package apple_test

import (
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/apple"
)

var sel = ffi.RegisterName

func class(name string) objc.ID { return objc.ID(ffi.GetClass(name)) }

func TestMain(m *testing.M) {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		panic(err)
	}
	if !ffi.LoadObjC() {
		panic("cannot load the Objective-C runtime")
	}
	os.Exit(m.Run())
}

func isMainThread() bool { return ffi.GetBool(class("NSThread"), sel("isMainThread")) }

// churn moves the calling goroutine's stack and collects garbage several times.
func churn() {
	for range 4 {
		growStack(4096)
		runtime.GC()
	}
}

//go:noinline
func growStack(n int) int {
	var pad [128]byte
	pad[n%len(pad)] = byte(n)
	if n == 0 {
		return int(pad[0])
	}
	return growStack(n-1) + int(pad[n%len(pad)])
}

func TestNewBlockRunsOnAnotherThreadAfterGCAndStackGrowth(t *testing.T) {
	queue := ffi.GetID(class("NSOperationQueue"), sel("new"))
	defer ffi.Send(queue, sel("release"))
	ffi.SendBool(queue, sel("setSuspended:"), true)
	offset := new(int64)
	*offset = 40
	ran := make(chan int64, 2)
	cleaned := make(chan struct{}, 2)
	block := apple.NewBlockWithCleanup(func(objc.Block) {
		value := *offset + 2
		if isMainThread() {
			value = -1
		}
		ran <- value
	}, func() { cleaned <- struct{}{} })
	apple.WithAutoreleasePool(func() { ffi.SendBlock(queue, sel("addOperationWithBlock:"), block) })
	// The queue copied the block, so only its copy keeps the callback from here on.
	ffi.BlockRelease(block)
	churn()
	ffi.SendBool(queue, sel("setSuspended:"), false)
	select {
	case got := <-ran:
		if got != 42 {
			t.Fatalf("the block ran with %d, want 42 off the main thread", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the operation queue did not run the block")
	}
	ffi.Send(queue, sel("waitUntilAllOperationsAreFinished"))
	select {
	case <-cleaned:
	case <-time.After(10 * time.Second):
		t.Fatal("cleanup did not run after the queue released the block")
	}
	select {
	case <-cleaned:
		t.Fatal("cleanup ran twice")
	case <-time.After(100 * time.Millisecond):
	}
	select {
	case <-ran:
		t.Fatal("the block ran twice")
	default:
	}
}

func TestNewBlockReceivesItsArgumentsFromFoundation(t *testing.T) {
	const n = 64
	var mu sync.Mutex
	seen := make([]int64, n)
	calls := 0
	offset := new(int64)
	*offset = 1000
	block := apple.NewBlock(func(_ objc.Block, number objc.ID, index uint, stop *bool) {
		value := int64(ffi.GetID(number, sel("longLongValue")))
		mu.Lock()
		defer mu.Unlock()
		calls++
		if index < n {
			seen[index] = value + *offset
		}
	})
	defer ffi.BlockRelease(block)
	churn()
	apple.WithAutoreleasePool(func() {
		numbers := ffi.GetID(class("NSMutableArray"), sel("array"))
		for i := range n {
			ffi.SendID(numbers, sel("addObject:"), ffi.GetIDOfInt(class("NSNumber"), sel("numberWithLongLong:"), int(int64(i*3))))
		}
		const enumerationConcurrent = 1
		ffi.SendUintBlock(numbers, sel("enumerateObjectsWithOptions:usingBlock:"), uint(enumerationConcurrent), block)
	})
	// The enumeration's threads wrote these under mu; only native code orders those writes before this read.
	mu.Lock()
	defer mu.Unlock()
	if calls != n {
		t.Fatalf("the block ran %d times, want %d", calls, n)
	}
	for i, got := range seen {
		if want := int64(i*3) + 1000; got != want {
			t.Fatalf("element %d: the block saw %d, want %d", i, got, want)
		}
	}
}

func TestWithAutoreleasePoolDrainsWhatItAutoreleases(t *testing.T) {
	alive := func(weak *objc.ID) bool {
		object := ffi.ObjcLoadWeakRetained(weak)
		if object == 0 {
			return false
		}
		ffi.Send(object, sel("release"))
		return true
	}
	done := make(chan string, 1)
	go func() {
		weak := new(objc.ID)
		defer runtime.KeepAlive(weak)
		inside := false
		apple.WithAutoreleasePool(func() {
			object := ffi.GetID(class("NSObject"), sel("new"))
			ffi.ObjcInitWeak(weak, object)
			ffi.Send(object, sel("autorelease"))
			inside = alive(weak)
		})
		after := alive(weak)
		ffi.ObjcDestroyWeak(weak)
		switch {
		case !inside:
			done <- "the object was released before the pool drained"
		case after:
			done <- "the pool did not release the autoreleased object"
		default:
			done <- ""
		}
	}()
	if msg := <-done; msg != "" {
		t.Fatal(msg)
	}
}
