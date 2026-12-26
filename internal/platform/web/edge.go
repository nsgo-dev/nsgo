//go:build js && wasm

package web

import (
	"fmt"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// A scroll view's edge effect at a side is a band over the content that
// sticks where it is as the browser scrolls (position: sticky, offset
// from the top left, since the content beside it is absolutely placed).
// A soft band stacks backdrop blurs that double toward the side, each
// fading in along the band (driver.SoftEdgeLevels), each blurring what
// those before it show, under the tint fading out; a hard band blurs
// evenly under the tint, with the hairline past it.

// edgeDirections are the CSS gradient directions across a band from each
// side.
var edgeDirections = [4]string{"to bottom", "to left", "to top", "to right"}

type edgeBand struct {
	el     js.Value
	effect driver.EdgeEffect
}

// placeEdges shows the scroll view's edge effects at its size.
func (s *surface) placeEdges(v *view) {
	sc := v.sc
	inner := driver.Size{Width: max(v.size.Width-v.border.Left-v.border.Right, 0),
		Height: max(v.size.Height-v.border.Top-v.border.Bottom, 0)}
	for side := range sc.edges {
		e := &sc.config.Edges[side]
		edge := &sc.edges[side]
		band := e.Band()
		if band <= 0 || inner.Width <= 0 || inner.Height <= 0 {
			if edge.el.Truthy() {
				edge.el.Call("remove")
				*edge = edgeBand{}
			}
			continue
		}
		el := edge.el
		effect := e.Drawn()
		if !el.Truthy() {
			el = s.doc.Call("createElement", "div")
			el.Call("setAttribute", "aria-hidden", "true")
			// After the content, which it shows over without a z-index
			// of its own, so views after the scroll view show over it.
			v.el.Call("appendChild", el)
		} else if edge.effect != effect {
			el.Call("replaceChildren")
		}
		*edge = edgeBand{el: el, effect: effect}
		r := driver.BandRect(driver.Side(side), inner, band)
		setStyle(el, map[string]string{"position": "sticky", "left": webstyle.Px(r.Origin.X), "top": webstyle.Px(r.Origin.Y),
			"width": webstyle.Px(r.Size.Width), "height": webstyle.Px(r.Size.Height), "margin-bottom": webstyle.Px(-r.Size.Height),
			"pointer-events": "none"})
		s.drawEdge(el, e, driver.Side(side), r.Size)
	}
}

// drawEdge applies declarations through CSSOM; HTML style attributes would
// be blocked by a policy disallowing inline styles.
func (s *surface) drawEdge(el js.Value, e *driver.ScrollEdge, side driver.Side, size driver.Size) {
	next := el.Get("firstElementChild")
	layer := func() js.Value {
		if child := next; child.Truthy() {
			next = child.Get("nextElementSibling")
			return child
		}
		child := s.element("div")
		el.Call("appendChild", child)
		return child
	}
	fullLayer := func(blur, mask, background string) {
		setStyle(layer(), map[string]string{"width": "100%", "height": "100%", "background": background,
			"backdrop-filter": blur, "-webkit-backdrop-filter": blur, "mask-image": mask, "-webkit-mask-image": mask})
	}
	if e.Drawn() == driver.EdgeEffectSoft {
		dir := edgeDirections[side]
		for _, l := range driver.SoftEdgeLevels() {
			mask := fmt.Sprintf("linear-gradient(%s, #000 %g%%, transparent %g%%)", dir, l.Full*100, l.Gone*100)
			fullLayer("blur("+webstyle.Px(l.Blur)+")", mask, "")
		}
		var gradient strings.Builder
		gradient.WriteString("linear-gradient(" + dir)
		for _, st := range e.SoftTint(driver.EdgeTint) {
			fmt.Fprintf(&gradient, ", %s %g%%", webstyle.Color(st.Color), st.Offset*100)
		}
		gradient.WriteByte(')')
		fullLayer("", "", gradient.String())
		return
	}
	fullLayer("blur("+webstyle.Px(driver.HardEdgeBlur)+")", "", webstyle.Color(e.Tint.Faded(driver.EdgeTint)))
	line := driver.HairlineRect(side, size)
	setStyle(layer(), map[string]string{"left": webstyle.Px(line.Origin.X), "top": webstyle.Px(line.Origin.Y),
		"width": webstyle.Px(line.Size.Width), "height": webstyle.Px(line.Size.Height), "background": webstyle.Color(e.Line)})
}

// updateFadingEdge updates the CSS alpha mask on v.content for
// Behavior.FadingEdge. Built-in pinned scroll bars and NSGo's overlay
// indicator live in v.sc.spacer outside v.content, so only the scrolled
// content fades.
func (v *view) updateFadingEdge() {
	sc := v.sc
	if sc == nil {
		return
	}
	clearMask := func() {
		if !sc.fadeActive {
			return
		}
		sc.fadeActive = false
		sc.fadeImage, sc.fadeSize, sc.fadePos = "", "", ""
		setStyle(v.content, map[string]string{
			"mask-image": "", "-webkit-mask-image": "",
			"mask-size": "", "-webkit-mask-size": "",
			"mask-position": "", "-webkit-mask-position": "",
			"mask-repeat": "", "-webkit-mask-repeat": "",
			"mask-origin": "", "-webkit-mask-origin": "",
			"mask-clip": "", "-webkit-mask-clip": "",
		})
	}
	fade := sc.config.Behavior.FadingEdge
	if fade.IsNone() {
		clearMask()
		return
	}
	b := v.border
	innerW := max(v.size.Width-b.Left-b.Right, 0)
	innerH := max(v.size.Height-b.Top-b.Bottom, 0)
	in := sc.config.Behavior.ContentInset
	z := sc.zoom
	if z <= 0 {
		z = 1
	}
	sl := v.el.Get("scrollLeft").Float()
	st := v.el.Get("scrollTop").Float()
	h := sc.config.Horizontal
	var viewport, total, offset driver.Points
	if h {
		viewport = innerW
		total = driver.Points(float64(v.scroll.Width)*z) + in.Left + in.Right - b.Left - b.Right
		offset = driver.Points(sl)
		rtl := v.el.Get("dir").String() == "rtl"
		if !rtl {
			if doc := v.el.Get("ownerDocument"); doc.Truthy() {
				if root := doc.Get("documentElement"); root.Truthy() {
					rtl = root.Get("dir").String() == "rtl"
				}
			}
		}
		if rtl {
			offset = driver.Points(sl) + max(total-viewport, 0)
		}
	} else {
		viewport = innerH
		total = driver.Points(float64(v.scroll.Height)*z) + in.Top + in.Bottom - b.Top - b.Bottom
		offset = driver.Points(st - sc.pull)
	}
	startFade, endFade := driver.FadingEdges(fade, viewport, total, offset)
	if !startFade.IsVisible() && !endFade.IsVisible() {
		clearMask()
		return
	}
	var ox, oy float64
	if sc.config.CenterContent {
		ox = max((float64(v.size.Width-in.Left-in.Right)-float64(v.scroll.Width)*z)/2, 0)
		oy = max((float64(v.size.Height-in.Top-in.Bottom)-float64(v.scroll.Height)*z)/2, 0)
	}
	var vpStart, vpLen, pad, across float64
	if h {
		vpStart = (sl - (float64(in.Left-b.Left) + ox)) / z
		vpLen = float64(innerW) / z
		pad = float64(total+viewport) / z
		across = (float64(v.scroll.Height)*z + float64(v.size.Height)) / z
	} else {
		vpStart = (st - (float64(in.Top-b.Top) + oy + sc.pull)) / z
		vpLen = float64(innerH) / z
		pad = float64(total+viewport) / z
		across = (float64(v.scroll.Width)*z + float64(v.size.Width)) / z
	}
	dir := "to bottom"
	if h {
		dir = "to right"
	}
	l0, l1 := float64(startFade.Length)/z, float64(endFade.Length)/z
	image := fmt.Sprintf(
		"linear-gradient(%s, rgba(0,0,0,%g) %gpx, #000 %gpx, #000 %gpx, rgba(0,0,0,%g) %gpx)",
		dir, startFade.EdgeOpacity(), pad, pad+l0, pad+vpLen-l1, endFade.EdgeOpacity(), pad+vpLen,
	)
	var size, pos string
	if h {
		size = fmt.Sprintf("%gpx %gpx", vpLen+2*pad, 2*across)
		pos = fmt.Sprintf("%gpx %gpx", vpStart-pad, -across)
	} else {
		size = fmt.Sprintf("%gpx %gpx", 2*across, vpLen+2*pad)
		pos = fmt.Sprintf("%gpx %gpx", -across, vpStart-pad)
	}
	styles := map[string]string{}
	if !sc.fadeActive {
		sc.fadeActive = true
		styles["mask-repeat"] = "no-repeat"
		styles["-webkit-mask-repeat"] = "no-repeat"
		styles["mask-origin"] = "padding-box"
		styles["-webkit-mask-origin"] = "padding-box"
		styles["mask-clip"] = "border-box"
		styles["-webkit-mask-clip"] = "border-box"
	}
	if image != sc.fadeImage {
		sc.fadeImage = image
		styles["mask-image"] = image
		styles["-webkit-mask-image"] = image
	}
	if size != sc.fadeSize {
		sc.fadeSize = size
		styles["mask-size"] = size
		styles["-webkit-mask-size"] = size
	}
	if pos != sc.fadePos {
		sc.fadePos = pos
		styles["mask-position"] = pos
		styles["-webkit-mask-position"] = pos
	}
	if len(styles) > 0 {
		setStyle(v.content, styles)
	}
}
