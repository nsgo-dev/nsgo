//go:build windows

package windows

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strings"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func TestWICIDs(t *testing.T) {
	for _, test := range []struct {
		name       string
		id         *guid
		documented string
	}{
		{"CLSID_WICImagingFactory", &clsidWICImagingFactory, "{CACAF262-9370-4615-A13B-9F5539DA4C0A}"},
		{"IID_IWICImagingFactory", &iidWICImagingFactory, "{EC5EC8A9-C395-4314-9C77-54D7A935FF70}"},
		{"GUID_WICPixelFormat32bppPBGRA", &guidWICPixelFormat32bppPBGRA, "{6FDDC324-4E03-4BFE-B185-3D77768DC910}"},
	} {
		var want guid
		if hr := ffi.CLSIDFromString(wide(test.documented), unsafe.Pointer(&want)); failed(hr) {
			t.Fatalf("CLSIDFromString(%s): HRESULT %#x", test.documented, uint32(hr))
		}
		if *test.id != want {
			t.Errorf("%s is %s, want %s", test.name, formatGUID(*test.id), test.documented)
		}
	}
}

func TestWICDecodesLocalFilePremultipliedBGRAAndFallsBack(t *testing.T) {
	imageload.Trim()
	t.Cleanup(imageload.Trim)

	dir := t.TempDir()

	// 1. Semi-transparent red PNG decodes through WIC into premultiplied BGRA outside Go's heap.
	pngPath := filepath.Join(dir, "red.png")
	m := image.NewNRGBA(image.Rect(0, 0, 6, 4))
	for i := 0; i < len(m.Pix); i += 4 {
		m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = 255, 0, 0, 128
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, m); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pngPath, pngBuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	pngURI := driver.CanonicalFileURL(pngPath, true)
	lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: pngURI})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile(png) = %v, %v", ok, err)
	}
	pic, err := decodeImageFile(t.Context(), lf, false, nil)
	if err != nil {
		t.Fatalf("decodeImageFile(png): %v", err)
	}
	defer pic.free()
	if pic.width != 6 || pic.height != 4 || pic.native == nil || len(pic.frames) != 1 {
		t.Fatalf("WIC picture = %dx%d native=%v frames=%d", pic.width, pic.height, pic.native != nil, len(pic.frames))
	}
	if got := pic.frames[0].Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] < 126 || got[2] > 129 || got[3] != 128 {
		t.Fatalf("first pixel = %v, want premultiplied BGRA 0 0 ~128 128", got)
	}
	if sz, err := wicSizeFile(pngPath); err != nil || sz != (driver.Size{Width: 6, Height: 4}) {
		t.Fatalf("wicSizeFile = %+v, %v; want 6x4", sz, err)
	}

	// 2. Long-preamble SVG falls back cleanly to imagedecode without polluting imageload LRU.
	svgPath := filepath.Join(dir, "icon.svg")
	svgDoc := "<!-- " + strings.Repeat("x", 5000) + ` --><svg xmlns="http://www.w3.org/2000/svg" width="32" height="16"><rect width="32" height="16" fill="#00ff00"/></svg>`
	if err := os.WriteFile(svgPath, []byte(svgDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	svgURI := driver.CanonicalFileURL(svgPath, true)
	lfSVG, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: svgURI})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile(svg) = %v, %v", ok, err)
	}
	svgPic, err := decodeImageFile(t.Context(), lfSVG, false, nil)
	if err != nil {
		t.Fatalf("decodeImageFile(svg): %v", err)
	}
	if !svgPic.svg || svgPic.size != (driver.Size{Width: 32, Height: 16}) {
		t.Fatalf("svg pic = svg=%v size=%+v, want svg 32x16", svgPic.svg, svgPic.size)
	}
	ev := imageload.InfoWithFile(&driver.MountItem{
		Kind:    driver.ItemImageInfo,
		Count:   1,
		Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: svgURI}},
	}, imageSizeFile, imagedecode.Size)
	if ev.Text != "" || ev.Size != (driver.Size{Width: 32, Height: 16}) {
		t.Fatalf("InfoWithFile(svg) = %+v, want 32x16", ev)
	}

	// 3. Animated GIF falls back to imagedecode when still=false, and decodes frame 0 via WIC when still=true.
	pal := color.Palette{color.Black, color.White}
	g := &gif.GIF{LoopCount: 2}
	for i := range 3 {
		f := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
		f.Pix[0] = uint8(i % 2)
		g.Image = append(g.Image, f)
		g.Delay = append(g.Delay, 20)
	}
	var gb bytes.Buffer
	if err := gif.EncodeAll(&gb, g); err != nil {
		t.Fatal(err)
	}
	gifPath := filepath.Join(dir, "anim.gif")
	if err := os.WriteFile(gifPath, gb.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	lfGif, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(gifPath, true)})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile(gif) = %v, %v", ok, err)
	}
	animPic, err := decodeImageFile(t.Context(), lfGif, false, nil)
	if err != nil {
		t.Fatalf("decodeImageFile(anim gif): %v", err)
	}
	if len(animPic.frames) != 3 || animPic.plays != 3 {
		t.Fatalf("anim gif frames=%d plays=%d, want 3 and 3", len(animPic.frames), animPic.plays)
	}
	stillPic, err := decodeImageFile(t.Context(), lfGif, true, nil)
	if err != nil {
		t.Fatalf("decodeImageFile(still gif): %v", err)
	}
	defer stillPic.free()
	if stillPic.native == nil || len(stillPic.frames) != 1 {
		t.Fatalf("still gif native=%v frames=%d, want native 1 frame", stillPic.native != nil, len(stillPic.frames))
	}

	if imageload.CacheSize() != 0 {
		t.Fatalf("imageload.CacheSize() = %d, want 0", imageload.CacheSize())
	}
}

func makeWICNoisyImage(w, h int, seed uint64) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	x := seed | 1
	for i := 0; i < len(m.Pix); i += 4 {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		m.Pix[i] = byte(x)
		m.Pix[i+1] = byte(x >> 8)
		m.Pix[i+2] = byte(x >> 16)
		m.Pix[i+3] = 255
	}
	return m
}

// TestWICLocalFileDecodingLeavesTheGoHeapAlone verifies that decoding multiple
// multi-megabyte local PNG and JPEG files via file:// URIs uses WIC directly
// from disk into native CoTaskMemAlloc memory, keeping both encoded file bytes
// and decoded pixels off Go's heap and out of imageload's LRU cache.
func TestWICLocalFileDecodingLeavesTheGoHeapAlone(t *testing.T) {
	imageload.Trim()
	t.Cleanup(imageload.Trim)

	dir := t.TempDir()
	type fileSpec struct {
		uri  string
		size int64
		w, h int
	}
	var files []fileSpec
	var setBytes uint64
	for i := range 4 {
		p := filepath.Join(dir, fmt.Sprintf("avatar-%d.png", i))
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := enc.Encode(f, makeWICNoisyImage(768, 768, uint64(i+1)*0x9e3779b97f4a7c15)); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, fileSpec{uri: driver.CanonicalFileURL(p, true), size: info.Size(), w: 768, h: 768})
		setBytes += uint64(info.Size())
	}
	for i := range 2 {
		p := filepath.Join(dir, fmt.Sprintf("photo-%d.jpg", i))
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := jpeg.Encode(f, makeWICNoisyImage(1200, 900, uint64(i+101)*0xbf58476d1ce4e5b9), &jpeg.Options{Quality: 95}); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, fileSpec{uri: driver.CanonicalFileURL(p, true), size: info.Size(), w: 1200, h: 900})
		setBytes += uint64(info.Size())
	}
	if setBytes < 6<<20 {
		t.Fatalf("test fixture total = %d bytes, want >= 6 MiB", setBytes)
	}

	// Warm WIC COM activation once.
	if lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: files[0].uri}); err != nil || !ok {
		t.Fatalf("ResolveLocalFile warm = %v, %v", ok, err)
	} else if pic, err := decodeImageFile(t.Context(), lf, false, nil); err != nil {
		t.Fatalf("decodeImageFile warm: %v", err)
	} else {
		pic.free()
	}

	samples := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}, {Name: "/gc/cycles/total:gc-cycles"}}
	readMetrics := func() (uint64, uint64) {
		metrics.Read(samples)
		return samples[0].Value.Uint64(), samples[1].Value.Uint64()
	}

	const rounds = 4
	totalFileBytes := setBytes * rounds
	var totalPixels uint64

	runtime.GC()
	allocs0, cycles0 := readMetrics()
	for range rounds {
		for _, f := range files {
			lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: f.uri})
			if err != nil || !ok {
				t.Fatalf("ResolveLocalFile(%s) = %v, %v", f.uri, ok, err)
			}
			sz, err := imageSizeFile(lf)
			if err != nil || int(sz.Width) != f.w || int(sz.Height) != f.h {
				t.Fatalf("imageSizeFile(%s) = %+v, %v; want %dx%d", f.uri, sz, err, f.w, f.h)
			}
			pic, err := decodeImageFile(t.Context(), lf, false, nil)
			if err != nil {
				t.Fatalf("decodeImageFile(%s): %v", f.uri, err)
			}
			if pic.native == nil {
				pic.free()
				t.Fatalf("decodeImageFile(%s) did not decode with WIC", f.uri)
			}
			totalPixels += uint64(len(pic.frames[0].Pix))
			pic.free()
		}
	}
	allocs1, cycles1 := readMetrics()
	allocated := allocs1 - allocs0
	cycles := cycles1 - cycles0

	t.Logf("Windows WIC: %d MiB files on disk (%d rounds), %d MiB pixels, %d KiB allocated on Go heap, %d GC cycles",
		totalFileBytes>>20, rounds, totalPixels>>20, allocated>>10, cycles)

	if got := imageload.CacheSize(); got != 0 {
		t.Fatalf("imageload.CacheSize() = %d after local file decodes, want 0", got)
	}
	if allocated > totalFileBytes/32 {
		t.Errorf("decoding %d MiB of local files via WIC allocated %d KiB on Go's heap, want under %d KiB",
			totalFileBytes>>20, allocated>>10, (totalFileBytes/32)>>10)
	}
}
