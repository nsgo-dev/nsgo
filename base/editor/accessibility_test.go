package editor_test

import (
	"fmt"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func findView(v *nsgotest.View, keep func(*nsgotest.View) bool) *nsgotest.View {
	if keep(v) {
		return v
	}
	for _, c := range v.Children {
		if f := findView(c, keep); f != nil {
			return f
		}
	}
	return nil
}

func units(s string, from, to int) string {
	u := utf16.Encode([]rune(s))
	if from < 0 || to > len(u) || from > to {
		return "<out of range>"
	}
	return string(utf16.Decode(u[from:to]))
}

// The sink reports the editor's whole text and primary selection to screen readers, with the rows in view placed on the texts that show them (#4813).
func TestEditorAccessibilityDocument(t *testing.T) {
	const text = "package main\n\tfmt.Println(\"🚲\")\n\nend"
	ref := &editor.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return editor.Editor{Ref: ref, TestID: "editor", Language: "go", Label: "Code", DefaultValue: text,
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, AccessibilityDocuments: true}))
	app.Settle()
	app.Post(func() {
		ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 1, Column: 5}, Head: editor.Position{Line: 1, Column: 12}}})
	})
	app.Settle()
	root := app.Find("id:editor")
	field := findView(root, func(v *nsgotest.View) bool { return v.Props.Document != nil })
	if field == nil {
		t.Fatal("the sink reports no document")
	}
	doc := field.Props.Document
	if doc.Text != text {
		t.Fatalf("text %q", doc.Text)
	}
	if doc.Selection != (core.TextRange{Start: 18, End: 25}) {
		t.Fatalf("selection %+v", doc.Selection)
	}
	byID := func(id core.NodeID) *nsgotest.View {
		return findView(root, func(v *nsgotest.View) bool { return v.ID == id })
	}
	shows := func(r core.TextRange) (string, core.NodeID) {
		t.Helper()
		p := doc.Pieces(r)
		if len(p) != 1 {
			t.Fatalf("%v: pieces %+v", r, p)
		}
		v := byID(p[0].View)
		if v == nil || v.Kind != nsgotest.KindText {
			t.Fatalf("%v: %+v is on no text", r, p[0])
		}
		return units(v.Text, p[0].From, p[0].To), p[0].View
	}
	println, second := shows(doc.Selection)
	if println != "Println" {
		t.Errorf("selection shows %q", println)
	}
	// The tab shows as the spaces it expands to.
	if tab, row := shows(core.TextRange{Start: 13, End: 14}); tab != "    " || row != second {
		t.Errorf("tab shows %q", tab)
	}
	if bike, _ := shows(core.TextRange{Start: 27, End: 29}); bike != "🚲" {
		t.Errorf("emoji shows %q", bike)
	}
	if first, row := shows(core.TextRange{Start: 0, End: 7}); first != "package" || row == second {
		t.Errorf("first row shows %q", first)
	}
	empty := doc.Pieces(core.TextRange{Start: 32, End: 32})
	if len(empty) != 1 || empty[0].From != 0 || empty[0].To != 0 || empty[0].View == second {
		t.Errorf("caret on the empty line %+v", empty)
	}
}

// A platform whose screen readers read no document, such as HarmonyOS, which reports itself as Android, gets none.
func TestEditorAccessibilityDocumentOnlyWhereRead(t *testing.T) {
	for _, reads := range []bool{false, true} {
		t.Run(fmt.Sprint(reads), func(t *testing.T) {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return editor.Editor{TestID: "editor", DefaultValue: "x", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)}}
			}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, AccessibilityDocuments: reads}))
			app.Settle()
			if got := findView(app.Find("id:editor"), func(v *nsgotest.View) bool { return v.Props.Document != nil }) != nil; got != reads {
				t.Errorf("the sink reports a document %v where screen readers read documents %v", got, reads)
			}
		})
	}
}

// The document says which of its units the sink's text stands for: what was typed just before the caret, emptied once the caret leaves it, or the selection an empty sink replaces.
func TestEditorAccessibilityDocumentValueIsTheSink(t *testing.T) {
	ref := &editor.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return editor.Editor{Ref: ref, TestID: "editor", Label: "Code", DefaultValue: "one\ntwo", AutoFocus: true,
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, AccessibilityDocuments: true}))
	app.Settle()
	app.Post(func() {
		ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 1, Column: 3}, Head: editor.Position{Line: 1, Column: 3}}})
	})
	app.Settle()
	app.Type("role:textbox", "😀s")
	app.Settle()
	field := findView(app.Find("id:editor"), func(v *nsgotest.View) bool { return v.Props.Document != nil })
	doc := field.Props.Document
	if doc.Text != "one\ntwo😀s" || field.Text != "😀s" {
		t.Fatalf("text %q, sink %q", doc.Text, field.Text)
	}
	if doc.Value != (core.TextRange{Start: 7, End: 10}) || doc.Selection != (core.TextRange{Start: 10, End: 10}) {
		t.Fatalf("value %+v, selection %+v", doc.Value, doc.Selection)
	}
	// Moving the caret empties the sink: its text no longer stands before it.
	app.Post(func() {
		ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 0, Column: 1}, Head: editor.Position{Line: 0, Column: 3}}})
	})
	app.Settle()
	field = findView(app.Find("id:editor"), func(v *nsgotest.View) bool { return v.Props.Document != nil })
	if doc := field.Props.Document; field.Text != "" || doc.Value != (core.TextRange{Start: 1, End: 3}) || doc.Selection != doc.Value {
		t.Fatalf("sink %q, value %+v, selection %+v", field.Text, doc.Value, doc.Selection)
	}
}

// A new selection needs fresh ranges, but the same immutable document text (#7491).
func TestEditorAccessibilitySelectionReusesText(t *testing.T) {
	ref := &editor.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return editor.Editor{Ref: ref, TestID: "editor", DefaultValue: "a\r\n中",
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, AccessibilityDocuments: true}))
	document := func(want string, offset int) string {
		app.Settle()
		field := findView(app.Find("id:editor"), func(v *nsgotest.View) bool { return v.Props.Document != nil })
		doc := field.Props.Document
		if doc.Text != want || doc.Selection != (core.TextRange{Start: offset, End: offset}) {
			t.Fatalf("text %q, selection %+v, want %q at %d", doc.Text, doc.Selection, want, offset)
		}
		return doc.Text
	}
	before := document("a\n中", 0)
	app.Post(func() {
		p := editor.Position{Line: 1, Column: 1}
		ref.SetSelections([]editor.Selection{{Anchor: p, Head: p}})
	})
	if after := document("a\n中", 3); unsafe.StringData(before) != unsafe.StringData(after) {
		t.Error("moving the caret rebuilt the document text")
	}
	app.Post(func() { ref.Edit([]editor.Edit{{Text: "😀\n"}}) })
	document("😀\na\n中", 6)
	app.Post(func() { ref.Run(editor.Undo) })
	document("a\n中", 3)
	app.Post(func() { ref.Run(editor.Redo) })
	document("😀\na\n中", 6)
}
