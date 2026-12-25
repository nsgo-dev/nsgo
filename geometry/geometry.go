// Package geometry names NSGo's value types, points, sizes, rectangles and colors, for code that runs without the UI: dedicated servers, simulations, asset tools and the data they share with an app. It links none of NSGo's runtime, only the standard library and NSGo's internal color math.
//
// Its types are core's, not copies: core.Color, core.Point, core.Size, core.Bounds and core.Points are aliases of the same types, so a value passes between this package and core without conversion. Apps that already import core keep using its names.
package geometry

import "github.com/nsgo-dev/nsgo/internal/geometry"

type (
	// Points is a length in platform-independent points (iOS points, Android dp, CSS pixels at a zoom of 1).
	Points = geometry.Points
	// Point is a position in points.
	Point = geometry.Point
	// Size is a width and a height in points.
	Size = geometry.Size
	// Bounds is a rectangle: its origin relative to the parent's and its size.
	Bounds = geometry.Bounds
	// Color is an sRGB color packed as 0xRRGGBBAA, or a theme color or currentColor expression that core resolves. Its zero value is unset.
	Color = geometry.Color
)

// Auto marks a length the layout computes.
var Auto = geometry.Auto

// Transparent is a color that draws nothing but, unlike 0, is set.
const Transparent = geometry.Transparent

// RGB returns an opaque color from 0xRRGGBB.
func RGB(hex uint32) Color { return geometry.RGB(hex) }

// RGBA returns a color from 0xRRGGBB and an alpha from 0 to 1.
func RGBA(hex uint32, alpha float32) Color { return geometry.RGBA(hex, alpha) }
