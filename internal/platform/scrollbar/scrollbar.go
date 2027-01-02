// Package scrollbar is the scroll logic of the backends that keep scroll
// offsets of their own: where a scroll view's thumb is, whether a point is
// on its bar, and where dragging the thumb scrolls to; the offsets its
// content inset allows; and where a snapping view settles after a wheel
// or a thumb drag. The backends show a bar while its scroll view moves,
// while the pointer is over it, or while its thumb is dragged. macOS
// takes the motion too (motion.go): the rubber band, eased snaps, the
// indicator's geometry and fade, and trackpad events shown in step with
// the display.
package scrollbar

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// Thickness is the thumb's, Inset its distance from the edge.
	Thickness driver.Points = 6
	Inset     driver.Points = 3
	// MinLength is the shortest a thumb gets on long content.
	MinLength driver.Points = 24
	// Grab is the widest the strip along the edge where a press takes the bar gets (GrabWidth).
	Grab driver.Points = 12
)

// Bar is a scroll view's scroll bar.
type Bar struct {
	Horizontal bool
	// RTL places a vertical scroll bar on the left edge instead of the right.
	RTL bool
	// Frame is the scroll view's size, Content its content's and Offset
	// how far the content is scrolled.
	Frame, Content driver.Size
	Offset         driver.Point
	// Inset is the content inset, which scrolls as part of the content.
	Inset driver.Edges
	// BarInset keeps the bar this far from each edge, clear of bars
	// floating over the content (driver.ScrollBehavior.BarInset).
	BarInset driver.Edges
	// Thickness overrides the drawn thumb thickness in points when positive
	// and finite without shrinking the edge grab strip (GrabWidth). Zero uses
	// Thickness.
	Thickness driver.Points
	// VirtualTotal, when greater than 0, maps the bar onto the logical
	// content length [0, VirtualTotal] with Offset 0 at VirtualOrigin.
	// While HasVirtualAt is set (an active thumb drag), the bar shows
	// VirtualAt instead of VirtualOrigin + Offset.
	VirtualTotal  float64
	VirtualOrigin float64
	VirtualAt     float64
	HasVirtualAt  bool
}

// ends returns how far the bar's track keeps from the start and the end
// of its axis: BarInset along it.
func (b Bar) ends() (before, after driver.Points) {
	if b.Horizontal {
		return b.BarInset.Left, b.BarInset.Right
	}
	return b.BarInset.Top, b.BarInset.Bottom
}

// room returns the length of the bar's track: the view's, less BarInset
// along the axis.
func (b Bar) room(frame driver.Points) driver.Points {
	before, after := b.ends()
	return frame - before - after
}

// thickness returns the drawn thumb thickness: Bar.Thickness when positive
// and finite, otherwise the default Thickness.
func (b Bar) thickness() driver.Points {
	if b.Thickness > 0 && !math.IsNaN(float64(b.Thickness)) && !math.IsInf(float64(b.Thickness), 0) {
		return b.Thickness
	}
	return Thickness
}

// IndicatorBaseColor returns the overlay scroll indicator's base color before
// fade opacity is applied: custom when non-zero, otherwise the platform
// default (black at 45% in light appearance, white at 55% in dark).
func IndicatorBaseColor(custom driver.Color, dark bool) driver.Color {
	if custom != 0 {
		return custom
	}
	if dark {
		return driver.RGBA(0xffffff, 0.55)
	}
	return driver.RGBA(0x000000, 0.45)
}

// IndicatorColor returns the overlay scroll indicator's color at fade opacity
// alpha (0..1): custom faded by alpha when non-zero, otherwise the platform
// default at that opacity.
func IndicatorColor(custom driver.Color, dark bool, alpha float32) driver.Color {
	if custom != 0 {
		return custom.Faded(alpha)
	}
	if dark {
		return driver.RGBA(0xffffff, 0.55*alpha)
	}
	return driver.RGBA(0x000000, 0.45*alpha)
}

// across returns where the bar sits across its axis: its x for a
// vertical bar, its y for a horizontal one, BarInset in from the edge.
func (b Bar) across() driver.Points {
	switch {
	case b.Horizontal:
		return b.Frame.Height - b.BarInset.Bottom - Inset - b.thickness()
	case b.RTL:
		return b.BarInset.Left + Inset
	}
	return b.Frame.Width - b.BarInset.Right - Inset - b.thickness()
}

// along returns the bar's lengths along its axis: the view's, the
// content's, the offset and the thumb's, which shares the track
// (room) as the view shares the content.
func (b Bar) along() (frame, content, offset, thumb driver.Points) {
	frame, content, offset = b.Frame.Height, b.Content.Height+b.Inset.Top+b.Inset.Bottom, b.Offset.Y+b.Inset.Top
	if b.Horizontal {
		frame, content, offset = b.Frame.Width, b.Content.Width+b.Inset.Left+b.Inset.Right, b.Offset.X+b.Inset.Left
	}
	room := b.room(frame)
	if content <= frame || frame <= 0 || room <= 0 {
		return frame, content, offset, 0
	}
	return frame, content, offset, min(max(room*frame/content, MinLength), room)
}

// virtualAlong returns the bar's lengths in float64 for a virtual range:
// frame, total logical length, logical offset, and edge overscroll.
func (b Bar) virtualAlong() (frame, total, logical, over float64) {
	inStart, inEnd := b.Inset.Top, b.Inset.Bottom
	f, c, off := b.Frame.Height, b.Content.Height, b.Offset.Y
	if b.Horizontal {
		inStart, inEnd = b.Inset.Left, b.Inset.Right
		f, c, off = b.Frame.Width, b.Content.Width, b.Offset.X
	}
	frame = float64(f)
	content := float64(c + inStart + inEnd)
	offset := float64(off + inStart)
	total = b.VirtualTotal + float64(inStart+inEnd)
	if b.HasVirtualAt {
		logical = b.VirtualAt + float64(inStart)
		return frame, total, logical, 0
	}
	logical = b.VirtualOrigin + offset
	if b.VirtualOrigin <= 0 && offset < 0 {
		over = -offset
	} else if b.VirtualOrigin+content >= total-0.5 && offset > content-frame {
		over = offset - (content - frame)
	}
	return frame, total, logical, over
}

// Thumb returns the thumb's rectangle in the scroll view, or false when
// the content fits and there is nothing to scroll.
func (b Bar) Thumb() (driver.Bounds, bool) {
	var at, length driver.Points
	before, _ := b.ends()
	if b.VirtualTotal > 0 {
		frame, total, logical, _ := b.virtualAlong()
		room := float64(b.room(driver.Points(frame)))
		if total <= frame || frame <= 0 || room <= 0 {
			return driver.Bounds{}, false
		}
		l := min(max(room*frame/total, float64(MinLength)), room)
		t := min(max(logical/(total-frame), 0), 1)
		at, length = before+driver.Points(t*(room-l)), driver.Points(l)
	} else {
		frame, content, offset, l := b.along()
		if l == 0 {
			return driver.Bounds{}, false
		}
		at, length = before+min(max(offset/(content-frame), 0), 1)*(b.room(frame)-l), l
	}
	thickness := b.thickness()
	if b.Horizontal {
		return driver.Bounds{Origin: driver.Point{X: at, Y: b.across()},
			Size: driver.Size{Width: length, Height: thickness}}, true
	}
	return driver.Bounds{Origin: driver.Point{X: b.across(), Y: at},
		Size: driver.Size{Width: thickness, Height: length}}, true
}

// Indicator returns the overlay indicator's rectangle in the scroll
// view, how far it travels along its track, and false when the content
// fits. It is macOS's: IndicatorMargin at each end, no shorter than
// indicatorMin, and shrinking while the content is pulled past an edge.
func (b Bar) Indicator() (rect driver.Bounds, travel driver.Points, ok bool) {
	var frame, start, length driver.Points
	before, after := b.ends()
	if b.VirtualTotal > 0 {
		f, total, logical, over := b.virtualAlong()
		room := f - float64(before+after)
		if total <= f+0.5 || room <= float64(4*IndicatorMargin) {
			return driver.Bounds{}, 0, false
		}
		track := room - 2*float64(IndicatorMargin)
		l := min(max(track*f/total-over, float64(indicatorMin)), track)
		t := min(max(logical/(total-f), 0), 1)
		frame, start, length, ok = driver.Points(f), before+driver.Points(float64(IndicatorMargin)+(track-l)*t), driver.Points(l), true
	} else {
		var content, offset driver.Points
		frame, content, offset, _ = b.along()
		start, length, ok = IndicatorWithin(frame, content, offset, before, after)
	}
	if !ok {
		return driver.Bounds{}, 0, false
	}
	thickness := b.thickness()
	if b.Horizontal {
		rect = driver.Bounds{Origin: driver.Point{X: start, Y: b.across()},
			Size: driver.Size{Width: length, Height: thickness}}
	} else {
		rect = driver.Bounds{Origin: driver.Point{X: b.across(), Y: start},
			Size: driver.Size{Width: thickness, Height: length}}
	}
	return rect, b.room(frame) - 2*IndicatorMargin - length, true
}

// GrabWidth returns how wide the strip along the bar's edge is: at least Grab
// (widening only if a custom thickness extends past Grab), or a third of the
// view across the bar where that is less, so a short strip, such as a row of
// tabs that overflows, keeps most of its content pressable (#3089).
func (b Bar) GrabWidth() driver.Points {
	grab := max(Grab, Inset+b.thickness())
	if b.Horizontal {
		return min(grab, b.Frame.Height/3)
	}
	return min(grab, b.Frame.Width/3)
}

// OnEdge reports whether p, in the scroll view, lies in the strip along the bar's edge, GrabWidth wide, within BarInset.
func (b Bar) OnEdge(p driver.Point) bool {
	in := b.BarInset
	strip := driver.Bounds{Origin: driver.Point{X: in.Left, Y: in.Top},
		Size: driver.Size{Width: b.Frame.Width - in.Left - in.Right, Height: b.Frame.Height - in.Top - in.Bottom}}
	if !strip.Contains(p) {
		return false
	}
	grab := b.GrabWidth()
	if b.Horizontal {
		return p.Y >= b.Frame.Height-in.Bottom-grab
	}
	if b.RTL {
		return p.X <= in.Left+grab
	}
	return p.X >= b.Frame.Width-in.Right-grab
}

// Contains reports whether p, in the scroll view, is on the bar: in the
// strip along its edge, while there is something to scroll.
func (b Bar) Contains(p driver.Point) bool {
	if _, ok := b.Thumb(); !ok {
		return false
	}
	return b.OnEdge(p)
}

// OnThumb reports whether p, in the scroll view, lies on the bar's edge
// strip within slop points of the Thumb rectangle's ends along the scroll
// axis.
func (b Bar) OnThumb(p driver.Point, slop driver.Points) bool {
	r, ok := b.Thumb()
	if !ok || !b.OnEdge(p) {
		return false
	}
	return onThumbSpan(b.Horizontal, r, p, slop)
}

// OnIndicatorThumb reports whether p, in the scroll view, lies on the bar's
// edge strip within slop points of the overlay Indicator thumb's ends along
// the scroll axis.
func (b Bar) OnIndicatorThumb(p driver.Point, slop driver.Points) bool {
	r, _, ok := b.Indicator()
	if !ok || !b.OnEdge(p) {
		return false
	}
	return onThumbSpan(b.Horizontal, r, p, slop)
}

func onThumbSpan(horizontal bool, r driver.Bounds, p driver.Point, slop driver.Points) bool {
	along, start, length := p.Y, r.Origin.Y, r.Size.Height
	if horizontal {
		along, start, length = p.X, r.Origin.X, r.Size.Width
	}
	return along >= start-slop && along <= start+length+slop
}

// Drag follows the pointer pressing a bar.
type Drag struct {
	bar     Bar
	from    driver.Points // where the pointer took the thumb, along the axis
	start   driver.Points // the offset then
	track   driver.Points // how far the thumb travels along its track
	span    driver.Points // how far the content can move
	virtual bool
	vStart  float64
	vSpan   float64
}

// Shift moves the drag along with the core moving the offset by d along
// the axis (ItemScrollBy), so it continues from the content it was on.
func (d *Drag) Shift(by driver.Points) { d.start += by }

// Press starts dragging the bar from p, in the scroll view. Off the
// thumb, the thumb first jumps to center under p.
func (b Bar) Press(p driver.Point) Drag {
	before, _ := b.ends()
	at := p.Y
	if b.Horizontal {
		at = p.X
	}
	if b.VirtualTotal > 0 {
		frame, total, logical, _ := b.virtualAlong()
		rect, ok := b.Thumb()
		if !ok {
			return Drag{bar: b, from: at, virtual: true, vStart: logical}
		}
		thumb, length := rect.Origin.Y, rect.Size.Height
		if b.Horizontal {
			thumb, length = rect.Origin.X, rect.Size.Width
		}
		d := Drag{bar: b, from: at, track: b.room(driver.Points(frame)) - length, virtual: true, vStart: logical, vSpan: max(total-frame, 0)}
		if d.track > 0 && (at < thumb || at >= thumb+length) {
			d.vStart = float64(at-before-length/2) / float64(d.track) * d.vSpan
		}
		return d
	}
	frame, content, offset, length := b.along()
	d := Drag{bar: b, from: at, start: offset, track: b.room(frame) - length, span: content - frame}
	if thumb := before + min(max(offset/(content-frame), 0), 1)*d.track; length > 0 && d.track > 0 &&
		(at < thumb || at >= thumb+length) {
		d.start = (at - before - length/2) / d.track * d.span
	}
	return d
}

// PressIndicator starts dragging the overlay indicator of Indicator from
// p, in the scroll view. Off the thumb, the thumb first jumps to center
// under p.
func (b Bar) PressIndicator(p driver.Point) Drag {
	before, _ := b.ends()
	at := p.Y
	if b.Horizontal {
		at = p.X
	}
	if b.VirtualTotal > 0 {
		frame, total, logical, _ := b.virtualAlong()
		if rect, travel, ok := b.Indicator(); ok {
			start, length := rect.Origin.Y, rect.Size.Height
			if b.Horizontal {
				start, length = rect.Origin.X, rect.Size.Width
			}
			d := Drag{bar: b, from: at, track: travel, virtual: true, vStart: logical, vSpan: max(total-frame, 0)}
			if travel > 0 && (at < start || at >= start+length) {
				d.vStart = float64(at-before-IndicatorMargin-length/2) / float64(travel) * d.vSpan
			}
			return d
		}
		return Drag{bar: b, from: at, virtual: true, vStart: logical}
	}
	frame, content, offset, _ := b.along()
	var start, length driver.Points
	if rect, travel, ok := b.Indicator(); ok {
		start, length = rect.Origin.Y, rect.Size.Height
		if b.Horizontal {
			start, length = rect.Origin.X, rect.Size.Width
		}
		d := Drag{bar: b, from: at, start: offset, track: travel, span: content - frame}
		if travel > 0 && (at < start || at >= start+length) {
			d.start = (at - before - IndicatorMargin - length/2) / travel * d.span
		}
		return d
	}
	return Drag{bar: b, from: at, start: offset}
}

// VirtualOffset returns the requested logical offset in [0, VirtualTotal-frame]
// when the drag is over a virtual range, or false for an ordinary scroll bar.
func (d Drag) VirtualOffset(p driver.Point) (float64, bool) {
	if !d.virtual {
		return 0, false
	}
	if d.track <= 0 || d.vSpan <= 0 {
		return 0, true
	}
	at := p.Y
	if d.bar.Horizontal {
		at = p.X
	}
	inStart := float64(d.bar.Inset.Top)
	if d.bar.Horizontal {
		inStart = float64(d.bar.Inset.Left)
	}
	to := min(max(d.vStart+float64(at-d.from)*d.vSpan/float64(d.track), 0), d.vSpan)
	return max(to-inStart, 0), true
}

// Offset returns where the content scrolls to with the pointer at p, in
// the scroll view, clamped to what it can show.
func (d Drag) Offset(p driver.Point) driver.Point {
	out := d.bar.Offset
	if d.track <= 0 || d.span <= 0 {
		return out
	}
	at := p.Y
	if d.bar.Horizontal {
		at = p.X
	}
	to := min(max(d.start+(at-d.from)*d.span/d.track, 0), d.span)
	if d.bar.Horizontal {
		out.X = to - d.bar.Inset.Left
	} else {
		out.Y = to - d.bar.Inset.Top
	}
	return out
}
