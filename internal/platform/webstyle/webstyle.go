// Package webstyle writes NSGo's styles as CSS, for the backends that
// draw with a browser's engine: the web and WeChat mini programs, whose
// render layer is a web view. It is plain Go, so it is tested on any host.
//
// Lengths are CSS pixels, which are points; what is at CSS's initial value
// comes back empty, so callers leave the property out.
package webstyle

import (
	"encoding/base64"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Px is p in CSS pixels.
func Px(p driver.Points) string {
	var b [24]byte
	return string(append(strconv.AppendFloat(b[:0], float64(p), 'g', -1, 32), "px"...))
}

// Color is c as CSS.
func Color(c driver.Color) string {
	r, g, b, a := c.Components()
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", int(r*255+0.5), int(g*255+0.5), int(b*255+0.5), a)
}

// Fill is the CSS of a background or border color, "" for none.
func Fill(c driver.Color) string {
	if c == 0 {
		return ""
	}
	return Color(c)
}

// Opacity is the CSS of an opacity, "" for opaque.
func Opacity(o float32) string {
	if o == 1 {
		return ""
	}
	return fmt.Sprint(o)
}

// Transform is t around the view's transform origin, in its order:
// perspective, translate, rotate, rotateX, rotateY, rotateZ, skew, then
// scale.
func Transform(t driver.Transform) string {
	if t == (driver.Transform{}) {
		return ""
	}
	sx, sy := t.Scales()
	var b strings.Builder
	if t.Perspective > 0 {
		fmt.Fprintf(&b, "perspective(%s) ", Px(t.Perspective))
	}
	fmt.Fprintf(&b, "translate(%s, %s) rotate(%gdeg)", Px(t.TranslateX), Px(t.TranslateY), t.Rotate)
	if !t.Flat() {
		fmt.Fprintf(&b, " rotateX(%gdeg) rotateY(%gdeg)", t.RotateX, t.RotateY)
	}
	if t.RotateZ != 0 {
		fmt.Fprintf(&b, " rotate(%gdeg)", t.RotateZ)
	}
	if t.SkewX != 0 || t.SkewY != 0 {
		fmt.Fprintf(&b, " skew(%gdeg, %gdeg)", t.SkewX, t.SkewY)
	}
	fmt.Fprintf(&b, " scale(%g, %g)", sx, sy)
	if t.Then != (driver.Matrix3D{}) {
		b.WriteString(" matrix3d(")
		for i, v := range t.Then {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, "%g", v)
		}
		b.WriteByte(')')
	}
	return b.String()
}

// transitionProperties are the CSS properties of each transition
// property.
var transitionProperties = []struct {
	property driver.TransitionProperty
	css      []string
}{
	{driver.TransitionOpacity, []string{"opacity"}},
	{driver.TransitionBackground, []string{"background-color"}},
	{driver.TransitionTransform, []string{"transform"}},
	{driver.TransitionBorder, []string{"border-width", "border-color", "border-radius", "outline-color", "outline-width", "outline-offset"}},
	{driver.TransitionShadow, []string{"box-shadow"}},
	{driver.TransitionFilter, []string{"filter"}},
	{driver.TransitionClipPath, []string{"clip-path"}},
}

// Transition animates the listed properties from what the view shows to
// what the same style change sets.
func Transition(t driver.Transition) string {
	return TransitionFor(t, 0)
}

// ViewTransition is vs's transition without its filters unless they
// are one Blur or none, as driver.MixFilters moves them, since CSS would
// also move other lists whose functions match.
func ViewTransition(vs *driver.ViewStyle) driver.Transition {
	t := vs.Transition
	var filters []driver.Filter
	if vs.Effects != nil {
		filters = vs.Effects.Filters
	}
	if _, ok := driver.LoneBlur(filters); !ok {
		if t.Properties == 0 {
			t.Properties = driver.TransitionDrawn
		}
		t.Properties &^= driver.TransitionFilter
	} else if len(filters) == 0 && t.Properties&driver.TransitionShadow != 0 && castsContentShadow(vs) {
		// The shadow is the filter.
		t.Properties |= driver.TransitionFilter
	}
	return t
}

// cssPropBound reports whether CSS property name is driven by bound (AnimatedValues.Set).
func cssPropBound(name string, bound uint16) bool {
	switch name {
	case "opacity":
		return bound&(1<<driver.PropOpacity) != 0
	case "background-color":
		return bound&(1<<driver.PropBackground) != 0
	case "transform":
		return bound&driver.AnimatedTransformMask != 0
	case "border-color":
		return bound&(1<<driver.PropBorderColor) != 0
	case "box-shadow":
		return bound&driver.AnimatedShadowMask != 0
	}
	return false
}

// TransitionFor returns the CSS transition of t excluding the CSS properties currently driven by bound (AnimatedValues.Set), so unbound properties keep transitioning alongside animated values.
func TransitionFor(t driver.Transition, bound uint16) string {
	if t.Duration <= 0 {
		return ""
	}
	timing := fmt.Sprintf(" %gms %s %gms", float64(t.Duration)/1e6, Easing(t.Easing), float64(t.Delay)/1e6)
	var parts []string
	for _, p := range transitionProperties {
		if t.Properties == 0 || t.Properties&p.property != 0 {
			for _, name := range p.css {
				if !cssPropBound(name, bound) {
					parts = append(parts, name+timing)
				}
			}
		}
	}
	return strings.Join(parts, ", ")
}

// AnimatedInline returns the inline CSS properties for a view with base style base and bound animated values vals. Only properties driven by vals are set inline; unbound properties stay empty so the view's class and its CSS transitions own them. When vals binds properties listed in base.Transition, transition is narrowed to the unbound ones (or "none" when none remain).
func AnimatedInline(base driver.ViewStyle, vals driver.AnimatedValues) map[string]string {
	style := map[string]string{
		"opacity": "", "transform": "", "background-color": "", "box-shadow": "", "filter": "",
		"transition": "", "-webkit-text-fill-color": "", "border-color": "", "will-change": "",
	}
	if vals.Set == 0 {
		return style
	}
	vs := vals.Apply(base)
	if vals.Has(driver.PropOpacity) {
		if o := Opacity(vs.Opacity); o != "" {
			style["opacity"] = o
		} else {
			style["opacity"] = "1"
		}
	}
	if vals.Set&driver.AnimatedTransformMask != 0 {
		if tf := Transform(vs.Transform); tf != "" {
			style["transform"] = tf
		} else {
			style["transform"] = "none"
		}
		if vals.Has(driver.PropTranslateX) || vals.Has(driver.PropTranslateY) {
			style["will-change"] = "transform"
		}
	}
	if vals.Has(driver.PropBackground) {
		if bg := Fill(vs.Background); bg != "" {
			style["background-color"] = bg
		} else {
			style["background-color"] = "transparent"
		}
	}
	if vals.Has(driver.PropBorderColor) {
		style["border-color"] = Color(vs.BorderColor)
	}
	filterBound := false
	if vals.Set&driver.AnimatedShadowMask != 0 {
		if sh := Shadow(&vs); sh != "" {
			style["box-shadow"] = sh
		} else {
			style["box-shadow"] = "none"
		}
		if castsContentShadow(&base) || castsContentShadow(&vs) {
			style["filter"] = "none"
			if f := Filters(&vs); f != "" {
				style["filter"] = f
			}
			filterBound = true
		}
	}
	// A bound color fills every glyph, the spans' too, which inherit the fill color over their own.
	if vals.Has(driver.PropTextColor) {
		style["-webkit-text-fill-color"] = Color(vals.TextColor)
	}
	if full := Transition(base.Transition); full != "" {
		tr := base.Transition
		if filterBound {
			// The bound shadow moves the filter, which must not glide after it.
			if tr.Properties == 0 {
				tr.Properties = driver.TransitionDrawn
			}
			if tr.Properties &^= driver.TransitionFilter; tr.Properties == 0 {
				tr.Duration = 0
			}
		}
		filtered := TransitionFor(tr, vals.Set)
		switch filtered {
		case "":
			style["transition"] = "none"
		case full:
		default:
			style["transition"] = filtered
		}
	}
	return style
}

// Easing is the CSS timing function of a curve, linear for none.
func Easing(c driver.Curve) string {
	if c == (driver.Curve{}) {
		return "linear"
	}
	return fmt.Sprintf("cubic-bezier(%g, %g, %g, %g)", c.X1, c.Y1, c.X2, c.Y2)
}

// Radius is the border-radius of vs, which the browser fits.
func Radius(vs *driver.ViewStyle) string {
	if c := vs.Corners; c != (driver.Corners{}) {
		return fmt.Sprintf("%s %s %s %s", Px(c.TopLeft), Px(c.TopRight), Px(c.BottomRight), Px(c.BottomLeft))
	}
	if vs.CornerRadius == 0 {
		return ""
	}
	return Px(vs.CornerRadius)
}

// LineStyle is the CSS of a border or outline style.
func LineStyle(s driver.BorderStyle) string {
	switch s {
	case driver.BorderDashed:
		return "dashed"
	case driver.BorderDotted:
		return "dotted"
	}
	return "solid"
}

// castsContentShadow reports whether vs's ShadowColor is the shadow of what the view draws, as native backends cast it from one without a fill, rather than of its box. A view that filters what lies behind it casts its box's, as a filter would cut it off from that.
func castsContentShadow(vs *driver.ViewStyle) bool {
	e := vs.Effects
	return vs.ShadowColor&0xff != 0 && (vs.ShadowRadius > 0 || vs.ShadowOffset != driver.Point{}) &&
		vs.Background&0xff == 0 && vs.Glass == driver.GlassNone &&
		(e == nil || len(e.Gradients) == 0 && len(e.BackdropFilters) == 0)
}

// Filters is CSS's filter of vs: the shadow of what it draws, if it casts one, then its filters.
func Filters(vs *driver.ViewStyle) string {
	var list []driver.Filter
	if castsContentShadow(vs) {
		list = append(list, driver.Filter{Kind: driver.FilterDropShadow,
			Shadow: driver.BoxShadow{Offset: vs.ShadowOffset, Blur: 2 * vs.ShadowRadius, Color: vs.ShadowColor}})
	}
	if vs.Effects != nil {
		list = append(list, vs.Effects.Filters...)
	}
	return Filter(list)
}

// Shadow is the box-shadow of vs: its layers, then React Native's shadow
// under them.
func Shadow(vs *driver.ViewStyle) string {
	var layers []string
	if e := vs.Effects; e != nil {
		for _, sh := range e.Shadows {
			layer := fmt.Sprintf("%s %s %s %s %s", Px(sh.Offset.X), Px(sh.Offset.Y), Px(sh.Blur), Px(sh.Spread), Color(sh.Color))
			if sh.Inset {
				layer = "inset " + layer
			}
			layers = append(layers, layer)
		}
	}
	if vs.ShadowColor != 0 && !castsContentShadow(vs) {
		// React Native's radius is the blur's standard deviation, half
		// CSS's blur radius.
		layers = append(layers, fmt.Sprintf("%s %s %s %s",
			Px(vs.ShadowOffset.X), Px(vs.ShadowOffset.Y), Px(2*vs.ShadowRadius), Color(vs.ShadowColor)))
	}
	return strings.Join(layers, ", ")
}

// Gradient is the CSS gradient of p on a box of size.
func Gradient(p *driver.GradientPaint, size driver.Size) string {
	var b strings.Builder
	stops := func(scale func(float32) string) {
		for _, s := range p.Stops {
			fmt.Fprintf(&b, ", %s %s", Color(s.Color), scale(s.Offset))
		}
	}
	pct := func(f float32) string { return fmt.Sprintf("%g%%", f*100) }
	switch p.Kind {
	case driver.GradientRadial:
		fmt.Fprintf(&b, "radial-gradient(%s %s at %s %s", pct(p.RX), pct(p.RY), pct(p.CX), pct(p.CY))
		stops(pct)
	case driver.GradientConic:
		fmt.Fprintf(&b, "conic-gradient(from %gdeg at %s %s", p.Angle, pct(p.CX), pct(p.CY))
		stops(pct)
	default:
		// CSS's line runs through the center at the angle, as long as the
		// corners need; the stops go where they fall on it.
		w, h := float64(size.Width), float64(size.Height)
		x0, y0 := float64(p.X0)*w, float64(p.Y0)*h
		dx, dy := float64(p.X1)*w-x0, float64(p.Y1)*h-y0
		angle := math.Atan2(dx, -dy)
		s, c := math.Sincos(angle)
		line := math.Abs(w*s) + math.Abs(h*c)
		startX, startY := w/2-s*line/2, h/2+c*line/2
		fmt.Fprintf(&b, "linear-gradient(%gdeg", angle*180/math.Pi)
		stops(func(f float32) string {
			x, y := x0+dx*float64(f)-startX, y0+dy*float64(f)-startY
			return fmt.Sprintf("%gpx", x*s-y*c)
		})
	}
	b.WriteByte(')')
	return b.String()
}

// Filter is CSS's filter of filters, or "" for none.
func Filter(filters []driver.Filter) string {
	var parts []string
	for _, f := range filters {
		a := f.Amount
		switch f.Kind {
		case driver.FilterBlur:
			parts = append(parts, fmt.Sprintf("blur(%gpx)", a))
		case driver.FilterBrightness:
			parts = append(parts, fmt.Sprintf("brightness(%g)", a))
		case driver.FilterContrast:
			parts = append(parts, fmt.Sprintf("contrast(%g)", a))
		case driver.FilterGrayscale:
			parts = append(parts, fmt.Sprintf("grayscale(%g)", a))
		case driver.FilterHueRotate:
			parts = append(parts, fmt.Sprintf("hue-rotate(%gdeg)", a))
		case driver.FilterInvert:
			parts = append(parts, fmt.Sprintf("invert(%g)", a))
		case driver.FilterOpacity:
			parts = append(parts, fmt.Sprintf("opacity(%g)", a))
		case driver.FilterSaturate:
			parts = append(parts, fmt.Sprintf("saturate(%g)", a))
		case driver.FilterSepia:
			parts = append(parts, fmt.Sprintf("sepia(%g)", a))
		case driver.FilterDropShadow:
			// drop-shadow() takes the deviation, half a shadow's blur radius.
			sh := f.Shadow
			parts = append(parts, fmt.Sprintf("drop-shadow(%s %s %s %s)", Px(sh.Offset.X), Px(sh.Offset.Y), Px(sh.Blur/2), Color(sh.Color)))
		}
	}
	return strings.Join(parts, " ")
}

// ClipPath is p as CSS's clip-path inset(), its edges' points and
// fractions summed by calc(), which the browser interpolates; "" for
// none.
func ClipPath(p *driver.ClipPath) string {
	if p == nil {
		return ""
	}
	edge := func(pt, fraction driver.Points) string {
		switch {
		case fraction == 0:
			return Px(pt)
		case pt == 0:
			return strconv.FormatFloat(float64(fraction*100), 'g', -1, 32) + "%"
		}
		return "calc(" + Px(pt) + " + " + strconv.FormatFloat(float64(fraction*100), 'g', -1, 32) + "%)"
	}
	in, f := p.Insets, p.Fractions
	s := "inset(" + edge(in.Top, f.Top) + " " + edge(in.Right, f.Right) + " " + edge(in.Bottom, f.Bottom) + " " + edge(in.Left, f.Left)
	if r := p.Radii; r != (driver.Corners{}) {
		s += " round " + Px(max(r.TopLeft, 0)) + " " + Px(max(r.TopRight, 0)) + " " + Px(max(r.BottomRight, 0)) + " " + Px(max(r.BottomLeft, 0))
	}
	return s + ")"
}

// TextShadow is the CSS of a text shadow.
func TextShadow(s driver.TextShadow) string {
	if s.Color == 0 {
		return "none"
	}
	return fmt.Sprintf("%s %s %s %s", Px(s.Offset.X), Px(s.Offset.Y), Px(s.Radius), Color(s.Color))
}

// DecorationStyles are the CSS of the decoration styles. DecorationZigzag maps
// to "wavy" as a fallback for CSS-only renderers (such as mini programs); the
// browser backend draws a crisp 45° SVG zigzag via ApplyZigzagDecoration.
var DecorationStyles = map[driver.TextDecorationStyle]string{
	0: "solid", driver.DecorationSolid: "solid", driver.DecorationDouble: "double", driver.DecorationDotted: "dotted",
	driver.DecorationDashed: "dashed", driver.DecorationWavy: "wavy", driver.DecorationZigzag: "wavy",
}

// HasZigzagDecoration reports whether t draws an underline or strikethrough in
// DecorationZigzag, which CSS text-decoration-style cannot express natively.
func HasZigzagDecoration(t driver.TextStyle) bool {
	return t.DecorationStyle == driver.DecorationZigzag &&
		t.Decoration&(driver.TextDecorationUnderline|driver.TextDecorationLineThrough) != 0
}

// ZigzagDecorationSVG returns a seamlessly tiling base64 SVG data-URI URL and
// its CSS pixel dimensions for a 45° triangular zigzag stroke in color and
// thickness (honoring sub-1pt thicknesses while keeping the 1pt minimum amplitude).
func ZigzagDecorationSVG(color driver.Color, thickness driver.Points) (url string, width, height float64) {
	t := float64(thickness)
	if t <= 0 {
		t = 1
	}
	amp, _ := driver.DecorationWaveMetrics(driver.DecorationZigzag, t)
	width = 4 * amp
	halfH := amp + t*math.Sqrt2/2 + 0.25
	height = 2 * halfH
	mid := halfH
	stroke := Color(color)
	if color == 0 {
		stroke = "rgba(0,0,0,1)"
	}
	// Extend one segment past [0, width] on both sides so horizontal tiling
	// crosses x=0 and x=width seamlessly at 45° with unclipped 90° miter peaks.
	f := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 32) }
	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s"><polyline fill="none" stroke="%s" stroke-width="%s" stroke-linejoin="miter" stroke-linecap="butt" points="%s,%s %s,%s %s,%s %s,%s"/></svg>`,
		f(width), f(height), f(width), f(height), stroke, f(t),
		f(-amp), f(mid+amp),
		f(amp), f(mid-amp),
		f(3*amp), f(mid+amp),
		f(5*amp), f(mid-amp),
	)
	return "url(data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg)) + ")", width, height
}

// ApplyZigzagDecoration adds repeating SVG background layer(s) to css for a
// DecorationZigzag underline and/or strikethrough, composing cleanly on top of
// any existing background-image layer (such as an inset span background) and
// cloning across wrapped inline fragments.
func ApplyZigzagDecoration(css map[string]string, t driver.TextStyle) {
	if !HasZigzagDecoration(t) {
		return
	}
	col := t.DecorationColor
	if col == 0 {
		col = t.Color
	}
	thick := t.DecorationThickness
	if thick <= 0 {
		thick = max(t.Font.Size/14, 1)
	}
	img, w, h := ZigzagDecorationSVG(col, thick)
	size := fmt.Sprintf("%gpx %gpx", w, h)
	var imgs, sizes, repeats, positions []string
	if t.Decoration&driver.TextDecorationUnderline != 0 {
		imgs = append(imgs, img)
		sizes = append(sizes, size)
		repeats = append(repeats, "repeat-x")
		positions = append(positions, "left bottom")
	}
	if t.Decoration&driver.TextDecorationLineThrough != 0 {
		imgs = append(imgs, img)
		sizes = append(sizes, size)
		repeats = append(repeats, "repeat-x")
		positions = append(positions, "left 55%")
	}
	prepend := func(key string, vals []string) {
		joined := strings.Join(vals, ", ")
		if existing := css[key]; existing != "" && existing != "none" {
			css[key] = joined + ", " + existing
		} else {
			css[key] = joined
		}
	}
	prepend("background-image", imgs)
	prepend("background-size", sizes)
	prepend("background-repeat", repeats)
	prepend("background-position", positions)
	css["box-decoration-break"] = "clone"
	css["-webkit-box-decoration-break"] = "clone"
}

// Decoration is CSS's text-decoration-line of d, "none" for none.
func Decoration(d driver.TextDecoration) string {
	var lines []string
	if d&driver.TextDecorationUnderline != 0 {
		lines = append(lines, "underline")
	}
	if d&driver.TextDecorationLineThrough != 0 {
		lines = append(lines, "line-through")
	}
	if len(lines) == 0 {
		return "none"
	}
	return strings.Join(lines, " ")
}
