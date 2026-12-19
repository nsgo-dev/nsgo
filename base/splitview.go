package base

import (
	"math"
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

// The columns' widths when the app sets none: a compact desktop sidebar,
// and iPadOS's default for a split view's supplementary column.
const (
	SplitSidebarWidth core.Points = 200
	SplitContentWidth core.Points = 320
)

// ColumnVisibility is which columns of a SplitView show (SwiftUI's
// NavigationSplitViewVisibility). Where one column shows, it is the
// first of those the value shows.
type ColumnVisibility uint8

const (
	// AllColumns shows every column.
	AllColumns ColumnVisibility = iota
	// DoubleColumn shows the content and the detail, without the sidebar;
	// with two columns, both of them, as AllColumns does.
	DoubleColumn
	// DetailOnly shows the detail alone.
	DetailOnly
)

func (v ColumnVisibility) String() string {
	switch v {
	case AllColumns:
		return "all"
	case DoubleColumn:
		return "double column"
	case DetailOnly:
		return "detail only"
	}
	return "ColumnVisibility(" + strconv.Itoa(int(v)) + ")"
}

// SplitColumnWidth bounds a SplitView column's width, in points: it
// starts at Ideal and the user resizes it within Min and Max. A bound
// that is not positive and finite is unset; Min above Max shrinks to Max,
// and Ideal is clamped between them. Unset, Ideal is the column's default
// width, Min the smaller of PanelMinSize and Ideal, and Max none.
type SplitColumnWidth struct {
	Min, Ideal, Max core.Points
}

// normalized drops bounds that are not positive and finite, shrinks Min
// to Max and clamps Ideal into them.
func (w SplitColumnWidth) normalized() SplitColumnWidth {
	valid := func(p core.Points) core.Points {
		if f := float64(p); f > 0 && !math.IsInf(f, 0) && !math.IsNaN(f) {
			return p
		}
		return 0
	}
	n := SplitColumnWidth{Min: valid(w.Min), Ideal: valid(w.Ideal), Max: valid(w.Max)}
	if n.Max > 0 && n.Min > n.Max {
		n.Min = n.Max
	}
	if n.Ideal > 0 {
		n.Ideal = clampWidth(n.Ideal, n.Min, n.Max)
	}
	return n
}

// resolve returns the column's starting width and its bounds, def its
// width when Ideal is unset; max is 0 when unbounded.
func (w SplitColumnWidth) resolve(def core.Points) (ideal, lo, hi core.Points) {
	n := w.normalized()
	ideal = n.Ideal
	if ideal == 0 {
		ideal = clampWidth(def, n.Min, n.Max)
	}
	lo = n.Min
	if lo == 0 {
		lo = min(PanelMinSize, ideal)
	}
	return ideal, lo, n.Max
}

func clampWidth(p, lo, hi core.Points) core.Points {
	if lo > 0 {
		p = max(p, lo)
	}
	if hi > 0 {
		p = min(p, hi)
	}
	return p
}

// SplitView shows two or three columns side by side, a Sidebar, an
// optional Content column and the Detail, each the app's navigation
// stack (a Nav's Stack) that pushes and pops on its own. It has no look:
// the pages draw the columns, and HandleStyle the lines between them.
//
// The columns start at their widths and the user resizes them by the
// handles between them, as a ResizablePanelGroup's panels, within the
// bounds SidebarWidth and ContentWidth set; the detail takes the rest,
// so the sidebar's handle resizes the detail and keeps the content
// column. Visibility says which columns show.
//
// While the window is narrower than CompactWidth, one column shows,
// filling the view: the first Visibility shows. A selection that should
// bring the detail forward sets DetailOnly then, and the app shows the
// way back, a back button or mobile.BackHandler. Every column stays
// mounted in both presentations, hidden ones out of layout and away from
// assistive technology, so each stack keeps its pages and their state.
type SplitView struct {
	// Sidebar is the first column, the app's sections or lists.
	Sidebar core.Node
	// Content is the middle column of three, the items of what the
	// sidebar selects; without it the view has two columns. Read as the
	// view is made.
	Content core.Node
	// Detail is the last column, what the others select.
	Detail core.Node
	// Visibility returns which columns show; without it, all of them.
	Visibility func() ColumnVisibility
	// CompactWidth is the window's width below which one column shows;
	// at 0 the columns always stand side by side.
	CompactWidth core.Points
	// SidebarWidth and ContentWidth bound the sidebar and content
	// columns, by default SplitSidebarWidth and SplitContentWidth wide.
	SidebarWidth, ContentWidth SplitColumnWidth

	// HandleStyle styles the lines between the columns, as a
	// ResizablePanelGroup's; HandleLabel names their handles for
	// assistive technology.
	HandleClass     string
	HandleStyle     core.Style
	HandleStyleFunc func() core.Style
	HandleLabel     string

	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	// TestID names the view; its columns are TestID-sidebar, -content and
	// -detail, the sidebar's handle TestID-handle-0 and the content's
	// TestID-center-handle-0.
	TestID string
}

// The columns of a SplitView, in order.
const (
	splitSidebar = iota
	splitContent
	splitDetail
)

// shows reports whether column shows beside the others for v.
func (v ColumnVisibility) shows(column int, triple bool) bool {
	switch column {
	case splitSidebar:
		return v == AllColumns || (v == DoubleColumn && !triple)
	case splitContent:
		return triple && v != DetailOnly
	}
	return true
}

// compactColumn is the column that shows alone for v: the first it shows.
func (v ColumnVisibility) compactColumn(triple bool) int {
	for _, c := range []int{splitSidebar, splitContent, splitDetail} {
		if (c != splitContent || triple) && v.shows(c, triple) {
			return c
		}
	}
	return splitDetail
}

// Render implements core.Node.
func (s SplitView) Render(cx *core.Scope) core.Node {
	triple := s.Content != nil
	env := cx.Env()
	compact := core.NewMemo(cx, func() bool {
		return s.CompactWidth > 0 && env.Window().Width < s.CompactWidth
	})
	visibility := core.NewMemo(cx, func() ColumnVisibility {
		if s.Visibility == nil {
			return AllColumns
		}
		return s.Visibility()
	})
	shown := func(column int) func() bool {
		return func() bool {
			if compact.Get() {
				return visibility.Get().compactColumn(triple) == column
			}
			return visibility.Get().shows(column, triple)
		}
	}
	// Where one column shows it fills the view, whatever its bounds.
	fill := func() core.Style {
		if !compact.Get() {
			return core.Style{}
		}
		return core.Style{FlexBasis: core.Pt(0), FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}
	}
	testID := func(part string) string {
		if s.TestID == "" {
			return ""
		}
		return s.TestID + "-" + part
	}
	column := core.Style{Direction: core.Column, Overflow: core.Hidden}
	sized := func(part string, w SplitColumnWidth, def core.Points, node core.Node, at int) ResizablePanel {
		ideal, lo, hi := w.resolve(def)
		return ResizablePanel{Size: func() core.Points { return ideal }, MinSize: lo, MaxSize: hi,
			Visible: shown(at), Style: column, StyleFunc: fill, TestID: testID(part), Children: splitColumn(node)}
	}
	// The content and the detail split the center, so the sidebar's
	// handle takes from the detail alone, as a desktop's split view does.
	var center []ResizablePanel
	if triple {
		center = append(center, sized("content", s.ContentWidth, SplitContentWidth, s.Content, splitContent))
	}
	center = append(center, ResizablePanel{Visible: shown(splitDetail), Style: column, StyleFunc: fill,
		TestID: testID("detail"), Children: splitColumn(s.Detail)})
	group := func(id string, panels []ResizablePanel) ResizablePanelGroup {
		return ResizablePanelGroup{Panels: panels, Disabled: compact.Get, TestID: id, HandleClass: s.HandleClass,
			HandleStyle: s.HandleStyle, HandleStyleFunc: s.HandleStyleFunc, HandleLabel: s.HandleLabel}
	}
	outer := group(s.TestID, []ResizablePanel{
		sized("sidebar", s.SidebarWidth, SplitSidebarWidth, s.Sidebar, splitSidebar),
		{Visible: func() bool { return shown(splitContent)() || shown(splitDetail)() }, StyleFunc: fill,
			Children: []core.Node{group(testID("center"), center)}},
	})
	outer.Class, outer.Style, outer.StyleFunc = s.Class, s.Style, s.StyleFunc
	return outer
}

func splitColumn(n core.Node) []core.Node {
	if n == nil {
		return nil
	}
	return []core.Node{n}
}
