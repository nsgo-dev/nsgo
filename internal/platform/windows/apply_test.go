//go:build windows

package windows

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestApplyTakesBatchesQueuedWhileApplying applies the batch queued while
// a batch applied, whose wakeup came into the call already applying: the
// queue wakes the main thread once per drain.
func TestApplyTakesBatchesQueuedWhileApplying(t *testing.T) {
	hwnd := startApp(t, t.Name(), func(*core.Scope) core.Node { return core.View{} }, 120, 80)
	windows[hwnd].engine.Sync()
	onMain(t, hwnd, func(w *window) {
		w.applyBatches()
		first, nested := &driver.MountBatch{Root: w.root}, &driver.MountBatch{Root: w.root}
		var applied []*driver.MountBatch
		prev := driver.Applied
		defer func() { driver.Applied = prev }()
		driver.Applied = func(b *driver.MountBatch, _ time.Duration) {
			applied = append(applied, b)
			if b == first {
				w.batches.Push(nested)
				w.applyBatches()
			}
		}
		w.batches.Push(first)
		w.applyBatches()
		if !slices.Equal(applied, []*driver.MountBatch{first, nested}) {
			t.Fatalf("applied %d batches, want the first and the nested one", len(applied))
		}
		if w.batches.Len() != 0 || w.reapply {
			t.Fatal("a batch queued while applying was left waiting")
		}
	})
}
