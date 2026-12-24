//go:build js && wasm

package web

import (
	"strconv"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A view's hit slop is a pseudo-element around it, whose events are the
// view's. What clips the view's children would clip it too, so a view with
// both holds its children in an element of their own (clip), which clips in
// its place; and a slop past the end of a scroll view's content would let it
// scroll there, so it stops at that end, as a scroll view takes no touches
// past it elsewhere either.

// slopCSS: the clip lies over the view's border box with a border as wide,
// so its corners are the view's and it clips and places children at the same
// padding box.
const slopCSS = `.nsgo-slop::before { content: ""; position: absolute; top: var(--nsgo-slop-top); right: var(--nsgo-slop-right);
  bottom: var(--nsgo-slop-bottom); left: var(--nsgo-slop-left); }
.nsgo-clipped { overflow: visible !important; }
.nsgo-clip { position: absolute; box-sizing: border-box; border: 0 solid transparent; border-width: inherit; border-radius: inherit; corner-shape: inherit; pointer-events: none; }
:where(.nsgo-clip > *) { pointer-events: auto; }`

// slop is a view's hit slop as shown.
type slop struct {
	edges driver.Edges
	// placed is the pseudo-element's distances from the view's padding box,
	// once ok.
	placed driver.Edges
	ok     bool
	// clip holds the view's children while it clips them, once it has.
	clip     js.Value
	clipping bool
	border   driver.Edges // clip's
}

// setSlop applies v's hit slop.
func (s *surface) setSlop(v *view, edges driver.Edges) {
	on := edges != (driver.Edges{})
	if on == (v.slop != nil && v.slop.edges != (driver.Edges{})) && (!on || v.slop.edges == edges) {
		return
	}
	if v.slop == nil {
		pageStyle(s.doc, "nsgo-slop", slopCSS)
		v.slop = &slop{}
	}
	v.slop.edges = edges
	v.el.Get("classList").Call("toggle", "nsgo-slop", on)
	if on {
		if s.slops == nil {
			s.slops = map[*view]bool{}
		}
		s.slops[v] = true
		s.slopsMoved = true
	} else {
		delete(s.slops, v)
		v.slop.ok = false
	}
	v.clipSlop()
}

// clipSlop has v's children clipped by v, or by an element of their own
// while v has a hit slop, which v would clip away.
func (v *view) clipSlop() {
	sl := v.slop
	if sl == nil || v.kind != driver.KindView {
		return
	}
	on := sl.edges != (driver.Edges{}) && v.viewStyle().Clip
	if !on && !sl.clipping {
		return
	}
	if !sl.clip.Truthy() {
		sl.clip = v.el.Get("ownerDocument").Call("createElement", "div")
		sl.clip.Set("className", "nsgo-clip")
		put := "appendChild"
		if canMove() && v.el.Get("isConnected").Bool() {
			put = "moveBefore" // keeps what the children hold
		}
		kids := v.el.Get("firstChild")
		v.el.Call("appendChild", sl.clip)
		for kids.Truthy() && !kids.Equal(sl.clip) {
			next := kids.Get("nextSibling")
			if put == "moveBefore" {
				sl.clip.Call(put, kids, js.Null())
			} else {
				sl.clip.Call(put, kids)
			}
			kids = next
		}
		v.content = sl.clip
		sl.border = driver.All(-1)
	}
	if b := v.border; b != sl.border {
		sl.border = b
		setStyle(sl.clip, map[string]string{"top": slopPx(b.Top), "right": slopPx(b.Right), "bottom": slopPx(b.Bottom), "left": slopPx(b.Left)})
	}
	if on != sl.clipping {
		sl.clipping = on
		overflow := ""
		if on {
			overflow = clipOverflow()
		}
		setStyle(sl.clip, map[string]string{"overflow": overflow})
		v.el.Get("classList").Call("toggle", "nsgo-clipped", on)
	}
}

// placeSlops places the slops the batch moved.
func (s *surface) placeSlops() {
	if !s.slopsMoved {
		return
	}
	s.slopsMoved = false
	for v := range s.slops {
		if s.view(v.id) != v {
			delete(s.slops, v)
			continue
		}
		v.placeSlop()
	}
}

func (v *view) placeSlop() {
	e, b := v.slop.edges, v.border
	if past := v.pastContent(); past != (driver.Size{}) {
		e.Right, e.Bottom = min(e.Right, max(e.Right-past.Width, 0)), min(e.Bottom, max(e.Bottom-past.Height, 0))
	}
	// CSS places it in the padding box.
	at := driver.Edges{Top: e.Top + b.Top, Right: e.Right + b.Right, Bottom: e.Bottom + b.Bottom, Left: e.Left + b.Left}
	if v.slop.ok && v.slop.placed == at {
		return
	}
	v.slop.placed, v.slop.ok = at, true
	v.css().set(map[string]string{"--nsgo-slop-top": slopPx(at.Top), "--nsgo-slop-right": slopPx(at.Right),
		"--nsgo-slop-bottom": slopPx(at.Bottom), "--nsgo-slop-left": slopPx(at.Left)})
}

func slopPx(p driver.Points) string { return strconv.FormatFloat(float64(-p), 'f', -1, 32) + "px" }

// pastContent returns how far v's slop reaches past the end of what the
// scroll view around it scrolls over, right and down.
func (v *view) pastContent() driver.Size {
	end := driver.Point{X: v.frame.Size.Width + v.slop.edges.Right, Y: v.frame.Size.Height + v.slop.edges.Bottom}
	for c := v; c.parent != nil; c = c.parent {
		end.X, end.Y = end.X+c.frame.Origin.X, end.Y+c.frame.Origin.Y
		p := c.parent
		if p.kind != driver.KindScroll {
			if p.viewStyle().Clip {
				break // cut off there
			}
			continue
		}
		in, z := p.sc.config.Behavior.ContentInset, driver.Points(p.sc.zoom)
		right := max(p.sc.extent.Width+p.border.Left, p.size.Width-p.border.Right) - in.Left
		bottom := max(p.sc.extent.Height+p.border.Top, p.size.Height-p.border.Bottom) - in.Top
		return driver.Size{Width: max(end.X-right/z, 0), Height: max(end.Y-bottom/z, 0)}
	}
	return driver.Size{}
}
