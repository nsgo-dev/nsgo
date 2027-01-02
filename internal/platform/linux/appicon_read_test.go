//go:build linux && !android

package linux

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func makeTestPNG(t *testing.T, side int, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadAppIconLinuxDesktopAndThemes(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	dataHome := filepath.Join(home, ".local", "share")
	dataSys := filepath.Join(root, "usr", "share")
	env := appIconEnv{
		home:        home,
		xdgDataHome: dataHome,
		xdgDataDirs: dataSys,
	}

	// Custom theme "MyTheme" inherits "hicolor" and has 48x48 and 128x128 fixed dirs.
	writeTestFile(t, filepath.Join(dataSys, "icons", "MyTheme", "index.theme"), []byte(`[Icon Theme]
Name=MyTheme
Inherits=hicolor
Directories=48x48/apps,128x128/apps

[48x48/apps]
Size=48
Type=Fixed

[128x128/apps]
Size=128
Type=Fixed
`))
	writeTestFile(t, filepath.Join(dataSys, "icons", "hicolor", "index.theme"), []byte(`[Icon Theme]
Name=Hicolor
Directories=scalable/apps,64x64/apps

[scalable/apps]
Size=128
MinSize=16
MaxSize=512
Type=Scalable

[64x64/apps]
Size=64
Type=Fixed
`))

	png48 := makeTestPNG(t, 48, color.NRGBA{R: 200, A: 255})
	png128 := makeTestPNG(t, 128, color.NRGBA{G: 200, A: 255})
	png64 := makeTestPNG(t, 64, color.NRGBA{B: 200, A: 255})
	svgDoc := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" fill="#3366ff"/></svg>`)

	// 1. Exact .desktop file with both 48x48 and 128x128 PNGs -> should pick 128x128.
	writeTestFile(t, filepath.Join(dataSys, "applications", "org.example.Editor.desktop"), []byte(`[Desktop Entry]
Name=Example Editor
Exec=/usr/bin/example-editor %F
Icon=example-editor
StartupWMClass=ExampleEditor
`))
	writeTestFile(t, filepath.Join(dataSys, "icons", "MyTheme", "48x48", "apps", "example-editor.png"), png48)
	writeTestFile(t, filepath.Join(dataSys, "icons", "MyTheme", "128x128", "apps", "example-editor.png"), png128)

	// 2. Inherited hicolor scalable SVG matched via StartupWMClass (X11 WM_CLASS).
	writeTestFile(t, filepath.Join(dataHome, "applications", "code.desktop"), []byte(`[Desktop Entry]
Name=Code
Exec=env FOO=1 /usr/bin/code --new-window
Icon=vscode
StartupWMClass=Code
`))
	writeTestFile(t, filepath.Join(dataSys, "icons", "hicolor", "scalable", "apps", "vscode.svg"), svgDoc)

	// 3. Absolute Icon= path in .desktop entry.
	absIcon := filepath.Join(root, "custom-abs.png")
	writeTestFile(t, absIcon, png64)
	writeTestFile(t, filepath.Join(dataSys, "applications", "absapp.desktop"), []byte("[Desktop Entry]\nName=AbsApp\nIcon="+absIcon+"\n"))

	// 4. Direct icon-name fallback with no .desktop entry (common on Wayland).
	writeTestFile(t, filepath.Join(dataSys, "icons", "hicolor", "64x64", "apps", "org.wayland.direct.png"), png64)

	// 5. Pixmaps fallback.
	writeTestFile(t, filepath.Join(dataSys, "pixmaps", "legacy-tool.png"), png48)
	writeTestFile(t, filepath.Join(dataSys, "applications", "legacy.desktop"), []byte("[Desktop Entry]\nName=Legacy\nIcon=legacy-tool.png\n"))

	t.Run("exact desktop prefers 128px", func(t *testing.T) {
		data, errCode := readAppIconPNG("org.example.Editor", "MyTheme", env)
		if errCode != "" {
			t.Fatalf("errCode = %q", errCode)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 {
			t.Fatalf("size = %v, want 128x128", img.Bounds())
		}
	})

	t.Run("StartupWMClass inherits hicolor SVG and rasterizes to PNG", func(t *testing.T) {
		data, errCode := readAppIconPNG("Code", "MyTheme", env)
		if errCode != "" {
			t.Fatalf("errCode = %q", errCode)
		}
		if driver.SniffImage(data) != "image/png" {
			t.Fatalf("sniffed %q, want image/png", driver.SniffImage(data))
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != driver.DefaultAppIconSize || img.Bounds().Dy() != driver.DefaultAppIconSize {
			t.Fatalf("rasterized SVG size = %v, want %dx%d", img.Bounds(), driver.DefaultAppIconSize, driver.DefaultAppIconSize)
		}
	})

	t.Run("absolute icon path", func(t *testing.T) {
		data, errCode := readAppIconPNG("absapp", "MyTheme", env)
		if errCode != "" || !bytes.Equal(data, png64) {
			t.Fatalf("abs icon = (%d bytes, %q), want png64", len(data), errCode)
		}
	})

	t.Run("direct icon name without desktop file", func(t *testing.T) {
		data, errCode := readAppIconPNG("org.wayland.direct", "MyTheme", env)
		if errCode != "" || !bytes.Equal(data, png64) {
			t.Fatalf("direct icon = (%d bytes, %q), want png64", len(data), errCode)
		}
	})

	t.Run("pixmaps fallback with extension", func(t *testing.T) {
		data, errCode := readAppIconPNG("legacy", "MyTheme", env)
		if errCode != "" || !bytes.Equal(data, png48) {
			t.Fatalf("pixmaps icon = (%d bytes, %q), want png48", len(data), errCode)
		}
	})

	t.Run("missing app returns AppIconNotFound", func(t *testing.T) {
		data, errCode := readAppIconPNG("com.nsgo.does-not-exist", "MyTheme", env)
		if errCode != driver.AppIconNotFound || len(data) != 0 {
			t.Fatalf("missing = (%d bytes, %q), want (0, %q)", len(data), errCode, driver.AppIconNotFound)
		}
	})
}

func TestExecBinaryName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`/usr/bin/firefox %u`, "firefox"},
		{`env GDK_BACKEND=x11 "/opt/My App/my-app" --flag`, "my-app"},
		{`FOO=bar /usr/local/bin/editor`, "editor"},
		{``, ""},
	}
	for _, tc := range cases {
		if got := execBinaryName(tc.in); got != tc.want {
			t.Errorf("execBinaryName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
