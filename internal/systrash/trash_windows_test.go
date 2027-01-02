//go:build windows

package systrash

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestMoveFromMTAThread verifies that Move works even when called from an OS
// thread already initialized as a multi-threaded COM apartment (MTA), by
// hopping to an STA thread instead of failing with RPC_E_CHANGED_MODE.
func TestMoveFromMTAThread(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mta-trash.txt")
	if err := os.WriteFile(path, []byte("mta"), 0o644); err != nil {
		t.Fatal(err)
	}

	type outcome struct {
		at  string
		err error
	}
	ch := make(chan outcome, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		const coinitMultithreaded = 0x0
		hr, _, _ := coInitializeEx.Call(0, coinitMultithreaded)
		if !failed(hr) {
			defer coUninitialize.Call()
		}
		at, err := Move(path)
		ch <- outcome{at: at, err: err}
	}()
	got := <-ch
	if got.at != "" {
		t.Cleanup(func() { _ = os.RemoveAll(got.at) })
	}
	if errors.Is(got.err, ErrNoTrash) {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("file missing after ErrNoTrash: %v", err)
		}
		return
	}
	if got.err != nil {
		t.Fatalf("Move from MTA thread failed: %v", got.err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("source still exists after Move: %v", err)
	}
}
