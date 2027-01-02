package base

import (
	"math"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base/locales"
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
// the pages draw the columns, SidebarClass, ContentClass and DetailClass
// with their styles their boxes, and HandleStyle the lines between them.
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
//
// On iOS and iPadOS the columns are a UISplitViewController's: its
// sidebar floats over the content in Liquid Glass on iPadOS 26, comes in
// with a swipe from the edge and the system's sidebar button, and the
// system shows another visibility where the window has no room for the
// app's, reporting it to OnVisibilityChange. SidebarWidth and
// ContentWidth are its columns' preferred, minimum and maximum widths,
// which the user does not drag, and nothing draws the handles. Below
// CompactWidth the split collapses into one navigation stack of the
// columns, the first Visibility shows on top: going back from a column's
// first page, by the back button or a swipe from the edge, shows the
// column before and reports it to OnVisibilityChange.
//
// On macOS the columns are an NSSplitViewController's, with a sidebar
// item (sidebarWithViewController:) that draws AppKit's sidebar material
// (the floating Liquid Glass sidebar on macOS 26+), native collapse
// animation, dividers, and a window toolbar toggle when filling a
// standard window. SidebarWidth and ContentWidth map to the items'
// minimum, maximum and initial thickness, and Visibility and
// OnVisibilityChange follow item collapse. Below CompactWidth one column
// fills the view while keeping every column mounted.
type SplitView struct {
	// Sidebar is the first column, the app's sections or lists.
	Sidebar core.Node
	// Content is the middle column of three, the items of what the
	// sidebar selects; without it the view has two columns. Read as the
	// view is made.
	Content core.Node
	// Detail is the last column, what the others select.
	Detail core.Node
	// Visibility returns which columns show. Without it the view keeps
	// its own, all of them to start, which follows what the user shows.
	Visibility func() ColumnVisibility
	// OnVisibilityChange reports what the user or the system showed
	// instead of Visibility, on iOS and macOS: set Visibility from it to
	// follow; a Visibility that keeps another value shows that one again.
	OnVisibilityChange func(ColumnVisibility)
	// CompactWidth is the window's width below which one column shows;
	// at 0 the columns always stand side by side.
	CompactWidth core.Points
	// SidebarWidth and ContentWidth bound the sidebar and content
	// columns, by default SplitSidebarWidth and SplitContentWidth wide.
	SidebarWidth, ContentWidth SplitColumnWidth

	// SidebarClass, ContentClass and DetailClass style the columns' boxes,
	// under their pages, and their styles merge over them.
	SidebarClass, ContentClass, DetailClass string
	SidebarStyle, ContentStyle, DetailStyle core.Style

	// HandleStyle styles the lines between the columns, and
	// HandleThumbStyle a grip on them, as a ResizablePanelGroup's;
	// HandleLabel names their handles for assistive technology, by
	// default with base's own word for resizing.
	HandleClass          string
	HandleStyle          core.Style
	HandleStyleFunc      func() core.Style
	HandleThumbClass     string
	HandleThumbStyle     core.Style
	HandleThumbStyleFunc func() core.Style
	HandleLabel          string
	HandleLabelFunc      func() string

	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	// TestID names the view; its columns are TestID-sidebar, -content and
	// -detail, the sidebar's handle TestID-handle-0 and the content's
	// TestID-center-handle-0, and on iOS and macOS the split TestID-split.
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

// nativeName is v's name to the native split view.
func (v ColumnVisibility) nativeName() string {
	switch v {
	case DoubleColumn:
		return "doubleColumn"
	case DetailOnly:
		return "detailOnly"
	}
	return "all"
}

// visibilityNamed is the visibility the native split view names name.
func visibilityNamed(name string) (ColumnVisibility, bool) {
	for _, v := range []ColumnVisibility{AllColumns, DoubleColumn, DetailOnly} {
		if v.nativeName() == name {
			return v, true
		}
	}
	return 0, false
}

// sameAs reports whether v and o show the same columns: with two, all
// and double column do.
func (v ColumnVisibility) sameAs(o ColumnVisibility, triple bool) bool {
	return v == o || !triple && v != DetailOnly && o != DetailOnly
}

// ofCompactColumn is the visibility whose compact column is column, the
// one the user went back to in the collapsed split.
func ofCompactColumn(column int, triple bool) ColumnVisibility {
	switch {
	case column <= splitSidebar:
		return AllColumns
	case column == splitContent && triple:
		return DoubleColumn
	}
	return DetailOnly
}

// native is w's bounds for the native split view, {min, ideal, max}
// with 0 for an unset bound, nil when none is set.
func (w SplitColumnWidth) native() []float64 {
	n := w.normalized()
	if n == (SplitColumnWidth{}) {
		return nil
	}
	return []float64{float64(n.Min), float64(n.Ideal), float64(n.Max)}
}

// SplitViewNative reports whether a SplitView shows as the platform's own
// split view: a UISplitViewController on iOS and iPadOS (not on a watch or
// a TV) or an NSSplitViewController on macOS, not in a web build that runs
// as them. Its sidebar then floats in the system's material, which a look
// leaves uncovered.
func SplitViewNative(cx *core.Scope) bool {
	env := cx.Env()
	if env.Simulated() {
		return false
	}
	switch core.Untracked(cx, env.OS) {
	case core.OSIOS:
		idiom := core.Untracked(cx, env.Idiom)
		return idiom != core.IdiomWatch && idiom != core.IdiomTV
	case core.OSMacOS:
		return true
	}
	return false
}

// Render implements core.Node.
func (s SplitView) Render(cx *core.Scope) core.Node {
	triple := s.Content != nil
	env := cx.Env()
	compact := core.NewMemo(cx, func() bool {
		return s.CompactWidth > 0 && env.Window().Width < s.CompactWidth
	})
	// What the view shows: the app's Visibility, or its own.
	own := core.NewSignal(cx, AllColumns)
	visibility := core.NewMemo(cx, func() ColumnVisibility {
		if s.Visibility == nil {
			return own.Get()
		}
		return s.Visibility()
	})
	testID := func(part string) string {
		if s.TestID == "" {
			return ""
		}
		return s.TestID + "-" + part
	}
	if SplitViewNative(cx) {
		return s.native(cx, triple, visibility.Get, own, compact.Get, testID)
	}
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
	column := core.Style{Direction: core.Column, Overflow: core.Hidden}
	sized := func(part string, w SplitColumnWidth, def core.Points, node core.Node, at int, class string, style core.Style) ResizablePanel {
		ideal, lo, hi := w.resolve(def)
		return ResizablePanel{Size: func() core.Points { return ideal }, MinSize: lo, MaxSize: hi,
			Visible: shown(at), Class: class, Style: column.Merge(style), StyleFunc: fill, TestID: testID(part), Children: splitColumn(node)}
	}
	// The content and the detail split the center, so the sidebar's
	// handle takes from the detail alone, as a desktop's split view does.
	var center []ResizablePanel
	if triple {
		center = append(center, sized("content", s.ContentWidth, SplitContentWidth, s.Content, splitContent, s.ContentClass, s.ContentStyle))
	}
	center = append(center, ResizablePanel{Visible: shown(splitDetail), Class: s.DetailClass, Style: column.Merge(s.DetailStyle), StyleFunc: fill,
		TestID: testID("detail"), Children: splitColumn(s.Detail)})
	group := func(id string, panels []ResizablePanel) ResizablePanelGroup {
		return ResizablePanelGroup{Panels: panels, Disabled: compact.Get, TestID: id, HandleClass: s.HandleClass,
			HandleStyle: s.HandleStyle, HandleStyleFunc: s.HandleStyleFunc, HandleThumbClass: s.HandleThumbClass,
			HandleThumbStyle: s.HandleThumbStyle, HandleThumbStyleFunc: s.HandleThumbStyleFunc, HandleLabel: s.HandleLabel, HandleLabelFunc: s.HandleLabelFunc}
	}
	outer := group(s.TestID, []ResizablePanel{
		sized("sidebar", s.SidebarWidth, SplitSidebarWidth, s.Sidebar, splitSidebar, s.SidebarClass, s.SidebarStyle),
		{Visible: func() bool { return shown(splitContent)() || shown(splitDetail)() }, StyleFunc: fill,
			Children: []core.Node{group(testID("center"), center)}},
	})
	outer.Class, outer.Style, outer.StyleFunc = s.Class, s.Style, s.StyleFunc
	return outer
}

// native is the view on iOS and macOS: a box per column, laid out where
// the split last put the column, and the UISplitViewController or
// NSSplitViewController that takes their views into its columns, over them.
func (s SplitView) native(cx *core.Scope, triple bool, visibility func() ColumnVisibility, own *core.Signal[ColumnVisibility],
	compact func() bool, testID func(string) string) core.Node {
	// Bumped to show the app's visibility again over what the user showed.
	revision := core.NewSignal(cx, 0)
	// Where the split put each column, in the view; empty until it says.
	frames := core.NewSignal(cx, [3]core.Bounds{})
	refs := [3]*core.Ref{{}, {}, {}}
	box := func(at int, part string, node core.Node, class string, style core.Style) core.Node {
		return core.View{Ref: refs[at], TestID: testID(part), Class: class,
			Style: core.Style{Position: core.Absolute, Direction: core.Column, Overflow: core.Hidden}.Merge(style),
			StyleFunc: func() core.Style {
				f := frames.Get()[at]
				if f.Size.Width <= 0 || f.Size.Height <= 0 {
					return core.Style{Left: core.Pt(0), Top: core.Pt(0), Width: core.Pct(100), Height: core.Pct(100)}
				}
				return core.Style{Left: core.Pt(f.Origin.X), Top: core.Pt(f.Origin.Y), Width: core.Pt(f.Size.Width), Height: core.Pt(f.Size.Height)}
			}, Children: splitColumn(node)}
	}
	changed := func(next ColumnVisibility) {
		if s.OnVisibilityChange != nil {
			s.OnVisibilityChange(next)
		}
		if s.Visibility == nil {
			own.Set(next)
			return
		}
		// The app kept another value: the split shows it again.
		if !core.Untracked(cx, s.Visibility).sameAs(next, triple) {
			revision.Set(revision.GetUntracked() + 1)
		}
	}
	children := []core.Node{box(splitSidebar, "sidebar", s.Sidebar, s.SidebarClass, s.SidebarStyle)}
	if triple {
		children = append(children, box(splitContent, "content", s.Content, s.ContentClass, s.ContentStyle))
	}
	children = append(children, box(splitDetail, "detail", s.Detail, s.DetailClass, s.DetailStyle), core.Native{
		Component: core.SplitViewComponent, TestID: testID("split"),
		Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
		PropsFunc: func() map[string]any {
			p := map[string]any{"visibility": visibility().nativeName(), "revision": revision.Get(), "compact": compact(),
				"sidebar": refs[splitSidebar], "detail": refs[splitDetail], "sidebarWidth": s.SidebarWidth.native(),
				"showSidebarLabel": locales.SplitViewShowSidebar(cx), "hideSidebarLabel": locales.SplitViewHideSidebar(cx)}
			if triple {
				p["content"], p["contentWidth"] = refs[splitContent], s.ContentWidth.native()
			}
			return p
		},
		OnEvent: func(name string, data any) {
			switch name {
			case "layout":
				if f, ok := splitFrames(data); ok && f != frames.GetUntracked() {
					frames.Set(f)
				}
			case "visibility":
				if name, ok := data.(string); ok {
					if v, ok := visibilityNamed(name); ok {
						changed(v)
					}
				}
			case "compactColumn":
				if column, ok := splitIndex(data); ok {
					changed(ofCompactColumn(column, triple))
				}
			}
		},
	})
	// It fills its container, as the resizable columns do, unless the app
	// sizes it.
	return core.View{TestID: s.TestID, Class: strings.TrimSpace("size-full " + s.Class), Style: core.Style{Position: core.Relative, Overflow: core.Hidden, MinWidth: core.Pt(0), MinHeight: core.Pt(0)}.Merge(s.Style),
		StyleFunc: s.StyleFunc, Children: children}
}

// splitFrames reads a "layout" event's frames: a map of the columns'
// names to {x, y, width, height}.
func splitFrames(data any) (f [3]core.Bounds, ok bool) {
	m, ok := data.(map[string][]float64)
	if !ok {
		return f, false
	}
	for at, name := range []string{"sidebar", "content", "detail"} {
		if b := m[name]; len(b) == 4 {
			f[at] = core.Bounds{Origin: core.Point{X: core.Points(b[0]), Y: core.Points(b[1])},
				Size: core.Size{Width: core.Points(b[2]), Height: core.Points(b[3])}}
		}
	}
	return f, true
}

// splitIndex reads a column's index from an event's data.
func splitIndex(data any) (int, bool) {
	switch v := data.(type) {
	case int:
		return v, true
	case float64:
		return int(v), true
	}
	return 0, false
}

func splitColumn(n core.Node) []core.Node {
	if n == nil {
		return nil
	}
	return []core.Node{n}
}
