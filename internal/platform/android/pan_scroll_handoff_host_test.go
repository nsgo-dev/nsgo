//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestEncodeBatchDefaultsAndItemPanScrollHandoffGated(t *testing.T) {
	props := driver.ViewProps{ScrollTarget: 9, PanScrollHandoff: true}
	batch := &driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{Kind: driver.ItemViewProps, ID: 7, ViewProps: &props},
		},
	}

	var stBatch, modernBatch writer
	encodeBatchWith(&stBatch, batch, true, true, false, false, false, false, false, nil, "", nil, nil, nil, nil)
	encodeBatchWith(&modernBatch, batch, true, true, true, false, false, false, false, nil, "", nil, nil, nil, nil)

	// Both defaults' ViewProps and ItemViewProps gain 1 byte when sendPanScrollHandoff is true.
	if len(modernBatch.buf) != len(stBatch.buf)+2 {
		t.Fatalf("modern batch len = %d, want stBatch (%d) + 2", len(modernBatch.buf), len(stBatch.buf))
	}

	r := reader{modernBatch.buf}
	_ = r.u32()  // root
	_ = r.byte() // layout animation
	if first := r.byte(); first != 1 {
		t.Fatalf("first flag = %d, want 1", first)
	}
	styleLen := int(r.u32())
	r.buf = r.buf[styleLen:]
	defaultPropsLen := int(r.u32())
	defaultProps := r.buf[:defaultPropsLen]
	r.buf = r.buf[defaultPropsLen:]

	var wantDefaultProps writer
	writeViewPropsCaps(&wantDefaultProps, &driver.ViewProps{}, true, true)
	if len(defaultProps) != len(wantDefaultProps.buf) || defaultProps[len(defaultProps)-1] != 0 {
		t.Fatalf("defaults props len=%d tail=%d, want len %d tail 0", len(defaultProps), defaultProps[len(defaultProps)-1], len(wantDefaultProps.buf))
	}

	if count := r.u32(); count != 1 {
		t.Fatalf("item count = %d, want 1", count)
	}
	if kind := r.byte(); kind != byte(driver.ItemViewProps) {
		t.Fatalf("item kind = %d, want %d", kind, driver.ItemViewProps)
	}
	if id := r.u32(); id != 7 {
		t.Fatalf("item id = %d, want 7", id)
	}
	var wantItemProps writer
	writeViewPropsCaps(&wantItemProps, &props, true, true)
	if len(r.buf) != len(wantItemProps.buf) || r.buf[len(r.buf)-1] != 1 {
		t.Fatalf("item props len=%d tail=%d, want len %d tail 1", len(r.buf), r.buf[len(r.buf)-1], len(wantItemProps.buf))
	}
}

func TestDefaultsCacheAllCapabilityCombinations(t *testing.T) {
	base := defaults(false, false)
	stOnly := defaults(true, false)
	handoffOnly := defaults(false, true)
	both := defaults(true, true)

	if len(stOnly) != len(base)+4 {
		t.Fatalf("defaults(true, false) len = %d, want base (%d) + 4", len(stOnly), len(base))
	}
	if len(handoffOnly) != len(base)+1 {
		t.Fatalf("defaults(false, true) len = %d, want base (%d) + 1", len(handoffOnly), len(base))
	}
	if len(both) != len(base)+5 {
		t.Fatalf("defaults(true, true) len = %d, want base (%d) + 5", len(both), len(base))
	}
}
