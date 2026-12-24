package driver

import "github.com/nsgo-dev/nsgo/internal/geometry"

// The value types, colors and their math live in internal/geometry, which imports nothing of NSGo's but color math, so the public geometry package can name them without linking the runtime (#5190). The driver names them here for the protocol, core and the backends.

type (
	// Points is a length in platform-independent points (iOS points, Android dp, CSS pixels at a zoom of 1).
	Points = geometry.Points
	// Point is a position in points.
	Point = geometry.Point
	// Size is a width and a height in points.
	Size = geometry.Size
	// Bounds is a rectangle: its origin relative to the parent's and its size.
	Bounds = geometry.Bounds
	// Color is an sRGB color packed as 0xRRGGBBAA in its low 32 bits, or a semantic or deferred color expression packed in its high 32 bits, resolved by core before reaching platform backends.
	Color = geometry.Color
	// ColorSpace is where a gradient's colors mix between stops.
	ColorSpace = geometry.ColorSpace
	// ColorLookup resolves semantic palette roles against an active Palette.
	ColorLookup = geometry.ColorLookup
)

// Auto marks a length the layout computes, such as a text engine's unbounded width. Styles use [Length] instead.
var Auto = geometry.Auto

// Transparent is a color that draws nothing but, unlike 0, is set.
const Transparent = geometry.Transparent

const (
	ColorSpaceOklab      = geometry.ColorSpaceOklab
	ColorSpaceSRGB       = geometry.ColorSpaceSRGB
	ColorSpaceLinearSRGB = geometry.ColorSpaceLinearSRGB
	ColorSpaceOklch      = geometry.ColorSpaceOklch

	// blendChannels mixes colors channel by channel, unpremultiplied, as platforms blend gradient stops.
	blendChannels = geometry.BlendChannels
)

// Built-in Palette role IDs (1..17) used internally for fast integer lookup without exposing a separate ColorRole type in the public API.
const (
	PaletteRoleBackground     = geometry.PaletteRoleBackground
	PaletteRoleSurface        = geometry.PaletteRoleSurface
	PaletteRoleSurfaceHover   = geometry.PaletteRoleSurfaceHover
	PaletteRoleSurfacePressed = geometry.PaletteRoleSurfacePressed
	PaletteRoleBorder         = geometry.PaletteRoleBorder
	PaletteRoleText           = geometry.PaletteRoleText
	PaletteRoleTextMuted      = geometry.PaletteRoleTextMuted
	PaletteRoleAccent         = geometry.PaletteRoleAccent
	PaletteRoleAccentHover    = geometry.PaletteRoleAccentHover
	PaletteRoleAccentPressed  = geometry.PaletteRoleAccentPressed
	PaletteRoleAccentText     = geometry.PaletteRoleAccentText
	PaletteRoleDanger         = geometry.PaletteRoleDanger
	PaletteRoleWarning        = geometry.PaletteRoleWarning
	PaletteRoleSuccess        = geometry.PaletteRoleSuccess
	PaletteRoleSelection      = geometry.PaletteRoleSelection
	PaletteRoleFocus          = geometry.PaletteRoleFocus
	PaletteRoleScrollbar      = geometry.PaletteRoleScrollbar
)

// CurrentColor is the CSS currentColor expression: the text color the view has (its own, else inherited, else its subtree's Palette.Text).
var CurrentColor = geometry.CurrentColor

// Built-in semantic theme colors resolved against the active Palette.
var (
	ColorBackground     = geometry.ColorBackground
	ColorSurface        = geometry.ColorSurface
	ColorSurfaceHover   = geometry.ColorSurfaceHover
	ColorSurfacePressed = geometry.ColorSurfacePressed
	ColorBorder         = geometry.ColorBorder
	ColorText           = geometry.ColorText
	ColorTextMuted      = geometry.ColorTextMuted
	ColorAccent         = geometry.ColorAccent
	ColorAccentHover    = geometry.ColorAccentHover
	ColorAccentPressed  = geometry.ColorAccentPressed
	ColorAccentText     = geometry.ColorAccentText
	ColorDanger         = geometry.ColorDanger
	ColorWarning        = geometry.ColorWarning
	ColorSuccess        = geometry.ColorSuccess
	ColorSelection      = geometry.ColorSelection
	ColorFocus          = geometry.ColorFocus
	ColorScrollbar      = geometry.ColorScrollbar
)

// RGB returns an opaque color from 0xRRGGBB.
func RGB(hex uint32) Color { return geometry.RGB(hex) }

// RGBA returns a color from 0xRRGGBB and an alpha from 0 to 1.
func RGBA(hex uint32, alpha float32) Color { return geometry.RGBA(hex, alpha) }

// ParseColor reads a CSS color: hex, rgb(), rgba(), hsl(), hsla(), oklab(), oklch(), color-mix(), a color name, transparent or currentColor.
func ParseColor(s string) (Color, error) { return geometry.ParseColor(s) }

// PaletteRoleByName returns the built-in palette role ID for a lower-camel-case role name, or 0 when name is not one of the 17 built-in roles.
func PaletteRoleByName(name string) uint8 { return geometry.PaletteRoleByName(name) }

// PaletteRoleNames returns the canonical lower-camel-case names of the 17 built-in palette roles.
func PaletteRoleNames() []string { return geometry.PaletteRoleNames() }

// ThemeColor returns a semantic Color that resolves name against the active Palette: a built-in role in camelCase or kebab-case, or a custom Palette.Colors entry.
func ThemeColor(name string) Color { return geometry.ThemeColor(name) }

// ColorWithAlpha returns c with its alpha channel set to a (0 to 1), deferred until c resolves when c is a semantic or currentColor expression.
func ColorWithAlpha(c Color, a float32) Color { return geometry.ColorWithAlpha(c, a) }

// ColorUsesPalette reports whether c carries a deferred expression that depends on the active theme Palette.
func ColorUsesPalette(c Color) bool { return geometry.ColorUsesPalette(c) }

// ColorUsesCurrent reports whether c carries a deferred expression that depends on the text color, currentColor.
func ColorUsesCurrent(c Color) bool { return geometry.ColorUsesCurrent(c) }

// ResolveColor evaluates c against text color current and palette lookup pal and returns the literal 32-bit RGBA Color. Concrete colors are returned unchanged.
func ResolveColor(c, current Color, pal ColorLookup) Color {
	return geometry.ResolveColor(c, current, pal)
}

// MixColors returns the color t of the way from a to b, mixed in space with premultiplied alpha, as CSS's gradients and color-mix() mix. When either operand is a deferred color, the mix is deferred until resolution.
func MixColors(a, b Color, t float32, space ColorSpace) Color {
	return geometry.MixColors(a, b, t, space)
}

func parseSVGColor(v string) (Color, bool, error) { return geometry.ParseSVGColor(v) }

func packColor(ch [4]float64) Color { return geometry.PackColor(ch) }
