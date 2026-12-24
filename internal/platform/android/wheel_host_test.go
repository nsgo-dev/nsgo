//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWheelActivationBatchGating(t *testing.T) {
	// defaultsWithAllFeatures gates the trailing 5-byte WheelActivation (u8 Source + f32 MinHorizontalRatio)
	// cleanly so prebuilt classes.dex without featWheelActivation receives identical defaultProps bytes.
	oldDef := defaultsWithAllFeatures(false, false, false, false, false, false, false, false, false)
	newDef := defaultsWithAllFeatures(false, false, false, false, false, true, false, false, false)
	if len(newDef) != len(oldDef)+5 {
		t.Fatalf("defaultsWithAllFeatures(..., true) len = %d, want legacy (%d) + 5", len(newDef), len(oldDef))
	}

	vp := driver.ViewProps{
		TestID:          "row",
		WheelActivation: driver.WheelActivation{Source: driver.WheelTouchpad, MinHorizontalRatio: 2.5},
	}
	batch := &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemViewProps, ID: 1, ViewProps: &vp}},
	}
	var oldB, newB writer
	encodeBatchWithAllFeatures(&oldB, batch, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	encodeBatchWithAllFeatures(&newB, batch, true, false, false, false, false, false, false, false, false, false, false, false, true, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	// First batch adds 5 bytes in defaultProps + 5 bytes in ItemViewProps = 10 bytes.
	if len(newB.buf) != len(oldB.buf)+10 {
		t.Fatalf("batch with featWheelActivation len = %d, want legacy (%d) + 10", len(newB.buf), len(oldB.buf))
	}
}
