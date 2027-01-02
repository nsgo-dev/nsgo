//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInputCompositionHoldsValueAndSelectionAndCommits(t *testing.T) {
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
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindInput},
		{Kind: driver.ItemInsert, ID: 4, Parent: 1},
		{Kind: driver.ItemInput, ID: 4, Payload: &driver.InputConfig{}},
		{Kind: driver.ItemEvents, ID: 4, Events: (1 << driver.EventChangeText) | (1 << driver.EventCompositionChange) | (1 << driver.EventSelectionChange)},
	}})
	events, batches = nil, nil

	// User types "a", then starts composing "ni" at offset 1.
	s.event([]js.Value{js.ValueOf("input"), js.ValueOf(4), js.ValueOf(0), js.ValueOf(0), js.ValueOf("a")})
	s.event([]js.Value{js.ValueOf("compose"), js.ValueOf(4), js.ValueOf(1), js.ValueOf(1), js.ValueOf("ni")})
	if len(events) != 2 || events[0].Kind != driver.EventChangeText || events[0].Text != "a" ||
		events[1].Kind != driver.EventCompositionChange || events[1].Text != "ni" || events[1].Finished {
		t.Fatalf("events after compose start = %+v", events)
	}

	// App sets Value and Selection during composition: both must be held.
	batches = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemInputValue, ID: 4, Value: "held", Count: 1},
		{Kind: driver.ItemSelection, ID: 4, Selection: driver.TextRange{Start: 1, End: 3}, Count: 2},
	}})
	if len(batches) != 0 {
		t.Fatalf("expected Value and Selection to be held during composition, got ops %v", batches)
	}
	if m.views[4].value != "a" {
		t.Fatalf("view value mutated during composition: %q", m.views[4].value)
	}

	// Cancelling the composition applies the held value and selection.
	events = nil
	s.event([]js.Value{js.ValueOf("compose"), js.ValueOf(4), js.ValueOf(0), js.ValueOf(0), js.ValueOf("")})
	if len(events) != 1 || events[0].Kind != driver.EventCompositionChange || !events[0].Finished {
		t.Fatalf("events after cancel = %+v, want finished composition", events)
	}
	if m.views[4].value != "held" {
		t.Fatalf("view value after cancel = %q, want held", m.views[4].value)
	}
	if len(batches) != 1 || len(batches[0]) != 2 ||
		batches[0][0][0] != "iv" || batches[0][0][2] != "held" ||
		batches[0][1][0] != "sel" || batches[0][1][2] != float64(1) || batches[0][1][3] != float64(3) {
		t.Fatalf("ops after cancel = %v, want iv(held) and sel(1,3)", batches)
	}

	// CommitComposition without a held value commits the active preview text first, then ends composition.
	events, batches = nil, nil
	s.event([]js.Value{js.ValueOf("compose"), js.ValueOf(4), js.ValueOf(1), js.ValueOf(4), js.ValueOf("!")})
	events = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCommitComposition, ID: 4},
	}})
	if len(events) != 2 || events[0].Kind != driver.EventChangeText || events[0].Text != "held!" ||
		events[1].Kind != driver.EventCompositionChange || !events[1].Finished {
		t.Fatalf("events after CommitComposition = %+v, want ChangeText(held!) then finished composition", events)
	}
	if m.views[4].value != "held!" {
		t.Fatalf("view value after CommitComposition = %q, want held!", m.views[4].value)
	}
	if len(batches) != 1 || len(batches[0]) != 2 || batches[0][0][0] != "cc" || batches[0][1][0] != "iv" || batches[0][1][2] != "held!" {
		t.Fatalf("ops after CommitComposition = %v, want cc + iv(held!)", batches)
	}

	// CommitComposition with a held value replaces the composition without reporting an edit for it.
	events, batches = nil, nil
	s.event([]js.Value{js.ValueOf("compose"), js.ValueOf(4), js.ValueOf(1), js.ValueOf(5), js.ValueOf("hao")})
	events, batches = nil, nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemInputValue, ID: 4, Value: "", Count: m.fieldState(m.views[4]).Count},
		{Kind: driver.ItemCommitComposition, ID: 4},
	}})
	if len(events) != 1 || events[0].Kind != driver.EventCompositionChange || !events[0].Finished {
		t.Fatalf("events after CommitComposition with held value = %+v, want only finished composition", events)
	}
	if m.views[4].value != "" {
		t.Fatalf("view value after replaced composition = %q, want empty", m.views[4].value)
	}
	if len(batches) != 1 || len(batches[0]) != 2 || batches[0][0][0] != "cc" || batches[0][1][0] != "iv" || batches[0][1][2] != "" {
		t.Fatalf("ops after replaced composition = %v, want cc + iv(\"\")", batches)
	}

	// CommitComposition with no active composition does nothing.
	events, batches = nil, nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCommitComposition, ID: 4},
	}})
	if len(events) != 0 || len(batches) != 0 {
		t.Fatalf("idle CommitComposition produced events=%+v batches=%v", events, batches)
	}
}
