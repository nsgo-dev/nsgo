package field_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
)

func snapshotField(t *testing.T, input core.Input) *field.State {
	t.Helper()
	root := core.NewRoot(core.RootOptions{})
	t.Cleanup(root.Dispose)
	tree := core.NewTree(root, core.ApproxTextEngine{})
	tree.Mount(func(*core.Scope) core.Node { return input })
	fs := field.State{Dispatch: tree.Dispatch}
	for _, it := range tree.Commit().Items {
		if it.Kind == driver.ItemCreate && it.View == driver.KindInput {
			fs.ID = it.ID
		}
		if it.Kind == driver.ItemEvents && it.ID == fs.ID {
			fs.Events = it.Events
		}
	}
	return &fs
}

func TestInputBeforeSelection(t *testing.T) {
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
	// Keep the app's value empty while the user edits the field.
	fs := snapshotField(t, core.Input{Ref: &ref, NativeEdits: true, Value: func() string { return "" },
		OnChange: func(string) { edits = append(edits, snapshot()) },
		OnSelectionChange: func(r core.TextRange) {
			moves = append(moves, snapshot())
			reported = append(reported, r)
		}})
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

func TestInputBeforePendingSelection(t *testing.T) {
	caret := func(at int) core.TextRange { return core.TextRange{Start: at, End: at} }
	for _, name := range []string{"clear", "consecutive edits", "replacement", "confirmed edit", "independent move"} {
		t.Run(name, func(t *testing.T) {
			var ref core.Ref
			var got, want core.InputSnapshot
			var ok, confirmed bool
			var calls int
			record := func() {
				got, ok = ref.InputBefore()
				calls++
			}
			fs := snapshotField(t, core.Input{Ref: &ref, NativeEdits: true,
				OnChange:            func(string) { record() },
				OnSelectionChange:   func(core.TextRange) { record() },
				OnCompositionChange: func(core.Composition) { record() }})
			fs.Edited("abc")
			fs.Selected(caret(3))
			calls = 0
			switch name {
			case "clear":
				fs.Value("", fs.Count)
				fs.Edited("x")
			case "consecutive edits":
				fs.SetSelection(caret(2))
				fs.Edited("a")
				calls = 0
				fs.Edited("")
			case "replacement":
				fs.Value("ab", fs.Count)
				fs.CompositionReplacement = core.TextRange{Start: 1, End: 2}
				fs.Compose(true, "n", nil, nil, "ab")
			case "confirmed edit":
				fs.Value("", fs.Count)
				fs.SetSelection(caret(0))
				fs.Edited("x")
				confirmed = true
			case "independent move":
				fs.Value("ab", fs.Count)
				fs.SetSelection(caret(2))
				fs.Selected(caret(1))
				confirmed = true
				want = core.InputSnapshot{Text: "ab", Selection: caret(2)}
			}
			if calls != 1 || ok != confirmed || got != want {
				t.Fatalf("%d callbacks, InputBefore = %+v, %t, want one with %+v, %t", calls, got, ok, want, confirmed)
			}
		})
	}
}
