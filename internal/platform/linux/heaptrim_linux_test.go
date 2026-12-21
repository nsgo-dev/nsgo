//go:build linux && !android

package linux

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

func readProcRssAnonKB(t *testing.T) int64 {
	t.Helper()
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		t.Fatalf("read /proc/self/status: %v", err)
	}
	for line := range strings.Lines(string(data)) {
		rest, ok := strings.CutPrefix(line, "RssAnon:")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			break
		}
		kb, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			t.Fatalf("parse RssAnon %q: %v", fields[0], err)
		}
		return kb
	}
	t.Fatal("RssAnon not found in /proc/self/status")
	return 0
}

func TestMallocTrimSafeCallAndSymbolLookup(t *testing.T) {
	// Must never panic or crash regardless of whether glibc or musl is in use.
	sym := resolveMallocTrim()
	_ = trimCHeap()
	if sym == 0 {
		// On musl or a libc without malloc_trim, trimCHeap must be a safe no-op.
		if trimCHeap() {
			t.Fatal("trimCHeap() = true with missing malloc_trim symbol")
		}
		return
	}

	// Verify optional glibc resolution actually returns freed C heap pages.
	var mallocSym, freeSym uintptr
	if libc, err := purego.Dlopen("libc.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL); err == nil {
		mallocSym, _ = purego.Dlsym(libc, "malloc")
		freeSym, _ = purego.Dlsym(libc, "free")
	}
	if mallocSym == 0 || freeSym == 0 {
		t.Skip("malloc/free symbols unavailable in libc.so.6")
	}

	// Pin the goroutine to one OS thread so all allocations land in the same
	// glibc arena. Keep the final block live while freeing the preceding blocks
	// so the freed chunks sit below a live allocation in the arena's bins
	// (matching real GTK/libghostty-vt fragmentation) rather than merging into
	// a non-main arena's top chunk, then verify trimCHeap() releases them.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const (
		blockSize = 64 * 1024
		blocks    = 257 // 256 freed (16 MiB) + 1 live top pin
		pageStep  = 4096
	)
	ptrs := make([]uintptr, 0, blocks)
	for range blocks {
		p := ffi.CallLeaf(mallocSym, blockSize)
		if p == 0 {
			continue
		}
		buf := unsafe.Slice((*byte)(cPointer(p)), blockSize)
		for off := 0; off < len(buf); off += pageStep {
			buf[off] = 1
		}
		ptrs = append(ptrs, p)
	}
	if len(ptrs) < 2 {
		t.Fatalf("allocated %d blocks, want >= 2", len(ptrs))
	}
	pin := ptrs[len(ptrs)-1]
	defer func() {
		ffi.CallLeaf(freeSym, pin)
		trimCHeap()
	}()

	rssPeak := readProcRssAnonKB(t)
	for _, p := range ptrs[:len(ptrs)-1] {
		ffi.CallLeaf(freeSym, p)
	}
	rssAfterFree := readProcRssAnonKB(t)
	trimmed := trimCHeap()
	rssAfterTrim := readProcRssAnonKB(t)

	t.Logf("RssAnon (KiB): peak=%d afterFree=%d afterTrim=%d trimmed=%v", rssPeak, rssAfterFree, rssAfterTrim, trimmed)
	if !trimmed {
		t.Errorf("trimCHeap() = false after freeing 16 MiB of arena memory, want true")
	}
	if drop := rssPeak - rssAfterTrim; drop < 8*1024 {
		t.Errorf("expected RssAnon to drop by >=8 MiB after trim: peak=%d KiB, afterFree=%d KiB, afterTrim=%d KiB (drop=%d KiB)",
			rssPeak, rssAfterFree, rssAfterTrim, drop)
	}
}
