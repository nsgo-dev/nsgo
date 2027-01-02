//go:build js && wasm

package web

import (
	"fmt"
	"strconv"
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
// evenly under the tint, with the hairline past it. Each side shows only
// as far as content has scrolled under it (driver.EdgeStrength), and over
// a background that is not opaque the content fades through v.content's
// CSS alpha mask (driver.FadeStops) in place of the tint.

// edgeDirections are the CSS gradient directions across a band from each
// side.
var edgeDirections = [4]string{"to bottom", "to left", "to top", "to right"}

type edgeBand struct {
	el     js.Value
	effect driver.EdgeEffect
	fades  bool
	shown  float32
	blurs  []js.Value
	tintEl js.Value
	lineEl js.Value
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
		fades := e.FadesContent()
		if !el.Truthy() {
			el = s.doc.Call("createElement", "div")
			el.Call("setAttribute", "aria-hidden", "true")
			// After the content, which it shows over without a z-index
			// of its own, so views after the scroll view show over it.
			v.el.Call("appendChild", el)
		} else if edge.effect != effect || edge.fades != fades {
			el.Call("replaceChildren")
			edge.blurs = nil
			edge.tintEl = js.Undefined()
			edge.lineEl = js.Undefined()
		}
		edge.el = el
		edge.effect = effect
		edge.fades = fades
		edge.shown = -1
		r := driver.BandRect(driver.Side(side), inner, band)
		setStyle(el, map[string]string{"position": "sticky", "left": webstyle.Px(r.Origin.X), "top": webstyle.Px(r.Origin.Y),
			"width": webstyle.Px(r.Size.Width), "height": webstyle.Px(r.Size.Height), "margin-bottom": webstyle.Px(-r.Size.Height),
			"pointer-events": "none"})
		s.drawEdge(edge, e, driver.Side(side), r.Size)
	}
	v.updateEdges()
}

// drawEdge applies declarations through CSSOM; HTML style attributes would
// be blocked by a policy disallowing inline styles.
func (s *surface) drawEdge(edge *edgeBand, e *driver.ScrollEdge, side driver.Side, size driver.Size) {
	el := edge.el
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
	edge.blurs = edge.blurs[:0]
	edge.tintEl = js.Undefined()
	edge.lineEl = js.Undefined()
	if e.Drawn() == driver.EdgeEffectSoft {
		dir := edgeDirections[side]
		for _, l := range driver.SoftEdgeLevels() {
			mask := fmt.Sprintf("linear-gradient(%s, #000 %g%%, transparent %g%%)", dir, l.Full*100, l.Gone*100)
			child := layer()
			setStyle(child, map[string]string{"width": "100%", "height": "100%", "background": "",
				"mask-image": mask, "-webkit-mask-image": mask})
			edge.blurs = append(edge.blurs, child)
		}
		if !e.FadesContent() {
			var gradient strings.Builder
			gradient.WriteString("linear-gradient(" + dir)
			for _, st := range e.SoftTint(driver.EdgeTint) {
				fmt.Fprintf(&gradient, ", %s %g%%", webstyle.Color(st.Color), st.Offset*100)
			}
			gradient.WriteByte(')')
			child := layer()
			setStyle(child, map[string]string{"width": "100%", "height": "100%", "background": gradient.String(),
				"backdrop-filter": "", "-webkit-backdrop-filter": "", "mask-image": "", "-webkit-mask-image": ""})
			edge.tintEl = child
		}
		return
	}
	blurLayer := layer()
	setStyle(blurLayer, map[string]string{"width": "100%", "height": "100%", "background": "",
		"mask-image": "", "-webkit-mask-image": ""})
	edge.blurs = append(edge.blurs, blurLayer)
	if !e.FadesContent() {
		tintLayer := layer()
		setStyle(tintLayer, map[string]string{"width": "100%", "height": "100%",
			"background":      webstyle.Color(e.Tint.Faded(driver.EdgeTint)),
			"backdrop-filter": "", "-webkit-backdrop-filter": "", "mask-image": "", "-webkit-mask-image": ""})
		edge.tintEl = tintLayer
	}
	line := driver.HairlineRect(side, size)
	lineLayer := layer()
	setStyle(lineLayer, map[string]string{"left": webstyle.Px(line.Origin.X), "top": webstyle.Px(line.Origin.Y),
		"width": webstyle.Px(line.Size.Width), "height": webstyle.Px(line.Size.Height), "background": webstyle.Color(e.Line)})
	edge.lineEl = lineLayer
}

func (v *view) isRTL() bool {
	if v.el.Get("dir").String() == "rtl" {
		return true
	}
	if doc := v.el.Get("ownerDocument"); doc.Truthy() {
		if root := doc.Get("documentElement"); root.Truthy() {
			return root.Get("dir").String() == "rtl"
		}
	}
	return false
}

// edgeUnder returns how far content has scrolled under side's bars past where
// it rests: along the cross axis of a non-zooming scroll view, which does not
// scroll, the content stays under them.
func (v *view) edgeUnder(side driver.Side) driver.Points {
	sc := v.sc
	c := &sc.config
	horizontal := side == driver.SideLeft || side == driver.SideRight
	if horizontal != c.Horizontal && !c.Zooms() {
		return driver.SoftEdgeTail
	}
	b := v.border
	in := c.Behavior.ContentInset
	z := sc.zoom
	if z <= 0 {
		z = 1
	}
	var viewport, total, offset driver.Points
	if horizontal {
		viewport = max(v.size.Width-b.Left-b.Right, 0)
		total = driver.Points(float64(v.scroll.Width)*z) + in.Left + in.Right - b.Left - b.Right
		sl := v.el.Get("scrollLeft").Float()
		offset = driver.Points(sl)
		if v.isRTL() {
			offset = driver.Points(sl) + max(total-viewport, 0)
		}
	} else {
		viewport = max(v.size.Height-b.Top-b.Bottom, 0)
		total = driver.Points(float64(v.scroll.Height)*z) + in.Top + in.Bottom - b.Top - b.Bottom
		offset = driver.Points(v.el.Get("scrollTop").Float() - sc.pull)
	}
	limit := max(total-viewport, 0)
	if side == driver.SideTop || side == driver.SideLeft {
		return offset
	}
	return limit - offset
}

func (v *view) edgeStrengths() [4]float32 {
	var k [4]float32
	if v.sc == nil {
		return k
	}
	for side := range k {
		if v.sc.config.Edges[side].Band() > 0 {
			k[side] = driver.EdgeStrength(v.edgeUnder(driver.Side(side)))
		}
	}
	return k
}

// showEdges updates each side's edge band visibility, blur radius, tint opacity,
// and hairline opacity to match driver.EdgeStrength at the current scroll offset.
func (v *view) showEdges() {
	sc := v.sc
	if sc == nil {
		return
	}
	k := v.edgeStrengths()
	levels := driver.SoftEdgeLevels()
	for side := range sc.edges {
		edge := &sc.edges[side]
		if !edge.el.Truthy() {
			continue
		}
		if k[side] == edge.shown {
			continue
		}
		edge.shown = k[side]
		if k[side] <= 0 {
			setStyle(edge.el, map[string]string{"display": "none"})
			continue
		}
		setStyle(edge.el, map[string]string{"display": ""})
		if edge.effect == driver.EdgeEffectSoft {
			for i, l := range levels {
				if i >= len(edge.blurs) {
					break
				}
				blur := "blur(" + webstyle.Px(l.Blur*driver.Points(k[side])) + ")"
				setStyle(edge.blurs[i], map[string]string{"backdrop-filter": blur, "-webkit-backdrop-filter": blur})
			}
		} else if len(edge.blurs) > 0 {
			blur := "blur(" + webstyle.Px(driver.HardEdgeBlur*driver.Points(k[side])) + ")"
			setStyle(edge.blurs[0], map[string]string{"backdrop-filter": blur, "-webkit-backdrop-filter": blur})
		}
		op := strconv.FormatFloat(float64(k[side]), 'g', -1, 32)
		if edge.tintEl.Truthy() {
			setStyle(edge.tintEl, map[string]string{"opacity": op})
		}
		if edge.lineEl.Truthy() {
			setStyle(edge.lineEl, map[string]string{"opacity": op})
		}
	}
}

// updateEdges refreshes both scroll edge band strengths and v.content's alpha
// fade mask on scroll, resize, content size, or configuration changes.
func (v *view) updateEdges() {
	v.showEdges()
	v.updateFadingEdge()
}

// updateFadingEdge updates the CSS alpha mask on v.content for both
// non-opaque EdgeEffects (driver.FadeStops) and Behavior.FadingEdge. Built-in
// pinned scroll bars and NSGo's overlay indicator live in v.sc.spacer outside
// v.content, so only the scrolled content fades.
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
		if v.isRTL() {
			offset = driver.Points(sl) + max(total-viewport, 0)
		}
	} else {
		viewport = innerH
		total = driver.Points(float64(v.scroll.Height)*z) + in.Top + in.Bottom - b.Top - b.Bottom
		offset = driver.Points(st - sc.pull)
	}
	edgeStops := driver.FadeStops(&sc.config.Edges, v.edgeStrengths(), viewport, h)
	var fadingStops []driver.GradientStop
	if fade := sc.config.Behavior.FadingEdge; !fade.IsNone() && viewport > 0 {
		startFade, endFade := driver.FadingEdges(fade, viewport, total, offset)
		fadingStops = driver.FadingEdgeStops(startFade, endFade, viewport)
	}
	stops := driver.CombineFadeStops(edgeStops, fadingStops)
	if len(stops) == 0 {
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
	var imageBuf strings.Builder
	fmt.Fprintf(&imageBuf, "linear-gradient(%s", dir)
	for _, st := range stops {
		alpha := float32(st.Color&0xff) / 255
		fmt.Fprintf(&imageBuf, ", rgba(0,0,0,%g) %gpx", alpha, pad+float64(st.Offset)*vpLen)
	}
	imageBuf.WriteByte(')')
	image := imageBuf.String()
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
