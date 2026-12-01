//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The DROPEFFECT a destination took, or the shell's Performed DropEffect after an optimized move, maps to the view's DragOperation.
func TestDropOperationMapsTheDragsEnd(t *testing.T) {
	for effect, want := range map[uint32]int{
		dropEffectNone:                  driver.DragOperationNone,
		dropEffectCopy:                  driver.DragOperationCopy,
		dropEffectMove:                  driver.DragOperationMove,
		dropEffectLink:                  driver.DragOperationLink,
		dropEffectCopy | dropEffectMove: driver.DragOperationMove,
		dropEffectCopy | dropEffectLink: driver.DragOperationCopy,
	} {
		if got := dropOperation(effect); got != want {
			t.Errorf("dropOperation(%b) = %d, want %d", effect, got, want)
		}
	}
}
