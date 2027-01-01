package assetcar

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/bom"
)

func testPNG(w, h int) string {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)))
	return b.String()
}

func writeCatalog(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Assets.xcassets")
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func options(platform Platform, idioms ...Idiom) Options {
	return Options{Platform: platform, Minimum: "17.0", Icon: "AppIcon", Idioms: idioms, PNG: func(_ image.Image, size int) []byte { return fmt.Append(nil, size) }}
}

func names(t *testing.T, catalog []byte, variable string) []string {
	t.Helper()
	s, err := bom.Parse(catalog)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := s.Entries(s.Var(variable))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, string(s.Block(e.Key)))
	}
	return out
}

func iosCatalog() map[string]string {
	return map[string]string{
		"AppIcon.appiconset/Contents.json":   `{"images":[{"filename":"Icon.png","idiom":"universal","platform":"ios","size":"1024x1024"}]}`,
		"AppIcon.appiconset/Icon.png":        testPNG(1024, 1024),
		"Back.colorset/Contents.json":        `{"colors":[{"idiom":"universal","color":{"color-space":"srgb","components":{"red":"0xFF","green":"16","blue":"0.5","alpha":"1.000"}}}]}`,
		"Launch.imageset/Contents.json":      `{"images":[{"idiom":"universal","filename":"a.png","scale":"2x"},{"idiom":"universal","filename":"a.png","scale":"2x","appearances":[{"appearance":"luminosity","value":"dark"}]}]}`,
		"Launch.imageset/a.png":              testPNG(8, 8),
		"Contents.json":                      `{}`,
		"AppIcon.appiconset/Unnamed@2x.json": ``,
	}
}

func TestCompileIOS(t *testing.T) {
	got, err := Compile([]string{writeCatalog(t, iosCatalog())}, options(IOS, Phone, Pad))
	if err != nil {
		t.Fatal(err)
	}
	if files := slices.Sorted(maps.Keys(got.Files)); !slices.Equal(files, []string{"AppIcon60x60@2x.png", "AppIcon76x76@2x~ipad.png", "Assets.car"}) {
		t.Errorf("files %q", files)
	}
	if f := names(t, got.Files["Assets.car"], "FACETKEYS"); !slices.Equal(f, []string{"AppIcon", "Back", "Launch"}) {
		t.Errorf("names %q", f)
	}
	if !strings.Contains(got.Info, "<key>CFBundleIcons~ipad</key>") || !strings.Contains(got.Info, "<key>CFBundleIconName</key><string>AppIcon</string>") {
		t.Errorf("Info.plist entries:\n%s", got.Info)
	}
	again, err := Compile([]string{writeCatalog(t, iosCatalog())}, options(IOS, Phone, Pad))
	if err != nil || !bytes.Equal(again.Files["Assets.car"], got.Files["Assets.car"]) {
		t.Errorf("the same catalog compiles to other bytes: %v", err)
	}
}

func tvCatalog() map[string]string {
	files := map[string]string{
		"AppIcon.brandassets/Contents.json":                `{"assets":[{"filename":"Store.imagestack","role":"primary-app-icon","size":"1280x768"},{"filename":"Home.imagestack","role":"primary-app-icon","size":"400x240"},{"filename":"Shelf.imageset","role":"top-shelf-image","size":"1920x720"}]}`,
		"AppIcon.brandassets/Shelf.imageset/Contents.json": `{"images":[{"filename":"s.png","idiom":"tv","scale":"1x"}]}`,
		"AppIcon.brandassets/Shelf.imageset/s.png":         testPNG(1920, 720),
	}
	for stack, size := range map[string]image.Point{"Store": {1280, 768}, "Home": {400, 240}} {
		dir := "AppIcon.brandassets/" + stack + ".imagestack/"
		files[dir+"Contents.json"] = `{"layers":[{"filename":"Front.imagestacklayer"},{"filename":"Back.imagestacklayer"}]}`
		for _, layer := range []string{"Front", "Back"} {
			files[dir+layer+".imagestacklayer/Contents.json"] = `{}`
			files[dir+layer+".imagestacklayer/Content.imageset/Contents.json"] = `{"images":[{"filename":"l.png","idiom":"tv","scale":"1x"}]}`
			files[dir+layer+".imagestacklayer/Content.imageset/l.png"] = testPNG(size.X, size.Y)
		}
	}
	return files
}

func TestCompileTVOS(t *testing.T) {
	got, err := Compile([]string{writeCatalog(t, tvCatalog())}, options(TVOS, TV))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Home", "Home/Back/Content", "Home/Front/Content", "Shelf", "Store/Back/Content", "Store/Front/Content"}
	if f := names(t, got.Files["Assets.car"], "FACETKEYS"); !slices.Equal(f, want) {
		t.Errorf("names %q, want %q", f, want)
	}
	// Each form of the icon is its stack, one flat image and its glow beside two layers, and there is the shelf.
	if n := len(names(t, got.Files["Assets.car"], "RENDITIONS")); n != 11 {
		t.Errorf("%d renditions", n)
	}
	if !strings.Contains(got.Info, "<key>CFBundlePrimaryIcon</key><string>Home</string>") || !strings.Contains(got.Info, "<key>TVTopShelfPrimaryImage</key><string>Shelf</string>") {
		t.Errorf("Info.plist entries:\n%s", got.Info)
	}
}

func TestCompileRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		file, data, want string
	}{
		"kind of set":    {"Thing.dataset/Contents.json", `{}`, "only Xcode"},
		"gamut":          {"Launch.imageset/Contents.json", `{"images":[{"filename":"a.png","display-gamut":"display-P3"}]}`, "only Xcode"},
		"tinted icon":    {"AppIcon.appiconset/Contents.json", `{"images":[{"filename":"Icon.png","size":"1024x1024","appearances":[{"appearance":"luminosity","value":"tinted"}]}]}`, "only Xcode"},
		"small icon":     {"AppIcon.appiconset/Icon.png", testPNG(64, 64), "64x64"},
		"vector":         {"Launch.imageset/a.png", "<svg/>", "no PNG or JPEG"},
		"color":          {"Back.colorset/Contents.json", `{"colors":[{"color":{"color-space":"srgb","components":{"red":"300"}}}]}`, "red"},
		"missing images": {"Launch.imageset/Contents.json", `{}`, "no images"},
	} {
		files := iosCatalog()
		files[c.file] = c.data
		if _, err := Compile([]string{writeCatalog(t, files)}, options(IOS, Phone)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	files := tvCatalog()
	files["AppIcon.brandassets/Home.imagestack/Front.imagestacklayer/Content.imageset/l.png"] = testPNG(401, 240)
	if _, err := Compile([]string{writeCatalog(t, files)}, options(TVOS, TV)); err == nil || !strings.Contains(err.Error(), "401x240") {
		t.Errorf("a layer of another size: %v", err)
	}
	o := options(IOS, Phone)
	o.Icon = "Other"
	if _, err := Compile([]string{writeCatalog(t, map[string]string{"Back.colorset/Contents.json": iosCatalog()["Back.colorset/Contents.json"]})}, o); err == nil || !strings.Contains(err.Error(), "Other") {
		t.Errorf("a missing icon: %v", err)
	}
}
