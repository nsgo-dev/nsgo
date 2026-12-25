package driver

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
	"unsafe"
	"weak"
)

//go:embed image_digest_test.go
var embeddedBytes []byte

// wantDataKey is the key of a source holding data, computed apart from Key.
func wantDataKey(data []byte) string { return fmt.Sprintf("data:%x", sha256.Sum256(data)) }

// numbered returns n bytes on the heap that start with i.
func numbered(i, n int) []byte {
	data := bytes.Repeat([]byte{0xa5}, n)
	data[0], data[1], data[2] = byte(i), byte(i>>8), byte(i>>16)
	return data
}

// TestImageSourceKeyNamesDataByItsBytes keys inline data by what it holds: equal bytes share a key wherever they are, and slices that overlap in one buffer have keys of their own.
func TestImageSourceKeyNamesDataByItsBytes(t *testing.T) {
	data := numbered(1, 4096)
	for _, d := range [][]byte{data, bytes.Clone(data), data[:100], data[100:], data[100:200], {1}, {1, 2, 3}} {
		for range 2 {
			if got, want := (ImageSource{Data: d}).Key(), wantDataKey(d); got != want {
				t.Fatalf("%d bytes have the key %q, not %q", len(d), got, want)
			}
		}
	}
}

// TestImageSourceKeyOutsideTheHeap keys bytes the garbage collector does not own: a go:embed variable's, and read-only memory's, which weak.Make and runtime.AddCleanup refuse as they would a mapped file's.
func TestImageSourceKeyOutsideTheHeap(t *testing.T) {
	const text = "bytes in the binary's read-only data, as an unsafe view of a string constant has them"
	readOnly := unsafe.Slice(unsafe.StringData(text), len(text))
	for name, data := range map[string][]byte{"embedded": embeddedBytes, "embedded part": embeddedBytes[7:99], "read-only": readOnly} {
		for range 2 {
			if got, want := (ImageSource{Data: data}).Key(), wantDataKey(data); got != want {
				t.Errorf("%s: key %q, not %q", name, got, want)
			}
		}
	}
}

// TestImageSourceKeyHashesABufferOnce asks for the keys of the same buffers again, which must neither allocate nor read their bytes, as canvases ask for every image of every frame (#6059).
func TestImageSourceKeyHashesABufferOnce(t *testing.T) {
	for name, data := range map[string][]byte{"heap": numbered(2, 64<<10), "embedded": embeddedBytes} {
		src := ImageSource{Data: data}
		key := src.Key()
		if n := testing.AllocsPerRun(20, func() { _ = src.Key() }); n != 0 {
			t.Errorf("%s: a repeated Key allocates %v times", name, n)
		}
		// Apps must not write to Data: this only shows whether Key reads it again.
		data[len(data)-1] ^= 0xff
		again := src.Key()
		data[len(data)-1] ^= 0xff
		if again != key {
			t.Errorf("%s: a repeated Key hashes the bytes again", name)
		}
	}
}

// keptKey returns the entry kept for span.
func keptKey(span dataSpan) *dataKey {
	dataKeys.Lock()
	defer dataKeys.Unlock()
	return dataKeys.m[span]
}

func spanOf(data []byte) dataSpan {
	return dataSpan{uintptr(unsafe.Pointer(&data[0])), len(data)}
}

// TestImageSourceKeyAtACollectedAddress keys new buffers at the addresses of collected ones, which must not get the old ones' keys, and whose own must outlive the old ones' cleanups (#738).
func TestImageSourceKeyAtACollectedAddress(t *testing.T) {
	const n, size = 256, 8 << 10
	reused := 0
	for round := range 100 {
		old := map[dataSpan]bool{}
		for i := range n {
			data := numbered(round*2*n+i, size)
			_ = ImageSource{Data: data}.Key()
			old[spanOf(data)] = true
		}
		runtime.GC()
		for i := range n {
			data := numbered((round*2+1)*n+i, size)
			if old[spanOf(data)] {
				reused++
			}
			if got, want := (ImageSource{Data: data}).Key(), wantDataKey(data); got != want {
				t.Fatalf("a new buffer at %+v has the key %q, not %q", spanOf(data), got, want)
			}
		}
		if reused >= n {
			break
		}
	}
	if reused == 0 {
		t.Fatal("no buffer came back at a collected one's address")
	}

	// The same with the old entry still there, whichever of its cleanup and the new buffer comes first.
	gone := numbered(1, size)
	stale := &dataKey{first: weak.Make(&gone[0]), key: "data:stale"}
	gone = nil
	for stale.first.Value() != nil {
		runtime.GC()
	}
	data := numbered(2, size)
	span := spanOf(data)
	dataKeys.Lock()
	dataKeys.m[span] = stale
	dataKeys.Unlock()
	src := ImageSource{Data: data}
	if got, want := src.Key(), wantDataKey(data); got != want {
		t.Fatalf("the key is %q, not %q", got, want)
	}
	dropDataKey(span, stale)
	if keptKey(span) == nil {
		t.Error("the old buffer's cleanup dropped the new one's key")
	}
	runtime.KeepAlive(data)
}

// TestImageSourceKeyDropsCollectedBuffers keys many buffers and lets them go, as an app decoding downloaded images does: nothing of them may stay.
func TestImageSourceKeyDropsCollectedBuffers(t *testing.T) {
	entries := map[dataSpan]weak.Pointer[dataKey]{}
	for i := range 500 {
		data := numbered(i, 4<<10)
		_ = ImageSource{Data: data}.Key()
		_ = ImageSource{Data: data[:1<<10]}.Key()
		for _, span := range []dataSpan{spanOf(data), spanOf(data[:1<<10])} {
			if k := keptKey(span); k != nil {
				entries[span] = weak.Make(k)
			}
		}
	}
	if len(entries) == 0 {
		t.Fatal("no key was kept")
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		runtime.GC()
		left := 0
		for span, k := range entries {
			if kept := keptKey(span); kept != nil && kept == k.Value() {
				left++
			}
		}
		if left == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d of %d collected buffers' keys are still kept", left, len(entries))
		}
		time.Sleep(time.Millisecond)
	}
}

// TestImageSourceKeyFromManyGoroutines keys shared and short-lived buffers from several goroutines at once, as loaders and canvases do.
func TestImageSourceKeyFromManyGoroutines(t *testing.T) {
	shared := numbered(4, 16<<10)
	want := wantDataKey(shared)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 100 {
				if got := (ImageSource{Data: shared}).Key(); got != want {
					t.Errorf("shared bytes have the key %q, not %q", got, want)
					return
				}
				own := numbered(g*100+i, 1<<10)
				if got, want := (ImageSource{Data: own}).Key(), wantDataKey(own); got != want {
					t.Errorf("own bytes have the key %q, not %q", got, want)
					return
				}
			}
		})
	}
	wg.Wait()
}

func BenchmarkImageSourceKeyData(b *testing.B) {
	src := ImageSource{Data: numbered(3, 330<<10)}
	b.SetBytes(int64(len(src.Data)))
	b.ReportAllocs()
	for b.Loop() {
		_ = src.Key()
	}
}
