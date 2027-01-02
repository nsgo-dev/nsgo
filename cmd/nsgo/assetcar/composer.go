package assetcar

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The appearances of an Icon Composer icon, as keys give them.
const (
	iconDark     = 1
	iconLight    = 4
	iconLightMac = 8
	iconTinted   = 10
)

// iconCanvas is the size of the square an icon's layers lie on.
const iconCanvas = 1024

// composerIcon is an Icon Composer icon. iOS and macOS 26 light and refract its layers when they draw it, so a catalog holds the layers and what icon.json says of them; older systems show it flat.
type composerIcon struct {
	dir      string
	platform string // its name in icon.json
	doc      specialized
	groups   []composerGroup // from front to back
}

type composerGroup struct {
	specialized
	name   string
	layers []composerLayer // from front to back
}

type composerLayer struct {
	specialized
	image string
}

// specialized is an object of icon.json. A property has one value, or under key-specializations one for each appearance and platform.
type specialized map[string]json.RawMessage

// get decodes key's value into v, and reports whether it is the appearance's own. Without a value v stays as it is. A platform's own value goes before an appearance's.
func (s specialized) get(key, platform, appearance string, v any) (own bool, err error) {
	value := s[key]
	if value == nil && s[key+"-specializations"] != nil {
		var list []struct {
			Appearance string          `json:"appearance"`
			Idiom      string          `json:"idiom"`
			Value      json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(s[key+"-specializations"], &list); err != nil {
			return false, fmt.Errorf("icon.json: %s: %w", key, err)
		}
		best := -1
		for _, e := range list {
			score := 0
			switch e.Idiom {
			case "":
			case "square":
				score = 2
			case platform:
				score = 4
			default:
				continue
			}
			switch e.Appearance {
			case "":
			case appearance:
				score++
			default:
				continue
			}
			if score > best {
				best, value, own = score, e.Value, e.Appearance != ""
			}
		}
	}
	if value == nil || string(value) == "null" {
		return false, nil
	}
	if err := json.Unmarshal(value, v); err != nil {
		return false, fmt.Errorf("icon.json: %s: %w", key, err)
	}
	return own, nil
}

// reader gets several properties of one object, keeping the first error.
type reader struct {
	specialized
	platform, appearance string
	err                  error
}

func (r *reader) get(key string, v any) (own bool) {
	own, err := r.specialized.get(key, r.platform, r.appearance, v)
	r.err = errors.Join(r.err, err)
	return own
}

// readComposerIcon reads the .icon dir, without the groups and layers it hides in every appearance.
func readComposerIcon(dir string, platform Platform) (*composerIcon, error) {
	icon := &composerIcon{dir: dir, platform: "iOS"}
	if platform == MacOS {
		icon.platform = "macOS"
	}
	data, err := os.ReadFile(filepath.Join(dir, "icon.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &icon.doc); err != nil {
		return nil, fmt.Errorf("icon.json: %w", err)
	}
	hidden := func(s specialized) bool {
		all := false
		return s["hidden"] != nil && json.Unmarshal(s["hidden"], &all) == nil && all
	}
	var groups []specialized
	if _, err := icon.doc.get("groups", "", "", &groups); err != nil {
		return nil, err
	}
	for _, g := range groups {
		group := composerGroup{specialized: g, name: "Group"}
		var layers []specialized
		r := reader{specialized: g}
		r.get("name", &group.name)
		r.get("layers", &layers)
		for _, l := range layers {
			layer := composerLayer{specialized: l}
			r := reader{specialized: l, platform: icon.platform, appearance: "light"}
			r.get("image-name", &layer.image)
			if r.err != nil {
				return nil, r.err
			}
			if layer.image == "" || layer.image != filepath.Base(layer.image) {
				return nil, fmt.Errorf("icon.json: a layer's image-name is %q", layer.image)
			}
			if !hidden(l) {
				group.layers = append(group.layers, layer)
			}
		}
		if r.err != nil {
			return nil, r.err
		}
		if len(group.layers) == 0 || hidden(g) {
			continue
		}
		base := group.name
		for n := 2; slices.ContainsFunc(icon.groups, func(o composerGroup) bool { return o.name == group.name }); n++ {
			group.name = fmt.Sprintf("%s %d", base, n)
		}
		icon.groups = append(icon.groups, group)
	}
	return icon, nil
}

// iconColor is a color in one of the spaces icon.json names, as a catalog numbers them.
type iconColor struct {
	space      uint32
	components [4]float64 // a gray uses the first and the last
}

var colorSpaces = map[string]uint32{"srgb": 1, "gray": 2, "display-p3": 3, "extended-srgb": 4, "extended-gray": 6}

func (c iconColor) gray() bool { return c.space == 2 || c.space == 6 }

func (c iconColor) encode() []byte {
	if c.gray() {
		return encodeColor(c.space, c.components[0], c.components[3])
	}
	return encodeColor(c.space, c.components[:]...)
}

func gray(space uint32, v float64) iconColor { return iconColor{space, [4]float64{v, v, v, 1}} }

// UnmarshalText reads a color such as srgb:0.1,0.2,0.3,1.
func (c *iconColor) UnmarshalText(text []byte) error {
	space, list, _ := strings.Cut(string(text), ":")
	c.space = colorSpaces[space]
	if c.space == 0 {
		return fmt.Errorf("only Xcode compiles the color %s", text)
	}
	var v []float64
	for part := range strings.SplitSeq(list, ",") {
		n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("the color %s is not numbers", text)
		}
		v = append(v, n)
	}
	switch {
	case c.gray() && len(v) == 2:
		c.components = [4]float64{v[0], v[0], v[0], v[1]}
	case !c.gray() && len(v) == 4:
		c.components = [4]float64(v)
	default:
		return fmt.Errorf("the color %s has %d components", text, len(v))
	}
	return nil
}

type iconPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// iconFill is what colors a background or a layer.
type iconFill struct {
	named     string // system-light or system-dark
	automatic bool   // a gradient the system makes of the one color
	colors    []iconColor
	from, to  iconPoint
}

var (
	systemLight = &iconFill{named: "system-light", colors: []iconColor{gray(2, 1), gray(2, 0.925)}, from: iconPoint{0.5, 0}, to: iconPoint{0.5, 1}}
	systemDark  = &iconFill{named: "system-dark", colors: []iconColor{gray(2, 0.192), gray(2, 0.078)}, from: iconPoint{0.5, 0}, to: iconPoint{0.5, 1}}
	whiteFill   = &iconFill{colors: []iconColor{gray(6, 1)}}
)

func (f *iconFill) UnmarshalJSON(data []byte) error {
	*f = iconFill{from: iconPoint{0.5, 0}, to: iconPoint{0.5, 1}}
	if data[0] == '"' {
		if err := json.Unmarshal(data, &f.named); err != nil {
			return err
		}
		if !slices.Contains([]string{"none", "automatic", "system-light", "system-dark"}, f.named) {
			return fmt.Errorf("only Xcode compiles the fill %s", f.named)
		}
		return nil
	}
	var v struct {
		Solid       *iconColor  `json:"solid"`
		Automatic   *iconColor  `json:"automatic-gradient"`
		Linear      []iconColor `json:"linear-gradient"`
		Orientation *struct {
			Start iconPoint `json:"start"`
			Stop  iconPoint `json:"stop"`
		} `json:"orientation"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch {
	case v.Solid != nil:
		f.colors = []iconColor{*v.Solid}
	case v.Automatic != nil:
		f.colors, f.automatic = []iconColor{*v.Automatic}, true
	case len(v.Linear) == 2:
		f.colors = v.Linear
	default:
		return fmt.Errorf("only Xcode compiles the fill %s", data)
	}
	if v.Orientation != nil {
		f.from, f.to = v.Orientation.Start, v.Orientation.Stop
	}
	return nil
}

// background is the icon's fill in an appearance. A dark icon that names none of its own has the system's, and a tinted one the usual.
func (icon *composerIcon) background(appearance string) (*iconFill, error) {
	if appearance == "tinted" {
		appearance = "light"
	}
	f := &iconFill{}
	own, err := icon.doc.get("fill", icon.platform, appearance, f)
	if err != nil {
		return nil, err
	}
	switch {
	case appearance == "dark" && !own, f.named == "system-dark":
		return systemDark, nil
	case f.named != "":
		return systemLight, nil
	case f.colors == nil:
		return whiteFill, nil
	}
	return f, nil
}

var blendModes = map[string]uint32{"normal": 0, "multiply": 1, "screen": 2, "overlay": 3, "darken": 4, "lighten": 5, "soft-light": 8, "hard-light": 9, "plus-darker": 26, "plus-lighter": 27}

type iconPosition struct {
	Scale       float64    `json:"scale"`
	Translation [2]float64 `json:"translation-in-points"`
}

// place is r, on the canvas, scaled about its middle and moved.
func (p iconPosition) place(r [4]float64) [4]float64 {
	const middle = iconCanvas / 2.0
	return [4]float64{
		middle + (r[0]-middle)*p.Scale + p.Translation[0],
		middle + (r[1]-middle)*p.Scale + p.Translation[1],
		r[2] * p.Scale, r[3] * p.Scale,
	}
}

// drawn is what groups and layers both say of how they are drawn.
type drawn struct {
	opacity  float32
	blend    uint32
	hidden   bool
	position iconPosition
}

func (r *reader) drawn() drawn {
	opacity, mode := float32(1), "normal"
	d := drawn{position: iconPosition{Scale: 1}}
	r.get("opacity", &opacity)
	r.get("blend-mode", &mode)
	r.get("hidden", &d.hidden)
	r.get("position", &d.position)
	blend, known := blendModes[mode]
	if !known {
		r.err = errors.Join(r.err, fmt.Errorf("icon.json: the blend mode %q is unknown", mode))
	}
	d.opacity, d.blend = opacity, blend
	if d.hidden {
		d.opacity = 0
	}
	return d
}

// composedLayer is a layer in one appearance.
type composedLayer struct {
	drawn
	image string
	fill  *iconFill // nil leaves the image's own colors
	rect  image.Rectangle
	lit   bool
}

// composedGroup is a group in one appearance, its layers from back to front.
type composedGroup struct {
	drawn
	name   string
	layers []composedLayer
	look   stackLayer
}

// compose resolves the icon in an appearance, from back to front. sizes are the images' own.
func (icon *composerIcon) compose(appearance string, sizes map[string]image.Point) ([]composedGroup, error) {
	var out []composedGroup
	for _, g := range slices.Backward(icon.groups) {
		r := reader{specialized: g.specialized, platform: icon.platform, appearance: appearance}
		group := composedGroup{drawn: r.drawn(), name: g.name}
		specular, lighting, blur := true, "individual", float32(0)
		translucency := struct {
			Enabled bool    `json:"enabled"`
			Value   float32 `json:"value"`
		}{true, 0.3}
		shadow := struct {
			Kind    string  `json:"kind"`
			Opacity float32 `json:"opacity"`
		}{"neutral", 0.5}
		var refractivity struct {
			Enabled  bool    `json:"enabled"`
			Depth    float32 `json:"depth"`
			Strength float32 `json:"strength"`
		}
		r.get("specular", &specular)
		r.get("lighting", &lighting)
		r.get("blur-material", &blur)
		r.get("translucency", &translucency)
		r.get("shadow", &shadow)
		r.get("refractivity", &refractivity)
		if r.err != nil {
			return nil, r.err
		}
		group.look = stackLayer{blend: group.blend, opacity: group.opacity, blur: blur, shadowOpacity: shadow.Opacity}
		if lighting != "combined" {
			group.look.flags = 2
		}
		if specular {
			group.look.specular = 1
		}
		if translucency.Enabled {
			group.look.translucency = translucency.Value
		}
		if refractivity.Enabled {
			group.look.refraction, group.look.depth = refractivity.Strength, refractivity.Depth
		}
		kind, known := map[string]uint32{"none": 0, "layer-color": 2, "neutral": 3}[shadow.Kind]
		if !known {
			return nil, fmt.Errorf("icon.json: the shadow %q is unknown", shadow.Kind)
		}
		group.look.shadow = kind
		for _, l := range slices.Backward(g.layers) {
			r := reader{specialized: l.specialized, platform: icon.platform, appearance: appearance}
			glass, fill := true, &iconFill{}
			layer := composedLayer{drawn: r.drawn(), image: l.image}
			r.get("glass", &glass)
			r.get("fill", fill)
			if r.err != nil {
				return nil, r.err
			}
			if fill.colors != nil {
				layer.fill = fill
			}
			layer.lit = glass && !group.hidden && !layer.hidden
			size := sizes[l.image]
			at := [4]float64{float64(iconCanvas-size.X) / 2, float64(iconCanvas-size.Y) / 2, float64(size.X), float64(size.Y)}
			at = group.position.place(layer.position.place(at))
			x, y := int(math.Round(at[0])), int(math.Round(at[1]))
			layer.rect = image.Rect(x, y, x+int(math.Round(at[2])), y+int(math.Round(at[3])))
			group.layers = append(group.layers, layer)
		}
		out = append(out, group)
	}
	return out, nil
}
