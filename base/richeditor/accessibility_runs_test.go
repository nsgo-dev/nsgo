package richeditor_test

import (
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/base/richeditor"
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

// The spoken document places each range on the text that shows it, so screen readers find any range on screen.
func TestAccessibilityDocumentRuns(t *testing.T) {
	exts := append(richeditor.StarterKit(richeditor.StarterOptions{}), richeditor.Mention(richeditor.MentionOptions{}))
	s, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: exts, JSON: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"🚲 "},{"type":"mention","attrs":{"id":"7","label":"Alice"}},{"type":"text","text":" now"}]},{"type":"paragraph"},{"type":"paragraph","content":[{"type":"text","text":"next"}]}]}`})
	if err != nil {
		t.Fatal(err)
	}
	app := nsgotest.Start(t, view(s), desktop())
	app.Settle()
	root := app.Find("id:rich")
	field := findView(root, func(v *nsgotest.View) bool { return v.Props.Document != nil })
	if field == nil {
		t.Fatal("no field reports the document")
	}
	doc := field.Props.Document
	if doc.Text != "🚲 @Alice now\n\nnext" {
		t.Fatalf("text %q", doc.Text)
	}
	byID := func(id core.NodeID) *nsgotest.View {
		return findView(root, func(v *nsgotest.View) bool { return v.ID == id })
	}
	for _, c := range []struct {
		r    core.TextRange
		want string
	}{{core.TextRange{Start: 10, End: 13}, "now"}, {core.TextRange{Start: 15, End: 19}, "next"}, {core.TextRange{Start: 16, End: 18}, "ex"}, {core.TextRange{Start: 0, End: 2}, "🚲"}} {
		pieces := doc.Pieces(c.r)
		if len(pieces) != 1 {
			t.Fatalf("%v: pieces %+v", c.r, pieces)
		}
		v := byID(pieces[0].View)
		if v == nil || v.Kind != nsgotest.KindText {
			t.Fatalf("%v: piece %+v is on no text", c.r, pieces[0])
		}
		if got := units(v.Text, pieces[0].From, pieces[0].To); got != c.want {
			t.Errorf("%v: shows %q, want %q", c.r, got, c.want)
		}
	}
	// The mention reads as its name and shows as one piece of its line.
	mention := doc.Pieces(core.TextRange{Start: 4, End: 6})
	if len(mention) != 1 || mention[0].To <= mention[0].From {
		t.Fatalf("mention pieces %+v", mention)
	}
	line := doc.Pieces(core.TextRange{Start: 0, End: 13})
	if len(line) != 1 || line[0].View != mention[0].View {
		t.Fatalf("first line pieces %+v", line)
	}
	// A caret on the empty line stands in that line's text.
	caret := doc.Pieces(core.TextRange{Start: 14, End: 14})
	if len(caret) != 1 || caret[0].From != 0 || caret[0].To != 0 || caret[0].View == line[0].View || caret[0].View == doc.Pieces(core.TextRange{Start: 15, End: 19})[0].View {
		t.Fatalf("caret pieces %+v", caret)
	}
	// A line break between blocks shows nowhere.
	if p := doc.Pieces(core.TextRange{Start: 13, End: 14}); len(p) != 0 {
		t.Fatalf("line break pieces %+v", p)
	}
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 6, 9)))
	app.Settle()
	field = findView(app.Find("id:rich"), func(v *nsgotest.View) bool { return v.Props.Document != nil })
	if got := field.Props.Document.Selection; got != (core.TextRange{Start: 10, End: 13}) {
		t.Errorf("selection %+v", got)
	}
}

// The document says which of its units the sink's text stands for, which the sink writes as the document does, mentions included, so a backend showing the document in the field maps edits there back to the sink. A block the document reads as a line of its own ends the sink's window.
func TestAccessibilityDocumentValueIsTheSink(t *testing.T) {
	exts := append(richeditor.StarterKit(richeditor.StarterOptions{}), richeditor.Mention(richeditor.MentionOptions{}))
	s, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: exts, JSON: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"intro"}]},{"type":"image","attrs":{"src":"bike.png","alt":"A bike"}},{"type":"paragraph","content":[{"type":"text","text":"🚲 "},{"type":"mention","attrs":{"id":"7","label":"Alice"}},{"type":"text","text":" now"}]},{"type":"paragraph","content":[{"type":"text","text":"next"}]}]}`})
	if err != nil {
		t.Fatal(err)
	}
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Settle()
	// The caret after "now".
	app.Post(func() { s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 21, 21))) })
	app.Settle()
	field := findView(app.Find("id:rich"), func(v *nsgotest.View) bool { return v.Props.Document != nil })
	doc := field.Props.Document
	if doc.Text != "intro\nA bike\n🚲 @Alice now\nnext" {
		t.Fatalf("text %q", doc.Text)
	}
	if field.Text != "🚲 @Alice now\u2029next" {
		t.Fatalf("sink %q", field.Text)
	}
	if got := units(doc.Text, doc.Value.Start, doc.Value.End); got != "🚲 @Alice now\nnext" {
		t.Fatalf("value stands for %q (%+v)", got, doc.Value)
	}
	if doc.Selection.Start-doc.Value.Start != field.Selection.Start {
		t.Fatalf("selection %+v in the document, %+v in the sink at %d", doc.Selection, field.Selection, doc.Value.Start)
	}
	// A selection empties the sink, which typing puts in its place.
	app.Post(func() { s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 18, 21))) })
	app.Settle()
	field = findView(app.Find("id:rich"), func(v *nsgotest.View) bool { return v.Props.Document != nil })
	if field.Text != "" || field.Props.Document.Value != field.Props.Document.Selection {
		t.Fatalf("sink %q, value %+v, selection %+v", field.Text, field.Props.Document.Value, field.Props.Document.Selection)
	}
}
