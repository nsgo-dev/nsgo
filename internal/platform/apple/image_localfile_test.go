//go:build darwin

package apple

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

func makeNoisyImage(w, h int, seed uint64) *image.NRGBA {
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

func writeNoisyPNG(t *testing.T, path string, w, h int, seed uint64) int64 {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, makeNoisyImage(w, h, seed)); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

func writeNoisyJPEG(t *testing.T, path string, w, h int, seed uint64) int64 {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, makeNoisyImage(w, h, seed), &jpeg.Options{Quality: 95}); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

// TestLocalFileDecodingLeavesTheGoHeapAlone verifies that decoding and querying
// multiple multi-megabyte local PNG and JPEG files via file:// URIs uses
// CGImageSourceCreateWithURL directly without copying encoded file bytes onto
// Go's heap or retaining them in imageload's in-memory LRU cache.
func TestLocalFileDecodingLeavesTheGoHeapAlone(t *testing.T) {
	savedLimit := decodedCache.limit
	decodedCache.clear()
	imageload.Trim()
	t.Cleanup(func() {
		decodedCache.setLimit(savedLimit)
		decodedCache.clear()
		imageload.Trim()
	})

	dir := t.TempDir()
	type fileSpec struct {
		uri  string
		path string
		size int64
		w, h int
	}
	var files []fileSpec
	var setBytes uint64
	for i := range 4 {
		p := filepath.Join(dir, fmt.Sprintf("avatar-%d.png", i))
		sz := writeNoisyPNG(t, p, 768, 768, uint64(i+1)*0x9e3779b97f4a7c15)
		files = append(files, fileSpec{
			uri:  driver.CanonicalFileURL(p, false),
			path: p,
			size: sz,
			w:    768,
			h:    768,
		})
		setBytes += uint64(sz)
	}
	for i := range 2 {
		p := filepath.Join(dir, fmt.Sprintf("photo-%d.jpg", i))
		sz := writeNoisyJPEG(t, p, 1200, 900, uint64(i+101)*0xbf58476d1ce4e5b9)
		files = append(files, fileSpec{
			uri:  driver.CanonicalFileURL(p, false),
			path: p,
			size: sz,
			w:    1200,
			h:    900,
		})
		setBytes += uint64(sz)
	}
	if setBytes < 6<<20 {
		t.Fatalf("test fixture total = %d bytes, want >= 6 MiB", setBytes)
	}

	// Thumbnail request matching small avatars (20x20 pt @ 2x) plus full size.
	thumbReq := request{mode: driver.Cover, view: CGSize{Width: 20, Height: 20}, ratio: 2, scale: 1}
	fullReq := request{mode: driver.Contain, scale: 1, ratio: 1}

	// Warm ImageIO framework loading once before measuring.
	if lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: files[0].uri}); err != nil || !ok {
		t.Fatalf("ResolveLocalFile warm = %v, %v", ok, err)
	} else if d, err := decodeFile(t.Context(), lf, thumbReq, nil); err != nil {
		t.Fatalf("decodeFile warm: %v", err)
	} else {
		d.release()
	}

	samples := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}, {Name: "/gc/cycles/total:gc-cycles"}}
	readMetrics := func() (uint64, uint64) {
		metrics.Read(samples)
		return samples[0].Value.Uint64(), samples[1].Value.Uint64()
	}

	const rounds = 4
	totalFileBytes := setBytes * rounds

	runtime.GC()
	allocs0, cycles0 := readMetrics()
	for range rounds {
		for _, f := range files {
			src := driver.ImageSource{URI: f.uri}
			lf, ok, err := imageload.ResolveLocalFile(t.Context(), src)
			if err != nil || !ok {
				t.Fatalf("ResolveLocalFile(%s) = ok=%v err=%v", f.uri, ok, err)
			}
			sz, err := imageSizeFile(lf)
			if err != nil || int(sz.Width) != f.w || int(sz.Height) != f.h {
				t.Fatalf("imageSizeFile(%s) = %+v, %v; want %dx%d", f.uri, sz, err, f.w, f.h)
			}
			dThumb, err := decodeFile(t.Context(), lf, thumbReq, nil)
			if err != nil {
				t.Fatalf("decodeFile(thumb %s): %v", f.uri, err)
			}
			if tw := ffi.CGImageGetWidth(dThumb.image); tw > 64 {
				dThumb.release()
				t.Fatalf("thumbnail width = %d, want <= 64", tw)
			}
			dThumb.release()

			dFull, err := decodeFile(t.Context(), lf, fullReq, nil)
			if err != nil {
				t.Fatalf("decodeFile(full %s): %v", f.uri, err)
			}
			if int(dFull.width) != f.w || int(dFull.height) != f.h {
				dFull.release()
				t.Fatalf("decoded size = %.0fx%.0f, want %dx%d", dFull.width, dFull.height, f.w, f.h)
			}
			dFull.release()
		}
	}
	allocs1, cycles1 := readMetrics()
	directAllocs := allocs1 - allocs0
	directCycles := cycles1 - cycles0

	t.Logf("Apple URL decode: %d MiB files on disk (%d rounds), %d KiB allocated on Go heap, %d GC cycles",
		totalFileBytes>>20, rounds, directAllocs>>10, directCycles)

	if got := imageload.CacheSize(); got != 0 {
		t.Fatalf("imageload.CacheSize() = %d after local file decodes, want 0", got)
	}
	if directAllocs > totalFileBytes/32 {
		t.Errorf("decoding %d MiB of local files via CGImageSourceCreateWithURL allocated %d KiB on Go's heap, want under %d KiB",
			totalFileBytes>>20, directAllocs>>10, (totalFileBytes/32)>>10)
	}

	// Verify the measurement detects heap traffic when bytes are read into Go.
	runtime.GC()
	allocs0, _ = readMetrics()
	for _, f := range files {
		data, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatal(err)
		}
		d, err := decode(t.Context(), data, thumbReq)
		if err != nil {
			t.Fatal(err)
		}
		d.release()
	}
	allocs1, _ = readMetrics()
	byteAllocs := allocs1 - allocs0
	t.Logf("Go-bytes decode (1 round): %d MiB files, %d MiB allocated on Go heap", setBytes>>20, byteAllocs>>20)
	if byteAllocs < setBytes {
		t.Fatalf("reading %d MiB into Go bytes allocated only %d bytes: measurement missed the heap", setBytes, byteAllocs)
	}
}

// TestLocalFileImageViewFormatsAccessAndInvalidation verifies file:// and
// asset: loading through ImageView and ImageInfo, SVG/long-preamble SVG
// fallback, ImageSourceCheck enforcement, and decodedCache invalidation when a
// local file's size or mtime changes on disk.
func TestLocalFileImageViewFormatsAccessAndInvalidation(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	savedLimit := decodedCache.limit
	SetImageCacheLimit(driver.DefaultImageCacheLimit)
	decodedCache.clear()
	imageload.Trim()
	t.Cleanup(func() {
		decodedCache.clear()
		SetImageCacheLimit(savedLimit)
		imageload.Trim()
	})

	dir := t.TempDir()
	resDir := filepath.Join(dir, "res")
	if err := os.MkdirAll(resDir, 0o755); err != nil {
		t.Fatal(err)
	}
	savedRoot := imageload.ResourceRoot
	imageload.ResourceRoot = resDir
	t.Cleanup(func() { imageload.ResourceRoot = savedRoot })

	writeSolidPNG := func(path string, w, h int, c color.NRGBA) {
		t.Helper()
		m := image.NewNRGBA(image.Rect(0, 0, w, h))
		for i := 0; i < len(m.Pix); i += 4 {
			m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = c.R, c.G, c.B, c.A
		}
		var b bytes.Buffer
		if err := png.Encode(&b, m); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	pngPath := filepath.Join(dir, "avatar.png")
	writeSolidPNG(pngPath, 32, 24, color.NRGBA{255, 0, 0, 255})
	fileURI := driver.CanonicalFileURL(pngPath, false)

	assetPNG := filepath.Join(resDir, "badge.png")
	writeSolidPNG(assetPNG, 16, 16, color.NRGBA{0, 255, 0, 255})

	svgPath := filepath.Join(dir, "icon.svg")
	longComment := "<!-- " + strings.Repeat("x", 5000) + " -->"
	svgDoc := longComment + `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="40" height="20" fill="#ff0000"/></svg>`
	if err := os.WriteFile(svgPath, []byte(svgDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	svgURI := driver.CanonicalFileURL(svgPath, false)

	loadInView := func(src driver.ImageSource) (driver.Size, string) {
		t.Helper()
		host := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
		defer ffi.Send(host, selRelease)
		iv := NewImageView(host)
		defer iv.Close()
		var done bool
		var gotSize driver.Size
		var gotErr string
		iv.Dispatch = func(ev driver.Event) {
			switch ev.Kind {
			case driver.EventLoad:
				gotSize = ev.Size
			case driver.EventError:
				gotErr = ev.Text
			case driver.EventLoadEnd:
				done = true
			}
		}
		iv.Configure(&driver.ImageConfig{Source: src, ResizeMode: driver.Contain})
		iv.Layout(CGSize{Width: 64, Height: 64})
		iv.Start(1)
		deadline := time.Now().Add(5 * time.Second)
		for !done {
			runMain()
			if !done {
				if time.Now().After(deadline) {
					t.Fatalf("timed out loading %+v", src)
				}
				time.Sleep(time.Millisecond)
			}
		}
		return gotSize, gotErr
	}

	// 1. Initial file:// load populates decodedCache without polluting imageload LRU.
	sz, errText := loadInView(driver.ImageSource{URI: fileURI})
	if errText != "" || sz != (driver.Size{Width: 32, Height: 24}) {
		t.Fatalf("initial file load = %+v, %q; want 32x24", sz, errText)
	}
	if imageload.CacheSize() != 0 {
		t.Fatalf("imageload.CacheSize() = %d, want 0", imageload.CacheSize())
	}

	// 2. Overwrite the file on disk with different dimensions; decodedCache must invalidate.
	writeSolidPNG(pngPath, 64, 48, color.NRGBA{0, 0, 255, 255})
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(pngPath, future, future); err != nil {
		t.Fatal(err)
	}
	sz, errText = loadInView(driver.ImageSource{URI: fileURI})
	if errText != "" || sz != (driver.Size{Width: 64, Height: 48}) {
		t.Fatalf("after overwrite load = %+v, %q; want 64x48", sz, errText)
	}

	// 3. mtime-only change with identical size also invalidates decodedCache.
	req := request{mode: driver.Contain, view: CGSize{Width: 64, Height: 64}, ratio: 1, scale: 1}
	key, ok := makeDecodedKey(driver.ImageSource{URI: fileURI}, req)
	if !ok {
		t.Fatal("expected cache key")
	}
	if hit, found := decodedCache.get(key); !found {
		t.Fatal("expected decodedCache hit before mtime change")
	} else {
		hit.release()
	}
	later := future.Add(2 * time.Second)
	if err := os.Chtimes(pngPath, later, later); err != nil {
		t.Fatal(err)
	}
	if hit, found := decodedCache.get(key); found {
		hit.release()
		t.Fatal("decodedCache returned stale entry after mtime changed")
	}

	// 4. On-disk asset: loads via CGImageSourceCreateWithURL without LRU retention.
	sz, errText = loadInView(driver.ImageSource{URI: "asset:/badge.png"})
	if errText != "" || sz != (driver.Size{Width: 16, Height: 16}) {
		t.Fatalf("asset load = %+v, %q; want 16x16", sz, errText)
	}
	if imageload.CacheSize() != 0 {
		t.Fatalf("imageload.CacheSize() after asset = %d, want 0", imageload.CacheSize())
	}

	// 5. Long-preamble SVG (>4 KiB comment before <svg) falls back cleanly in both ImageView and ImageInfo.
	sz, errText = loadInView(driver.ImageSource{URI: svgURI})
	if errText != "" || sz != (driver.Size{Width: 40, Height: 20}) {
		t.Fatalf("long-preamble SVG load = %+v, %q; want 40x20", sz, errText)
	}
	infoCh := make(chan driver.Event, 1)
	ImageInfo(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 11, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: svgURI}}}, func(ev driver.Event) {
		infoCh <- ev
	})
	if ev := <-infoCh; ev.Text != "" || ev.Size != (driver.Size{Width: 40, Height: 20}) {
		t.Fatalf("ImageInfo(long SVG) = %+v, want 40x20", ev)
	}

	// 6. ImageInfo on local raster PNG reads dimensions via CGImageSourceCopyPropertiesAtIndex.
	ImageInfo(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 12, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: fileURI}}}, func(ev driver.Event) {
		infoCh <- ev
	})
	if ev := <-infoCh; ev.Text != "" || ev.Size != (driver.Size{Width: 64, Height: 48}) {
		t.Fatalf("ImageInfo(local PNG) = %+v, want 64x48", ev)
	}
	if imageload.CacheSize() != 0 {
		t.Fatalf("imageload.CacheSize() after ImageInfo = %d, want 0", imageload.CacheSize())
	}

	// 7. ImageSourceCheck denies restricted file:// access in both ImageView and ImageInfo.
	denied := driver.ImageSource{URI: fileURI}
	driver.SetImageSourceCheck(&denied, func(string) error {
		return errors.New("access denied by test")
	})
	_, errText = loadInView(denied)
	if !strings.Contains(errText, "access denied by test") {
		t.Fatalf("restricted file load error = %q, want access denied", errText)
	}
	ImageInfo(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 13, Payload: &driver.ImageConfig{Source: denied}}, func(ev driver.Event) {
		infoCh <- ev
	})
	if ev := <-infoCh; !strings.Contains(ev.Text, "access denied by test") {
		t.Fatalf("restricted ImageInfo = %+v, want access denied", ev)
	}

	// 8. LoadStillImage works directly on local file without LRU retention.
	cg, cgSz := LoadStillImage(context.Background(), driver.ImageSource{URI: fileURI})
	if cg == 0 || cgSz.Width != 64 || cgSz.Height != 48 {
		t.Fatalf("LoadStillImage(file) = %#x, %+v; want non-zero 64x48", cg, cgSz)
	}
	Release(cg)
	if imageload.CacheSize() != 0 {
		t.Fatalf("imageload.CacheSize() after LoadStillImage = %d, want 0", imageload.CacheSize())
	}
}
