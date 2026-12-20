package ui

import (
	"reflect"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// Command is a command palette as Raycast's: a bare search
// field over the app's commands, ranked as they match and under their
// sections, the first one lit and Return running it. A row shows an icon,
// a label with a description, and the item's Trailing and shortcut at its
// end. Put it in a CommandDialog, or anywhere with a height of its own.
type Command struct {
	Items func() []base.CommandItem
	// Placeholder and SearchLabel are the field's, EmptyText what shows while none matches, LoadingText while Loading: all have words of their own.
	Placeholder, SearchLabel, EmptyText, LoadingText string
	// PlaceholderFunc, SearchLabelFunc, EmptyTextFunc and LoadingTextFunc replace those strings and may change while the palette shows.
	PlaceholderFunc, SearchLabelFunc, EmptyTextFunc, LoadingTextFunc func() string
	// Empty shows in EmptyText's place while none matches.
	Empty core.Node
	// Header and Footer go above the search bar and below the rows, and SearchSuffix after the field, as they are.
	Header, Footer, SearchSuffix core.Node
	// RenderItem draws a row's content in CommandRow's place, inside the row that keeps its highlight, padding and choosing; RenderGroup draws a group's heading inside ui's heading row.
	RenderItem  func(base.CommandEntry) core.Node
	RenderGroup func(base.CommandGroup) core.Node
	// Query makes the query the app's, nil for the field's own, from
	// DefaultQuery.
	Query         func() *string
	DefaultQuery  string
	OnQueryChange func(query string)
	// Filter replaces base.FilterCommands, and NoFilter leaves the items to
	// the app, as a search it answers itself.
	Filter   func(items []base.CommandItem, query string) []base.CommandItem
	NoFilter bool
	// ExpandOnSearch shows the field alone until the query holds more than
	// spaces, then the Height of Style.
	ExpandOnSearch bool
	// Loading takes the rows' place with LoadingText, Error with what it
	// says, while it says something.
	Loading func() bool
	Error   func() string
	// InputSource and KeepInputSource are base.Command's.
	InputSource     string
	KeepInputSource bool
	// Ref's Focus, Highlight and MatchedCount are the palette's.
	Ref               *base.CommandRef
	AutoFocus         bool
	OnSelect          func(id string)
	OnHighlightChange func(highlighted *string)
	// OnCancel hears Escape with no query.
	OnCancel func()
	// Label names the list for assistive technology.
	Label  string
	TestID string
	// Style merges over the palette's.
	Style core.Style
}

// Render implements core.Node.
func (c Command) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	placeholder, placeholderFunc := textBinding(c.Placeholder, c.PlaceholderFunc, "", func() string { return locales.CommandSearchPlaceholder(cx) })
	searchLabel, searchLabelFunc := textBinding(c.SearchLabel, c.SearchLabelFunc, "", func() string { return locales.CommandSearch(cx) })
	loading, loadingFunc := textBinding(c.LoadingText, c.LoadingTextFunc, "", func() string { return locales.CommandLoading(cx) })
	label := c.Label
	if label == "" {
		label = locales.CommandList(cx)
	}
	style, expanded := core.Style{MinHeight: core.Pt(0)}.Merge(c.Style), core.Style{}
	if c.ExpandOnSearch {
		style.Height, expanded.Height = core.Length{}, style.Height
	}
	empty := c.Empty
	if empty == nil {
		emptyText, emptyTextFunc := textBinding(c.EmptyText, c.EmptyTextFunc, "", func() string { return locales.CommandNoMatches(cx) })
		empty = commandMessage(cx, emptyText, emptyTextFunc)
	}
	var row func(*core.Scope, base.CommandRow) core.Node
	if c.RenderItem == nil {
		row = commandRow
	}
	group, groupLook := listGroupStyle(cx)
	group.Padding = core.Symmetric(8, 10)
	return base.Command{Items: c.Items, Query: c.Query, DefaultQuery: c.DefaultQuery, OnQueryChange: c.OnQueryChange, Filter: c.Filter, NoFilter: c.NoFilter,
		Placeholder: placeholder, PlaceholderFunc: placeholderFunc, SearchLabel: searchLabel, SearchLabelFunc: searchLabelFunc, AutoFocus: c.AutoFocus, Ref: c.Ref, OnSelect: c.OnSelect, OnHighlightChange: c.OnHighlightChange,
		OnCancel: c.OnCancel, ExpandOnSearch: c.ExpandOnSearch, ExpandedStyle: expanded, Loading: c.Loading, Error: c.Error,
		InputSource: c.InputSource, KeepInputSource: c.KeepInputSource, Label: label, TestID: c.TestID, Style: style,
		SearchBarStyle: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.All(18), FlexShrink: core.NoShrink},
		Header:         c.Header, Footer: c.Footer, SearchPrefix: core.Icon{SVGFunc: lucide.Search, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}.WithColor(core.ColorTextMuted)}, SearchSuffix: c.SearchSuffix,
		SearchField: func(in core.Input) core.Node {
			in.Style = in.Style.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: 15, Padding: core.All(0), BorderWidth: 0, Background: core.Transparent})
			in.StyleFunc = func() core.Style {
				return core.Style{Color: colors.Text(), PlaceholderColor: colors.Faint(), CaretColor: colors.Accent(), SelectionColor: cx.Palette().Selection}
			}
			return in
		},
		ListStyle: core.Style{FlexGrow: 1, Padding: core.Edges{Right: 8, Bottom: 12, Left: 8}},
		ItemStyle: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.All(10), CornerRadius: RadiusCard, Disabled: Dimmed()},
		ItemStyleFunc: func() core.Style {
			return core.Style{Focus: &core.Style{Background: Alpha(colors.Text(), 0.1)}, Checked: &core.Style{Background: Alpha(colors.Text(), 0.04)}}
		},
		GroupStyle: group, GroupStyleFunc: groupLook, NoSeparator: true,
		Empty: empty, Pending: commandMessage(cx, loading, loadingFunc),
		RenderError: func(message string) core.Node { return commandMessage(cx, message, nil) },
		Row:         row, RenderItem: c.RenderItem, RenderGroup: c.RenderGroup}
}

// commandMessage is what shows in a palette's rows' place.
func commandMessage(_ *core.Scope, text string, textFunc func() string) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Padding: core.All(16), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		Children: []core.Node{core.Text{Content: text, ContentFunc: textFunc, LiveRegion: core.LiveRegionPolite,
			Style: TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter}).WithColor(core.ColorTextMuted)}}}
}

// CommandRow draws what a Command's row shows: the entry's icon or Leading, its label over its description, then its Trailing and shortcut. A RenderItem can wrap it or put it beside what it adds.
func CommandRow(cx *core.Scope, e base.CommandEntry) core.Node {
	var children []core.Node
	switch {
	case e.Leading != nil:
		children = append(children, core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{e.Leading}})
	case e.Icon != nil:
		children = append(children, core.Icon{SVG: e.Icon, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), FlexShrink: core.NoShrink}.WithColor(core.ColorText)})
	}
	text := []core.Node{core.Text{Content: e.Label, MaxLines: 1, Style: TypeBody.WithColor(core.ColorText)}}
	if e.Description != "" {
		text = append(text, core.Text{Content: e.Description, MaxLines: 1, Style: TypeCaption.WithColor(core.ColorTextMuted)})
	}
	children = append(children, core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: text})
	if e.Trailing != nil {
		children = append(children, e.Trailing)
	}
	if e.ShortcutLabel != "" {
		children = append(children, core.Show{
			When: func() bool { return showShortcuts(cx) },
			Then: func(*core.Scope) core.Node {
				return core.Text{Content: e.ShortcutLabel, MaxLines: 1, Style: TypeCaption.Merge(core.Style{FlexShrink: core.NoShrink}).WithColor(core.ColorTextMuted)}
			},
		})
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: children}
}

// commandRow is the recycled stock row of ui.Command: it keeps its views alive
// across list cell reuse and updates each slot in place.
func commandRow(cx *core.Scope, row base.CommandRow) core.Node {
	colors := ColorsOf(cx)
	label := core.NewMemo(cx, func() string { return row.Entry().Label })
	desc := core.NewMemo(cx, func() string { return row.Entry().Description })
	icon := core.NewMemo(cx, func() *core.SVG {
		e := row.Entry()
		if e.Leading != nil {
			return nil
		}
		return e.Icon
	})
	shortcut := core.NewMemo(cx, func() string { return row.Entry().ShortcutLabel })
	hasLeading := core.NewMemo(cx, func() bool { return row.Entry().Leading != nil })

	leading := core.View{
		Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		StyleFunc: func() core.Style {
			if !hasLeading.Get() {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{}
		},
		Children: commandSlotNodes(cx, colors, func() core.Node { return row.Entry().Leading }),
	}
	glyph := core.Icon{
		SVGFunc: icon.Get,
		Style:   core.Style{Width: core.Pt(20), Height: core.Pt(20), FlexShrink: core.NoShrink},
		StyleFunc: func() core.Style {
			if icon.Get() == nil {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{Color: colors.Text()}
		},
	}
	text := core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.Text{ContentFunc: label.Get, MaxLines: 1, Style: TypeBody.WithColor(core.ColorText)},
			core.Text{
				ContentFunc: desc.Get,
				MaxLines:    1,
				Style:       TypeCaption,
				StyleFunc: func() core.Style {
					if desc.Get() == "" {
						return core.Style{Display: core.DisplayNone}
					}
					return core.Style{Color: colors.Muted()}
				},
			},
		},
	}
	shortcutText := core.Text{
		ContentFunc: shortcut.Get,
		MaxLines:    1,
		Style:       TypeCaption.Merge(core.Style{FlexShrink: core.NoShrink}),
		StyleFunc: func() core.Style {
			if shortcut.Get() == "" || !showShortcuts(cx) {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{Color: colors.Muted()}
		},
	}
	trailing := commandSlotNodes(cx, colors, func() core.Node { return row.Entry().Trailing })
	children := make([]core.Node, 0, 4+len(trailing))
	children = append(children, leading, glyph, text)
	children = append(children, trailing...)
	children = append(children, shortcutText)
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: children}
}

type commandSlotKind uint8

const (
	commandSlotNone commandSlotKind = iota
	commandSlotText
	commandSlotIcon
	commandSlotBadge
	commandSlotView
	commandSlotOther
)

type commandSlot struct {
	kind  commandSlotKind
	text  core.Text
	icon  core.Icon
	badge Badge
	view  core.View
	other core.Node
}

func classifyCommandSlot(n core.Node) commandSlot {
	if n == nil {
		return commandSlot{kind: commandSlotNone}
	}
	if t, ok := recyclableCommandText(n); ok {
		return commandSlot{kind: commandSlotText, text: t}
	}
	if ic, ok := recyclableCommandIcon(n); ok {
		return commandSlot{kind: commandSlotIcon, icon: ic}
	}
	if b, ok := n.(Badge); ok {
		return commandSlot{kind: commandSlotBadge, badge: b}
	}
	if v, ok := recyclableCommandView(n); ok {
		return commandSlot{kind: commandSlotView, view: v}
	}
	return commandSlot{kind: commandSlotOther, other: n}
}

func recyclableCommandText(n core.Node) (core.Text, bool) {
	var t core.Text
	switch v := n.(type) {
	case core.Text:
		t = v
	case *core.Text:
		if v == nil {
			return core.Text{}, false
		}
		t = *v
	default:
		return core.Text{}, false
	}
	rest := t
	rest.Class, rest.ClassFunc = "", nil
	rest.Content, rest.ContentFunc = "", nil
	rest.Style, rest.StyleFunc = core.Style{}, nil
	rest.Label, rest.LabelFunc = "", nil
	rest.Hint, rest.HintFunc = "", nil
	rest.TestID, rest.TestIDFunc = "", nil
	if !reflect.ValueOf(rest).IsZero() {
		return core.Text{}, false
	}
	return t, true
}

func recyclableCommandIcon(n core.Node) (core.Icon, bool) {
	var ic core.Icon
	switch v := n.(type) {
	case core.Icon:
		ic = v
	case *core.Icon:
		if v == nil {
			return core.Icon{}, false
		}
		ic = *v
	default:
		return core.Icon{}, false
	}
	rest := ic
	rest.SVG, rest.SVGFunc = nil, nil
	rest.Style, rest.StyleFunc = core.Style{}, nil
	rest.Label, rest.LabelFunc = "", nil
	if !reflect.ValueOf(rest).IsZero() {
		return core.Icon{}, false
	}
	return ic, true
}

func recyclableCommandView(n core.Node) (core.View, bool) {
	var v core.View
	switch x := n.(type) {
	case core.View:
		v = x
	case *core.View:
		if x == nil {
			return core.View{}, false
		}
		v = *x
	default:
		return core.View{}, false
	}
	rest := v
	rest.Class, rest.ClassFunc = "", nil
	rest.Style, rest.StyleFunc = core.Style{}, nil
	rest.Label, rest.LabelFunc = "", nil
	rest.Hint, rest.HintFunc = "", nil
	rest.TestID, rest.TestIDFunc = "", nil
	if !reflect.ValueOf(rest).IsZero() {
		return core.View{}, false
	}
	return v, true
}

func joinCommandClasses(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + " " + b
}

func commandSlotNodes(cx *core.Scope, colors Colors, read func() core.Node) []core.Node {
	slot := core.NewMemoFunc(cx, func() commandSlot {
		return classifyCommandSlot(read())
	}, func(a, b commandSlot) bool {
		return a.kind == commandSlotNone && b.kind == commandSlotNone
	})
	other := core.NewMemoFunc(cx, func() core.Node {
		s := slot.Get()
		if s.kind != commandSlotOther {
			return nil
		}
		return s.other
	}, func(a, b core.Node) bool {
		return a == nil && b == nil
	})

	textNode := core.Text{
		ClassFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotText {
				return ""
			}
			if s.text.ClassFunc != nil {
				return joinCommandClasses(s.text.Class, s.text.ClassFunc())
			}
			return s.text.Class
		},
		ContentFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotText {
				return ""
			}
			if s.text.ContentFunc != nil {
				return s.text.ContentFunc()
			}
			return s.text.Content
		},
		StyleFunc: func() core.Style {
			s := slot.Get()
			if s.kind != commandSlotText {
				return core.Style{Display: core.DisplayNone}
			}
			st := s.text.Style
			if s.text.StyleFunc != nil {
				st = st.Merge(s.text.StyleFunc())
			}
			return st
		},
		LabelFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotText {
				return ""
			}
			if s.text.LabelFunc != nil {
				return s.text.LabelFunc()
			}
			return s.text.Label
		},
		HintFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotText {
				return ""
			}
			if s.text.HintFunc != nil {
				return s.text.HintFunc()
			}
			return s.text.Hint
		},
		TestIDFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotText {
				return ""
			}
			if s.text.TestIDFunc != nil {
				return s.text.TestIDFunc()
			}
			return s.text.TestID
		},
	}

	iconNode := core.Icon{
		SVGFunc: func() *core.SVG {
			s := slot.Get()
			if s.kind != commandSlotIcon {
				return nil
			}
			if s.icon.SVGFunc != nil {
				return s.icon.SVGFunc()
			}
			return s.icon.SVG
		},
		StyleFunc: func() core.Style {
			s := slot.Get()
			if s.kind != commandSlotIcon {
				return core.Style{Display: core.DisplayNone}
			}
			st := s.icon.Style
			if s.icon.StyleFunc != nil {
				st = st.Merge(s.icon.StyleFunc())
			}
			return st
		},
		LabelFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotIcon {
				return ""
			}
			if s.icon.LabelFunc != nil {
				return s.icon.LabelFunc()
			}
			return s.icon.Label
		},
	}

	badgeVariant := func(b Badge) BadgeVariant {
		if b.VariantFunc != nil {
			return b.VariantFunc()
		}
		return b.Variant
	}
	badgeNode := core.View{
		TestIDFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotBadge {
				return ""
			}
			return s.badge.TestID
		},
		Style: core.Style{Padding: core.Symmetric(2, 8), AlignSelf: core.AlignStart, CornerRadius: 12, JustifyContent: core.JustifyCenter, BorderWidth: 1},
		StyleFunc: func() core.Style {
			s := slot.Get()
			if s.kind != commandSlotBadge {
				return core.Style{Display: core.DisplayNone}
			}
			if tint, ok := badgeVariant(s.badge).tint(colors); ok {
				return core.Style{Background: Mix(colors.Background(), tint, 0.12), BorderColor: Mix(colors.Background(), tint, 0.3)}.Merge(s.badge.Style)
			}
			return core.Style{Background: colors.Surface(), BorderColor: colors.Border()}.Merge(s.badge.Style)
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string {
					s := slot.Get()
					if s.kind != commandSlotBadge {
						return ""
					}
					if s.badge.TextFunc != nil {
						return s.badge.TextFunc()
					}
					return s.badge.Text
				},
				Style: core.Style{FontSize: 11, FontWeight: Medium},
				StyleFunc: func() core.Style {
					s := slot.Get()
					if s.kind != commandSlotBadge {
						return core.Style{}.WithColor(core.ColorText)
					}
					if tint, ok := badgeVariant(s.badge).tint(colors); ok {
						return core.Style{Color: Mix(tint, colors.Text(), 0.3)}
					}
					return core.Style{}.WithColor(core.ColorText)
				},
			},
		},
	}

	viewNode := core.View{
		ClassFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotView {
				return ""
			}
			if s.view.ClassFunc != nil {
				return joinCommandClasses(s.view.Class, s.view.ClassFunc())
			}
			return s.view.Class
		},
		StyleFunc: func() core.Style {
			s := slot.Get()
			if s.kind != commandSlotView {
				return core.Style{Display: core.DisplayNone}
			}
			st := s.view.Style
			if s.view.StyleFunc != nil {
				st = st.Merge(s.view.StyleFunc())
			}
			return st
		},
		LabelFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotView {
				return ""
			}
			if s.view.LabelFunc != nil {
				return s.view.LabelFunc()
			}
			return s.view.Label
		},
		HintFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotView {
				return ""
			}
			if s.view.HintFunc != nil {
				return s.view.HintFunc()
			}
			return s.view.Hint
		},
		TestIDFunc: func() string {
			s := slot.Get()
			if s.kind != commandSlotView {
				return ""
			}
			if s.view.TestIDFunc != nil {
				return s.view.TestIDFunc()
			}
			return s.view.TestID
		},
	}

	fallback := core.Dynamic(func(*core.Scope) core.Node { return other.Get() })
	return []core.Node{textNode, iconNode, badgeNode, viewNode, fallback}
}
