//go:build android || nsgoandroidhost

package android

import (
	"encoding/binary"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMaskImageBatchGating(t *testing.T) {
	// defaultsWithAllFeatures gates the trailing absent-mask byte on featMaskImage.
	oldDef := defaultsWithAllFeatures(false, false, false, false, false, false, false, false, false)
	newDef := defaultsWithAllFeatures(false, false, false, false, false, false, true, false, false)
	if len(newDef) != len(oldDef)+1 {
		t.Fatalf("defaultsWithAllFeatures(mask=true) len = %d, want legacy (%d) + 1", len(newDef), len(oldDef))
	}

	vs := driver.DefaultViewStyle
	vs.Effects = &driver.Effects{
		Mask: &driver.GradientPaint{
			Kind: driver.GradientLinear,
			X0:   0, Y0: 0, X1: 0, Y1: 1,
			Stops: []driver.GradientStop{
				{Offset: 0, Color: 0xffffffff},
				{Offset: 1, Color: 0xffffff00},
			},
		},
	}
	batch := &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &vs}},
	}
	var oldB, newB writer
	encodeBatchWithAllFeatures(&oldB, batch, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	encodeBatchWithAllFeatures(&newB, batch, true, false, false, false, false, false, false, false, false, false, false, false, false, true, false, false, false, false, nil, "", nil, nil, nil, nil)
	// First batch adds 1 byte (absent mask in defaultStyle) + 1 byte (present) + 1 (kind) + 9*4 (geometry) + 4 (count) + 2*(4+4) (stops) = 59 bytes.
	if want := len(oldB.buf) + 59; len(newB.buf) != want {
		t.Fatalf("batch with featMaskImage len = %d, want %d (legacy %d + 59)", len(newB.buf), want, len(oldB.buf))
	}
}

func TestModalBackPreviewBatchGating(t *testing.T) {
	batch := &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemBackPreview, ID: 0, Uncovered: 0, Scrim: 0, Count: 77}},
	}
	var oldB, newB writer
	encodeBatchWithAllFeatures(&oldB, batch, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	encodeBatchWithAllFeatures(&newB, batch, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, false, false, false, nil, "", nil, nil, nil, nil)
	if len(newB.buf) != len(oldB.buf)+4 {
		t.Fatalf("batch with featModalBackPreview len = %d, want legacy (%d) + 4", len(newB.buf), len(oldB.buf))
	}
	gotModal := binary.BigEndian.Uint32(newB.buf[len(newB.buf)-4:])
	if gotModal != 77 {
		t.Fatalf("trailing modal node ID = %d, want 77", gotModal)
	}
}

func TestScreenConfigHeaderBackgroundOnScrollWireBit(t *testing.T) {
	for _, tc := range []struct {
		name               string
		titleFills         bool
		search             bool
		backgroundOnScroll bool
		wantFlags2         byte
	}{
		{"none", false, false, false, 0},
		{"onScroll_only", false, false, true, 1 << 2},
		{"titleFills_and_onScroll", true, false, true, (1 << 0) | (1 << 2)},
		{"all_three", true, true, true, (1 << 0) | (1 << 1) | (1 << 2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &driver.ScreenConfig{
				Title:                    "Home",
				HeaderTransparent:        true,
				TitleFills:               tc.titleFills,
				HeaderBackgroundOnScroll: tc.backgroundOnScroll,
			}
			if tc.search {
				cfg.Search = &driver.ScreenSearchConfig{Placeholder: "Find"}
			}
			var wLegacy, wWithScroll writer
			cfgNoScroll := *cfg
			cfgNoScroll.HeaderBackgroundOnScroll = false
			writeScreenConfig(&wLegacy, &cfgNoScroll, tc.search)
			writeScreenConfig(&wWithScroll, cfg, tc.search)
			if len(wWithScroll.buf) != len(wLegacy.buf) {
				t.Fatalf("HeaderBackgroundOnScroll changed wire length from %d to %d", len(wLegacy.buf), len(wWithScroll.buf))
			}
			r := reader{wWithScroll.buf}
			_ = r.str() // title
			_ = r.byte()
			flags2 := r.byte()
			if flags2 != tc.wantFlags2 {
				t.Fatalf("flags2 = %08b, want %08b", flags2, tc.wantFlags2)
			}
		})
	}
}
