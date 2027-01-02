//go:build windows

package windows

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAppIconParsingName(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "sample.exe")
	if err := os.WriteFile(exe, []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got, ok := appIconParsingName(exe); !ok || got != exe {
		t.Errorf("existing path = (%q, %v), want (%q, true)", got, ok, exe)
	}
	if got, ok := appIconParsingName(filepath.Join(dir, "missing.exe")); ok || got != "" {
		t.Errorf("missing path = (%q, %v), want (\"\", false)", got, ok)
	}
	if got, ok := appIconParsingName("Microsoft.WindowsCalculator_8wekyb3d8bbwe!App"); !ok || got != `shell:AppsFolder\Microsoft.WindowsCalculator_8wekyb3d8bbwe!App` {
		t.Errorf("AUMID = (%q, %v)", got, ok)
	}
	if got, ok := appIconParsingName(`shell:AppsFolder\Foo!App`); !ok || got != `shell:AppsFolder\Foo!App` {
		t.Errorf("explicit shell path = (%q, %v)", got, ok)
	}
	if got, ok := appIconParsingName("   "); ok || got != "" {
		t.Errorf("blank = (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestHBitmapPixelsToImageAlphaHandling(t *testing.T) {
	// Legacy 24-bit / zero-alpha icon: alpha bytes are 0 while RGB is non-zero -> promoted to opaque.
	legacy := []byte{
		0x10, 0x20, 0x30, 0x00, // BGRA -> R=0x30, G=0x20, B=0x10, A->0xff
		0x00, 0x00, 0x00, 0x00,
	}
	img := hbitmapPixelsToImage(legacy, 2, 1)
	nrgba, ok := img.(*image.NRGBA)
	if !ok {
		t.Fatalf("legacy alpha image type = %T, want *image.NRGBA", img)
	}
	if got := nrgba.NRGBAAt(0, 0); got.R != 0x30 || got.G != 0x20 || got.B != 0x10 || got.A != 0xff {
		t.Errorf("legacy pixel(0,0) = %+v, want {48 32 16 255}", got)
	}
	if got := nrgba.NRGBAAt(1, 0); got.A != 0xff {
		t.Errorf("legacy pixel(1,0).A = %d, want 255", got.A)
	}

	// Straight 32-bit ARGB (R > A) keeps NRGBA without double unpremultiplication.
	straight := []byte{
		0x00, 0x00, 0xff, 0x80, // BGRA -> R=255, G=0, B=0, A=128
	}
	img = hbitmapPixelsToImage(straight, 1, 1)
	nrgba, ok = img.(*image.NRGBA)
	if !ok {
		t.Fatalf("straight alpha image type = %T, want *image.NRGBA", img)
	}
	if got := nrgba.NRGBAAt(0, 0); got.R != 0xff || got.A != 0x80 {
		t.Errorf("straight pixel = %+v, want R=255 A=128", got)
	}

	// Premultiplied 32-bit ARGB uses *image.RGBA so png.Encode unpremultiplies cleanly.
	premul := []byte{
		0x00, 0x40, 0x80, 0x80, // BGRA -> R=128, G=64, B=0, A=128
	}
	img = hbitmapPixelsToImage(premul, 1, 1)
	rgba, ok := img.(*image.RGBA)
	if !ok {
		t.Fatalf("premultiplied alpha image type = %T, want *image.RGBA", img)
	}
	if got := rgba.RGBAAt(0, 0); got.R != 0x80 || got.G != 0x40 || got.A != 0x80 {
		t.Errorf("premul pixel = %+v, want R=128 G=64 A=128", got)
	}
}

func TestReadAppIconNative(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	data, errCode := readAppIconPNG(exe)
	if errCode != "" {
		t.Fatalf("readAppIconPNG(%q) errCode = %q", exe, errCode)
	}
	if driver.SniffImage(data) != "image/png" {
		t.Fatalf("sniffed %q, want image/png", driver.SniffImage(data))
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if img.Bounds().Empty() {
		t.Fatalf("decoded icon has empty bounds %v", img.Bounds())
	}

	if got, code := readAppIconPNG(`C:\nonexistent\nsgo-missing-6506.exe`); code != driver.AppIconNotFound || len(got) != 0 {
		t.Errorf("missing exe = (%d bytes, %q), want (0, %q)", len(got), code, driver.AppIconNotFound)
	}
}
