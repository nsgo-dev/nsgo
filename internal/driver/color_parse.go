package driver

import (
	"fmt"
	"hash/maphash"
	"maps"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// parseSVGColor reads a hex color, rgb(), rgba(), hsl(), hsla(), oklab(),
// oklch(), a concrete color-mix(), a CSS color name or transparent. A
// malformed hex color is an error; anything else it does not read reports
// ok false.
func parseSVGColor(v string) (c Color, ok bool, err error) {
	cv, ok, err := parseColorValue(v, false)
	if err != nil || !ok || cv.IsDeferred() {
		return 0, false, err
	}
	return cv.Color, true, nil
}

func parseColorValue(v string, allowCurrent bool) (cv ColorValue, ok bool, err error) {
	v = strings.TrimSpace(v)
	if allowCurrent && strings.EqualFold(v, "currentColor") {
		return ColorValue{Deferred: CurrentColor}, true, nil
	}
	if strings.HasPrefix(v, "#") {
		c, err := parseSVGHex(v[1:])
		return ColorValue{Color: c}, err == nil, err
	}
	lower := strings.ToLower(v)
	if open := strings.IndexByte(lower, '('); open > 0 && strings.HasSuffix(lower, ")") && strings.TrimSpace(lower[:open]) == "color-mix" {
		return cssColorMix(lower[open+1:len(lower)-1], allowCurrent)
	}
	if open := strings.IndexByte(lower, '('); open > 0 && strings.HasSuffix(lower, ")") {
		args := strings.FieldsFunc(lower[open+1:len(lower)-1], func(r rune) bool {
			return r == ',' || r == '/' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
		})
		var c Color
		switch strings.TrimSpace(lower[:open]) {
		case "rgb", "rgba":
			c, ok, err = cssRGB(args)
		case "hsl", "hsla":
			c, ok, err = cssHSL(args)
		case "oklab":
			c, ok, err = cssOklab(args, ColorSpaceOklab)
		case "oklch":
			c, ok, err = cssOklab(args, ColorSpaceOklch)
		default:
			return ColorValue{}, false, nil
		}
		return ColorValue{Color: c}, ok, err
	}
	if lower == "transparent" {
		return ColorValue{}, true, nil
	}
	if i := strings.Index(cssColorNames, " "+lower+":"); i >= 0 {
		hex := cssColorNames[i+len(lower)+2:]
		n, err := strconv.ParseUint(hex[:6], 16, 32)
		if err == nil {
			return ColorValue{Color: RGB(uint32(n))}, true, nil
		}
	}
	return ColorValue{}, false, nil
}

func parseSVGHex(h string) (Color, error) {
	var r, g, b, a uint32
	a = 0xff
	switch len(h) {
	case 3, 4:
		v, err := strconv.ParseUint(h, 16, 16)
		if err != nil {
			return 0, err
		}
		n := func(shift uint) uint32 { return uint32(v>>shift&0xf) * 0x11 }
		r, g, b = n(8), n(4), n(0)
		if len(h) == 4 {
			r, g, b = n(12), n(8), n(4)
			a = n(0)
		}
	case 6, 8:
		v, err := strconv.ParseUint(h, 16, 64)
		if err != nil {
			return 0, err
		}
		if len(h) == 8 {
			r, g, b, a = uint32(v>>24&0xff), uint32(v>>16&0xff), uint32(v>>8&0xff), uint32(v&0xff)
		} else {
			v <<= 8
			r, g, b = uint32(v>>24&0xff), uint32(v>>16&0xff), uint32(v>>8&0xff)
		}
	default:
		return 0, fmt.Errorf("bad color %q", h)
	}
	return Color(r<<24 | g<<16 | b<<8 | a), nil
}

// cssChannel reads a channel: a number up to scale, or a percentage.
func cssChannel(v string, scale float64) (float64, bool) {
	pct := strings.HasSuffix(v, "%")
	if pct {
		v = v[:len(v)-1]
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	if pct {
		n = n / 100 * scale
	}
	return min(max(n/scale, 0), 1), true
}

// cssAlpha reads the optional alpha argument at args[i].
func cssAlpha(args []string, i int) (float64, bool) {
	if len(args) <= i {
		return 1, true
	}
	return cssChannel(args[i], 1)
}

func cssRGB(args []string) (Color, bool, error) {
	if len(args) < 3 || len(args) > 4 {
		return 0, false, nil
	}
	var ch [4]float64
	for i := range 3 {
		n, ok := cssChannel(args[i], 255)
		if !ok {
			return 0, false, nil
		}
		ch[i] = n
	}
	a, ok := cssAlpha(args, 3)
	if !ok {
		return 0, false, nil
	}
	ch[3] = a
	return packColor(ch), true, nil
}

func cssHSL(args []string) (Color, bool, error) {
	if len(args) < 3 || len(args) > 4 {
		return 0, false, nil
	}
	hue := args[0]
	turns := 1.0 / 360
	for _, u := range []struct {
		suffix string
		turns  float64
	}{{"deg", 1.0 / 360}, {"grad", 1.0 / 400}, {"rad", 1 / (2 * math.Pi)}, {"turn", 1}} {
		if strings.HasSuffix(hue, u.suffix) {
			hue, turns = hue[:len(hue)-len(u.suffix)], u.turns
			break
		}
	}
	h, err := strconv.ParseFloat(hue, 64)
	if err != nil || h != h || math.IsInf(h, 0) {
		return 0, false, nil
	}
	h *= turns
	h -= math.Floor(h)
	s, ok1 := cssChannel(args[1], 100)
	l, ok2 := cssChannel(args[2], 100)
	a, ok3 := cssAlpha(args, 3)
	if !ok1 || !ok2 || !ok3 {
		return 0, false, nil
	}
	f := func(n float64) float64 {
		k := math.Mod(n+h*12, 12)
		return l - s*min(l, 1-l)*max(-1, min(k-3, 9-k, 1))
	}
	return packColor([4]float64{f(0), f(8), f(4), a}), true, nil
}

func packColor(ch [4]float64) Color {
	var c uint32
	for _, v := range ch {
		c = c<<8 | uint32(min(max(v, 0), 1)*255+0.5)
	}
	return Color(c)
}

// cssColorNames are CSS's named colors, each as " name:rrggbb".
const cssColorNames = " aliceblue:f0f8ff antiquewhite:faebd7 aqua:00ffff aquamarine:7fffd4" +
	" azure:f0ffff beige:f5f5dc bisque:ffe4c4 black:000000 blanchedalmond:ffebcd blue:0000ff" +
	" blueviolet:8a2be2 brown:a52a2a burlywood:deb887 cadetblue:5f9ea0 chartreuse:7fff00" +
	" chocolate:d2691e coral:ff7f50 cornflowerblue:6495ed cornsilk:fff8dc crimson:dc143c" +
	" cyan:00ffff darkblue:00008b darkcyan:008b8b darkgoldenrod:b8860b darkgray:a9a9a9" +
	" darkgreen:006400 darkgrey:a9a9a9 darkkhaki:bdb76b darkmagenta:8b008b darkolivegreen:556b2f" +
	" darkorange:ff8c00 darkorchid:9932cc darkred:8b0000 darksalmon:e9967a darkseagreen:8fbc8f" +
	" darkslateblue:483d8b darkslategray:2f4f4f darkslategrey:2f4f4f darkturquoise:00ced1" +
	" darkviolet:9400d3 deeppink:ff1493 deepskyblue:00bfff dimgray:696969 dimgrey:696969" +
	" dodgerblue:1e90ff firebrick:b22222 floralwhite:fffaf0 forestgreen:228b22 fuchsia:ff00ff" +
	" gainsboro:dcdcdc ghostwhite:f8f8ff gold:ffd700 goldenrod:daa520 gray:808080 green:008000" +
	" greenyellow:adff2f grey:808080 honeydew:f0fff0 hotpink:ff69b4 indianred:cd5c5c" +
	" indigo:4b0082 ivory:fffff0 khaki:f0e68c lavender:e6e6fa lavenderblush:fff0f5" +
	" lawngreen:7cfc00 lemonchiffon:fffacd lightblue:add8e6 lightcoral:f08080 lightcyan:e0ffff" +
	" lightgoldenrodyellow:fafad2 lightgray:d3d3d3 lightgreen:90ee90 lightgrey:d3d3d3" +
	" lightpink:ffb6c1 lightsalmon:ffa07a lightseagreen:20b2aa lightskyblue:87cefa" +
	" lightslategray:778899 lightslategrey:778899 lightsteelblue:b0c4de lightyellow:ffffe0" +
	" lime:00ff00 limegreen:32cd32 linen:faf0e6 magenta:ff00ff maroon:800000" +
	" mediumaquamarine:66cdaa mediumblue:0000cd mediumorchid:ba55d3 mediumpurple:9370db" +
	" mediumseagreen:3cb371 mediumslateblue:7b68ee mediumspringgreen:00fa9a" +
	" mediumturquoise:48d1cc mediumvioletred:c71585 midnightblue:191970 mintcream:f5fffa" +
	" mistyrose:ffe4e1 moccasin:ffe4b5 navajowhite:ffdead navy:000080 oldlace:fdf5e6" +
	" olive:808000 olivedrab:6b8e23 orange:ffa500 orangered:ff4500 orchid:da70d6" +
	" palegoldenrod:eee8aa palegreen:98fb98 paleturquoise:afeeee palevioletred:db7093" +
	" papayawhip:ffefd5 peachpuff:ffdab9 peru:cd853f pink:ffc0cb plum:dda0dd powderblue:b0e0e6" +
	" purple:800080 rebeccapurple:663399 red:ff0000 rosybrown:bc8f8f royalblue:4169e1" +
	" saddlebrown:8b4513 salmon:fa8072 sandybrown:f4a460 seagreen:2e8b57 seashell:fff5ee" +
	" sienna:a0522d silver:c0c0c0 skyblue:87ceeb slateblue:6a5acd slategray:708090" +
	" slategrey:708090 snow:fffafa springgreen:00ff7f steelblue:4682b4 tan:d2b48c teal:008080" +
	" thistle:d8bfd8 tomato:ff6347 turquoise:40e0d0 violet:ee82ee wheat:f5deb3 white:ffffff" +
	" whitesmoke:f5f5f5 yellow:ffff00 yellowgreen:9acd32"

// ParseColor reads a concrete CSS color into a literal 32-bit RGBA Color:
// hex, rgb(), rgba(), hsl(), hsla(), oklab(), oklch(), a concrete
// color-mix(), a CSS color name or transparent. Colors that depend on
// currentColor return an error; use ParseColorValue to read them as a
// DeferredColor.
func ParseColor(s string) (Color, error) {
	cv, ok, err := parseColorValue(s, true)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fmt.Errorf("driver: %q is no CSS color", s)
	}
	if cv.IsDeferred() {
		return 0, fmt.Errorf("driver: %q depends on currentColor", s)
	}
	return cv.Color, nil
}

// ParseColorValue reads a CSS color, returning either a literal 32-bit
// RGBA Color or a self-contained DeferredColor for currentColor and
// color-mix() expressions referencing currentColor.
func ParseColorValue(s string) (ColorValue, error) {
	cv, ok, err := parseColorValue(s, true)
	if err != nil {
		return ColorValue{}, err
	}
	if !ok {
		return ColorValue{}, fmt.Errorf("driver: %q is no CSS color", s)
	}
	return cv, nil
}

// cssOklab reads oklab(L a b [/ alpha]) or oklch(L C H [/ alpha]): L a
// number from 0 to 1 or a percentage, a and b or C numbers (a percentage
// of 0.4), H an angle (deg, rad, grad, turn), bare number, or none.
func cssOklab(args []string, space ColorSpace) (Color, bool, error) {
	if len(args) != 3 && len(args) != 4 {
		return 0, false, nil
	}
	parseComponent := func(raw string, pctScale float64) (float64, bool) {
		if raw == "none" {
			return 0, true
		}
		num, pct := strings.CutSuffix(raw, "%")
		n, err := strconv.ParseFloat(num, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false
		}
		if pct {
			n = n / 100 * pctScale
		}
		return n, !math.IsInf(n, 0) && !math.IsNaN(n)
	}
	parseHue := func(raw string) (float64, bool) {
		if raw == "none" {
			return 0, true
		}
		scale := 1.0
		num := raw
		for _, u := range []struct {
			suffix string
			scale  float64
		}{{"deg", 1}, {"grad", 0.9}, {"rad", 180 / math.Pi}, {"turn", 360}} {
			if cut, ok := strings.CutSuffix(raw, u.suffix); ok {
				num, scale = cut, u.scale
				break
			}
		}
		n, err := strconv.ParseFloat(num, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false
		}
		deg := n * scale
		return deg, !math.IsInf(deg, 0) && !math.IsNaN(deg)
	}
	var v [3]float64
	l, ok := parseComponent(args[0], 1)
	if !ok {
		return 0, false, nil
	}
	v[0] = l
	c, ok := parseComponent(args[1], 0.4)
	if !ok {
		return 0, false, nil
	}
	v[1] = c
	if space == ColorSpaceOklch {
		h, ok := parseHue(args[2])
		if !ok {
			return 0, false, nil
		}
		v[2] = h
	} else {
		b, ok := parseComponent(args[2], 0.4)
		if !ok {
			return 0, false, nil
		}
		v[2] = b
	}
	alpha := 1.0
	if len(args) == 4 {
		a, ok := cssChannel(args[3], 1)
		if !ok {
			return 0, false, nil
		}
		alpha = a
	}
	r, g, b := fromSpace(v, space)
	clamp := func(x float64) float64 { return math.Min(math.Max(x, 0), 1) }
	return packColor([4]float64{clamp(r), clamp(g), clamp(b), clamp(alpha)}), true, nil
}

// cssColorMix reads color-mix()'s arguments: "in <space>, <color> [p%],
// <color> [p%]", as CSS Color 5 mixes them.
func cssColorMix(args string, allowCurrent bool) (ColorValue, bool, error) {
	var parts []string
	depth, start := 0, 0
	for i, c := range args {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(args[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(args[start:]))
	if len(parts) != 3 || !strings.HasPrefix(parts[0], "in ") {
		return ColorValue{}, false, nil
	}
	method := strings.Fields(parts[0])
	if len(method) < 2 {
		return ColorValue{}, false, nil
	}
	space := map[string]ColorSpace{"srgb": ColorSpaceSRGB, "srgb-linear": ColorSpaceLinearSRGB,
		"oklab": ColorSpaceOklab, "oklch": ColorSpaceOklch, "xyz": ColorSpaceLinearSRGB,
		"xyz-d65": ColorSpaceLinearSRGB, "hsl": ColorSpaceSRGB, "hwb": ColorSpaceSRGB, "lab": ColorSpaceOklab,
		"lch": ColorSpaceOklch}
	sp, ok := space[method[1]]
	if !ok {
		return ColorValue{}, false, nil
	}
	read := func(p string) (ColorValue, float64, bool, bool) {
		pct, has := 0.0, false
		if i := strings.LastIndexByte(p, ' '); i > 0 && strings.HasSuffix(p, "%") && !strings.HasSuffix(p, ")") {
			n, err := strconv.ParseFloat(strings.TrimSuffix(p[i+1:], "%"), 64)
			if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 100 {
				return ColorValue{}, 0, false, false
			}
			pct, has, p = n/100, true, strings.TrimSpace(p[:i])
		}
		cv, ok, err := parseColorValue(p, allowCurrent)
		if err != nil || !ok {
			return ColorValue{}, 0, false, false
		}
		return cv, pct, has, true
	}
	c1, p1, has1, ok1 := read(parts[1])
	c2, p2, has2, ok2 := read(parts[2])
	if !ok1 || !ok2 {
		return ColorValue{}, false, nil
	}
	switch {
	case !has1 && !has2:
		p1, p2 = 0.5, 0.5
	case !has2:
		p2 = 1 - p1
	case !has1:
		p1 = 1 - p2
	}
	sum := p1 + p2
	if sum <= 0 {
		return ColorValue{}, false, nil
	}
	t := canonicalFloat32(float32(p2 / sum))
	scale := canonicalFloat32(float32(min(sum, 1)))
	if c1.IsDeferred() || c2.IsDeferred() {
		return ColorValue{Deferred: makeDeferredColor(deferredColor{
			kind:        deferredMix,
			a:           c1,
			b:           c2,
			t:           t,
			scale:       scale,
			space:       sp,
			usesPalette: c1.Deferred.UsesPalette() || c2.Deferred.UsesPalette(),
		})}, true, nil
	}
	return ColorValue{Color: mixScaled(c1.Color, c2.Color, t, scale, sp)}, true, nil
}

func canonicalFloat32(v float32) float32 {
	if v == 0 {
		return 0
	}
	return v
}

// Built-in Palette role IDs (1..17) used internally for fast integer lookup
// without exposing a separate ColorRole type in the public API.
const (
	PaletteRoleBackground uint8 = iota + 1
	PaletteRoleSurface
	PaletteRoleSurfaceHover
	PaletteRoleSurfacePressed
	PaletteRoleBorder
	PaletteRoleText
	PaletteRoleTextMuted
	PaletteRoleAccent
	PaletteRoleAccentHover
	PaletteRoleAccentPressed
	PaletteRoleAccentText
	PaletteRoleDanger
	PaletteRoleWarning
	PaletteRoleSuccess
	PaletteRoleSelection
	PaletteRoleFocus
	PaletteRoleScrollbar
)

type paletteRoleSpec struct {
	role  uint8
	camel string
	kebab string
}

// paletteRoles is the single canonical table of NSGo's 17 built-in palette roles.
var paletteRoles = [...]paletteRoleSpec{
	{PaletteRoleBackground, "background", ""},
	{PaletteRoleSurface, "surface", ""},
	{PaletteRoleSurfaceHover, "surfaceHover", "surface-hover"},
	{PaletteRoleSurfacePressed, "surfacePressed", "surface-pressed"},
	{PaletteRoleBorder, "border", ""},
	{PaletteRoleText, "text", ""},
	{PaletteRoleTextMuted, "textMuted", "text-muted"},
	{PaletteRoleAccent, "accent", ""},
	{PaletteRoleAccentHover, "accentHover", "accent-hover"},
	{PaletteRoleAccentPressed, "accentPressed", "accent-pressed"},
	{PaletteRoleAccentText, "accentText", "accent-text"},
	{PaletteRoleDanger, "danger", ""},
	{PaletteRoleWarning, "warning", ""},
	{PaletteRoleSuccess, "success", ""},
	{PaletteRoleSelection, "selection", ""},
	{PaletteRoleFocus, "focus", ""},
	{PaletteRoleScrollbar, "scrollbar", ""},
}

var (
	paletteRoleByCamel map[string]uint8
	paletteRoleByAny   map[string]uint8
)

const (
	deferredCurrentID uint32 = 1
	deferredRoleBase  uint32 = 2
	deferredRoleCount uint32 = uint32(PaletteRoleScrollbar - PaletteRoleBackground + 1)

	deferredBaseMask  uint32 = 0xffff
	deferredFadeShift        = 16
	deferredFadeMax   uint32 = 0xffff
	deferredMaxBaseID uint32 = 0xfffe

	deferredPageShift = 8
	deferredPageSize  = 1 << deferredPageShift
	deferredPageCount = (int(deferredBaseMask) + 1) / deferredPageSize
)

// Built-in semantic theme colors resolved against the active Palette.
var (
	ColorBackground     = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleBackground-PaletteRoleBackground)}
	ColorSurface        = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleSurface-PaletteRoleBackground)}
	ColorSurfaceHover   = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleSurfaceHover-PaletteRoleBackground)}
	ColorSurfacePressed = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleSurfacePressed-PaletteRoleBackground)}
	ColorBorder         = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleBorder-PaletteRoleBackground)}
	ColorText           = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleText-PaletteRoleBackground)}
	ColorTextMuted      = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleTextMuted-PaletteRoleBackground)}
	ColorAccent         = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleAccent-PaletteRoleBackground)}
	ColorAccentHover    = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleAccentHover-PaletteRoleBackground)}
	ColorAccentPressed  = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleAccentPressed-PaletteRoleBackground)}
	ColorAccentText     = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleAccentText-PaletteRoleBackground)}
	ColorDanger         = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleDanger-PaletteRoleBackground)}
	ColorWarning        = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleWarning-PaletteRoleBackground)}
	ColorSuccess        = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleSuccess-PaletteRoleBackground)}
	ColorSelection      = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleSelection-PaletteRoleBackground)}
	ColorFocus          = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleFocus-PaletteRoleBackground)}
	ColorScrollbar      = DeferredColor{id: deferredRoleBase + uint32(PaletteRoleScrollbar-PaletteRoleBackground)}
)

var (
	deferredMu       sync.Mutex
	deferredMap      = map[deferredColor]uint32{}
	deferredSnapSize int
	deferredMisses   int
	deferredReadMap  atomic.Pointer[map[deferredColor]uint32]
	deferredPages    [deferredPageCount]atomic.Pointer[[deferredPageSize]deferredColor]
	deferredLen      atomic.Uint32
)

func init() {
	paletteRoleByCamel = make(map[string]uint8, len(paletteRoles))
	paletteRoleByAny = make(map[string]uint8, len(paletteRoles)*2)
	for _, r := range paletteRoles {
		paletteRoleByCamel[r.camel] = r.role
		paletteRoleByAny[r.camel] = r.role
		if r.kebab != "" {
			paletteRoleByAny[r.kebab] = r.role
		}
	}

	page0 := new([deferredPageSize]deferredColor)
	page0[deferredCurrentID] = deferredColor{kind: deferredCurrent}
	deferredMap[page0[deferredCurrentID]] = deferredCurrentID
	for _, r := range paletteRoles {
		id := deferredRoleBase + uint32(r.role-PaletteRoleBackground)
		e := deferredColor{kind: deferredRole, role: r.role, usesPalette: true}
		page0[id] = e
		deferredMap[e] = id
	}
	deferredPages[0].Store(page0)
	deferredLen.Store(deferredRoleBase + deferredRoleCount)
	snap := maps.Clone(deferredMap)
	deferredSnapSize = len(snap)
	deferredReadMap.Store(&snap)
}

// PaletteRoleByName returns the built-in palette role ID for a lower-camel-case
// role name, or 0 when name is not one of the 17 built-in roles.
func PaletteRoleByName(name string) uint8 {
	return paletteRoleByCamel[name]
}

// PaletteRoleNames returns the canonical lower-camel-case names of the 17
// built-in palette roles.
func PaletteRoleNames() []string {
	names := make([]string, len(paletteRoles))
	for i, r := range paletteRoles {
		names[i] = r.camel
	}
	return names
}

// DeferredColorTableLen returns the number of interned base DeferredColor
// entries (for tests verifying bounded interning).
func DeferredColorTableLen() int {
	return int(deferredLen.Load())
}

func makeDeferredColor(e deferredColor) DeferredColor {
	if m := deferredReadMap.Load(); m != nil {
		if id, ok := (*m)[e]; ok {
			return DeferredColor{id: id}
		}
	}
	deferredMu.Lock()
	defer deferredMu.Unlock()
	if id, ok := deferredMap[e]; ok {
		deferredMisses++
		if deferredMisses >= len(deferredMap) {
			snap := maps.Clone(deferredMap)
			deferredSnapSize = len(snap)
			deferredMisses = 0
			deferredReadMap.Store(&snap)
		}
		return DeferredColor{id: id}
	}
	id := deferredLen.Load()
	if id > deferredMaxBaseID {
		return DeferredColor{}
	}
	pageIdx := id >> deferredPageShift
	page := deferredPages[pageIdx].Load()
	if page == nil {
		page = new([deferredPageSize]deferredColor)
		deferredPages[pageIdx].Store(page)
	}
	page[id&(deferredPageSize-1)] = e
	deferredLen.Store(id + 1)
	deferredMap[e] = id
	if len(deferredMap) <= 64 || len(deferredMap) >= deferredSnapSize*2 {
		snap := maps.Clone(deferredMap)
		deferredSnapSize = len(snap)
		deferredMisses = 0
		deferredReadMap.Store(&snap)
	}
	return DeferredColor{id: id}
}

func (d DeferredColor) value() deferredColor {
	base := d.id & deferredBaseMask
	if base == 0 || base >= deferredLen.Load() {
		return deferredColor{}
	}
	page := deferredPages[base>>deferredPageShift].Load()
	return page[base&(deferredPageSize-1)]
}

// ThemeColor returns a semantic DeferredColor that resolves name against the
// active Palette: built-in palette roles (camelCase or kebab-case, such as
// "surface", "textMuted", or "text-muted") resolve via a fast integer switch,
// and custom Palette.Colors entries (such as ui's "inset" or shadcn tokens
// like "card", "muted-foreground", "destructive") resolve by name.
func ThemeColor(name string) DeferredColor {
	if name == "" {
		return DeferredColor{}
	}
	if r := paletteRoleByAny[name]; r != 0 {
		return DeferredColor{id: deferredRoleBase + uint32(r-PaletteRoleBackground)}
	}
	return makeDeferredColor(deferredColor{
		kind:        deferredRole,
		name:        name,
		usesPalette: true,
	})
}

// ColorSource is a color value accepted by fluent style helpers: either a
// literal 32-bit RGBA Color or a semantic/CSS DeferredColor.
type ColorSource interface {
	colorValue() ColorValue
}

func (c Color) colorValue() ColorValue         { return ColorValue{Color: c} }
func (d DeferredColor) colorValue() ColorValue { return ColorValue{Deferred: d} }

// ColorSourceValue converts a ColorSource to its ColorValue representation.
func ColorSourceValue(s ColorSource) ColorValue {
	if s == nil {
		return ColorValue{}
	}
	return s.colorValue()
}

// DeferredColorID returns d's packed handle ID (0 when unset). Unfaded base
// handles occupy the low 16 bits (with invFade == 0 in the high 16 bits).
func DeferredColorID(d DeferredColor) uint32 { return d.id }

// ColorLookup resolves semantic palette roles against an active Palette.
type ColorLookup interface {
	LookupColorRole(role uint8, name string) Color
}

// DeferredColor is an immutable, self-contained color expression whose RGBA
// value is resolved when a view commits: CSS currentColor, a semantic theme
// color (core.Color*, ui.Color*, or core.ThemeColor), an alpha-scaled form
// (such as .Faded(0.5) or Tailwind's bg-current/50), or a color-mix() tree.
// Its zero value is unset. Equal expressions compare equal with == as well as Equal.
//
// The low 16 bits identify the base expression (0 = unset, 1 = CurrentColor,
// 2..18 = the 17 built-in palette roles, 19..0xfffe = interned named roles and
// color-mix() trees). The high 16 bits encode invFade (0 = unfaded 1.0,
// 0xffff = 0.0, 1..0xfffe = fixed-point scale (65535-invFade)/65535), so
// .Faded(alpha) / .WithAlpha(alpha) composes lock-free with zero intern growth.
type DeferredColor struct {
	id uint32
}

type deferredColorKind uint8

const (
	deferredCurrent deferredColorKind = iota + 1
	deferredRole
	deferredMix
)

type deferredColor struct {
	kind        deferredColorKind
	role        uint8
	usesPalette bool
	name        string
	a, b        ColorValue
	t           float32
	scale       float32
	space       ColorSpace
}

// ColorValue is either a literal 32-bit RGBA Color or a DeferredColor
// resolved against the view's text color or active Palette. Its zero value is unset.
type ColorValue struct {
	Color    Color
	Deferred DeferredColor
}

// CurrentColor is the CSS currentColor expression: the text color the view
// has (its own, else inherited, else its subtree's Palette.Text). It is
// carried separately from literal 32-bit RGBA Color values.
var CurrentColor = DeferredColor{id: deferredCurrentID}

// IsSet reports whether d carries a deferred color expression.
func (d DeferredColor) IsSet() bool { return d.id&deferredBaseMask != 0 }

// IsCurrentColor reports whether d is plain CSS currentColor without alpha
// scaling or color-mix().
func (d DeferredColor) IsCurrentColor() bool {
	return d.id == deferredCurrentID
}

// UsesPalette reports whether d depends on the active theme Palette.
func (d DeferredColor) UsesPalette() bool {
	base := d.id & deferredBaseMask
	if base >= deferredRoleBase && base < deferredRoleBase+deferredRoleCount {
		return true
	}
	return base > deferredCurrentID && d.value().usesPalette
}

// Faded returns d with its resolved alpha multiplied by alpha (0 to 1).
func (d DeferredColor) Faded(alpha float32) DeferredColor { return d.WithAlpha(alpha) }

// WithAlpha returns d with its resolved alpha multiplied by alpha (0 to 1).
func (d DeferredColor) WithAlpha(alpha float32) DeferredColor {
	base := d.id & deferredBaseMask
	if base == 0 || alpha >= 1 {
		return d
	}
	if alpha <= 0 || alpha != alpha {
		return DeferredColor{id: base | (deferredFadeMax << deferredFadeShift)}
	}
	curInv := d.id >> deferredFadeShift
	curScale := float64(deferredFadeMax-curInv) / float64(deferredFadeMax)
	combined := curScale * float64(alpha)
	if combined <= 0 {
		return DeferredColor{id: base | (deferredFadeMax << deferredFadeShift)}
	}
	if combined >= 1 {
		return DeferredColor{id: base}
	}
	scaled := uint32(combined*float64(deferredFadeMax) + 0.5)
	if scaled >= deferredFadeMax {
		return DeferredColor{id: base}
	}
	invFade := deferredFadeMax - scaled
	return DeferredColor{id: base | (invFade << deferredFadeShift)}
}

// Resolve evaluates d against text color current and returns the literal
// 32-bit RGBA Color. Palette roles resolve to 0 without a palette; core
// resolves palette roles via ResolveDeferredColor.
func (d DeferredColor) Resolve(current Color) Color {
	return ResolveDeferredColor(d, current, nil)
}

// ResolveDeferredColor evaluates d against text color current and palette
// lookup pal and returns the literal 32-bit RGBA Color.
func ResolveDeferredColor(d DeferredColor, current Color, pal ColorLookup) Color {
	if !d.IsSet() {
		return 0
	}
	var c Color
	v := d.value()
	switch v.kind {
	case deferredCurrent:
		c = current
	case deferredRole:
		if pal != nil {
			c = pal.LookupColorRole(v.role, v.name)
		}
	case deferredMix:
		a, b := resolveColorValue(v.a, current, pal), resolveColorValue(v.b, current, pal)
		c = mixScaled(a, b, v.t, v.scale, v.space)
	default:
		return 0
	}
	if invFade := d.id >> deferredFadeShift; invFade != 0 {
		if invFade == deferredFadeMax {
			return c &^ 0xff
		}
		return fadeColor(c, float32(deferredFadeMax-invFade)/float32(deferredFadeMax))
	}
	return c
}

func resolveColorValue(v ColorValue, current Color, pal ColorLookup) Color {
	if v.Deferred.IsSet() {
		return ResolveDeferredColor(v.Deferred, current, pal)
	}
	return v.Color
}

// Equal reports whether d and o represent the same deferred color expression.
func (d DeferredColor) Equal(o DeferredColor) bool {
	return d.id == o.id
}

// WriteHash writes a structural hash of d into h.
func (d DeferredColor) WriteHash(h *maphash.Hash) {
	if !d.IsSet() {
		h.WriteByte(0)
		return
	}
	v := d.value()
	h.WriteByte(1)
	maphash.WriteComparable(h, uint16(d.id>>deferredFadeShift))
	maphash.WriteComparable(h, v.kind)
	maphash.WriteComparable(h, v.role)
	h.WriteString(v.name)
	maphash.WriteComparable(h, v.t)
	maphash.WriteComparable(h, v.scale)
	maphash.WriteComparable(h, v.space)
	v.a.WriteHash(h)
	v.b.WriteHash(h)
}

// IsSet reports whether v holds either a deferred color or a non-zero literal color.
func (v ColorValue) IsSet() bool { return v.Deferred.IsSet() || v.Color != 0 }

// IsDeferred reports whether v carries a deferred color expression.
func (v ColorValue) IsDeferred() bool { return v.Deferred.IsSet() }

// Resolve returns v's concrete 32-bit RGBA Color for text color current.
func (v ColorValue) Resolve(current Color) Color {
	if v.Deferred.IsSet() {
		return v.Deferred.Resolve(current)
	}
	return v.Color
}

// Equal reports whether v and o represent the same color value.
func (v ColorValue) Equal(o ColorValue) bool {
	if v.Deferred.IsSet() || o.Deferred.IsSet() {
		return v.Deferred.Equal(o.Deferred)
	}
	return v.Color == o.Color
}

// WriteHash writes a structural hash of v into h.
func (v ColorValue) WriteHash(h *maphash.Hash) {
	if v.Deferred.IsSet() {
		h.WriteByte(2)
		v.Deferred.WriteHash(h)
		return
	}
	h.WriteByte(1)
	maphash.WriteComparable(h, v.Color)
}

func mixScaled(a, b Color, t, scale float32, space ColorSpace) Color {
	c := MixColors(a, b, t, space)
	if scale >= 1 {
		return c
	}
	r, g, bl, al := c.Components()
	return packColor([4]float64{r, g, bl, al * float64(scale)})
}

func fadeColor(c Color, a float32) Color {
	if a >= 1 {
		return c
	}
	if a < 0 {
		a = 0
	}
	alpha := float32(c&0xff) * a
	return c&^0xff | Color(alpha+0.5)
}
