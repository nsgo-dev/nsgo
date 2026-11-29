//go:build darwin && !ios

package macos

import (
	"slices"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestApplyTakesBatchesANestedRunLoopQueued applies the batch a run loop
// a batch spun queued, as performClose: on a key window does with the
// batch that destroys it: Mount woke the main thread once, into the call
// already applying.
func TestApplyTakesBatchesANestedRunLoopQueued(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := newSurface(Options{}, false)
		root := objc.ID(apple.Class("NSView")).Send(selNew)
		defer root.Send(selRelease)
		s.views = []*view{{native: root}}
		defer func() {
			s.views = nil
			s.destroy()
		}()
		first, nested := &driver.MountBatch{}, &driver.MountBatch{}
		var applied []*driver.MountBatch
		prev := driver.Applied
		defer func() { driver.Applied = prev }()
		driver.Applied = func(b *driver.MountBatch, _ time.Duration) {
			applied = append(applied, b)
			if b == first {
				if !s.batches.Push(nested) {
					t.Fatal("the nested batch did not wake the main thread")
				}
				s.applyBatches(0, true)
			}
		}
		s.batches.Push(first)
		s.applyBatches(0, true)
		if !slices.Equal(applied, []*driver.MountBatch{first, nested}) {
			t.Fatalf("applied %d batches, want the first and the nested one", len(applied))
		}
		if s.batches.Len() != 0 || len(s.waiting) != 0 || s.reapply {
			t.Fatal("a batch queued while applying was left waiting")
		}
	})
}
