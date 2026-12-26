//go:build ios && !tvos && nsgotest

package ios_test

import (
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTitledScreenAccessibility(t *testing.T) {
	const wait = 5 * time.Second
	var rename, labelNote func(string)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		title := core.NewSignal(cx, "Details")
		note := core.NewSignal(cx, "")
		rename, labelNote = title.Set, note.Set
		nav := base.NewNav(cx, false)
		buttonStyle := core.Style{Width: core.Pt(160), Height: core.Pt(44)}
		return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, open bool, _ func() int) base.NavPage {
			if !open {
				return base.NavPage{Title: "Home", Children: []core.Node{
					base.Button{TestID: "open", Label: "Open details", Style: buttonStyle, OnPress: func(core.PressEvent) { nav.Push(true) }},
				}}
			}
			return base.NavPage{TestID: "details", TitleFunc: title.Get, Children: []core.Node{
				base.Button{TestID: "edit", Label: "Edit", Style: buttonStyle},
				base.Button{TestID: "share", Label: "Share", Style: buttonStyle},
				core.View{TestID: "note", LabelFunc: note.Get, Style: buttonStyle},
			}}
		})
	})
	app.Press("id:open")
	check := func(id, wantLabel string, wantExposed bool) {
		t.Helper()
		app.WaitUntil(wait, func() bool {
			label, exposed, ok := ios.ViewAccessibilityForTest(id)
			return ok && label == wantLabel && exposed == wantExposed
		})
	}
	check("details", "Details", false)
	check("edit", "Edit", true)
	check("share", "Share", true)
	check("note", "", false)

	app.Post(func() { rename("Détails"); labelNote("A note") })
	check("details", "Détails", false)
	check("edit", "Edit", true)
	check("share", "Share", true)
	check("note", "A note", true)
	app.Post(func() { labelNote("") })
	check("note", "", false)
}

// VoiceOver reaches a dialog and what the page shows over it, a sheet and a Topmost overlay, and what the dialog covers only once it closes.
func TestVoiceOverReachesAPageSheetOverADialog(t *testing.T) {
	var dialog, sheet *core.Signal[bool]
	button := func(id string) core.Node {
		return base.Button{TestID: id, Label: id, Style: core.Style{Width: core.Pt(160), Height: core.Pt(44)}}
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dialog, sheet = core.NewSignal(cx, false), core.NewSignal(cx, false)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			button("page"),
			base.Dialog{Open: dialog.Get, Children: []core.Node{button("in-dialog")}},
			core.Show{When: sheet.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Topmost: true, Children: []core.Node{button("in-overlay")}}
			}},
			base.Sheet{Open: sheet.Get, Children: []core.Node{button("in-sheet")}},
		}}
	})
	for _, step := range []struct {
		dialog, sheet bool
		want          map[string]bool
	}{
		{false, false, map[string]bool{"page": true}},
		{true, false, map[string]bool{"page": false, "in-dialog": true}},
		{true, true, map[string]bool{"page": false, "in-dialog": true, "in-overlay": true, "in-sheet": true}},
		{true, false, map[string]bool{"page": false, "in-dialog": true}},
		{false, false, map[string]bool{"page": true}},
	} {
		app.Post(func() { dialog.Set(step.dialog); sheet.Set(step.sheet) })
		for id, want := range step.want {
			app.WaitUntil(5*time.Second, func() bool {
				_, exposed, ok := ios.ViewAccessibilityForTest(id)
				return ok && exposed == want
			})
		}
	}
}

// A custom editor's field reads, to VoiceOver, as its document: the document's text and selection, and any range's boxes where the text that shows it is.
func TestCustomEditorDocumentAccessibility(t *testing.T) {
	text := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.Edges{Top: 80, Left: 20}}, Children: []core.Node{
			core.Text{Ref: text, TestID: "shown", Content: "hello world", Style: core.Style{FontSize: 17}},
			core.Input{TestID: "sink", Label: "Doc", Style: core.Style{Width: core.Pt(1), Height: core.Pt(20)},
				AccessibilityDocument: func() core.AccessibilityDocument {
					return core.AccessibilityDocument{Text: "say: world", Selection: core.TextRange{Start: 6, End: 8},
						Runs: []core.AccessibilityRun{{Start: 5, End: 10, Ref: text, From: 6, To: 11}}}
				}},
		}}
	})
	app.Settle()
	value, selection, rects, shown, ok := ios.DocumentAccessForTest("sink", "shown", 5, 10)
	if !ok {
		t.Fatal("no field or text")
	}
	if value != "say: world" || selection != [2]int{6, 8} {
		t.Fatalf("value %q, selection %v", value, selection)
	}
	if len(rects) != 1 {
		t.Fatalf("world's boxes %v", rects)
	}
	r := rects[0]
	// The text stretches across its parent: "world" starts past "hello " and is only a word wide.
	if r[0] <= shown[0]+10 || r[2] <= 10 || r[2] >= shown[2]/2 || r[1] < shown[1]-1 || r[1]+r[3] > shown[1]+shown[3]+1 {
		t.Errorf("world at %v in a text at %v", r, shown)
	}
	if _, _, rects, _, _ := ios.DocumentAccessForTest("sink", "shown", 0, 4); len(rects) != 0 {
		t.Errorf("a range no text shows has boxes %v", rects)
	}
}
