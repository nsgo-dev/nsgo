package assetcar

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	_ "image/jpeg" // layers of an Apple TV's icon may be JPEGs
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Options say what Compile makes of a catalog.
type Options struct {
	Platform Platform
	// Minimum is the oldest system the app runs on.
	Minimum string
	// Icon is the app icon's name, or empty without one.
	Icon string
	// Idioms are the devices the app is for, of Phone, Pad and TV.
	Idioms []Idiom
	// PNG scales an image to size pixels a side.
	PNG func(img image.Image, size int) []byte
	// ICNS makes an image a macOS icon file.
	ICNS func(img image.Image) []byte
}

// Compiled is what actool writes of a catalog.
type Compiled struct {
	// Files are the files of the app's bundle, Assets.car among them.
	Files map[string][]byte
	// Info is the entries of the app's Info.plist that name its icon.
	Info string
}

// contents is a Contents.json, of any kind of set.
type contents struct {
	Images []entry `json:"images"`
	Colors []entry `json:"colors"`
	Layers []entry `json:"layers"`
	Assets []entry `json:"assets"`
	// Properties of a layer may move or resize it.
	Properties map[string]any `json:"properties"`
}

type entry struct {
	Filename    string `json:"filename"`
	Idiom       string `json:"idiom"`
	Scale       string `json:"scale"`
	Size        string `json:"size"`
	Role        string `json:"role"`
	Gamut       string `json:"display-gamut"`
	Subtype     string `json:"subtype"`
	Appearances []struct {
		Appearance string `json:"appearance"`
		Value      string `json:"value"`
	} `json:"appearances"`
	Color struct {
		Space      string            `json:"color-space"`
		Components map[string]string `json:"components"`
	} `json:"color"`
}

func readContents(dir string) (contents, error) {
	var c contents
	data, err := os.ReadFile(filepath.Join(dir, "Contents.json"))
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("%s: %w", filepath.Join(filepath.Base(dir), "Contents.json"), err)
	}
	return c, nil
}

// Compile compiles asset catalogs of app icons, brand assets and sets of images and colors, and Icon Composer's .icon directories.
func Compile(inputs []string, o Options) (*Compiled, error) {
	p := &compiler{Options: o, catalog: New(o.Platform, o.Minimum), out: &Compiled{Files: map[string][]byte{}}}
	var err error
	for _, input := range inputs {
		if filepath.Ext(input) == ".icon" {
			err = p.composerIcon(input)
		} else {
			err = p.sets(input)
		}
		if err != nil {
			return nil, err
		}
	}
	if o.Icon != "" && p.out.Info == "" {
		return nil, fmt.Errorf("no icon is named %s", o.Icon)
	}
	p.out.Files["Assets.car"], err = p.catalog.Bytes()
	return p.out, err
}

// sets compiles the asset catalog dir.
func (p *compiler) sets(dir string) error {
	sets, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, d := range sets {
		if !d.IsDir() {
			continue // the catalog's own Contents.json
		}
		path := filepath.Join(dir, d.Name())
		ext := filepath.Ext(path)
		name := strings.TrimSuffix(d.Name(), ext)
		switch {
		case ext == ".imageset":
			err = p.images(path, name)
		case ext == ".colorset":
			err = p.colors(path, name)
		case ext == ".appiconset" && name == p.Icon:
			err = p.icon(path, name)
		case ext == ".brandassets" && name == p.Icon:
			err = p.brand(path)
		default:
			err = errors.New("only Xcode compiles this kind of asset")
		}
		if err != nil {
			return fmt.Errorf("%s: %w", d.Name(), err)
		}
	}
	return nil
}

// composerIcon compiles an Icon Composer icon, which its name has to make the app's.
func (p *compiler) composerIcon(dir string) error {
	name := strings.TrimSuffix(filepath.Base(dir), ".icon")
	if name != p.Icon {
		return fmt.Errorf("%s is not the app's icon %s", filepath.Base(dir), p.Icon)
	}
	flat, err := p.catalog.addComposerIcon(dir, name, p.Idioms)
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(dir), err)
	}
	if p.Platform == MacOS {
		p.out.Files[name+".icns"] = p.ICNS(flat)
		p.out.Info = fmt.Sprintf("\t<key>CFBundleIconFile</key><string>%[1]s</string>\n\t<key>CFBundleIconName</key><string>%[1]s</string>\n", html.EscapeString(name))
		return nil
	}
	p.homeScreen(name, flat)
	return nil
}

type compiler struct {
	Options
	catalog *Catalog
	out     *Compiled
}

var idiomNames = map[string]Idiom{"": Universal, "universal": Universal, "iphone": Phone, "ipad": Pad, "tv": TV, "tv-marketing": Marketing}

// dark reports whether e is for the dark appearance, and refuses what this package does not write.
func (e entry) dark() (bool, error) {
	if e.Gamut != "" && e.Gamut != "sRGB" || e.Subtype != "" {
		return false, fmt.Errorf("only Xcode compiles assets of a display gamut or device subtype")
	}
	dark := false
	for _, a := range e.Appearances {
		if a.Appearance != "luminosity" || a.Value != "dark" {
			return false, fmt.Errorf("only Xcode compiles assets for the appearance %s %s", a.Appearance, a.Value)
		}
		dark = true
	}
	return dark, nil
}

// readImages reads an image set.
func readImages(dir string) ([]Image, error) {
	c, err := readContents(dir)
	if err != nil {
		return nil, err
	}
	var images []Image
	for _, e := range c.Images {
		if e.Filename == "" {
			continue
		}
		m := Image{File: e.Filename, Scale: 1}
		if m.Dark, err = e.dark(); err != nil {
			return nil, err
		}
		if e.Scale != "" {
			if m.Scale, err = strconv.Atoi(strings.TrimSuffix(e.Scale, "x")); err != nil || m.Scale < 1 || m.Scale > 3 {
				return nil, fmt.Errorf("%s has the unknown scale %q", e.Filename, e.Scale)
			}
		}
		idiom, known := idiomNames[e.Idiom]
		if !known {
			continue // for a device the app is not built for
		}
		m.Idiom = idiom
		if m.Image, err = readImage(filepath.Join(dir, e.Filename)); err != nil {
			return nil, err
		}
		images = append(images, m)
	}
	if len(images) == 0 {
		return nil, fmt.Errorf("%s holds no images", filepath.Base(dir))
	}
	return images, nil
}

func readImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s is no PNG or JPEG, the images compiled without Xcode: %w", filepath.Base(path), err)
	}
	return m, nil
}

func (p *compiler) images(dir, name string) error {
	images, err := readImages(dir)
	if err == nil {
		p.catalog.AddImages(name, images...)
	}
	return err
}

func (p *compiler) colors(dir, name string) error {
	c, err := readContents(dir)
	if err != nil {
		return err
	}
	var colors []Color
	for _, e := range c.Colors {
		if len(e.Color.Components) == 0 {
			continue
		}
		if e.Color.Space != "srgb" || idiomNames[e.Idiom] != Universal {
			return errors.New("only Xcode compiles colors outside sRGB or for one kind of device")
		}
		dark, err := e.dark()
		if err != nil {
			return err
		}
		var v [4]uint8
		for i, part := range []string{"red", "green", "blue", "alpha"} {
			if v[i], err = component(e.Color.Components[part]); err != nil {
				return fmt.Errorf("%s: %w", part, err)
			}
		}
		colors = append(colors, Color{R: v[0], G: v[1], B: v[2], A: v[3], Dark: dark})
	}
	if len(colors) == 0 {
		return errors.New("no colors")
	}
	p.catalog.AddColors(name, colors...)
	return nil
}

// component reads a color's component: 0xFF, 255 or 1.000.
func component(s string) (uint8, error) {
	if strings.Contains(s, ".") {
		v, err := strconv.ParseFloat(s, 64)
		if err == nil && !(v >= 0 && v <= 1) {
			err = fmt.Errorf("%s is not between 0 and 1", s)
		}
		return uint8(math.Round(v * 255)), err
	}
	v, err := strconv.ParseUint(s, 0, 8)
	return uint8(v), err
}

// icon compiles an app icon of one image, from which iOS scales each size.
func (p *compiler) icon(dir, name string) error {
	c, err := readContents(dir)
	if err != nil {
		return err
	}
	if len(c.Images) != 1 || c.Images[0].Size != "1024x1024" || len(c.Images[0].Appearances) > 0 {
		return errors.New("only Xcode compiles an app icon of other than one image of 1024x1024")
	}
	file := c.Images[0].Filename
	img, err := readImage(filepath.Join(dir, file))
	if err != nil {
		return err
	}
	if size := img.Bounds().Size(); size != image.Pt(1024, 1024) {
		return fmt.Errorf("%s is %dx%d, not 1024x1024", file, size.X, size.Y)
	}
	p.catalog.AddIcon(name, file, img, p.Idioms...)
	p.homeScreen(name, img)
	return nil
}

// homeScreen lays the home screen's sizes of an icon beside the catalog, for what reads the files the Info.plist names.
func (p *compiler) homeScreen(name string, img image.Image) {
	var info strings.Builder
	entry := func(key string, files ...string) {
		fmt.Fprintf(&info, "\t<key>%s</key><dict><key>CFBundlePrimaryIcon</key><dict><key>CFBundleIconFiles</key><array>", key)
		for _, f := range files {
			fmt.Fprintf(&info, "<string>%s</string>", html.EscapeString(f))
		}
		fmt.Fprintf(&info, "</array><key>CFBundleIconName</key><string>%s</string></dict></dict>\n", html.EscapeString(name))
	}
	phone, pad := name+"60x60", name+"76x76"
	p.out.Files[phone+"@2x.png"] = p.PNG(img, 120)
	if slices.Contains(p.Idioms, Phone) {
		entry("CFBundleIcons", phone)
	}
	if slices.Contains(p.Idioms, Pad) {
		p.out.Files[pad+"@2x~ipad.png"] = p.PNG(img, 152)
		entry("CFBundleIcons~ipad", phone, pad)
	}
	p.out.Info = info.String()
}

// brand compiles an Apple TV's brand assets: its icon's layers, for its home screen and the App Store, and the images of its top shelf.
func (p *compiler) brand(dir string) error {
	c, err := readContents(dir)
	if err != nil {
		return err
	}
	// The App Store's icon is another form of the home screen's, whose name both have.
	store := func(e entry) bool { return e.Size == "1280x768" }
	home := ""
	shelf := map[string]string{}
	for _, e := range c.Assets {
		name := strings.TrimSuffix(e.Filename, filepath.Ext(e.Filename))
		switch e.Role {
		case "primary-app-icon":
			if !store(e) {
				home = name
			}
		case "top-shelf-image":
			shelf["TVTopShelfPrimaryImage"] = name
		case "top-shelf-image-wide":
			shelf["TVTopShelfPrimaryImageWide"] = name
		}
	}
	if home == "" {
		return errors.New("no primary-app-icon for the home screen")
	}
	for _, e := range c.Assets {
		if e.Filename == "" {
			continue
		}
		path, ext := filepath.Join(dir, e.Filename), filepath.Ext(e.Filename)
		name := strings.TrimSuffix(e.Filename, ext)
		switch {
		case e.Role == "primary-app-icon" && ext == ".imagestack":
			idiom := TV
			if store(e) {
				idiom = Marketing
			}
			err = p.stack(path, home, name, e.Size, idiom)
		case strings.HasPrefix(e.Role, "top-shelf-image") && ext == ".imageset":
			err = p.images(path, name)
		default:
			err = fmt.Errorf("only Xcode compiles a %s as %s", ext, e.Role)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", e.Filename, err)
		}
	}
	var info strings.Builder
	fmt.Fprintf(&info, "\t<key>CFBundleIcons</key><dict><key>CFBundlePrimaryIcon</key><string>%s</string></dict>\n", html.EscapeString(home))
	if len(shelf) > 0 {
		info.WriteString("\t<key>TVTopShelfImage</key><dict>")
		for _, key := range []string{"TVTopShelfPrimaryImage", "TVTopShelfPrimaryImageWide"} {
			if shelf[key] != "" {
				fmt.Fprintf(&info, "<key>%s</key><string>%s</string>", key, html.EscapeString(shelf[key]))
			}
		}
		info.WriteString("</dict>\n")
	}
	p.out.Info = info.String()
	return nil
}

// stack compiles the image stack dir, called name, as the form of icon that idiom shows.
func (p *compiler) stack(dir, icon, name, size string, idiom Idiom) error {
	c, err := readContents(dir)
	if err != nil {
		return err
	}
	var layers []Layer
	for _, e := range c.Layers {
		path := filepath.Join(dir, e.Filename)
		l, err := readContents(path)
		if err != nil {
			return err
		}
		for _, key := range []string{"frame-center", "frame-size"} {
			if l.Properties[key] != nil {
				return fmt.Errorf("%s: only Xcode compiles a layer with a %s", e.Filename, key)
			}
		}
		images, err := readImages(filepath.Join(path, "Content.imageset"))
		if err != nil {
			return fmt.Errorf("%s: %w", e.Filename, err)
		}
		for i := range images {
			m := &images[i]
			m.Idiom = idiom
			at := m.Bounds().Size()
			if got := fmt.Sprintf("%dx%d", at.X/m.Scale, at.Y/m.Scale); size != "" && got != size {
				return fmt.Errorf("%s: %s is %dx%d, not %s at %dx", e.Filename, m.File, at.X, at.Y, size, m.Scale)
			}
		}
		layer := strings.TrimSuffix(e.Filename, filepath.Ext(e.Filename))
		layers = append(layers, Layer{Name: name + "/" + layer + "/Content", Images: images})
	}
	slices.Reverse(layers) // Contents.json lists the front first
	return p.catalog.AddLayeredIcon(icon, idiom, layers...)
}
