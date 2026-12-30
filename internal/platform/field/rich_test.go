package field_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
)

type richField struct {
	editor *richeditor.Session
	tree   *core.Tree
	state  field.State
	posts  []func()
}

func newRichField(t *testing.T, markdown string) *richField {
	t.Helper()
	s, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: richeditor.StarterKit(richeditor.StarterOptions{}), Markdown: markdown})
	if err != nil {
		t.Fatal(err)
	}
	f := &richField{editor: s}
	root := core.NewRoot(core.RootOptions{Clock: core.NewManualClock(time.Time{}), Post: func(fn func()) { f.posts = append(f.posts, fn) }})
	t.Cleanup(root.Dispose)
	tree := core.NewTree(root, core.ApproxTextEngine{})
	tree.SetEnvironment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet})
	tree.Resize(driver.Size{Width: 400, Height: 200}, driver.Geometry{})
	tree.Mount(func(*core.Scope) core.Node { return richeditor.View{Editor: s, AutoFocus: true} })
	f.tree = tree
	f.state.Dispatch = tree.Dispatch
	f.apply(tree.Commit())
	tree.Dispatch(driver.Event{ID: f.state.ID, Kind: driver.EventFocus})
	return f
}

func (f *richField) apply(batch *driver.MountBatch) {
	fs := &f.state
	if batch == nil {
		return
	}
	for _, it := range batch.Items {
		if it.Kind == driver.ItemCreate && it.View == driver.KindInput {
			fs.ID = it.ID
		}
		if it.ID != fs.ID {
			continue
		}
		switch it.Kind {
		case driver.ItemEvents:
			fs.Events = it.Events
		case driver.ItemInputValue:
			fs.Value(it.Value, it.Count)
		case driver.ItemSelection:
			if fs.Select(it.Selection, it.Count) {
				fs.SetSelection(it.Selection)
			}
		}
	}
}

func (f *richField) settle() {
	f.apply(f.tree.Commit())
	for len(f.posts) > 0 {
		fn := f.posts[0]
		f.posts = f.posts[1:]
		fn()
	}
	f.apply(f.tree.Commit())
}

func TestTypingAcrossWindowChange(t *testing.T) {
	f := newRichField(t, "前旧后")
	s, fs := f.editor, &f.state
	st := s.State()
	s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, 2, 3)))
	f.apply(f.tree.Commit())
	for at, letter := range []string{"新", "啊"} {
		fs.Insert(fs.Known(), 0, letter)
		fs.Edited(fs.Known() + letter)
		fs.Selected(driver.TextRange{Start: at + 1, End: at + 1})
	}
	f.settle()
	if sel := s.State().Selection; s.Text() != "前新啊后" || sel.From() != 4 || sel.To() != 4 {
		t.Fatalf("got %q at %d-%d, want 前新啊后 at 4", s.Text(), sel.From(), sel.To())
	}
}

// A software Backspace at a paragraph start joins two paragraphs. The
// next deletion can reach the engine before the larger window reaches UIKit.
func TestBackspaceAcrossWindowChange(t *testing.T) {
	for _, mode := range []string{"settled", "answered", "one-pass", "held", "repeated", "moved", "native move", "switched"} {
		t.Run(mode, func(t *testing.T) {
			tail := "后段"
			if mode == "repeated" {
				tail = "段后"
			}
			f := newRichField(t, "上\n\n前段\n\n"+tail+"\n\n下")
			s, fs := f.editor, &f.state
			move := func(at int) {
				st := s.State()
				s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, at, at)))
			}
			move(8)
			f.apply(f.tree.Commit())
			back := func() {
				text, at := fs.Known(), fs.Selection().Start
				if at == 0 {
					t.Fatal("expected a native character before the caret")
				}
				fs.Insert(text, 1, "")
				fs.Edited(text[:driver.UTF16Offset(text, at-1)] + text[driver.UTF16Offset(text, at):])
				fs.Selected(driver.TextRange{Start: at - 1, End: at - 1})
			}
			back()
			var pending *driver.MountBatch
			want, head := "上\n\n前"+tail+"\n\n下", 5
			switch mode {
			case "settled":
				f.apply(f.tree.Commit())
			case "answered":
				pending = f.tree.Commit()
			case "held":
				back()
				want, head = "上\n\n后段\n\n下", 4
			case "native move":
				fs.Selected(driver.TextRange{Start: 1, End: 1})
				fs.Selected(driver.TextRange{Start: 2, End: 2})
				want, head = "上\n\n前段后段\n\n下", 6
			case "moved":
				move(8)
				want, head = "上\n\n前段后段\n\n下", 8
			case "switched":
				doc, err := richeditor.ParseMarkdown(s.State().Schema, "另段")
				if err != nil {
					t.Fatal(err)
				}
				s.SetContent(doc)
				move(3)
				want, head = "另段", 3
			}
			back()
			f.apply(pending)
			f.settle()
			if sel := s.State().Selection; s.Text() != want || sel.From() != head || sel.To() != head {
				t.Fatalf("got %q at %d-%d, want %q at %d", s.Text(), sel.From(), sel.To(), want, head)
			}
		})
	}
}
