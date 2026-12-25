package ui

import (
	"slices"
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// Combobox is a text field that filters Options as it is typed in and
// picks from them: one value that a choice replaces, closing the list, or
// with Multiple several that a choice toggles. The list marks what is chosen
// with its rows' selected face. Options' Icon and Content go unused.
type Combobox[T comparable] struct {
	Ref         *base.ComboboxRef
	Options     []Option[T]
	OptionsFunc func() []Option[T]
	Multiple    bool
	Value       func() []T
	OnChange    func(value []T)
	// AutoFocus moves the keyboard focus to the input once it mounts.
	AutoFocus bool
	// NoFilter skips built-in title filtering and shows Options as given, for
	// server-backed or custom search via OnQueryChange.
	NoFilter bool
	// Loading marks the listbox busy for assistive technology and hides Empty
	// while a search is under way.
	Loading func() bool
	// Query, DefaultQuery and OnQueryChange are the search's, as base.Combobox's.
	Query         func() *string
	DefaultQuery  string
	OnQueryChange func(query string)
	Placeholder   string
	// Empty shows while none matches.
	Empty    string
	Disabled func() bool
	// Label names the field for assistive technology.
	Label string
	// TestID names the box around the field.
	TestID string
	// Style merges over the box's.
	Style core.Style
	// OnFocusIn and OnFocusOut are base.Combobox's.
	OnFocusIn, OnFocusOut func()
}

// Render implements core.Node.
func (c Combobox[T]) Render(cx *core.Scope) core.Node { return compactForms(cx, c.render) }

// render is the combobox in a small window's forms (Adapt.Compact) or not.
func (c Combobox[T]) render(cx *core.Scope, compact bool) core.Node {
	present := presentation(compact)
	row := listRowStyle(present)
	group := listGroupStyle()
	popup, backdrop := pickerSurface(cx, present)
	var end core.Style
	if present != base.PresentSheet {
		end = popupFaded
	}
	options := func() []Option[T] {
		if c.OptionsFunc != nil {
			return c.OptionsFunc()
		}
		return c.Options
	}
	indexes := core.NewMemoFunc(cx, func() []string {
		var out []string
		opts := options()
		if c.Value != nil {
			for _, v := range c.Value() {
				if i := slices.IndexFunc(opts, func(o Option[T]) bool { return o.Value == v }); i >= 0 {
					out = append(out, strconv.Itoa(i))
				}
			}
		}
		return out
	}, slices.Equal[[]string])
	empty := c.Empty
	if empty == "" {
		empty = locales.ListNothingFound(cx)
	}
	return base.Combobox{OnFocusIn: c.OnFocusIn, OnFocusOut: c.OnFocusOut, Ref: c.Ref, Items: optionItemsFunc(options), Multiple: c.Multiple, Value: indexes.Get, Disabled: c.Disabled,
		AutoFocus: c.AutoFocus, NoFilter: c.NoFilter, Loading: c.Loading, Query: c.Query, DefaultQuery: c.DefaultQuery, OnQueryChange: c.OnQueryChange,
		Presentation: present, Placeholder: c.Placeholder,
		OnChange: func(v []string) {
			if c.OnChange == nil {
				return
			}
			opts := core.Untracked(cx, options)
			out := make([]T, 0, len(v))
			for _, s := range v {
				if i, err := strconv.Atoi(s); err == nil && i >= 0 && i < len(opts) {
					out = append(out, opts[i].Value)
				}
			}
			c.OnChange(out)
		},
		Offset: 4, Margin: 8, Label: c.Label, TestID: c.TestID, Style: core.Style{Position: core.Relative, AlignItems: core.AlignCenter, Disabled: disabledFade()}.Merge(c.Style),
		Field: func(in core.Input) core.Node {
			in.Style = in.Style.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Padding: core.Edges{Left: 10, Right: 28}, Disabled: disabledFill()})
			return Input(in)
		},
		TriggerButton: core.Icon{SVGFunc: lucide.ChevronDown, Style: core.Style{Width: core.Pt(iconSize - 2), Height: core.Pt(iconSize - 2), Color: core.ColorTextMuted}},
		TriggerButtonStyle: core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(28),
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		PopupStyleFunc: popup, BackdropStyle: backdrop, EndingStyle: end, ListStyle: core.Style{MaxHeight: core.Pt(320)}, Empty: emptyList(cx, empty),
		ItemStyle: row, GroupStyle: group,
		RenderItem: func(e base.SelectEntry) core.Node {
			opts := core.Untracked(cx, options)
			if e.Index < 0 || e.Index >= len(opts) {
				return nil
			}
			return optionRow(cx, opts[e.Index], opts[e.Index].TestID)
		}}
}
