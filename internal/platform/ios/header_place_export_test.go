//go:build ios && !tvos && nsgotest

package ios

import (
	"strings"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// HeaderPlace is where the bar has one of the shown screen's header views, in the window.
type HeaderPlace struct {
	// View is the header view and Glass the capsule around it, empty without one.
	View, Glass apple.CGRect
	// Around names the classes around the view up to the bar.
	Around []string
}

// HeaderPlaces returns where the bar has the shown screen's Left and Right views.
func HeaderPlaces() (left, right HeaderPlace) {
	onMainSync(func() {
		for _, st := range runner.navs {
			if st.shown == nil {
				continue
			}
			st.bar.Send(sel("layoutIfNeeded"))
			c := &st.shown.bar.config
			left, right = st.headerPlace(st.shown.surface.viewOf(c.Left)), st.headerPlace(st.shown.surface.viewOf(c.Right))
		}
	})
	return left, right
}

func (st *navStack) headerPlace(h *view) (p HeaderPlace) {
	if h == nil || !objc.Send[bool](h.native, selIsDescendant, st.bar) {
		return p
	}
	window := func(n objc.ID) apple.CGRect {
		return objc.Send[apple.CGRect](n, sel("convertRect:toView:"), objc.Send[apple.CGRect](n, selBounds), objc.ID(0))
	}
	p.View = window(h.native)
	for n := h.headerWrap.Send(selSuperview); n != 0 && n != st.bar; n = n.Send(selSuperview) {
		name := apple.GoString(n.Send(sel("class")).Send(sel("description")))
		p.Around = append(p.Around, name)
		if p.Glass.Size.Height == 0 && strings.HasSuffix(name, "GlassInteractionView") {
			p.Glass = window(n)
		}
	}
	return p
}
