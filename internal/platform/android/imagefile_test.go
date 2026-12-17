//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// imageFiles writes a PNG, an SVG behind a long comment, a KTX2 header and an empty file into a directory.
func imageFiles(t *testing.T) (dir string, pngBytes []byte) {
	t.Helper()
	dir = t.TempDir()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		"a@2x.png":  b.Bytes(),
		"icon.svg":  []byte("<!--" + strings.Repeat("x", 2*imageFileHead) + `--><svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"/>`),
		"tex.ktx2":  {0xAB, 'K', 'T', 'X', ' ', '2', '0', 0xBB, '\r', '\n', 0x1A, '\n', 0},
		"empty.png": nil,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir, b.Bytes()
}

func TestLocalImageSourceNamesRasterFiles(t *testing.T) {
	dir, _ := imageFiles(t)
	pngPath := filepath.Join(dir, "a@2x.png")
	ctx := context.Background()
	for _, uri := range []string{"file://" + filepath.ToSlash(pngPath), pngPath} {
		name, from, ok, err := localImageSource(ctx, driver.ImageSource{URI: uri})
		if err != nil || !ok || from != imageFromFile || name != pngPath {
			t.Fatalf("%s: %q %#x %v %v, want the file's path", uri, name, from, ok, err)
		}
	}
	// What Go prepares or fetches keeps the byte path.
	for _, src := range []driver.ImageSource{
		{URI: filepath.Join(dir, "icon.svg")},
		{URI: filepath.Join(dir, "tex.ktx2")},
		{URI: filepath.Join(dir, "empty.png")},
		{URI: "https://example.com/a.png"},
		{URI: "data:image/png;base64,AAAA"},
		{URI: pngPath, Data: []byte{1}},
		{Data: []byte{1}},
	} {
		if name, _, ok, err := localImageSource(ctx, src); ok || err != nil {
			t.Fatalf("%q: named %q (%v), want the byte path", src.URI, name, err)
		}
	}
	if _, _, _, err := localImageSource(ctx, driver.ImageSource{URI: filepath.Join(dir, "missing.png")}); err == nil {
		t.Fatal("a missing file resolved")
	}
	denied := errors.New("denied")
	src := driver.ImageSource{URI: pngPath}
	driver.SetImageSourceCheck(&src, func(string) error { return denied })
	if _, _, ok, err := localImageSource(ctx, src); ok || !errors.Is(err, denied) {
		t.Fatalf("a refused file: ok %v, err %v", ok, err)
	}
}

func TestLocalImageSourceNamesAPKAssets(t *testing.T) {
	dir, _ := imageFiles(t)
	inAPK, peek := assetsInAPK, peekAsset
	t.Cleanup(func() { assetsInAPK, peekAsset = inAPK, peek })
	assetsInAPK = true
	peekAsset = func(path string, buf []byte) ([]byte, error) {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
		return buf[:copy(buf, data)], err
	}
	ctx := context.Background()
	name, from, ok, err := localImageSource(ctx, driver.ImageSource{URI: "asset:a@2x.png"})
	if err != nil || !ok || from != imageFromAsset || name != "a@2x.png" {
		t.Fatalf("asset: %q %#x %v %v, want the asset's name", name, from, ok, err)
	}
	if _, _, ok, err := localImageSource(ctx, driver.ImageSource{URI: "asset:icon.svg"}); ok || err != nil {
		t.Fatalf("an SVG asset: ok %v, err %v, want the byte path", ok, err)
	}
	if _, _, ok, err := localImageSource(ctx, driver.ImageSource{URI: "asset:../a.png"}); ok || err == nil {
		t.Fatal("an asset outside the assets resolved")
	}
}

// load sends a runtime with capImageFile a file's path, marked on the part byte, and an older one the file's bytes.
func TestLoadSendsAFilesPathOnlyToARuntimeThatReadsIt(t *testing.T) {
	dir, pngBytes := imageFiles(t)
	pngPath := filepath.Join(dir, "a@2x.png")
	for _, capable := range []bool{true, false} {
		pr, pw, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		s := &surface{out: pw}
		s.imageFileCap.Store(capable)
		go s.load(imageLoad{ctx: context.Background(), surface: 1, id: 2, request: 3, source: driver.ImageSource{URI: pngPath}})
		kind, payload, err := readMessage(bufio.NewReader(pr))
		pr.Close()
		pw.Close()
		if err != nil || kind != msgImage {
			t.Fatalf("capable %v: message %d, %v", capable, kind, err)
		}
		r := reader{buf: payload}
		r.u32()
		r.u32()
		r.u32()
		part, scale := r.byte(), r.float()
		r.float()
		r.float()
		body := r.buf[4:]
		wantPart, wantBody := byte(imageSource), pngBytes
		if capable {
			wantPart, wantBody = imageSource|imageFromFile, []byte(pngPath)
		}
		if part != wantPart || scale != 2 || !bytes.Equal(body, wantBody) {
			t.Fatalf("capable %v: part %#x, scale %v, body %q", capable, part, scale, body)
		}
	}
}

func TestCanvasImageFlags(t *testing.T) {
	for _, c := range []struct {
		unavailable bool
		from, want  byte
	}{{false, 0, 0}, {true, 0, 1}, {false, imageFromFile, imageFromFile}, {false, imageFromAsset, imageFromAsset}} {
		if got := canvasImageFlags(c.unavailable, c.from); got != c.want {
			t.Fatalf("canvasImageFlags(%v, %#x) = %#x, want %#x", c.unavailable, c.from, got, c.want)
		}
	}
}
