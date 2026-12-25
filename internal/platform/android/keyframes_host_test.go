//go:build android || nsgoandroidhost

package android

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestKeyframeFrameRateBatchGating(t *testing.T) {
	anim := driver.KeyframeAnimation{
		Keyframes:  driver.KeyframesPing,
		Duration:   1000 * time.Millisecond,
		Iterations: 2,
		FrameRate:  30,
	}

	// defaultsWithFeatures gates the trailing 4-byte FrameRate cleanly for prebuilt classes.dex.
	oldDef := defaultsWithFeatures(false, false, false, false, false)
	newDef := defaultsWithFeatures(false, false, false, false, true)
	if len(newDef) != len(oldDef)+4 {
		t.Fatalf("defaultsWithFeatures(true) len = %d, want legacy (%d) + 4", len(newDef), len(oldDef))
	}

	vs := driver.DefaultViewStyle
	vs.Animation = anim
	batch := &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &vs}},
	}
	var oldB, newB writer
	encodeBatchWithFeatures(&oldB, batch, true, false, false, false, false, false, false, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	encodeBatchWithFeatures(&newB, batch, true, false, false, false, false, false, false, false, false, false, false, true, nil, "", nil, nil, nil, nil)
	// First batch adds 4 bytes in defaultStyle + 4 bytes in ItemViewStyle = 8 bytes.
	if len(newB.buf) != len(oldB.buf)+8 {
		t.Fatalf("batch with featKeyframeFrameRate len = %d, want legacy (%d) + 8", len(newB.buf), len(oldB.buf))
	}
}
