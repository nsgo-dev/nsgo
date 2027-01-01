// Package assetcar writes compiled asset catalogs, Assets.car, as Xcode's actool makes them, of the icons, images and colors NSGo's apps hold. The format is Apple's own and undocumented: a BOMStore file of renditions, each an image or color under a key that says for what device, scale and appearance it stands.
package assetcar

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/bom"
)

// Idiom is a kind of device an asset is for.
type Idiom uint16

const (
	Universal Idiom = iota
	Phone
	Pad
	TV
)

// Marketing is the App Store.
const Marketing Idiom = 6

// Platform names the system a catalog is for.
type Platform string

const (
	IOS  Platform = "ios"
	TVOS Platform = "atv"
)

// An Image is one scale and appearance of an image set.
type Image struct {
	image.Image
	// File is the name of the file it was.
	File  string
	Scale int
	Dark  bool
	Idiom Idiom
}

// A Layer is one of the images an Apple TV tilts apart under focus.
type Layer struct {
	// Name is the layer's own path in the catalog, such as App Icon/Front/Content.
	Name string
	// Images holds the layer once for every scale.
	Images []Image
}

// A Color is one appearance of a color set.
type Color struct {
	color.NRGBA
	Dark bool
}

// Catalog is what a catalog holds.
type Catalog struct {
	platform   Platform
	minimum    string
	facets     []facet
	renditions []rendition
	dark       bool
}

// New returns an empty catalog for the systems of platform from minimum on.
func New(platform Platform, minimum string) *Catalog {
	return &Catalog{platform: platform, minimum: minimum}
}

// The attributes of a rendition's key.
const (
	attrElement    = 1
	attrPart       = 2
	attrDimension2 = 9
	attrScale      = 12
	attrLocale     = 13
	attrIdiom      = 15
	attrSubtype    = 16
	attrID         = 17
	attrAppearance = 7
)

// keyFormat is the order of the attributes in keys.
var keyFormat = []uint16{attrAppearance, attrLocale, attrScale, attrIdiom, attrSubtype, attrDimension2, attrID, attrElement, attrPart}

// The parts that say what a rendition is, all of the element of sets.
const (
	elementSet    = 85
	partImage     = 181
	partFlattened = 208
	partRadiosity = 209
	partColor     = 217
	partIconSizes = 218
	partIcon      = 220
)

// The layouts of a rendition's data.
const (
	layoutWhole   = 0
	layoutOnePart = 12
	layoutLayered = 1002
	layoutColor   = 1009
	layoutSizes   = 1010
)

// facet is a set's name and the attributes it stands for.
type facet struct {
	name string
	part uint16
	id   uint16
}

type rendition struct {
	key  map[uint16]uint16
	data []byte
}

var le = binary.LittleEndian

// add names a set and returns the number its renditions carry in its place, which a program finds by the name alone.
func (c *Catalog) add(name string, part uint16) uint16 {
	for _, f := range c.facets {
		if f.name == name && f.part == part {
			return f.id
		}
	}
	id := uint16(0)
	for _, b := range []byte(name) {
		id = id*31 + uint16(b)
	}
	for id == 0 || slices.ContainsFunc(c.facets, func(f facet) bool { return f.id == id }) {
		id++
	}
	c.facets = append(c.facets, facet{name, part, id})
	return id
}

func appearance(dark bool) uint16 {
	if dark {
		return 1
	}
	return 0
}

// AddIcon adds the app icon name for the devices of idioms, from which the system scales every size.
func (c *Catalog) AddIcon(name, file string, icon image.Image, idioms ...Idiom) {
	id := c.add(name, partIconSizes)
	size := icon.Bounds().Dx()
	data := csi{name: file, width: size, height: size, scale: 1, layout: layoutOnePart, image: icon}.encode()
	sizes := []byte("SISM")
	for _, v := range []uint32{1, 1, uint32(size), uint32(size), 1} {
		sizes = le.AppendUint32(sizes, v)
	}
	index := csi{name: name, layout: layoutSizes, data: sizes}.encode()
	for _, idiom := range idioms {
		key := map[uint16]uint16{attrScale: 1, attrIdiom: uint16(idiom), attrID: id, attrElement: elementSet}
		c.put(key, partIconSizes, 0, index)
		c.put(key, partIcon, 1, data)
	}
}

func (c *Catalog) put(key map[uint16]uint16, part, dimension uint16, data []byte) {
	k := map[uint16]uint16{attrPart: part, attrDimension2: dimension}
	for a, v := range key {
		k[a] = v
	}
	c.renditions = append(c.renditions, rendition{k, data})
}

// AddImages adds the image set name.
func (c *Catalog) AddImages(name string, images ...Image) {
	id := c.add(name, partImage)
	for _, m := range images {
		size := m.Bounds().Size()
		data := csi{name: m.File, width: size.X, height: size.Y, scale: m.Scale, layout: layoutOnePart, flags: templateAutomatic, image: m.Image}.encode()
		c.put(map[uint16]uint16{attrAppearance: appearance(m.Dark), attrScale: uint16(m.Scale), attrIdiom: uint16(m.Idiom), attrID: id, attrElement: elementSet}, partImage, 0, data)
		c.dark = c.dark || m.Dark
	}
}

// AddLayeredIcon adds the form of the layered app icon name that idiom shows, of layers from back to front. Each layer needs the same scales, 1 among them, and at each all of them the same size.
func (c *Catalog) AddLayeredIcon(name string, idiom Idiom, layers ...Layer) error {
	if len(layers) == 0 || len(layers[0].Images) == 0 {
		return fmt.Errorf("the icon %s has no layers", name)
	}
	flattened := map[int]*image.RGBA{}
	for i, l := range layers {
		if len(l.Images) != len(layers[0].Images) {
			return fmt.Errorf("the layers of the icon %s have different scales", name)
		}
		for _, m := range l.Images {
			size := image.Rectangle{Max: m.Bounds().Size()}
			if i == 0 {
				flattened[m.Scale] = image.NewRGBA(size)
			}
			under := flattened[m.Scale]
			if under == nil || under.Rect != size {
				return fmt.Errorf("the layers of the icon %s have different sizes or scales", name)
			}
			draw.Draw(under, size, m, m.Bounds().Min, draw.Over)
		}
	}
	if flattened[1] == nil {
		return fmt.Errorf("the icon %s has no images at 1x", name)
	}
	size := flattened[1].Rect.Size()
	id := c.add(name, partImage)

	// The stack itself names its layers by their keys.
	count := uint32(len(layers))
	stack := le.AppendUint32(nil, count)
	stack = le.AppendUint32(stack, 0)
	for _, l := range layers {
		c.AddImages(l.Name, l.Images...)
		for _, v := range []uint32{0, 0, 0, uint32(size.X), uint32(size.Y), 0, math.Float32bits(1), 16} { // its place, opacity and its key's length
			stack = le.AppendUint32(stack, v)
		}
		for _, v := range []uint16{attrElement, elementSet, attrPart, partImage, attrID, c.add(l.Name, partImage), 0, 0} {
			stack = le.AppendUint16(stack, v)
		}
	}
	var properties []byte
	property := func(tag uint32, value []byte) {
		properties = le.AppendUint32(properties, tag)
		properties = le.AppendUint32(properties, uint32(len(value)))
		properties = append(properties, value...)
	}
	perLayer := func(layer []byte) []byte { // what each layer has beside its place, all of it as usual
		return append(le.AppendUint32(nil, count), append(make([]byte, 4), bytes.Repeat(layer, len(layers))...)...)
	}
	property(1012, stack)
	visible := make([]byte, 13)
	visible[8] = 1
	property(1020, perLayer(visible))
	property(1021, perLayer(make([]byte, 20)))
	property(1022, perLayer(make([]byte, 12)))
	stackIdiom := idiom
	if idiom == TV {
		stackIdiom = Universal
	}
	key := func(idiom Idiom, scale int) map[uint16]uint16 {
		return map[uint16]uint16{attrScale: uint16(scale), attrIdiom: uint16(idiom), attrID: id, attrElement: elementSet}
	}
	data := append([]byte("DWAR"), make([]byte, 8)...)
	c.put(key(stackIdiom, 1), partImage, 0, csi{name: "Contents.json", width: size.X, height: size.Y, scale: 1, layout: layoutLayered, format: "ATAD", kind: "public.layeredimage", properties: properties, data: data}.encode())

	// Beside it is the icon in one piece, and the glow it casts.
	for scale, whole := range flattened {
		glow := radiosity(whole, 40*scale)
		c.put(key(idiom, scale), partFlattened, 0, csi{name: fmt.Sprintf("ZZZZFlattenedImage-%d.1.0-gamut0", scale), width: whole.Rect.Dx(), height: whole.Rect.Dy(), scale: scale, layout: layoutWhole, image: whole}.encode())
		c.put(key(idiom, scale), partRadiosity, 0, csi{name: fmt.Sprintf("ZZZZRadiosityImage-%d.0.0", scale), width: glow.Rect.Dx(), height: glow.Rect.Dy(), scale: scale, layout: layoutWhole, image: glow}.encode())
	}
	return nil
}

// radiosity is m blurred within a margin around it.
func radiosity(m *image.RGBA, margin int) *image.RGBA {
	b := m.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()+2*margin, b.Dy()+2*margin))
	draw.Draw(out, b.Add(image.Pt(margin, margin)), m, image.Point{}, draw.Src)
	// Three box blurs are close to a Gaussian's, and reach the margin's end together.
	radius := margin / 3
	line := make([]uint8, 4*max(out.Rect.Dx(), out.Rect.Dy()))
	blur := func(start, step, n int) {
		for c := range 4 {
			sum := 0
			for i := range min(radius, n) {
				sum += int(out.Pix[start+i*step+c])
			}
			for i := range n {
				if i+radius < n {
					sum += int(out.Pix[start+(i+radius)*step+c])
				}
				if i-radius-1 >= 0 {
					sum -= int(line[i-radius-1])
				}
				line[i] = out.Pix[start+i*step+c]
				out.Pix[start+i*step+c] = uint8(sum / (2*radius + 1))
			}
		}
	}
	for range 3 {
		for y := range out.Rect.Dy() {
			blur(y*out.Stride, 4, out.Rect.Dx())
		}
		for x := range out.Rect.Dx() {
			blur(4*x, out.Stride, out.Rect.Dy())
		}
	}
	return out
}

// AddColors adds the color set name.
func (c *Catalog) AddColors(name string, colors ...Color) {
	id := c.add(name, partColor)
	for _, v := range colors {
		data := []byte("RLOC")
		for _, n := range []uint32{1, 1, 4} { // one color, in sRGB, of four components
			data = le.AppendUint32(data, n)
		}
		for _, n := range []uint8{v.R, v.G, v.B, v.A} {
			data = le.AppendUint64(data, math.Float64bits(float64(n)/255))
		}
		c.put(map[uint16]uint16{attrAppearance: appearance(v.Dark), attrScale: 1, attrID: id, attrElement: elementSet}, partColor, 0, csi{name: name, layout: layoutColor, data: data}.encode())
		c.dark = c.dark || v.Dark
	}
}

// templateAutomatic leaves it to where an image is shown whether its shape alone counts.
const templateAutomatic = 1 << 4

// csi is a rendition's value: a header, a list of tagged properties and the data.
type csi struct {
	name                 string
	flags                uint32
	width, height, scale int
	layout               uint16
	image                image.Image
	// format, kind and properties describe data that is not an image's.
	format, kind string
	properties   []byte
	data         []byte
}

func (s csi) encode() []byte {
	out := []byte("ISTC")
	u32 := func(values ...uint32) {
		for _, v := range values {
			out = le.AppendUint32(out, v)
		}
	}
	format, space := uint32(0), uint32(0)
	data := s.data
	properties := slices.Clone(s.properties)
	property := func(tag uint32, values ...uint32) {
		properties = le.AppendUint32(properties, tag)
		properties = le.AppendUint32(properties, uint32(4*len(values)))
		for _, v := range values {
			properties = le.AppendUint32(properties, v)
		}
	}
	opacity := uint32(0)
	if s.format != "" {
		format, opacity = le.Uint32([]byte(s.format)), math.Float32bits(1)
	}
	w, h := uint32(s.width), uint32(s.height)
	if s.image != nil {
		format, space = le.Uint32([]byte("BGRA")), 1 // ARGB in sRGB
		opacity = math.Float32bits(1)
		data = encodeImage(s.image)
		if s.layout == layoutWhole {
			property(1001, 1, 0, 0, 0, 0)
		} else {
			property(1001, 1, 0, 0, w, h)       // the one slice
			property(1003, 1, 0, 0, 0, 0, w, h) // and its metrics
		}
	}
	property(1004, 0, opacity) // blended as usual
	if s.kind != "" {
		properties = le.AppendUint32(properties, 1005)
		properties = le.AppendUint32(properties, uint32(8+len(s.kind)+1))
		properties = le.AppendUint32(properties, uint32(len(s.kind)+1))
		properties = le.AppendUint32(properties, 0)
		properties = append(append(properties, s.kind...), 0)
	}
	property(1006, 1) // upright
	if s.image != nil {
		property(1007, 4*w) // the bytes of a row
	}
	u32(1, s.flags, w, h, uint32(100*s.scale), format, space, 0, uint32(s.layout))
	name := make([]byte, 128)
	copy(name[:127], s.name)
	out = append(out, name...)
	u32(uint32(len(properties)), 1, 0, uint32(len(data)))
	return append(append(out, properties...), data...)
}

// chunkBytes is the most of an image's pixels one chunk holds. CoreUI leaves the end of a chunk of 1 MiB in one LZVN block black.
const chunkBytes = 1 << 18

// encodeImage is the pixels of m, compressed in chunks of rows.
func encodeImage(m image.Image) []byte {
	b := m.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy())) // with premultiplied alpha
	draw.Draw(rgba, rgba.Bounds(), m, b.Min, draw.Src)
	flags := uint32(1) // in chunks
	if rgba.Opaque() {
		flags |= 2
	}
	pix := rgba.Pix
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+2] = pix[i+2], pix[i]
	}
	rows := max(1, chunkBytes/rgba.Stride)
	chunks := (b.Dy() + rows - 1) / rows
	out := []byte("MLEC")
	for _, v := range []uint32{flags, 4, uint32(chunks)} { // 4 is LZFSE
		out = le.AppendUint32(out, v)
	}
	for y := 0; y < b.Dy(); y += rows {
		n := min(rows, b.Dy()-y)
		packed := compress(pix[y*rgba.Stride : (y+n)*rgba.Stride])
		out = append(out, "KCBC"...)
		for _, v := range []uint32{0, 0, uint32(n), uint32(len(packed))} {
			out = le.AppendUint32(out, v)
		}
		out = append(out, packed...)
	}
	return out
}

// Bytes is the compiled catalog.
func (c *Catalog) Bytes() ([]byte, error) {
	if len(c.renditions) == 0 {
		return nil, errors.New("an asset catalog without assets")
	}
	s := &bom.Store{}
	text := func(size int, value string) []byte {
		b := make([]byte, size)
		copy(b[:size-1], value)
		return b
	}

	// CoreUI reads files of older and of its own version, which this is the layout of.
	header := []byte("RATC")
	for _, v := range []uint32{1011, 17, 0, uint32(len(c.renditions))} {
		header = le.AppendUint32(header, v)
	}
	header = append(header, text(128, "NSGo")...)
	header = append(header, text(256, "nsgo build")...)
	header = append(header, make([]byte, 16)...) // no UUID
	for _, v := range []uint32{0, 2, 1, 2} {     // no checksum, the schema's version, sRGB, keys by attribute
		header = le.AppendUint32(header, v)
	}
	s.Name("CARHEADER", s.Add(header))

	keys := make([][]byte, len(c.renditions))
	order := make([]int, len(c.renditions))
	for i, r := range c.renditions {
		for _, a := range keyFormat {
			keys[i] = le.AppendUint16(keys[i], r.key[a])
		}
		order[i] = i
	}
	// The tree is searched by the keys' bytes, not their numbers.
	slices.SortFunc(order, func(a, b int) int { return bytes.Compare(keys[a], keys[b]) })
	var renditions []bom.Entry
	for _, i := range order {
		renditions = append(renditions, bom.Entry{Key: s.Add(keys[i]), Value: s.Add(c.renditions[i].data)})
	}
	s.Name("RENDITIONS", s.Tree(4096, renditions))

	facets := slices.Clone(c.facets)
	slices.SortFunc(facets, func(a, b facet) int { return cmp.Compare(a.name, b.name) })
	var names []bom.Entry
	for _, f := range facets {
		var value []byte
		for _, v := range []uint16{0, 0, 3, attrElement, elementSet, attrPart, f.part, attrID, f.id} {
			value = le.AppendUint16(value, v)
		}
		names = append(names, bom.Entry{Key: s.Add([]byte(f.name)), Value: s.Add(value)})
	}
	s.Name("FACETKEYS", s.Tree(4096, names))

	appearances := []bom.Entry{{Key: s.Add([]byte("UIAppearanceAny")), Value: s.Add([]byte{0, 0})}}
	if c.dark {
		appearances = append(appearances, bom.Entry{Key: s.Add([]byte("UIAppearanceDark")), Value: s.Add([]byte{1, 0})})
	}
	s.Name("APPEARANCEKEYS", s.Tree(4096, appearances))

	format := append([]byte("tmfk"), 0, 0, 0, 0)
	format = le.AppendUint32(format, uint32(len(keyFormat)))
	for _, a := range keyFormat {
		format = le.AppendUint32(format, uint32(a))
	}
	s.Name("KEYFORMAT", s.Add(format))

	metadata := []byte("META")
	for _, v := range []string{"", c.minimum, string(c.platform), "NSGo"} {
		metadata = append(metadata, text(256, v)...)
	}
	s.Name("EXTENDED_METADATA", s.Add(metadata))
	return s.Bytes(), nil
}
