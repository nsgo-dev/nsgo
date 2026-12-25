package imageload

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestOnNetworkVolume sees a temporary directory as local, and the directory
// NSGO_TEST_NETWORK_DIR names (a mounted share) as not, when it is set.
func TestOnNetworkVolume(t *testing.T) {
	dir := t.TempDir()
	if OnNetworkVolume(dir) {
		t.Errorf("OnNetworkVolume(%s) = true, want false", dir)
	}
	if OnNetworkVolume(filepath.Join(dir, "missing")) {
		t.Errorf("OnNetworkVolume(missing) = true, want false")
	}
	if dir := os.Getenv("NSGO_TEST_NETWORK_DIR"); dir != "" && !OnNetworkVolume(dir) {
		t.Errorf("OnNetworkVolume(%s) = false, want true", dir)
	}
}

func writeNativeFixture(t *testing.T, n int) LocalFile {
	t.Helper()
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(i * 31)
	}
	p := filepath.Join(t.TempDir(), "f.bin")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return LocalFile{Path: p, Size: int64(n)}
}

// TestReadNativeReadsTheWholeFileInLargeReads fills the caller's buffer with
// the file, reporting progress once per chunk.
func TestReadNativeReadsTheWholeFileInLargeReads(t *testing.T) {
	size := 2*networkReadChunk + 123
	lf := writeNativeFixture(t, size)
	var buf []byte
	var reports []int64
	n, err := ReadNative(t.Context(), lf, func(m int) []byte {
		buf = make([]byte, m)
		return buf
	}, func(got, total int64) {
		if total != lf.Size {
			t.Errorf("progress total = %d, want %d", total, lf.Size)
		}
		reports = append(reports, got)
	})
	if err != nil || n != size {
		t.Fatalf("ReadNative = %d, %v; want %d", n, err, size)
	}
	want, _ := os.ReadFile(lf.Path)
	if !bytes.Equal(buf, want) {
		t.Fatal("ReadNative's bytes differ from the file's")
	}
	if len(reports) != 3 || reports[2] != lf.Size {
		t.Errorf("progress = %v, want three reports ending at %d", reports, lf.Size)
	}
}

// TestReadNativeShrunkFile returns how much a file that shrank since it was
// resolved still holds.
func TestReadNativeShrunkFile(t *testing.T) {
	lf := writeNativeFixture(t, 1000)
	lf.Size = 4000
	n, err := ReadNative(t.Context(), lf, func(m int) []byte { return make([]byte, m) }, nil)
	if err != nil || n != 1000 {
		t.Fatalf("ReadNative = %d, %v; want 1000", n, err)
	}
}

// TestReadNativeRefusals allocates nothing for a cancelled load, an empty or
// missing file, or one over the download limit, and reports a failed
// allocation.
func TestReadNativeRefusals(t *testing.T) {
	lf := writeNativeFixture(t, 1000)
	allocated := false
	alloc := func(m int) []byte { allocated = true; return make([]byte, m) }
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := ReadNative(ctx, lf, alloc, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled ReadNative = %v, want context.Canceled", err)
	}
	if _, err := ReadNative(t.Context(), LocalFile{Path: lf.Path}, alloc, nil); err == nil {
		t.Error("ReadNative of an empty file succeeded")
	}
	if _, err := ReadNative(t.Context(), LocalFile{Path: lf.Path + ".missing", Size: 10}, alloc, nil); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("ReadNative of a missing file = %v, want ErrNotExist", err)
	}
	SetDownloadLimit(lf.Size - 1)
	t.Cleanup(func() { SetDownloadLimit(0) })
	if _, err := ReadNative(t.Context(), lf, alloc, nil); !errors.Is(err, ErrResponseTooLarge) {
		t.Errorf("ReadNative over the limit = %v, want ErrResponseTooLarge", err)
	}
	SetDownloadLimit(0)
	if allocated {
		t.Error("a refused read allocated memory")
	}
	if _, err := ReadNative(t.Context(), lf, func(int) []byte { return nil }, nil); err == nil {
		t.Error("ReadNative with a failed allocation succeeded")
	}
}
