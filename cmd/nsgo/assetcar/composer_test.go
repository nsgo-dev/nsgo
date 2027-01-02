package assetcar

import (
	"encoding/json"
	"image"
	"image/color"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const iconSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024"><rect x="256" y="256" width="512" height="512" fill="#f00"/></svg>`

// writeIcon writes an Icon Composer icon named AppIcon with the images it may name.
func writeIcon(t *testing.T, doc string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "AppIcon.icon")
	if err := os.MkdirAll(filepath.Join(dir, "Assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"icon.json":       doc,
		"Assets/a.svg":    iconSVG,
		"Assets/a.png":    testPNG(500, 400),
		"Assets/wide.svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 300"><circle cx="100" cy="100" r="50"/></svg>`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const composerDoc = `{
	"fill": {"linear-gradient": ["srgb:0.4,0.6,1,1", "display-p3:0.2,0.3,0.4,1"]},
	"groups": [
		{"name": "Front", "blend-mode": "multiply", "shadow": {"kind": "layer-color", "opacity": 0.25}, "layers": [{"image-name": "a.svg", "fill": {"automatic-gradient": "srgb:0,0.5,1,1"}}, {"image-name": "a.png"}]},
		{"name": "Front", "layers": [{"image-name": "wide.svg", "glass": false, "fill-specializations": [{"value": {"solid": "gray:0.5,1"}}, {"appearance": "dark", "value": "none"}]}]}
	],
	"supported-platforms": {"squares": "shared"}
}`

func TestCompileComposerIcon(t *testing.T) {
	icon := writeIcon(t, composerDoc)
	catalog := writeCatalog(t, map[string]string{"Back.colorset/Contents.json": iosCatalog()["Back.colorset/Contents.json"]})
	got, err := Compile([]string{icon, catalog}, options(IOS, Phone, Pad))
	if err != nil {
		t.Fatal(err)
	}
	if files := slices.Sorted(maps.Keys(got.Files)); !slices.Equal(files, []string{"AppIcon60x60@2x.png", "AppIcon76x76@2x~ipad.png", "Assets.car"}) {
		t.Errorf("files %q", files)
	}
	if !strings.Contains(got.Info, "<key>CFBundleIcons~ipad</key>") {
		t.Errorf("Info.plist entries: %s", got.Info)
	}
	want := []string{"AppIcon", "AppIcon/Front", "AppIcon/Front 2", "AppIcon_Assets/Color-1", "AppIcon_Assets/Gradient-1", "AppIcon_Assets/a", "AppIcon_Assets/a 2", "AppIcon_Assets/system-dark", "AppIcon_Assets/wide", "Back"}
	facets := names(t, got.Files["Assets.car"], "FACETKEYS")
	for _, name := range want {
		if !slices.Contains(facets, name) {
			t.Errorf("no %s among %q", name, facets)
		}
	}
	if a := names(t, got.Files["Assets.car"], "APPEARANCEKEYS"); !slices.Equal(a, []string{"ISAppearanceTintable", "UIAppearanceAny", "UIAppearanceDark", "UIAppearanceLight"}) {
		t.Errorf("appearances %q", a)
	}

	o := options(MacOS)
	o.ICNS = func(m image.Image) []byte {
		if _, _, _, a := m.At(50, 512).RGBA(); a != 0 {
			t.Error("the macOS tile has no margin")
		}
		if _, _, _, a := m.At(102, 102).RGBA(); a != 0 {
			t.Error("the macOS tile's corners are not round")
		}
		return []byte("icns")
	}
	got, err = Compile([]string{icon}, o)
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Files["AppIcon.icns"]) != "icns" || !strings.Contains(got.Info, "<key>CFBundleIconName</key><string>AppIcon</string>") {
		t.Errorf("macOS's files %q and entries %s", slices.Sorted(maps.Keys(got.Files)), got.Info)
	}
}

// What the catalog does not hold as actool writes it is refused, so a build can use another icon.
func TestComposerIconRefuses(t *testing.T) {
	layer := func(layer string) string { return `{"groups": [{"layers": [` + layer + `]}]}` }
	for doc, want := range map[string]string{
		`{"fill": {"linear-gradient": ["srgb:1,0,0,1", "srgb:0,1,0,1", "srgb:0,0,1,1"]}}`: "only Xcode",
		`{"fill": {"solid": "extended-display-p3:0,0,0,1"}}`:                              "only Xcode",
		`{"fill": {"solid": "srgb:0,0,1"}}`:                                               "3 components",
		layer(`{"image-name": "missing.svg"}`):                                            "missing.svg",
		layer(`{"image-name": "../a.svg"}`):                                               "image-name",
		layer(`{}`):                                                                       "image-name",
		`{"groups": [{"blend-mode": "hue", "layers": [{"image-name": "a.svg"}]}]}`:        "blend mode",
		`[]`: "icon.json",
	} {
		if _, err := Compile([]string{writeIcon(t, doc)}, options(IOS, Phone)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", doc, err, want)
		}
	}
}

// These are actool's own choices among the values of a property.
func TestSpecialized(t *testing.T) {
	for _, tt := range []struct {
		doc  string
		dark float64
		own  bool
	}{
		{`{"opacity-specializations": [{"value": 0.1}, {"appearance": "dark", "value": 0.2}, {"idiom": "square", "value": 0.3}, {"idiom": "iOS", "value": 0.4}]}`, 0.4, false},
		{`{"opacity-specializations": [{"idiom": "square", "appearance": "dark", "value": 0.2}, {"idiom": "square", "value": 0.4}, {"value": 0.1}]}`, 0.2, true},
		{`{"opacity-specializations": [{"idiom": "macOS", "value": 0.2}, {"appearance": "tinted", "value": 0.4}]}`, 1, false},
		{`{"opacity": 0.5, "opacity-specializations": [{"appearance": "dark", "value": 0.2}]}`, 0.5, false},
	} {
		var s specialized
		if err := json.Unmarshal([]byte(tt.doc), &s); err != nil {
			t.Fatal(err)
		}
		got := 1.0
		own, err := s.get("opacity", "iOS", "dark", &got)
		if err != nil || got != tt.dark || own != tt.own {
			t.Errorf("%s: %v, %v, %v", tt.doc, got, own, err)
		}
	}
}

func TestComposeIcon(t *testing.T) {
	icon, err := readComposerIcon(writeIcon(t, `{"groups": [
		{"name": "Front", "position": {"scale": 1.5, "translation-in-points": [30, -50]}, "layers": [{"image-name": "a.png", "position": {"scale": 0.5, "translation-in-points": [100, 40]}}]},
		{"hidden": true, "layers": [{"image-name": "a.svg"}]},
		{"hidden-specializations": [{"appearance": "dark", "value": true}], "lighting": "combined", "translucency": {"enabled": false, "value": 0.7}, "layers": [{"image-name": "a.svg"}, {"image-name": "a.svg", "hidden": true}]}
	]}`), IOS)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := icon.compose("dark", map[string]image.Point{"a.png": {X: 500, Y: 400}, "a.svg": {X: 1024, Y: 1024}})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || groups[0].name != "Group" || groups[1].name != "Front" || len(groups[0].layers) != 1 {
		t.Fatalf("groups %+v", groups)
	}
	// The group moves and scales what the layer already did.
	if got, want := groups[1].layers[0].rect, image.Rect(505, 372, 880, 672); got != want {
		t.Errorf("rect %v, want %v", got, want)
	}
	back := groups[0]
	if back.opacity != 0 || back.layers[0].lit || back.look.flags != 0 || back.look.translucency != 0 {
		t.Errorf("a group hidden in the dark is %+v", back.look)
	}
	front := groups[1].look
	if front.flags != 2 || front.specular != 1 || front.translucency != 0.3 || front.shadow != 3 || front.shadowOpacity != 0.5 {
		t.Errorf("a group of no properties is %+v", front)
	}
}

func TestFlattenIcon(t *testing.T) {
	c := New(IOS, "17.0")
	flat, err := c.addComposerIcon(writeIcon(t, `{"fill": {"solid": "srgb:0,0,1,1"}, "groups": [{"opacity": 0.5, "layers": [{"image-name": "a.svg", "fill": {"solid": "srgb:0,1,0,1"}}]}]}`), "AppIcon", []Idiom{Phone})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := flat.RGBAAt(10, 10), (color.RGBA{0, 0, 255, 255}); got != want {
		t.Errorf("background %v, want %v", got, want)
	}
	if got, want := flat.RGBAAt(512, 512), (color.RGBA{0, 128, 128, 255}); got != want {
		t.Errorf("layer %v, want %v", got, want)
	}
}

func TestBlend(t *testing.T) {
	for mode, want := range map[uint32]float64{0: 0.25, 1: 0.1875, 2: 0.8125, 3: 0.625, 4: 0.25, 5: 0.75, 8: 0.65625, 9: 0.375, 26: 0, 27: 1} {
		got := blended(mode, [4]float64{0.75, 0.75, 0.75, 1}, [4]float64{0.25, 0.25, 0.25, 1})
		if math.Abs(got[0]-want) > 1e-9 || got[3] != 1 {
			t.Errorf("mode %d gives %v, want %v", mode, got, want)
		}
	}
}

func TestSVGSize(t *testing.T) {
	for svg, want := range map[string]image.Point{
		`<?xml version="1.0"?><!-- a --><svg width="500px" height="300"/>`: {X: 500, Y: 300},
		`<svg width="100%" height="100%" viewBox="0,0 200 100"/>`:          {X: 200, Y: 100},
		`<svg/>`:                       {},
		`<html width="5" height="5"/>`: {},
	} {
		got, err := svgSize([]byte(svg))
		if got != want || (err != nil) != (want == image.Point{}) {
			t.Errorf("%s: %v, %v", svg, got, err)
		}
	}
}
