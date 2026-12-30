package field_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
)

func TestInputBeforeSelection(t *testing.T) {
	root := core.NewRoot(core.RootOptions{})
	defer root.Dispose()
	tree := core.NewTree(root, core.ApproxTextEngine{})
	var ref core.Ref
	var edits, moves []core.InputSnapshot
	var reported []core.TextRange
	snapshot := func() core.InputSnapshot {
		b, ok := ref.InputBefore()
		if !ok {
			t.Fatal("missing native snapshot")
		}
		return b
	}
	tree.Mount(func(*core.Scope) core.Node {
		// Keep the app's value empty while the user edits the field.
		return core.Input{Ref: &ref, NativeEdits: true, Value: func() string { return "" },
			OnChange: func(string) { edits = append(edits, snapshot()) },
			OnSelectionChange: func(r core.TextRange) {
				moves = append(moves, snapshot())
				reported = append(reported, r)
			}}
	})
	fs := field.State{Dispatch: tree.Dispatch}
	for _, it := range tree.Commit().Items {
		if it.Kind == driver.ItemCreate && it.View == driver.KindInput {
			fs.ID = it.ID
		}
		if it.Kind == driver.ItemEvents && it.ID == fs.ID {
			fs.Events = it.Events
		}
	}
	start, end := core.TextRange{}, core.TextRange{Start: 1, End: 1}
	fs.Edited("a")
	fs.Selected(end)
	fs.Selected(start)
	fs.Selected(end)
	fs.Edited("")
	fs.Selected(start)

	empty, after := core.InputSnapshot{}, core.InputSnapshot{Text: "a", Selection: end}
	if want := []core.InputSnapshot{empty, after}; !slices.Equal(edits, want) {
		t.Errorf("OnChange snapshots %+v, want %+v", edits, want)
	}
	if want := []core.InputSnapshot{after, after, {Text: "a"}, empty}; !slices.Equal(moves, want) {
		t.Errorf("OnSelectionChange snapshots %+v, want %+v", moves, want)
	}
	if want := []core.TextRange{end, start, end, start}; !slices.Equal(reported, want) {
		t.Errorf("native selections %v, want %v", reported, want)
	}
}
