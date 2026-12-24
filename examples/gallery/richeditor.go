package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
	uirich "github.com/nsgo-dev/nsgo/ui/richeditor"
)

const richDoc = "# Release notes\n\n" +
	"Type [**Markdown**](https://commonmark.org/help/) as you go: `#` and a space makes a heading, `-` a list, `1.` a numbered one, `>` a quote, and `@` mentions someone.\n\n" +
	"- Lists split on Enter\n- Tab indents an item, Shift-Tab outdents it\n  - Nested items keep their place\n\n" +
	"- [x] Undo groups what you type by time\n- [ ] Input methods compose in the line\n\n" +
	"> Select text for the bubble menu, or use Mod-B and Mod-I.\n\n" +
	"## Details\n\n" +
	"| Key | In a table |\n| --- | --- |\n| Tab | The next cell, a new row after the last |\n| Shift-Tab | The previous cell |\n\n" +
	"Drag a column's or row's border to resize it, and the grips on the table's edges to select and move rows and columns.\n\n" +
	"<details>\n<summary>What a fold hides</summary>\n\nPress the arrow before a summary line to open or close it. Folds hold any blocks:\n\n- lists\n- tables, and other folds\n\n</details>\n\n" +
	"---\n\n```\nsession, _ := richeditor.NewSession(richeditor.SessionConfig{Markdown: text})\n```\n"

var richPeople = []string{"Ada Lovelace", "Alan Turing", "Grace Hopper", "Katherine Johnson", "Linus Torvalds", "Margaret Hamilton"}

// richSample is richDoc as JSON, its table's columns sized so FullWidth shows.
func richSample() string {
	s, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: richExtensions(nil, nil, false), Markdown: richDoc})
	if err != nil {
		panic(err)
	}
	tr := s.State().Tr()
	s.State().Doc.Descendants(func(n *richeditor.Node, pos int, parent *richeditor.Node, index int) bool {
		if parent != nil && parent.Type.Name == "tableRow" {
			tr.SetNodeAttribute(pos, "colwidth", []any{[]float64{90, 160}[index]})
		}
		return true
	})
	s.Dispatch(tr)
	return s.JSON()
}

func richExtensions(open func(href string), key func(key string) bool, fullWidth bool) []richeditor.Extension {
	return append(richeditor.StarterKit(richeditor.StarterOptions{Link: richeditor.LinkOptions{Open: open}}),
		richeditor.TableKit(richeditor.TableOptions{FullWidth: fullWidth}),
		richeditor.Details(),
		richeditor.Mention(richeditor.MentionOptions{Suggestion: richeditor.SuggestionOptions{OnKey: key}}))
}

// richKnobs are the page's options, and docs each content as last edited.
type richKnobs struct {
	content, placeholder                                        *core.Signal[string]
	editable, auto, linkHint, fullWidth, toolbar, custom, menus *core.Signal[bool]
	markdown                                                    *core.Signal[bool]
	maxHeight, offset                                           *core.Signal[float64]
	placement                                                   *core.Signal[core.Placement]
	docs                                                        map[string]string
}

// richEditorDemo is ui/richeditor's View under its Toolbar, with the same
// buttons in its bubble menu, beside its options.
func richEditorDemo(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	on := func(v bool) *core.Signal[bool] { return core.NewSignal(cx, v) }
	k := &richKnobs{content: core.NewSignal(cx, "document"), placeholder: core.NewSignal(cx, tr.RichPlaceholder()),
		editable: on(true), auto: on(false), linkHint: on(true), fullWidth: on(true), toolbar: on(true), custom: on(false), menus: on(true), markdown: on(false),
		maxHeight: core.NewSignal(cx, 240.0), offset: core.NewSignal(cx, 4.0), placement: core.NewSignal(cx, core.PlaceTop),
		docs: map[string]string{"document": richSample()}}
	stage := core.Dynamic(func(*core.Scope) core.Node {
		// A session's extensions and content are its own: these make another.
		content, fullWidth := k.content.Get(), k.fullWidth.Get()
		return core.Func(func(cx *core.Scope) core.Node { return richEditorStage(cx, k, content, fullWidth) })
	})
	return stagePage(cx, stage,
		Section{Title: tr.TerminalOptions(), Note: "richeditor.View", Children: []core.Node{
			choiceKnob("Content", k.content, options([]string{"document", "empty"}, tr.RichDocument(), tr.RichEmpty())...),
			Knob{Name: "Placeholder", Control: ui.Input{Label: "Placeholder", Value: k.placeholder.Get, OnChange: k.placeholder.Set}},
			boolKnob("Editable", k.editable),
			choiceKnob("Height", k.auto, options([]bool{false, true}, tr.RichFill(), tr.RichAuto())...),
			core.Show{When: k.auto.Get, Then: func(*core.Scope) core.Node { return numberKnob("MaxHeight", k.maxHeight, 60, 600, 20) }},
			boolKnob("LinkHint", k.linkHint),
			boolKnob("FullWidth", k.fullWidth),
			boolKnob("Toolbar", k.toolbar),
			boolKnob("Styles", k.custom),
			boolKnob("Markdown", k.markdown),
		}},
		Section{Title: tr.RichBubbleMenu(), Note: "View.BubbleMenu", Children: []core.Node{
			boolKnob("BubbleMenu", k.menus),
			choiceKnob("Placement", k.placement, options([]core.Placement{core.PlaceTop, core.PlaceBottom}, tr.RichAbove(), tr.RichBelow())...),
			numberKnob("Offset", k.offset, 1, 24, 1),
		}},
	)
}

// richLook is the look the Styles knob gives the editor's parts and the
// controls around it, over ui's.
type richLook struct {
	bar, button, menuButton core.Style
	editor                  richeditor.Styles
}

func (k *richKnobs) look() richLook {
	if !k.custom.Get() {
		return richLook{}
	}
	round := func(ink core.Color) core.Style {
		return core.Style{CornerRadius: ui.RadiusFull, Hover: &core.Style{Background: ui.Alpha(ink, 0.12)}, Active: &core.Style{Background: ui.Alpha(ink, 0.2)}}
	}
	button := round(core.ColorAccent)
	button.Selected = &core.Style{Background: ui.Alpha(core.ColorAccent, 0.18), Color: core.ColorAccent}
	menuButton := round(ui.ColorOnLight)
	menuButton.Color, menuButton.Selected = ui.ColorOnLight, &core.Style{Background: ui.Alpha(ui.ColorOnLight, 0.24)}
	return richLook{
		bar:        core.Style{Background: core.ColorSurface, CornerRadius: ui.RadiusCard, BorderWidth: 1, BorderColor: core.ColorBorder, Padding: core.All(4)},
		button:     button,
		menuButton: menuButton,
		editor: richeditor.Styles{
			BubbleMenu:   core.Style{Background: ui.ColorLight, BorderColor: ui.ColorLight, CornerRadius: 19},
			TaskCheckbox: core.Style{CornerRadius: 8, Selected: &core.Style{Background: core.ColorSuccess, BorderColor: core.ColorSuccess, Color: core.ColorBackground}},
		},
	}
}

// richEditorStage is the editor on content, with a list of who to mention and
// a handle that drags blocks, both the app's.
func richEditorStage(cx *core.Scope, k *richKnobs, content string, fullWidth bool) core.Node {
	tr := locales.For(cx)
	// mentionKey is the mention list's keys, set once the list is made.
	var mentionKey func(key string) bool
	session, err := richeditor.NewSession(richeditor.SessionConfig{JSON: k.docs[content],
		Extensions: richExtensions(func(href string) { cx.OpenURL(href, nil) }, func(key string) bool { return mentionKey(key) }, fullWidth)})
	if err != nil {
		return core.Text{Content: err.Error()}
	}
	rev := core.NewSignal(cx, 0)
	stop := session.Subscribe(func(*richeditor.State, []*richeditor.Transaction) { rev.Update(func(n int) int { return n + 1 }) })
	cx.Cleanup(func() {
		stop()
		k.docs[content] = session.JSON()
	})
	cx.Effect(func() { session.SetEditable(k.editable.Get()) })
	ref := &richeditor.Ref{}
	picked := core.NewSignal(cx, 0)

	button := func(icon func() *core.SVG, label, command, active string, args richeditor.Attrs, style core.Style) core.Node {
		return uirich.ToolbarButton{Icon: icon, Label: label, Command: command, Active: active, Args: args, Style: style}
	}
	marks := func(style core.Style) core.Node {
		return ui.ToolbarGroup{Children: []core.Node{
			button(lucide.Bold, tr.RichBold(), "toggleBold", "bold", nil, style),
			button(lucide.Italic, tr.RichItalic(), "toggleItalic", "italic", nil, style),
			button(lucide.Strikethrough, tr.RichStrike(), "toggleStrike", "strike", nil, style),
			button(lucide.Code, tr.RichCode(), "toggleCode", "code", nil, style),
			button(lucide.Highlighter, tr.RichHighlight(), "toggleHighlight", "highlight", nil, style),
		}}
	}
	bar := core.Dynamic(func(*core.Scope) core.Node {
		if !k.toolbar.Get() {
			return nil
		}
		look := k.look()
		style := look.button
		group := func(children ...core.Node) core.Node { return ui.ToolbarGroup{Children: children} }
		bar := uirich.Toolbar{Editor: session, TestID: "rich-toolbar", Label: tr.RichToolbar(), Style: look.bar,
			Children: []core.Node{
				group(button(lucide.Undo2, tr.RichUndo(), "undo", "", nil, style), button(lucide.Redo2, tr.RichRedo(), "redo", "", nil, style)),
				ui.ToolbarSeparator{},
				marks(style),
				ui.ToolbarSeparator{},
				group(button(lucide.Heading1, tr.RichHeading(1), "toggleHeading", "heading", richeditor.Attrs{"level": 1}, style),
					button(lucide.Heading2, tr.RichHeading(2), "toggleHeading", "heading", richeditor.Attrs{"level": 2}, style)),
				ui.ToolbarSeparator{},
				group(button(lucide.List, tr.RichBulletList(), "toggleBulletList", "bulletList", nil, style),
					button(lucide.ListOrdered, tr.RichOrderedList(), "toggleOrderedList", "orderedList", nil, style),
					button(lucide.ListChecks, tr.RichTaskList(), "toggleTaskList", "taskList", nil, style),
					button(lucide.TextQuote, tr.RichQuote(), "toggleBlockquote", "blockquote", nil, style)),
				ui.ToolbarSeparator{},
				group(button(lucide.Table, tr.RichTable(), "insertTable", "", richeditor.Attrs{"rows": 3, "cols": 3, "withHeaderRow": true}, style),
					button(lucide.TableCellsMerge, tr.RichMergeCells(), "mergeCells", "", nil, style)),
			}}
		// Where it does not fit it scrolls in one row.
		return core.Scroll{Horizontal: true, HideIndicator: true, Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{bar}}
	})

	suggestion := func() *richeditor.SuggestionState {
		rev.Get()
		return richeditor.SuggestionStateOf(session.State(), "mention")
	}
	matches := func() []string {
		s := suggestion()
		var out []string
		if s == nil || !s.Active {
			return nil
		}
		for _, p := range richPeople {
			if strings.Contains(strings.ToLower(p), strings.ToLower(s.Query)) {
				out = append(out, p)
			}
		}
		return out
	}
	insert := func(name string) {
		session.RunNamed("insertMention", richeditor.Attrs{"id": name, "label": name})
		picked.Set(0)
	}
	// With no one to list, the keys stay the editor's.
	mentionKey = func(key string) bool {
		list := core.Untracked(cx, matches)
		if len(list) == 0 {
			return false
		}
		at := min(picked.GetUntracked(), len(list)-1)
		switch key {
		case "ArrowDown":
			picked.Set((at + 1) % len(list))
		case "ArrowUp":
			picked.Set((at + len(list) - 1) % len(list))
		case "Enter", "Tab":
			insert(list[at])
		default:
			return false
		}
		return true
	}
	mentions := core.Show{When: func() bool { return len(matches()) > 0 }, Then: func(cx *core.Scope) core.Node {
		return core.Overlay{Placement: core.PlaceBottom, Offset: 4, TestID: "rich-mentions",
			AnchorBounds: func() core.Bounds {
				if s := suggestion(); s != nil {
					return ref.PageBounds(s.From)
				}
				return core.Bounds{}
			},
			StyleFunc: func() core.Style {
				return ui.FinOf(cx).Menu().Over(core.Style{CornerRadius: ui.RadiusControl + 2, Padding: core.All(4), Width: core.Pt(220), BorderWidth: 1})
			},
			Children: []core.Node{
				core.Each(matches, func(s string) string { return s }, func(cx *core.Scope, name func() string, i func() int) core.Node {
					item := core.View{
						Role:    core.RoleMenuItem,
						OnPress: func(core.PressEvent) { insert(name()) },
						Style:   core.Style{Padding: core.Symmetric(4, 8), CornerRadius: ui.RadiusControl - 2},
						StyleFunc: func() core.Style {
							if i() == picked.Get() {
								return core.Style{Background: core.ColorAccent.Faded(0.15)}
							}
							return core.Style{}
						},
						Children: []core.Node{core.Text{ContentFunc: name, Style: ui.TypeBody}},
					}
					item.NoFocus = true
					return item
				}),
			}}
	}}
	textSelected := core.NewMemo(cx, func() bool {
		rev.Get()
		sel := session.State().Selection
		_, text := sel.(*richeditor.TextSelection)
		return text && !sel.Empty() && session.Editable()
	})
	editor := core.Dynamic(func(*core.Scope) core.Node {
		look := k.look()
		v := uirich.View{Editor: session, Ref: ref, TestID: "rich", Label: tr.DemoRichEditor(), Placeholder: k.placeholder.Get(), Styles: look.editor,
			StyleFunc: func() core.Style {
				if k.auto.Get() {
					return core.Style{MaxHeight: core.Pt(core.Points(k.maxHeight.Get()))}
				}
				return core.Style{FlexGrow: 1, MinHeight: core.Pt(0)}
			}}
		if k.menus.Get() {
			v.BubbleMenuPlacement, v.BubbleMenuOffset = k.placement.Get(), core.Points(k.offset.Get())
			v.BubbleMenu = func() core.Node {
				if !textSelected.Get() {
					return nil
				}
				return uirich.Toolbar{Label: tr.RichToolbar(), Children: []core.Node{marks(look.menuButton)}}
			}
		}
		if !k.linkHint.Get() {
			v.LinkHint = func(base.LinkHint) core.Node { return nil }
		}
		return v
	})
	// On desktops a handle beside the block holding the selection drags it
	// to another place, which the editor's drop cursor shows. It stands in
	// the editor's margin, clear of a task's checkbox and a fold's marker.
	box := new(core.Ref)
	handle := core.Show{When: func() bool { return core.Untracked(cx, cx.Env().Desktop) }, Then: func(cx *core.Scope) core.Node {
		at := func() int {
			rev.Get()
			st := session.State()
			from, _, ok := richeditor.DragSource(st, st.Selection.From())
			if !ok {
				return -1
			}
			if sel := richeditor.SelectionFindFrom(st.Doc.Resolve(from), 1, true); sel != nil {
				return sel.Head()
			}
			return from
		}
		grip := core.View{
			Label: tr.RichDragBlock(),
			Role:  core.RoleButton,
			Style: core.Style{Width: core.Pt(14), Height: core.Pt(20), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{
				core.Icon{SVGFunc: lucide.GripVertical, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: core.ColorTextMuted}},
			},
		}
		grip.NoFocus = true
		grip.Responder = &core.Responder{Claims: []core.TouchClaim{{OnMove: true}}, Keep: true,
			OnGrant: func(e core.ResponderEvent) {
				session.DragBlock(session.State().Selection.From(), float64(e.PagePosition.X), float64(e.PagePosition.Y))
			},
			OnMove:      func(e core.ResponderEvent) { session.DragTo(float64(e.PagePosition.X), float64(e.PagePosition.Y)) },
			OnRelease:   func(core.ResponderEvent) { session.EndDrag() },
			OnTerminate: func(core.ResponderEvent) { session.DragTo(-1, -1e6); session.EndDrag() }}
		return core.Overlay{Placement: core.PlaceLeft, Offset: 2, TestID: "rich-drag-handle",
			AnchorBounds: func() core.Bounds {
				if pos := at(); pos >= 0 {
					b := ref.PageBounds(pos)
					if in, ok := box.Bounds(); ok {
						b.Origin.X = in.Origin.X + 17 // Its border and padding.
					}
					return b
				}
				return core.Bounds{}
			},
			Children: []core.Node{grip}}
	}}
	source := core.Show{When: k.markdown.Get, Then: func(*core.Scope) core.Node {
		md := core.Text{ContentFunc: func() string { rev.Get(); return session.Markdown() }, Style: ui.TypeCode.Merge(core.Style{Padding: core.All(12), Color: core.ColorText})}
		md.Selectable = core.SelectableOn
		return core.Scroll{
			Style:    core.Style{FlexBasis: core.Pt(180), FlexShrink: core.NoShrink, CornerRadius: ui.RadiusControl, BorderWidth: 1, BorderColor: core.ColorBorder},
			Children: []core.Node{md},
		}
	}}
	return core.VStack(
		core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Gap: 8},
		bar,
		core.View{Ref: box,
			Style: core.Style{MinHeight: core.Pt(0), CornerRadius: ui.RadiusInset, Overflow: core.Hidden, BorderWidth: 1, BorderColor: core.ColorBorder},
			StyleFunc: func() core.Style {
				if k.auto.Get() {
					return core.Style{FlexShrink: core.Shrink(1)}
				}
				return core.Style{FlexGrow: 1}
			},
			Children: []core.Node{editor}},
		mentions,
		core.Show{When: k.editable.Get, Then: func(*core.Scope) core.Node { return handle }},
		source,
	)
}
