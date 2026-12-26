//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestEncodeBatchScrollFadingAndStickyPinnedCapabilityGating(t *testing.T) {
	batch := &driver.MountBatch{Items: []driver.MountItem{
		driver.NewStickyCellsItem(2, []driver.StickyCell{
			{Cell: 4, Pinned: true},
			{Cell: 6, Start: 10, End: 50},
		}),
		driver.NewScrollConfigItem(2, &driver.ScrollConfig{
			Behavior: driver.ScrollBehavior{
				FadingEdge: driver.FadingEdge{Start: 12, End: 24},
			},
			MinZoomScale: 1,
			MaxZoomScale: 1,
			ZoomScale:    1,
		}),
	}}
	var oldW, newW writer
	encodeBatchFull(&oldW, batch, false, false, false, false, false, false, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	encodeBatchFull(&newW, batch, false, false, false, false, false, true, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	// Two pinned flags, four bar insets and two fading edge lengths add 26 bytes.
	if len(newW.buf) != len(oldW.buf)+26 {
		t.Fatalf("batch len with capScrollFadingAndPin = %d, want %d (+26 bytes)", len(newW.buf), len(oldW.buf)+26)
	}
}
