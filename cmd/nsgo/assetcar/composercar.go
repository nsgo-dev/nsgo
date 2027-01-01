package assetcar

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// A composerImage is the image of a layer.
type composerImage struct {
	data   []byte
	size   image.Point
	raster image.Image // nil for an SVG
}

// readLayerImage reads an SVG or PNG, whose natural size is the one it has on the canvas.
func readLayerImage(path string) (composerImage, error) {
	if !strings.EqualFold(filepath.Ext(path), ".svg") {
		m, err := readImage(path)
		if err != nil {
			return composerImage{}, err
		}
		return composerImage{size: m.Bounds().Size(), raster: m}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return composerImage{}, err
	}
	size, err := svgSize(data)
	if err != nil {
		return composerImage{}, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return composerImage{data: data, size: size}, nil
}

// svgSize is the size an SVG gives itself, or its viewBox's.
func svgSize(data []byte) (image.Point, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := d.Token()
		if err != nil {
			return image.Point{}, fmt.Errorf("no SVG: %w", err)
		}
		root, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		var w, h float64
		var box []string
		for _, a := range root.Attr {
			switch a.Name.Local {
			case "width":
				w, _ = strconv.ParseFloat(strings.TrimSuffix(a.Value, "px"), 64)
			case "height":
				h, _ = strconv.ParseFloat(strings.TrimSuffix(a.Value, "px"), 64)
			case "viewBox":
				box = strings.FieldsFunc(a.Value, func(r rune) bool { return strings.ContainsRune(", \t\r\n", r) })
			}
		}
		if (w == 0 || h == 0) && len(box) == 4 {
			w, _ = strconv.ParseFloat(box[2], 64)
			h, _ = strconv.ParseFloat(box[3], 64)
		}
		if root.Name.Local != "svg" || !(w >= 1 && h >= 1 && w <= 1<<14 && h <= 1<<14) {
			return image.Point{}, fmt.Errorf("an SVG of no usable size")
		}
		return image.Pt(int(math.Round(w)), int(math.Round(h))), nil
	}
}

// addComposerIcon adds the Icon Composer icon dir, called name, and returns how systems before 26 show it: flat, in the icon's usual appearance.
func (c *Catalog) addComposerIcon(dir, name string, idioms []Idiom) (*image.RGBA, error) {
	icon, err := readComposerIcon(dir, c.platform)
	if err != nil {
		return nil, err
	}
	c.composer = true
	part := uint16(partIcon)
	light := uint16(iconLight)
	if c.platform == MacOS {
		part, light = partIconStack, iconLightMac
	}
	id := c.add(name, part)
	assets := name + "_Assets/"
	key := func(appearance, id uint16) map[uint16]uint16 {
		return map[uint16]uint16{attrAppearance: appearance, attrScale: 1, attrID: id, attrElement: elementSet}
	}

	images, sizes := map[string]composerImage{}, map[string]image.Point{}
	imageIDs, taken := map[string]uint16{}, map[string]bool{}
	for _, g := range icon.groups {
		for _, l := range g.layers {
			if _, known := images[l.image]; known {
				continue
			}
			m, err := readLayerImage(filepath.Join(dir, "Assets", l.image))
			if err != nil {
				return nil, err
			}
			images[l.image], sizes[l.image] = m, m.size
			base := strings.TrimSuffix(l.image, filepath.Ext(l.image))
			asset := base
			for n := 2; taken[asset]; n++ {
				asset = fmt.Sprintf("%s %d", base, n)
			}
			taken[asset] = true
			imageID := c.add(assets+asset, partImage)
			imageIDs[l.image] = imageID
			s := csi{name: "image.png", flags: templateAutomatic, width: m.size.X, height: m.size.Y, scale: 1, layout: layoutOnePart, image: m.raster}
			if m.raster == nil {
				s = csi{name: "image.svg", flags: 1 << 2, layout: layoutVector, format: " GVS", data: rawData(m.data)}
			}
			c.put(key(0, imageID), partImage, 0, s.encode())
		}
	}

	// Colors and gradients are assets of their own, which layers name.
	fills := map[string]string{}
	colors, gradients := 0, 0
	color := func(v iconColor) string {
		data := v.encode()
		if fills[string(data)] == "" {
			colors++
			asset := fmt.Sprintf("%sColor-%d", assets, colors)
			fills[string(data)] = asset
			c.put(key(0, c.add(asset, partColor)), partColor, 0, csi{name: asset, layout: layoutColor, data: data}.encode())
		}
		return fills[string(data)]
	}
	fill := func(f *iconFill) (asset string, part uint16) {
		if len(f.colors) == 1 && !f.automatic {
			return color(f.colors[0]), partColor
		}
		kind := uint32(1)
		if f.automatic {
			kind = 0
		}
		data := []byte("ARGG")
		for _, v := range []uint32{uint32(len(f.colors)), kind, 0} {
			data = le.AppendUint32(data, v)
		}
		for _, v := range []float64{f.from.X, f.from.Y, f.to.X, f.to.Y} {
			data = le.AppendUint32(data, math.Float32bits(float32(v)))
		}
		for i, v := range f.colors {
			stop := color(v)
			data = le.AppendUint32(data, math.Float32bits(float32(i)))
			data = le.AppendUint32(data, uint32(len(stop)+1))
			data = append(append(data, stop...), 0)
		}
		if fills[f.named+string(data)] == "" {
			asset := assets + f.named
			if f.named == "" {
				gradients++
				asset = fmt.Sprintf("%sGradient-%d", assets, gradients)
			}
			fills[f.named+string(data)] = asset
			c.put(key(0, c.add(asset, partGradient)), partGradient, 0, csi{name: asset, layout: layoutGradient, data: data}.encode())
		}
		return fills[f.named+string(data)], partGradient
	}

	var usual *image.RGBA
	var flats []iconImage
	for _, a := range []struct {
		key  uint16
		name string
	}{{light, "light"}, {iconDark, "dark"}, {iconTinted, "tinted"}} {
		back, err := icon.background(a.name)
		if err != nil {
			return nil, err
		}
		groups, err := icon.compose(a.name, sizes)
		if err != nil {
			return nil, err
		}
		asset, part := fill(back)
		stack := []stackLayer{{opacity: 1, part: part, id: c.add(asset, part)}}
		for _, g := range groups {
			var layers []stackLayer
			for _, l := range g.layers {
				s := stackLayer{rect: l.rect, blend: l.blend, opacity: l.opacity, part: partImage, id: imageIDs[l.image]}
				if l.lit {
					s.flags = 1
				}
				if l.fill != nil {
					s.fill, _ = fill(l.fill)
				}
				layers = append(layers, s)
			}
			g.look.part, g.look.id = partIconGroup, c.add(name+"/"+g.name, partIconGroup)
			c.put(key(a.key, g.look.id), partIconGroup, 0, csi{name: "IconGroup", scale: 1, layout: layoutIconGroup, format: "ATAD", properties: stackProperties(layers), data: rawData(nil)}.encode())
			stack = append(stack, g.look)
		}
		c.put(key(a.key, id), partIconStack, 0, csi{name: name + ".iconstack", width: iconCanvas, height: iconCanvas, scale: 1, layout: layoutIconStack, format: "ATAD", kind: "public.layeredimage", properties: stackProperties(stack), data: rawData(nil)}.encode())

		if c.platform == MacOS && a.name != "light" {
			continue // macOS before 26 has one appearance
		}
		flat, err := flatten(back, groups, images, a.name == "tinted")
		if err != nil {
			return nil, err
		}
		appearance := a.key
		if a.name == "light" {
			usual, appearance = flat, 0
		}
		flats = append(flats, iconImage{Image: Image{Image: flat, File: name + "-" + a.name + ".png", Scale: 1}, appearance: appearance})
	}
	if c.platform == MacOS {
		usual = macTile(usual)
		flats = nil
		for _, size := range []int{16, 32, 64, 128, 256, 512, 1024} {
			scale := 2
			if size == iconCanvas {
				scale = 1
			}
			flats = append(flats, iconImage{Image: Image{Image: resized(usual, size*scale, size*scale), File: fmt.Sprintf("%s-%d.png", name, size), Scale: scale}})
		}
		idioms = []Idiom{Universal}
	}
	c.addIcon(id, name, idioms, flats...)
	return usual, nil
}
