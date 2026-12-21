//go:build ios && !tvos && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// SplitState is what a test reads of the surface's one split view.
type SplitState struct {
	// Found: there is one split with a controller in a window.
	Found bool
	// Collapsed is the controller's, DisplayMode its display mode, and
	// Pages how many pages the collapsed stack has.
	Collapsed   bool
	DisplayMode int
	Pages       int
	// Adopted: each column's box shows in the controller that shows the
	// column (a column of the expanded split, a page of the collapsed).
	Adopted bool
	// Widths are the controller's minimum, preferred and maximum primary
	// and supplementary column widths.
	Primary, Supplementary [3]float64
	// Button is the title of the header that carries the sidebar button,
	// and BackTitles the back button titles of the columns' top pages that
	// go back to a column.
	Button     string
	BackTitles map[int]string
	// Reported are the frames last reported.
	Reported map[string][]float64
	// ButtonLabel is what the sidebar button says.
	ButtonLabel string
	// Bars counts the navigation bars UIKit shows of its own in the split.
	Bars int
}

// Split reads the surface's split view.
func Split() SplitState {
	var st SplitState
	onMainSync(func() {
		var sp *splitView
		for _, s := range splitsOf {
			if s.controller != 0 && ffi.GetID(s.holder, sel("window")) != 0 {
				sp = s
			}
		}
		if sp == nil {
			return
		}
		c := sp.controller
		st.Found = true
		st.Collapsed = ffi.GetBool(c, sel("isCollapsed"))
		st.DisplayMode = ffi.GetInt(c, sel("displayMode"))
		st.Pages = int(ffi.GetUint(ffi.GetID(sp.compactNav, sel("viewControllers")), sel("count")))
		st.Adopted = true
		for _, at := range sp.columnsShown() {
			v := sp.s.viewOf(sp.boxes[at])
			if v == nil || ffi.GetID(v.native, selSuperview) != sp.containers[sp.host(at)] {
				st.Adopted = false
			}
		}
		for i, name := range []string{"minimum%sColumnWidth", "preferred%sColumnWidth", "maximum%sColumnWidth"} {
			st.Primary[i] = ffi.GetFloat(c, sel(sprintf(name, "Primary")))
			st.Supplementary[i] = ffi.GetFloat(c, sel(sprintf(name, "Supplementary")))
		}
		if sp.item != 0 {
			st.ButtonLabel = apple.GoString(ffi.GetID(sp.item, sel("accessibilityLabel")))
		}
		if sp.button != nil && sp.button.bar != nil {
			st.Button = sp.button.bar.config.Title
		}
		st.BackTitles = map[int]string{}
		for _, at := range sp.columnsShown() {
			if top := sp.topScreen(at); top != nil && top.bar != nil && top.bar.backShown && !top.bar.config.CanGoBack {
				st.BackTitles[at] = top.bar.backTitle
			}
		}
		st.Reported = sp.reported
		var count func(objc.ID)
		count = func(v objc.ID) {
			if ffi.GetBoolOfClass(v, sel("isKindOfClass:"), apple.Class("UINavigationBar")) && !ffi.GetBool(v, sel("isHidden")) {
				if bars[v] == nil {
					st.Bars++
				}
			}
			for _, sub := range apple.Subviews(v) {
				count(sub)
			}
		}
		count(ffi.GetID(c, sel("view")))
	})
	return st
}

// SplitToggleSidebar presses the expanded split's sidebar button.
func SplitToggleSidebar() {
	onMainSync(func() {
		for _, sp := range splitsOf {
			if sp.item != 0 {
				ffi.SendID(ffi.GetID(sp.item, sel("target")), sel("nsgoToggleSidebar:"), sp.item)
				return
			}
		}
	})
}

// SplitGoBack presses the back button of the collapsed split's top page.
func SplitGoBack() bool {
	var ok bool
	onMainSync(func() {
		for _, sp := range splitsOf {
			if sp.controller == 0 || !sp.collapsed {
				continue
			}
			if top := sp.topScreen(sp.columnsShown()[sp.compactCount-1]); top != nil {
				ok = sp.s.splitGoBack(top)
			}
			return
		}
	})
	return ok
}

func sprintf(format, name string) string {
	for i := 0; i+1 < len(format); i++ {
		if format[i:i+2] == "%s" {
			return format[:i] + name + format[i+2:]
		}
	}
	return format
}
