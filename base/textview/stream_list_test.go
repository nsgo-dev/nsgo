package textview_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTextViewStreamsNestedListItemsInPlace(t *testing.T) {
	const initial = "> - Completed outer\n> - Active outer\n>   - Completed middle\n>   - Active middle\n>\n>     7. Completed inner\n>     8. Current"
	var md *core.Signal[string]
	var selection core.TextSelection
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			TestID:          "report",
			MarkdownFunc:    md.Get,
			Options:         textview.Options{Streaming: true},
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selection = s },
			StreamingCaret:  core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
		}
	}, nsgotest.Offscreen())

	type mountedItem struct{ text, row *nsgotest.View }
	findItem := func(label string) mountedItem {
		v := app.Find("text:/^" + label + "/")
		return mountedItem{v, v.Parent.Parent}
	}
	resident := map[string]mountedItem{}
	for _, label := range []string{"Completed outer", "Active outer", "Completed middle", "Active middle", "Completed inner", "Current"} {
		resident[label] = findItem(label)
	}
	update := func(next, tail string) {
		t.Helper()
		app.Post(func() { md.Set(next) })
		app.Settle()
		for label, want := range resident {
			got := findItem(label)
			if got != want || got.text.ID != want.text.ID || got.row.ID != want.row.ID {
				t.Errorf("%q was remounted: text %d → %d, row %d → %d", label, want.text.ID, got.text.ID, want.row.ID, got.row.ID)
			}
		}
		carets := app.Query("id:caret")
		if len(carets) != 1 || carets[0].Parent.Parent != findItem(tail).text {
			t.Fatalf("want one caret at %q, got %d carets\n%s", tail, len(carets), app.Dump())
		}
	}

	continued := initial + " text continues"
	update(continued, "Current text continues")
	app.Find("text:7.")
	app.Find("text:8.")

	unchecked := continued + "\n>     9. [ ] Check item"
	update(unchecked, "Check item")
	if app.Find("role:checkbox").Props.Checked {
		t.Fatal("new task is checked")
	}
	resident["Check item"] = findItem("Check item")

	checked := continued + "\n>     9. [x] Check item"
	update(checked, "Check item")
	if !app.Find("role:checkbox").Props.Checked {
		t.Fatal("updated task is unchecked")
	}
	app.Find("text:✓")

	appended := checked + "\n>     10. Last item"
	update(appended, "Last item")
	app.Find("text:10.")
	app.SelectTextRange("id:report", "text:Check item", 0, "text:/^Last item/", len("Last item"))
	if !strings.Contains(selection.Markdown, "- [x] Check item") || !strings.Contains(selection.Markdown, "10. Last item") {
		t.Errorf("selection lost task state or numbering: %q", selection.Markdown)
	}

	resident["Last item"] = findItem("Last item")
	update(appended+"\n\nAfter list", "After list")
	delete(resident, "Last item")
	update(checked, "Check item")
	if app.Exists("text:/^Last item/") {
		t.Fatal("removed list item stayed mounted")
	}
}

func TestTextViewStreamsTightToLooseListInPlace(t *testing.T) {
	const initial = "- First ![icon](https://example.com/a.png)\n- Second"
	var md *core.Signal[string]
	var selection core.TextSelection
	renderImages := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			TestID:          "report",
			MarkdownFunc:    md.Get,
			Options:         textview.Options{Streaming: true},
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selection = s },
			RenderImage: func(_ *core.Scope, img textview.Image) core.Node {
				renderImages++
				return core.View{TestID: "img", Style: core.Style{Width: core.Pt(16), Height: core.Pt(16)}}
			},
			StreamingCaret: core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
		}
	}, nsgotest.Offscreen())

	firstText := app.Find("text:/^First/")
	secondText := app.Find("text:/^Second/")
	imgView := app.Find("id:img")
	if renderImages != 1 {
		t.Fatalf("initial RenderImage calls = %d, want 1", renderImages)
	}

	app.SelectTextRange("id:report", "text:/^First/", 0, "text:/^Second/", len("Second"))
	if strings.Contains(selection.Markdown, "\n\n") || !strings.Contains(selection.HTML, "<li>Second</li>") {
		t.Fatalf("tight list selection unexpectedly loose: md=%q html=%q", selection.Markdown, selection.HTML)
	}

	// Appending an item after a blank line flips List.Loose from false to true.
	app.Post(func() { md.Set(initial + "\n\n- Third") })
	app.Settle()

	if got := app.Find("text:/^First/"); got != firstText || got.ID != firstText.ID {
		t.Fatalf("first item text remounted on tight->loose transition: %d -> %d", firstText.ID, got.ID)
	}
	if got := app.Find("text:/^Second/"); got != secondText || got.ID != secondText.ID {
		t.Fatalf("second item text remounted on tight->loose transition: %d -> %d", secondText.ID, got.ID)
	}
	if got := app.Find("id:img"); got != imgView || got.ID != imgView.ID {
		t.Fatalf("inline image remounted on tight->loose transition: %d -> %d", imgView.ID, got.ID)
	}
	if renderImages != 1 {
		t.Fatalf("RenderImage called again on tight->loose transition: %d, want 1", renderImages)
	}
	carets := app.Query("id:caret")
	if len(carets) != 1 || carets[0].Parent.Parent != app.Find("text:/^Third/") {
		t.Fatalf("want one caret at Third, got %d\n%s", len(carets), app.Dump())
	}

	app.SelectTextRange("id:report", "text:/^First/", 0, "text:/^Third/", len("Third"))
	if !strings.Contains(selection.Markdown, "\n\n- Second\n\n- Third") {
		t.Fatalf("loose list selection lost loose Markdown spacing: %q", selection.Markdown)
	}
	if !strings.Contains(selection.HTML, "<li>\n<p>Second</p>\n</li>") {
		t.Fatalf("loose list selection lost loose HTML paragraphs: %q", selection.HTML)
	}
}

func TestTextViewTaskDoneDoesNotCascadeIntoNestedLists(t *testing.T) {
	bodyColor := core.RGB(0x111111)
	mutedColor := core.RGB(0x777777)
	codeColor := core.RGB(0x0055aa)

	makeMD := func(parentChecked bool) string {
		box := " "
		if parentChecked {
			box = "x"
		}
		return "- [" + box + "] Parent task\n\n" +
			"  Second paragraph\n\n" +
			"  - Child bullet 1\n" +
			"  - Child bullet 2 with **bold** and `code`\n" +
			"  - [ ] Unchecked child task\n" +
			"  - [x] Checked child task\n" +
			"    - Grandchild bullet\n"
	}

	styles := textview.Styles{
		textview.PartRoot:     {Color: bodyColor},
		textview.PartCode:     {Color: codeColor},
		textview.PartTaskDone: {Color: mutedColor, TextDecoration: core.TextDecorationLineThrough},
	}
	classes := textview.Classes{
		textview.PartTaskDone: "opacity-50",
	}

	hasOpacityAncestor := func(v *nsgotest.View, want float32) bool {
		for p := v; p != nil; p = p.Parent {
			if p.Style.Opacity == want {
				return true
			}
		}
		return false
	}

	assertState := func(t *testing.T, app *nsgotest.App, parentDone bool) {
		t.Helper()
		wantParentColor := bodyColor
		wantParentDec := core.TextDecoration(0)
		if parentDone {
			wantParentColor = mutedColor
			wantParentDec = core.TextDecorationLineThrough
		}

		for _, label := range []string{"Parent task", "Second paragraph"} {
			v := app.Find("text:" + label)
			sp := app.Span("text:" + label)
			if sp.Style.Color != wantParentColor || sp.Style.Decoration != wantParentDec {
				t.Errorf("%q (parentDone=%v): color=%08x dec=%v, want color=%08x dec=%v",
					label, parentDone, sp.Style.Color, sp.Style.Decoration, wantParentColor, wantParentDec)
			}
			if got := hasOpacityAncestor(v, 0.5); got != parentDone {
				t.Errorf("%q (parentDone=%v): PartTaskDone class opacity-50 ancestor = %v, want %v", label, parentDone, got, parentDone)
			}
		}

		// Nested bullets and unchecked child task never inherit PartTaskDone.
		for _, label := range []string{"Child bullet 1", "bold", "Unchecked child task", "Grandchild bullet"} {
			v := app.Find("text:/" + label + "/")
			sp := app.Span("text:" + label)
			if sp.Style.Color != bodyColor || sp.Style.Decoration != 0 {
				t.Errorf("nested %q (parentDone=%v): color=%08x dec=%v, want body=%08x dec=0",
					label, parentDone, sp.Style.Color, sp.Style.Decoration, bodyColor)
			}
			if hasOpacityAncestor(v, 0.5) {
				t.Errorf("nested %q (parentDone=%v) unexpectedly inherited PartTaskDone class opacity-50", label, parentDone)
			}
		}
		codeSpan := app.Span("text:code")
		if codeSpan.Style.Color != codeColor || codeSpan.Style.Decoration != 0 {
			t.Errorf("nested inline code (parentDone=%v): color=%08x dec=%v, want color=%08x dec=0",
				parentDone, codeSpan.Style.Color, codeSpan.Style.Decoration, codeColor)
		}

		// Checked child task still gets PartTaskDone on its own text (but not its grandchild list).
		checkedChild := app.Find("text:Checked child task")
		checkedChildSpan := app.Span("text:Checked child task")
		if checkedChildSpan.Style.Color != mutedColor || checkedChildSpan.Style.Decoration != core.TextDecorationLineThrough {
			t.Errorf("checked child task (parentDone=%v): color=%08x dec=%v, want muted=%08x line-through",
				parentDone, checkedChildSpan.Style.Color, checkedChildSpan.Style.Decoration, mutedColor)
		}
		if !hasOpacityAncestor(checkedChild, 0.5) {
			t.Errorf("checked child task missing PartTaskDone class opacity-50")
		}
	}

	// 1. Static paths: top-level Markdown and static r.blocks (<details open>, live == nil).
	for _, tc := range []struct {
		name string
		md   string
	}{
		{"top_level", makeMD(true)},
		{"details_static", "<details open><summary>Tasks</summary>\n\n" + makeMD(true) + "\n</details>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sel core.TextSelection
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return textview.TextView{
					TestID:          "doc",
					Markdown:        tc.md,
					Selectable:      true,
					OnTextSelection: func(s core.TextSelection) { sel = s },
					Styles:          styles,
					Classes:         classes,
				}
			}, nsgotest.Offscreen())

			assertState(t, app, true)

			app.SelectTextRange("id:doc", "text:Parent task", 0, "text:Grandchild bullet", len("Grandchild bullet"))
			for _, want := range []string{"- [x] Parent task", "Second paragraph", "- Child bullet 1", "- [ ] Unchecked child task", "- [x] Checked child task", "- Grandchild bullet"} {
				if !strings.Contains(sel.Markdown, want) {
					t.Errorf("selection Markdown missing %q:\n%s", want, sel.Markdown)
				}
			}
			if !strings.Contains(sel.HTML, `<input type="checkbox" checked disabled>`) || !strings.Contains(sel.HTML, `<input type="checkbox" disabled>`) {
				t.Errorf("selection HTML lost checkbox inputs:\n%s", sel.HTML)
			}
		})
	}

	// 2. Streaming path: reactive Done toggling updates PartTaskDone in place without remounting.
	t.Run("streaming_reactive_toggle", func(t *testing.T) {
		var md *core.Signal[string]
		var sel core.TextSelection
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			md = core.NewSignal(cx, makeMD(false))
			return textview.TextView{
				TestID:          "doc",
				MarkdownFunc:    md.Get,
				Options:         textview.Options{Streaming: true},
				Selectable:      true,
				OnTextSelection: func(s core.TextSelection) { sel = s },
				Styles:          styles,
				Classes:         classes,
			}
		}, nsgotest.Offscreen())

		assertState(t, app, false)
		parentID := app.Find("text:Parent task").ID
		childID := app.Find("text:Child bullet 1").ID
		uncheckedID := app.Find("text:Unchecked child task").ID
		checkedID := app.Find("text:Checked child task").ID

		// Toggle parent task to checked in place.
		app.Post(func() { md.Set(makeMD(true)) })
		app.Settle()
		assertState(t, app, true)
		if got := app.Find("text:Parent task").ID; got != parentID {
			t.Fatalf("parent task text remounted on Done toggle: %d -> %d", parentID, got)
		}
		if got := app.Find("text:Child bullet 1").ID; got != childID {
			t.Fatalf("nested bullet remounted on parent Done toggle: %d -> %d", childID, got)
		}
		if got := app.Find("text:Unchecked child task").ID; got != uncheckedID {
			t.Fatalf("unchecked child task remounted on parent Done toggle: %d -> %d", uncheckedID, got)
		}
		if got := app.Find("text:Checked child task").ID; got != checkedID {
			t.Fatalf("checked child task remounted on parent Done toggle: %d -> %d", checkedID, got)
		}

		// Selection serialization across the toggled checked parent and nested items stays intact.
		app.SelectTextRange("id:doc", "text:Parent task", 0, "text:Grandchild bullet", len("Grandchild bullet"))
		if !strings.Contains(sel.Markdown, "- [x] Parent task") || !strings.Contains(sel.Markdown, "- [ ] Unchecked child task") {
			t.Errorf("streaming selection Markdown lost task structure:\n%s", sel.Markdown)
		}
		if !strings.Contains(sel.HTML, `<input type="checkbox" checked disabled>`) || !strings.Contains(sel.HTML, `<input type="checkbox" disabled>`) {
			t.Errorf("streaming selection HTML lost checkbox inputs:\n%s", sel.HTML)
		}

		// Toggle parent task back to unchecked in place.
		app.Post(func() { md.Set(makeMD(false)) })
		app.Settle()
		assertState(t, app, false)
		if got := app.Find("text:Parent task").ID; got != parentID {
			t.Fatalf("parent task text remounted on uncheck toggle: %d -> %d", parentID, got)
		}
	})
}
