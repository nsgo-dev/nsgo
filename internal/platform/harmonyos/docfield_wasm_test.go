//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMounterAccessibilityDocumentRoundTrip(t *testing.T) {
	var events []driver.Event
	var batches [][][]any
	s := &surface{
		dispatchFn: func(ev driver.Event) { events = append(events, ev) },
		submitFn: func(ops []byte) {
			var got [][]any
			if err := json.Unmarshal(ops, &got); err != nil {
				t.Errorf("unmarshal ops %q: %v", ops, err)
				return
			}
			batches = append(batches, got)
		},
	}
	m := newMounter(s)
	s.m = m

	doc1 := &driver.AccessibilityDocument{
		Text:      "first\nmiddle\nlast",
		Selection: driver.TextRange{Start: 12, End: 12},
		Value:     driver.TextRange{Start: 6, End: 12},
		Runs: []driver.AccessibilityRun{
			{Start: 0, End: 5, View: 10, From: 0, To: 5},
			{Start: 6, End: 12, View: 11, From: 0, To: 6},
			{Start: 13, End: 17, View: 12, From: 0, To: 4},
		},
	}

	// Mount editor container(1), text lines(10,11,12), and hidden input sink(2)
	// whose ItemViewProps arrives before its matching ItemInputValue("middle").
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindInput},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemInput, ID: 2, Payload: &driver.InputConfig{}},
		{Kind: driver.ItemViewProps, ID: 2, ViewProps: &driver.ViewProps{Label: "Code", Document: doc1}},
		{Kind: driver.ItemInputValue, ID: 2, Value: "middle", Count: 0},
	}})

	// Because the sink starts empty, ItemViewProps emits doc1 immediately, and
	// ItemInputValue("middle") must not emit an "iv" op that would clobber it.
	var docOps []string
	var ivOps []string
	for _, b := range batches {
		for _, op := range b {
			switch op[0] {
			case "doc":
				docOps = append(docOps, op[2].(string))
			case "iv":
				ivOps = append(ivOps, op[2].(string))
			}
		}
	}
	if len(ivOps) != 0 {
		t.Fatalf("document input emitted iv ops %v, want none", ivOps)
	}
	if len(docOps) != 1 {
		t.Fatalf("doc ops = %v, want 1", docOps)
	}
	var parsed harmonyDocOp
	if err := json.Unmarshal([]byte(docOps[0]), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Text != "first\nmiddle\nlast" || parsed.Start != 12 || parsed.End != 12 {
		t.Fatalf("parsed doc = %+v", parsed)
	}
	wantRuns := []int{0, 5, 10, 0, 5, 6, 12, 11, 0, 6, 13, 17, 12, 0, 4}
	if !slices.Equal(parsed.Runs, wantRuns) {
		t.Fatalf("runs = %v, want %v", parsed.Runs, wantRuns)
	}

	// Editing inside Value maps back to EventChangeText on the sink value.
	events = nil
	batches = nil
	m.edited(2, "first\nmiddle!\nlast")
	if len(events) != 1 || events[0].Kind != driver.EventChangeText || events[0].Text != "middle!" || events[0].Count != 1 {
		t.Fatalf("events after in-span edit = %+v", events)
	}
	if m.views[2].value != "middle!" {
		t.Fatalf("sink value = %q, want middle!", m.views[2].value)
	}

	// An edit outside Value is rejected and reverts the host document.
	events = nil
	batches = nil
	m.edited(2, "FIRST\nmiddle!\nlast")
	if len(events) != 0 {
		t.Fatalf("out-of-span edit dispatched events %+v, want none", events)
	}
	if len(batches) != 1 || len(batches[0]) != 1 || batches[0][0][0] != "doc" {
		t.Fatalf("out-of-span edit revert ops = %v, want single doc op", batches)
	}
	var reverted harmonyDocOp
	if err := json.Unmarshal([]byte(batches[0][0][2].(string)), &reverted); err != nil {
		t.Fatal(err)
	}
	if reverted.Text != "first\nmiddle!\nlast" {
		t.Fatalf("reverted text = %q, want %q", reverted.Text, "first\nmiddle!\nlast")
	}

	// Selection inside Value maps to sink coordinates; outside is ignored.
	events = nil
	m.selectionChanged(2, driver.TextRange{Start: 8, End: 10})
	if len(events) != 1 || events[0].Kind != driver.EventSelectionChange || events[0].Index != 2 || events[0].Count != 4 {
		t.Fatalf("in-span selection events = %+v, want [2..4]", events)
	}
	events = nil
	m.selectionChanged(2, driver.TextRange{Start: 1, End: 3})
	if len(events) != 0 {
		t.Fatalf("out-of-span selection dispatched %+v, want none", events)
	}

	// ItemSelection on the sink maps to document coordinates.
	batches = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemSelection, ID: 2, Selection: driver.TextRange{Start: 1, End: 4}},
	}})
	if len(batches) != 1 || len(batches[0]) != 1 || batches[0][0][0] != "sel" ||
		batches[0][0][2] != float64(7) || batches[0][0][3] != float64(10) {
		t.Fatalf("mapped ItemSelection ops = %v, want [sel 2 7 10]", batches)
	}

	// A document ahead of its ItemInputValue waits until the value arrives.
	batches = nil
	doc2 := &driver.AccessibilityDocument{
		Text:      "first\nmiddle!!\nlast",
		Selection: driver.TextRange{Start: 14, End: 14},
		Value:     driver.TextRange{Start: 6, End: 14},
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemViewProps, ID: 2, ViewProps: &driver.ViewProps{Label: "Code", Document: doc2}},
	}})
	for _, b := range batches {
		for _, op := range b {
			if op[0] == "doc" {
				t.Fatalf("document ahead of value should wait, got %v", op)
			}
		}
	}
	batches = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemInputValue, ID: 2, Value: "middle!!", Count: 1},
	}})
	if len(batches) != 1 || len(batches[0]) != 1 || batches[0][0][0] != "doc" {
		t.Fatalf("matching value should emit doc op, got %v", batches)
	}

	// Clearing Document emits empty "doc" and restores "iv" and "sel".
	batches = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemViewProps, ID: 2, ViewProps: &driver.ViewProps{Label: "Code"}},
	}})
	var sawClearDoc, sawRestoreIV, sawRestoreSel bool
	for _, b := range batches {
		for _, op := range b {
			switch op[0] {
			case "doc":
				if op[2] == "" {
					sawClearDoc = true
				}
			case "iv":
				if op[2] == "middle!!" {
					sawRestoreIV = true
				}
			case "sel":
				sawRestoreSel = true
			}
		}
	}
	if !sawClearDoc || !sawRestoreIV || !sawRestoreSel {
		t.Fatalf("clear document ops = %v (clearDoc=%v iv=%v sel=%v)", batches, sawClearDoc, sawRestoreIV, sawRestoreSel)
	}
}

func TestMounterMaskedInputIgnoresAccessibilityDocument(t *testing.T) {
	var ops [][]any
	s := &surface{submitFn: func(b []byte) {
		var got [][]any
		if err := json.Unmarshal(b, &got); err == nil {
			ops = append(ops, got...)
		}
	}}
	m := newMounter(s)
	s.m = m
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindInput},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemInput, ID: 2, Payload: &driver.InputConfig{Masked: true}},
		{Kind: driver.ItemViewProps, ID: 2, ViewProps: &driver.ViewProps{
			Document: &driver.AccessibilityDocument{Text: "secret", Value: driver.TextRange{Start: 0, End: 6}},
		}},
		{Kind: driver.ItemInputValue, ID: 2, Value: "secret"},
	}})
	for _, op := range ops {
		if op[0] == "doc" {
			t.Fatalf("masked input emitted doc op: %v", op)
		}
	}
}
