//go:build js && wasm

package web

import (
	"fmt"
	"maps"
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// The browser draws what CSS has: per-corner radii, dashed borders,
// outlines, layered shadows, gradients, filters, backdrop filters, masks,
// blend modes and 3D transforms are CSS properties of the view's element.
// Gradients arrive resolved against the box in fractions, so their CSS is
// written again when the box changes size.

// decorCSS appends the CSS of vs's shape and effects on a box of size; what is at CSS's initial value it leaves out. When vs.Glass is set and glassActive is true, the HTML-in-Canvas glass shader draws the refracted backdrop, tint and specular rim so CSS omits backdrop-filter and fallback rim; when glassActive is false, CSS falls back to backdrop-filter plus an inset rim.
func decorCSS(c *cssText, vs *driver.ViewStyle, size driver.Size, kind driver.ViewKind, glassActive, dark bool) {
	c.add("border-radius", webstyle.Radius(vs))
	if vs.ContinuousCorners {
		c.add("corner-shape", "squircle")
	}
	if o := vs.Outline; o.Visible() {
		c.add("outline", webstyle.Px(o.Width)+" "+webstyle.LineStyle(o.Style)+" "+webstyle.Color(o.Color))
		c.add("outline-offset", webstyle.Px(o.Offset))
	}
	shadow := webstyle.Shadow(vs)
	if vs.Glass != driver.GlassNone && !glassActive {
		if rim := webstyle.GlassFallbackRim(vs, dark); rim != "" {
			if shadow != "" {
				shadow += ", " + rim
			} else {
				shadow = rim
			}
		}
	}
	c.add("box-shadow", shadow)
	if vs.BlendMode != driver.BlendNormal {
		c.add("mix-blend-mode", vs.BlendMode.Name())
	}
	if o := vs.Origin; o != (driver.Point{}) || vs.OriginZ != 0 {
		c.add("transform-origin", fmt.Sprintf("calc(50%% + %s) calc(50%% + %s) %s", webstyle.Px(o.X), webstyle.Px(o.Y), webstyle.Px(vs.OriginZ)))
	}
	if vs.ChildPerspective > 0 {
		c.add("perspective", webstyle.Px(vs.ChildPerspective))
	}
	if vs.BackfaceHidden {
		c.add("backface-visibility", "hidden")
	}
	e := vs.Effects
	if e != nil {
		if len(e.Gradients) > 0 && !(e.BackgroundClipText && kind != driver.KindText) {
			images := make([]string, len(e.Gradients))
			for i := range e.Gradients {
				images[i] = webstyle.Gradient(&e.Gradients[i], size)
			}
			c.add("background-image", strings.Join(images, ", "))
			// The gradient spans the box, its border included.
			c.add("background-origin", "border-box")
		}
	}
	c.add("filter", webstyle.Filters(vs))
	if vs.Glass != driver.GlassNone {
		if !glassActive {
			if f := webstyle.GlassFallbackBackdrop(vs); f != "" {
				c.add("backdrop-filter", f)
				c.add("-webkit-backdrop-filter", f)
			}
		}
	} else if e != nil {
		if f := webstyle.Filter(e.BackdropFilters); f != "" {
			c.add("backdrop-filter", f)
			c.add("-webkit-backdrop-filter", f)
		}
	}
	if e != nil && e.ClipPath != nil {
		c.add("clip-path", webstyle.ClipPath(e.ClipPath))
	}
	if e != nil && e.Mask != nil {
		m := webstyle.Gradient(e.Mask, size)
		c.add("mask-image", m)
		c.add("-webkit-mask-image", m)
	}
}

// redrawGradients writes v's gradients again for its new size.
func (s *surface) redrawGradients(v *view) {
	if e := v.viewStyle().Effects; e != nil && (len(e.Gradients) > 0 || e.Mask != nil) {
		s.setLook(v)
	}
}

// setKeyframes runs v's keyframe animation with the Web Animations API, on the individual transform properties and an additive opacity, so it goes on top of the view's own transform and opacity. A new opacity of the view leaves the animation where it is.
func (s *surface) setKeyframes(v *view, a driver.KeyframeAnimation) {
	a = v.keyframeGate.Pass(a, s.motionReduced())
	baseOpacity := v.viewStyle().Opacity
	d, frames := a.Cycle()
	if a.Equal(v.keyframes) {
		if len(v.running) > 0 && baseOpacity != v.keyframeOpacity {
			v.keyframeOpacity = baseOpacity
			v.running[1].Get("effect").Call("setKeyframes", keyframeFades(frames, baseOpacity))
		}
		return
	}
	v.keyframes = a
	v.keyframeOpacity = baseOpacity
	for _, anim := range v.running {
		anim.Call("cancel")
	}
	clear(v.running)
	v.running = v.running[:0]
	if d <= 0 {
		return
	}
	iterations := any(math.Inf(1))
	if a.Iterations > 0 {
		iterations = a.Iterations
	}
	timing := map[string]any{"duration": float64(d) / 1e6, "delay": float64(a.Delay) / 1e6, "iterations": iterations,
		"fill": keyframeFill(a.Fill)}
	var moves []any
	for _, k := range frames {
		moves = append(moves, map[string]any{"offset": k.Offset, "easing": keyframeEasing(k),
			"rotate": fmt.Sprintf("%gdeg", k.Rotate), "scale": fmt.Sprint(k.Scale),
			"translate": fmt.Sprintf("%g%% %g%%", k.TranslateX*100, k.TranslateY*100)})
	}
	v.running = append(v.running, v.el.Call("animate", moves, timing))
	fade := map[string]any{"composite": "add"}
	maps.Copy(fade, timing)
	v.running = append(v.running, v.el.Call("animate", keyframeFades(frames, baseOpacity), fade))
}

// keyframeFades is the additive opacity of frames over a view of opacity base.
func keyframeFades(frames []driver.Keyframe, base float32) []any {
	var fades []any
	for _, k := range frames {
		fades = append(fades, map[string]any{"offset": k.Offset, "easing": keyframeEasing(k), "opacity": base * (k.Opacity - 1)})
	}
	return fades
}

func keyframeEasing(k driver.Keyframe) string {
	c := k.Easing
	if c == (driver.Curve{}) {
		return "linear"
	}
	return fmt.Sprintf("cubic-bezier(%g, %g, %g, %g)", c.X1, c.Y1, c.X2, c.Y2)
}

// keyframeFill is the Web Animations fill f names.
func keyframeFill(f driver.KeyframeFill) string {
	switch f {
	case driver.FillForwards:
		return "forwards"
	case driver.FillBackwards:
		return "backwards"
	case driver.FillBoth:
		return "both"
	}
	return "none"
}

// stopKeyframes cancels v's keyframe animation.
func (v *view) stopKeyframes() {
	for _, anim := range v.running {
		anim.Call("cancel")
	}
	v.running = nil
	v.keyframes, v.keyframeGate = driver.KeyframeAnimation{}, driver.KeyframeGate{}
	v.keyframeOpacity = 0
}
