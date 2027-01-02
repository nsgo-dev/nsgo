//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAccessibilityCurrentBatchGating(t *testing.T) {
	defLegacy := defaultsWithCurrent(true, true, true, true, true, true, true, true, true, true, false, false, false)
	defCapable := defaultsWithCurrent(true, true, true, true, true, true, true, true, true, true, true, false, false)
	if len(defCapable) != len(defLegacy)+1 || defCapable[len(defCapable)-1] != byte(driver.AccessibilityCurrentNone) {
		t.Fatalf("defaultsWithCurrent lengths = (%d, %d), trailing = %d", len(defLegacy), len(defCapable), defCapable[len(defCapable)-1])
	}

	vp := driver.ViewProps{Role: driver.RoleLink, Label: "Page 2", Current: driver.AccessibilityCurrentPage}
	batch := &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemViewProps, ID: 1, ViewProps: &vp}},
	}
	var oldB, newB writer
	encodeBatchWithCurrent(&oldB, batch, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, false, nil, "", nil, nil, nil, nil)
	encodeBatchWithCurrent(&newB, batch, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, nil, "", nil, nil, nil, nil)
	// First batch adds 1 byte in defaultProps + 1 byte in ItemViewProps = 2 bytes.
	if len(newB.buf) != len(oldB.buf)+2 {
		t.Fatalf("batch with capAccessibilityCurrent len = %d, want legacy (%d) + 2", len(newB.buf), len(oldB.buf))
	}
}

func TestAccessibilityPositionBatchGating(t *testing.T) {
	defLegacy := defaultsWithPosition(true, true, true, true, true, true, true, true, true, true, true, true, true, false)
	defCapable := defaultsWithPosition(true, true, true, true, true, true, true, true, true, true, true, true, true, true)
	if len(defCapable) != len(defLegacy)+16 {
		t.Fatalf("defaultsWithPosition lengths = (%d, %d), want +16", len(defLegacy), len(defCapable))
	}

	vp := driver.ViewProps{
		Role:     driver.RoleRow,
		Label:    "main.go",
		Position: driver.AccessibilityPosition{RowIndex: 5, RowCount: 42, PosInSet: 2, SetSize: 7},
	}
	batch := &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemViewProps, ID: 1, ViewProps: &vp}},
	}
	var oldB writer
	newB := writer{accessibilityPosition: true}
	encodeBatchWithCurrent(&oldB, batch, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, nil, "", nil, nil, nil, nil)
	encodeBatchWithCurrent(&newB, batch, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, nil, "", nil, nil, nil, nil)
	// First batch adds 16 bytes in defaultProps + 16 bytes in ItemViewProps = 32 bytes.
	if len(newB.buf) != len(oldB.buf)+32 {
		t.Fatalf("batch with featAccessibilityPosition len = %d, want legacy (%d) + 32", len(newB.buf), len(oldB.buf))
	}
}

func TestSelectionActionsBatchGating(t *testing.T) {
	area := driver.ViewProps{SelectionArea: true, SelectionActions: &[]driver.SelectionAction{{Name: "quote", Label: "Quote"}}}
	batch := &driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemViewProps, ID: 1, ViewProps: &area}}}
	size := func(capable bool) int {
		w := writer{selectionActions: capable}
		encodeBatchWithCurrent(&w, batch, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, nil, "", nil, nil, nil, nil)
		return len(w.buf)
	}
	var want writer
	want.u32(0) // the defaults'
	want.u32(1)
	want.str("quote")
	want.str("Quote")
	if got := size(true) - size(false); got != len(want.buf) {
		t.Errorf("the first batch grew by %d bytes, want %d", got, len(want.buf))
	}
}
