package core_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// focusList is a list of rows that take the focus, with what they and the frame around the list heard of it.
type focusList struct {
	app  *nsgotest.App
	cx   *core.Scope
	list *core.Ref
	rows *core.Signal[[]int]
	refs map[int]*core.Ref
	log  []string
}

func startFocusList(t *testing.T, count int, keyed, input bool) *focusList {
	f := &focusList{list: new(core.Ref), refs: map[int]*core.Ref{}}
	ids := make([]int, count)
	for i := range ids {
		ids[i] = i
	}
	heard := func(what string) func() { return func() { f.log = append(f.log, what) } }
	f.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		f.cx, f.rows = cx, core.NewSignalFunc(cx, ids, nil)
		l := core.List{Ref: f.list, Style: core.Style{Height: core.Pt(200)}, EstimatedSize: 50,
			Count: func() int { return len(f.rows.Get()) },
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				ref := new(core.Ref)
				id := func() string {
					i := f.rows.Get()[row.Index()]
					f.refs[i] = ref
					return fmt.Sprint("row-", i)
				}
				style := core.Style{Height: core.Pt(50)}
				if input {
					return core.View{TestIDFunc: id, Style: style, OnFocusOut: heard("row out"), Children: []core.Node{core.Input{Ref: ref, OnBlur: heard("blur")}}}
				}
				return core.View{Ref: ref, TestIDFunc: id, Style: style, OnPress: func(core.PressEvent) {}, OnBlur: heard("blur"), OnFocusOut: heard("row out")}
			}}
		if keyed {
			l.Key = func(i int) any { return f.rows.Get()[i] }
		}
		return core.View{OnFocusOut: heard("out"), Children: []core.Node{l}}
	}, nsgotest.Size(200, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	return f
}

// focus gives row id the focus, as the user reaching it does.
func (f *focusList) focus(t *testing.T, id int) {
	t.Helper()
	f.refs[id].Focus()
	f.app.Settle()
	if !f.refs[id].HoldsFocus() || len(f.log) != 0 {
		t.Fatalf("row %d does not take the focus, heard %q\n%s", id, f.log, f.app.Dump())
	}
}

// remove takes row id out of the list, as an app that deleted it does.
func (f *focusList) remove(id int) {
	f.rows.Set(slices.DeleteFunc(slices.Clone(f.rows.GetUntracked()), func(i int) bool { return i == id }))
}

// A row that goes lets go of the focus as any removed view does, whether its cell hides or shows another row at once.
func TestListRowThatGoesLosesTheFocus(t *testing.T) {
	for _, c := range []struct {
		name         string
		count, row   int
		keyed, input bool
	}{
		{"cell hides", 3, 1, true, false},
		{"cell shows another row", 100, 1, true, false},
		{"last row", 3, 2, true, false},
		{"no keys", 3, 2, false, false},
		{"keys of the live rows", 5000, 1, true, false},
		{"input, cell hides", 3, 1, true, true},
		{"input, cell shows another row", 100, 1, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := startFocusList(t, c.count, c.keyed, c.input)
			f.focus(t, c.row)
			f.remove(c.row)
			f.app.Settle()
			if core.FocusedRef(f.cx) != nil {
				t.Errorf("the focus stays in the cell of the row that went\n%s", f.app.Dump())
			}
			if want := []string{"blur", "row out", "out"}; !slices.Equal(f.log, want) {
				t.Errorf("heard %q, want %q", f.log, want)
			}
			// The row that takes its place can have it next.
			next := f.rows.GetUntracked()[min(c.row, len(f.rows.GetUntracked())-1)]
			f.log = nil
			f.focus(t, next)
		})
	}
}

// The focus an app moves as it removes the row stays where the app put it.
func TestListRowThatGoesLeavesAFocusMovedOn(t *testing.T) {
	for _, first := range []string{"focus", "remove"} {
		t.Run(first+" first", func(t *testing.T) {
			f := startFocusList(t, 100, true, false)
			f.focus(t, 1)
			if first == "focus" {
				f.refs[2].Focus()
				f.remove(1)
			} else {
				f.remove(1)
				f.refs[2].Focus()
			}
			f.app.Settle()
			if !f.app.Find("id:row-2").Focused {
				t.Fatalf("row 2 lost the focus it was given\n%s", f.app.Dump())
			}
			if n := len(slices.DeleteFunc(slices.Clone(f.log), func(s string) bool { return s != "blur" })); n != 1 {
				t.Errorf("OnBlur ran %d times, want once: %q", n, f.log)
			}
		})
	}
}

// A focused row that scrolls out of view, or that others move, keeps its cell and the focus.
func TestListRowThatStaysKeepsTheFocus(t *testing.T) {
	f := startFocusList(t, 100, true, false)
	f.focus(t, 1)
	f.list.ScrollTo(core.Point{Y: 4000}, false)
	f.app.Settle()
	f.remove(0)
	f.app.Settle()
	if !f.app.Find("id:row-1").Focused || core.FocusedRef(f.cx) == nil || len(f.log) != 0 {
		t.Fatalf("row 1 lost the focus, heard %q\n%s", f.log, f.app.Dump())
	}
}
