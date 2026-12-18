//go:build windows

package windows

import (
	"bytes"
	"context"
	"errors"
	"image/jpeg"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

func writeNetworkJPEG(t *testing.T, dir string, w, h int) imageload.LocalFile {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, makeWICNoisyImage(w, h, uint64(w*h)), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "photo.jpg")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(p, true)})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile(%s) = %v, %v", p, ok, err)
	}
	return lf
}

// TestWICNetworkFileDecodesOffTheGoHeap decodes a file the way a network
// volume's is, from one plain read into native memory: to the same pixels as
// WIC reading it from its path, with its bytes kept off Go's heap.
func TestWICNetworkFileDecodesOffTheGoHeap(t *testing.T) {
	lf := writeNetworkJPEG(t, t.TempDir(), 1600, 1200)
	request := imageDecodeRequest{still: true}
	if pic, err := wicDecodeNetworkFile(t.Context(), lf, request, nil); err != nil {
		t.Fatalf("wicDecodeNetworkFile warm: %v", err)
	} else {
		pic.free()
	}
	samples := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}}
	allocs := func() uint64 { metrics.Read(samples); return samples[0].Value.Uint64() }
	const rounds = 4
	runtime.GC()
	a0 := allocs()
	for range rounds {
		var loaded int64
		pic, err := wicDecodeNetworkFile(t.Context(), lf, request, func(n, _ int64) { loaded = n })
		if err != nil {
			t.Fatalf("wicDecodeNetworkFile: %v", err)
		}
		if pic.native == nil || pic.width != 1600 || pic.height != 1200 {
			pic.free()
			t.Fatalf("wicDecodeNetworkFile = %dx%d native=%v, want 1600x1200 native", pic.width, pic.height, pic.native != nil)
		}
		if loaded != lf.Size {
			pic.free()
			t.Fatalf("progress reached %d of %d bytes", loaded, lf.Size)
		}
		pic.free()
	}
	got := allocs() - a0
	total := uint64(lf.Size) * rounds
	t.Logf("network-style decode: %d KiB of files, %d KiB on Go's heap", total>>10, got>>10)
	if got > total/32 {
		t.Errorf("decoding %d KiB of files allocated %d KiB on Go's heap, want under %d KiB", total>>10, got>>10, total/32>>10)
	}
	pic, err := wicDecodeNetworkFile(t.Context(), lf, request, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pic.free()
	viaPath, err := wicDecodeFile(lf.Path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer viaPath.free()
	if !bytes.Equal(pic.frames[0].Pix, viaPath.frames[0].Pix) {
		t.Fatal("wicDecodeNetworkFile decoded other pixels than CreateDecoderFromFilename")
	}
}

// TestWICNetworkFileReadStopsWhenCancelled returns the context's error, and
// the download limit's for a file over it, without decoding.
func TestWICNetworkFileReadStopsWhenCancelled(t *testing.T) {
	lf := writeNetworkJPEG(t, t.TempDir(), 64, 48)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := wicDecodeNetworkFile(ctx, lf, imageDecodeRequest{still: true}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("wicDecodeNetworkFile after cancel = %v, want context.Canceled", err)
	}
	imageload.SetDownloadLimit(lf.Size - 1)
	t.Cleanup(func() { imageload.SetDownloadLimit(0) })
	if _, err := wicDecodeNetworkFile(t.Context(), lf, imageDecodeRequest{still: true}, nil); !errors.Is(err, imageload.ErrResponseTooLarge) {
		t.Fatalf("wicDecodeNetworkFile over limit = %v, want ErrResponseTooLarge", err)
	}
}

// TestWICDecodesAUNCFile decodes a file reached through this machine's
// administrative share, a remote drive to Windows, through an image view's
// file path.
func TestWICDecodesAUNCFile(t *testing.T) {
	lf := writeNetworkJPEG(t, t.TempDir(), 320, 240)
	vol := filepath.VolumeName(lf.Path)
	if len(vol) != 2 || vol[1] != ':' {
		t.Skipf("%s is not on a drive letter", lf.Path)
	}
	unc := `\\localhost\` + strings.ToUpper(vol[:1]) + `$` + lf.Path[2:]
	if _, err := os.Stat(unc); err != nil {
		t.Skipf("the administrative share is not reachable: %v", err)
	}
	if !imageload.OnNetworkVolume(unc) {
		t.Fatalf("OnNetworkVolume(%s) = false, want true", unc)
	}
	ulf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(unc, true)})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile(%s) = %v, %v", unc, ok, err)
	}
	var loaded int64
	pic, err := decodeImageFileRequest(t.Context(), ulf, imageDecodeRequest{}, func(n, _ int64) { loaded = n })
	if err != nil {
		t.Fatalf("decodeImageFileRequest(%s): %v", unc, err)
	}
	defer pic.free()
	if pic.native == nil || pic.width != 320 || pic.height != 240 || loaded != ulf.Size {
		t.Fatalf("decodeImageFileRequest(%s) = %dx%d native=%v progress %d of %d", unc, pic.width, pic.height, pic.native != nil, loaded, ulf.Size)
	}
}
