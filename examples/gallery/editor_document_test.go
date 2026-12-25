package main

import (
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	uieditor "github.com/nsgo-dev/nsgo/ui/editor"
	uirich "github.com/nsgo-dev/nsgo/ui/richeditor"
)

// documentField is the field under selector that reports a document, and the part of its text the field's value stands for.
func documentField(t *testing.T, app *nsgotest.App, selector string) (*nsgotest.AccessibilityDocument, string) {
	t.Helper()
	var find func(v *nsgotest.View) *nsgotest.View
	find = func(v *nsgotest.View) *nsgotest.View {
		if v.Props.Document != nil {
			return v
		}
		for _, c := range v.Children {
			if f := find(c); f != nil {
				return f
			}
		}
		return nil
	}
	field := find(app.Find(selector))
	if field == nil {
		t.Fatalf("no field in %s reports a document", selector)
	}
	d := field.Props.Document
	u := utf16.Encode([]rune(d.Text))
	if d.Value.Start < 0 || d.Value.End > len(u) || d.Value.Start > d.Value.End {
		t.Fatalf("value %+v outside %q", d.Value, d.Text)
	}
	return d, string(utf16.Decode(u[d.Value.Start:d.Value.End]))
}

// The rich and code editors report their documents where screen readers read them, the web included, and typing there, through the platform's own input, lands in the document the field reports.
func TestEditorsReportTheirDocumentsAsTheyAreTyped(t *testing.T) {
	s, err := richeditor.NewSession(richeditor.SessionConfig{
		Extensions: append(richeditor.StarterKit(richeditor.StarterOptions{}), richeditor.Mention(richeditor.MentionOptions{})),
		JSON:       `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Coffee with "},{"type":"mention","attrs":{"id":"7","label":"Alice"}}]},{"type":"paragraph","content":[{"type":"text","text":"Second line"}]}]}`})
	if err != nil {
		t.Fatal(err)
	}
	reads := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(core.DefaultTheme())
		reads = core.Untracked(cx, cx.Env().ReadsAccessibilityDocuments)
		return core.View{Style: core.Style{Gap: 12}, Children: []core.Node{
			uirich.View{Editor: s, TestID: "rich", Label: "Note", Style: core.Style{Width: core.Pt(360), Height: core.Pt(160)}},
			uieditor.Editor{TestID: "code", Label: "Code", DefaultValue: "func main() {\n}", Style: core.Style{Width: core.Pt(360), Height: core.Pt(160)}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, AccessibilityDocuments: true}))
	app.Settle()
	if !reads {
		t.Skip("screen readers here read no custom editor's document")
	}
	if d, _ := documentField(t, app, "id:rich"); d.Text != "Coffee with @Alice\nSecond line" {
		t.Fatalf("rich editor reports %q", d.Text)
	}
	app.Press("id:rich-editor-content >> text:Second line")
	app.Settle()
	app.Post(func() { s.Dispatch(s.State().Tr().SetSelection(richeditor.SelectionAtEnd(s.State().Doc))) })
	app.Settle()
	app.Type("id:rich >> role:textbox", "!")
	app.Settle()
	d, value := documentField(t, app, "id:rich")
	if d.Text != "Coffee with @Alice\nSecond line!" || d.Selection != (core.TextRange{Start: 31, End: 31}) {
		t.Fatalf("rich editor reports %q selecting %+v after typing", d.Text, d.Selection)
	}
	if value != "Coffee with @Alice\nSecond line!" {
		t.Fatalf("the rich editor's field stands for %q", value)
	}

	app.Press("id:code >> text:func main() {")
	app.Settle()
	app.Type("id:code >> role:textbox", "x")
	app.Settle()
	d, value = documentField(t, app, "id:code")
	if len(d.Text) != len("func main() {\n}")+1 || value != "x" || d.Selection.End != d.Value.End {
		t.Fatalf("code editor reports %q selecting %+v, its field standing for %q", d.Text, d.Selection, value)
	}
}
