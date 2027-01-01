package driver

import "math"

// WindowPlacement is the side of an anchor rectangle a panel goes on (core.Window.ShowAt), kept apart from core.Placement so that the platforms do not depend on core.
type WindowPlacement uint8

const (
	// WindowPlaceDefault places the panel at no rectangle.
	WindowPlaceDefault WindowPlacement = iota
	WindowPlaceBottom
	WindowPlaceTop
	WindowPlaceLeft
	WindowPlaceRight
)

// WindowAlign aligns a panel along its anchor's side (core.Window.ShowAt), kept apart from core.Align so that the platforms do not depend on core.
type WindowAlign uint8

const (
	// WindowAlignCenter centers the panel along its anchor's side.
	WindowAlignCenter WindowAlign = iota
	// WindowAlignStart aligns the panel's start edge (left for top/bottom, top for left/right) with the anchor's.
	WindowAlignStart
	// WindowAlignEnd aligns the panel's end edge (right for top/bottom, bottom for left/right) with the anchor's.
	WindowAlignEnd
)

// DefaultPanelGap is the default space in points between a panel and the rectangle it is placed beside.
const DefaultPanelGap Points = 6

// SanitizePanelGap clamps negative or nonfinite gaps to zero.
func SanitizePanelGap(gap Points) Points {
	if gap < 0 || math.IsNaN(float64(gap)) || math.IsInf(float64(gap), 0) {
		return 0
	}
	return gap
}

// PlaceWindow returns the top-left corner of a panel of size placed beside anchor in area, a display's visible frame, and the side it took, using DefaultPanelGap (6 pt): side, below for WindowPlaceDefault, unless the panel overflows area there and fits on the opposite side. Along the side it is aligned to anchor by align (centered for WindowAlignCenter), and either way it is kept inside area, at its top-left corner when it is larger.
func PlaceWindow(anchor Bounds, size Size, area Bounds, side WindowPlacement, align WindowAlign) (Point, WindowPlacement) {
	return PlaceWindowGap(anchor, size, area, side, align, DefaultPanelGap)
}

// PlaceWindowGap is PlaceWindow with an explicit gap in points between the panel and anchor (negative or nonfinite values become zero).
func PlaceWindowGap(anchor Bounds, size Size, area Bounds, side WindowPlacement, align WindowAlign, gap Points) (Point, WindowPlacement) {
	gap = SanitizePanelGap(gap)
	along := func(origin, anchorLen, panelLen Points) Points {
		switch align {
		case WindowAlignStart:
			return origin
		case WindowAlignEnd:
			return origin + anchorLen - panelLen
		default:
			return origin + (anchorLen-panelLen)/2
		}
	}
	at := func(p WindowPlacement) Point {
		switch p {
		case WindowPlaceTop:
			return Point{X: along(anchor.Origin.X, anchor.Size.Width, size.Width), Y: anchor.Origin.Y - size.Height - gap}
		case WindowPlaceLeft:
			return Point{X: anchor.Origin.X - size.Width - gap, Y: along(anchor.Origin.Y, anchor.Size.Height, size.Height)}
		case WindowPlaceRight:
			return Point{X: anchor.Origin.X + anchor.Size.Width + gap, Y: along(anchor.Origin.Y, anchor.Size.Height, size.Height)}
		default:
			return Point{X: along(anchor.Origin.X, anchor.Size.Width, size.Width), Y: anchor.Origin.Y + anchor.Size.Height + gap}
		}
	}
	// fits says whether the panel at p stays in area across the side it is on; along the side it is clamped anyway.
	fits := func(p WindowPlacement, at Point) bool {
		if p == WindowPlaceLeft || p == WindowPlaceRight {
			return at.X >= area.Origin.X && at.X+size.Width <= area.Origin.X+area.Size.Width
		}
		return at.Y >= area.Origin.Y && at.Y+size.Height <= area.Origin.Y+area.Size.Height
	}
	if side == WindowPlaceDefault || side > WindowPlaceRight {
		side = WindowPlaceBottom
	}
	opposite := map[WindowPlacement]WindowPlacement{WindowPlaceBottom: WindowPlaceTop, WindowPlaceTop: WindowPlaceBottom,
		WindowPlaceLeft: WindowPlaceRight, WindowPlaceRight: WindowPlaceLeft}[side]
	chosen := at(side)
	if flipped := at(opposite); !fits(side, chosen) && fits(opposite, flipped) {
		side, chosen = opposite, flipped
	}
	chosen.X = max(min(chosen.X, area.Origin.X+area.Size.Width-size.Width), area.Origin.X)
	chosen.Y = max(min(chosen.Y, area.Origin.Y+area.Size.Height-size.Height), area.Origin.Y)
	return chosen, side
}

// DisplayInfo describes a display in the platform's screen coordinate space.
// Frame is its whole area; VisibleFrame is the area available to windows.
// Scale is device pixels per point, and Main marks the primary display, on
// Wayland the first the compositor lists.
//
// ID identifies the display for desktop.SetFullScreen and package
// screencapture: on macOS it is the decimal CGDirectDisplayID (falling back to
// screen index); on Windows, the GDI monitor device name such as "\\.\DISPLAY1"
// (falling back to the hex HMONITOR); on Linux, the GDK connector name such as
// "DP-1" (falling back to the hex monitor pointer); on mobile and the web, a
// platform display index or identifier.
type DisplayInfo struct {
	ID           string
	Frame        Bounds
	VisibleFrame Bounds
	Scale        float32
	Main         bool
	// RefreshRate is the active mode's rate in Hz, or the panel rate when
	// the platform reports only that. Zero means the rate is unavailable.
	RefreshRate float64
	// MaxRefreshRate is the panel's maximum when the platform reports it.
	MaxRefreshRate float64
	// RefreshRateEstimated marks a rate measured from browser frame callbacks.
	RefreshRateEstimated bool
	// HDR reports whether the display is currently accepting HDR output
	// (extended dynamic range / HDR mode active).
	HDR bool
	// HDRSupported reports whether the display is capable of HDR output, even
	// when HDR mode is currently off in OS settings.
	HDRSupported bool
	// HDRHeadroom is the display's current peak luminance relative to SDR
	// reference white (1.0 for SDR; > 1.0 when HDR headroom is active, such as
	// Apple EDR headroom or MaxLuminance / SDRWhiteLevel). Zero means
	// unavailable.
	HDRHeadroom float32
	// SDRWhiteLevel is the display's reference SDR white luminance in nits
	// (cd/m²), or zero when unavailable.
	SDRWhiteLevel float32
	// MaxLuminance is the display's peak HDR luminance in nits (cd/m²), or
	// zero when unavailable.
	MaxLuminance float32
}

// Edges holds a length per side.
type Edges struct{ Top, Right, Bottom, Left Points }

// All returns edges of the same length on every side.
func All(p Points) Edges { return Edges{p, p, p, p} }

// Symmetric returns edges with vertical and horizontal lengths.
func Symmetric(vertical, horizontal Points) Edges {
	return Edges{vertical, horizontal, vertical, horizontal}
}

// Horizontal returns the left and right edges together.
func (e Edges) Horizontal() Points { return e.Left + e.Right }

// Vertical returns the top and bottom edges together.
func (e Edges) Vertical() Points { return e.Top + e.Bottom }

// Length is a style's length. Its zero value is auto: the layout decides.
type Length struct {
	value float32
	unit  unit
}

type unit uint8

const (
	unitAuto unit = iota
	unitPoints
	unitPercent
	unitMinContent
	unitMaxContent
	unitFitContent
	unitAutoMinimum
)

// The intrinsic sizes, for widths and heights: the narrowest a box gets
// without overflowing (its longest word), the widest its content asks for
// (no wrapping), and the widest it asks for up to the space it has.
var (
	MinContent = Length{unit: unitMinContent}
	MaxContent = Length{unit: unitMaxContent}
	FitContent = Length{unit: unitFitContent}
)

// AutoMinimum is CSS's automatic minimum, for a minimum size: a flex
// item keeps its content's size, where an unset minimum is 0, as in Yoga.
var AutoMinimum = Length{unit: unitAutoMinimum}

// Pt returns a length in points.
func Pt(p Points) Length { return Length{float32(p), unitPoints} }

// Pct returns a length in percent of the containing block's size.
func Pct(percent float32) Length { return Length{percent, unitPercent} }

// IsAuto reports whether l is auto.
func (l Length) IsAuto() bool { return l.unit == unitAuto }

// Points returns l's value in points, and whether l is a length in
// points.
func (l Length) Points() (Points, bool) {
	return Points(l.value), l.unit == unitPoints
}

// Percent returns l's value in percent, and whether l is a percentage.
func (l Length) Percent() (float32, bool) {
	return l.value, l.unit == unitPercent
}

// Resolve returns l in points against base, or Auto. A percentage of an
// unknown base is Auto.
func (l Length) Resolve(base Points) Points {
	switch l.unit {
	case unitPoints:
		return Points(l.value)
	case unitPercent:
		if base.IsAuto() {
			return Auto
		}
		return base * Points(l.value) / 100
	}
	return Auto
}
