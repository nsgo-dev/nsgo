package systrash

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestRecycleBinKeeps checks Windows' Recycle Bin size check: Windows 11
// deletes a file over its volume's Recycle Bin size for good, even with
// FOFX_RECYCLEONDELETE and nothing in the bin, so move refuses a file the bin
// may not keep. A 1 MB bin kept a file of 1 MiB and deleted one a byte larger;
// the check refuses the first too, and a bin it cannot size.
func TestRecycleBinKeeps(t *testing.T) {
	const mb = 1 << 20
	const volume = 200_000 * mb
	for _, c := range []struct {
		size           uint64
		maxMB, percent uint32
		volume         uint64
		keeps          bool
	}{
		{0, 1, 100, volume, true},
		{mb - 1, 1, 100, volume, true},
		{mb, 1, 100, volume, false},
		{mb + 1, 1, 100, volume, false},
		{3 * mb, 7167, 100, volume, true},
		{7167 * mb, 7167, 100, volume, false},
		// MaxCapacity unknown reads as 0, as does a volume of unknown size.
		{0, 0, 100, volume, false},
		{mb, 7167, 100, 0, false},
		// The policy's percentage of the volume caps the bin.
		{mb / 2, 7167, 1, 100 * mb, true},
		{2 * mb, 7167, 1, 100 * mb, false},
		{1 << 40, 0xFFFFFFFF, 100, 1 << 50, true},
	} {
		if got := recycleBinKeeps(c.size, c.maxMB, c.percent, c.volume); got != c.keeps {
			t.Errorf("recycleBinKeeps(%d, %d MB, %d%% of %d) = %v, want %v", c.size, c.maxMB, c.percent, c.volume, got, c.keeps)
		}
	}
}

func TestMoveValidation(t *testing.T) {
	if !supported {
		if _, err := Move(""); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatalf("Move(\"\") err = %v, want errors.ErrUnsupported", err)
		}
		return
	}
	if _, err := Move(""); err == nil {
		t.Fatal("Move(\"\") succeeded, want error")
	}
	missing := filepath.Join(t.TempDir(), "missing.txt")
	if _, err := Move(missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Move(missing) err = %v, want os.ErrNotExist", err)
	}
}

func TestMoveFileFromBackgroundGoroutine(t *testing.T) {
	if !supported {
		t.Skip("system trash unsupported on this target")
	}
	if runtime.GOOS == "linux" {
		t.Setenv("XDG_DATA_HOME", t.TempDir())
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "trash-me.txt")
	const wantBody = "nsgo systrash test"
	if err := os.WriteFile(path, []byte(wantBody), 0o644); err != nil {
		t.Fatal(err)
	}

	type outcome struct {
		at  string
		err error
	}
	ch := make(chan outcome, 1)
	go func() {
		at, err := Move(path)
		ch <- outcome{at: at, err: err}
	}()
	got := <-ch

	if got.at != "" {
		t.Cleanup(func() { _ = os.RemoveAll(got.at) })
	}

	if errors.Is(got.err, ErrNoTrash) {
		if runtime.GOOS == "darwin" {
			t.Fatalf("Move(%q) returned ErrNoTrash on macOS", path)
		}
		// On headless Windows runners without Explorer's BitBucket sizing or
		// Linux volumes separated from $HOME, Move must leave the item intact.
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("item missing after ErrNoTrash: %v", err)
		}
		if string(data) != wantBody {
			t.Fatalf("item contents = %q, want %q", data, wantBody)
		}
		return
	}
	if got.err != nil {
		t.Fatalf("Move(%q) error = %v", path, got.err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("source still exists after Move: %v", err)
	}
	if runtime.GOOS == "darwin" {
		if got.at == "" {
			t.Fatal("Move on macOS returned empty trashedAt")
		}
		data, err := os.ReadFile(got.at)
		if err != nil {
			t.Fatalf("read trashed item %q: %v", got.at, err)
		}
		if string(data) != wantBody {
			t.Fatalf("trashed item contents = %q, want %q", data, wantBody)
		}
	}
}
