//go:build linux && !android

package linux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// TestGlycinNetworkFileDecodesOffTheGoHeap decodes files the way a network
// volume's are, from one plain read into GLib memory: to the same pixels as
// glycin reading them through a GFile, with their bytes kept off Go's heap.
func TestGlycinNetworkFileDecodesOffTheGoHeap(t *testing.T) {
	needGlycin(t)
	dir := t.TempDir()
	type spec struct {
		lf   imageload.LocalFile
		w, h int
	}
	var files []spec
	var total uint64
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprintf("%d", i))
		var buf bytes.Buffer
		w, h := 1600, 1200
		if i == 2 {
			w, h = 768, 768
			if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, makeNoisyImage(w, h, uint64(i+7)*0x9e3779b97f4a7c15)); err != nil {
				t.Fatal(err)
			}
		} else if err := jpeg.Encode(&buf, makeNoisyImage(w, h, uint64(i+11)*0xbf58476d1ce4e5b9), &jpeg.Options{Quality: 95}); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(p, false)})
		if err != nil || !ok {
			t.Fatalf("ResolveLocalFile(%s) = %v, %v", p, ok, err)
		}
		files = append(files, spec{lf, w, h})
		total += uint64(lf.Size)
	}
	full := decodeRequest{mode: driver.Contain}
	if pic, err := glycinDecodeNetworkFile(t.Context(), files[0].lf, full, nil); err != nil {
		t.Fatalf("glycinDecodeNetworkFile warm: %v", err)
	} else {
		pic.free()
	}

	samples := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}}
	allocs := func() uint64 { metrics.Read(samples); return samples[0].Value.Uint64() }
	const rounds = 3
	runtime.GC()
	a0 := allocs()
	for range rounds {
		for _, f := range files {
			var loaded int64
			pic, err := glycinDecodeNetworkFile(t.Context(), f.lf, full, func(n, _ int64) { loaded = n })
			if err != nil {
				t.Fatalf("glycinDecodeNetworkFile(%s): %v", f.lf.Path, err)
			}
			if pic.nat() == nil || pic.width != f.w || pic.height != f.h {
				pic.free()
				t.Fatalf("glycinDecodeNetworkFile(%s) = %dx%d native=%v, want %dx%d native", f.lf.Path, pic.width, pic.height, pic.nat() != nil, f.w, f.h)
			}
			viaFile, err := glycinDecodeFile(f.lf.Path, full)
			if err != nil {
				pic.free()
				t.Fatalf("glycinDecodeFile(%s): %v", f.lf.Path, err)
			}
			same := bytes.Equal(pic.pix, viaFile.pix)
			pic.free()
			viaFile.free()
			if !same {
				t.Fatalf("glycinDecodeNetworkFile(%s) decoded other pixels than glycinDecodeFile", f.lf.Path)
			}
			if loaded != f.lf.Size {
				t.Fatalf("progress reached %d of %d bytes", loaded, f.lf.Size)
			}
		}
	}
	got := allocs() - a0
	t.Logf("network-style decode: %d KiB of files (%d rounds), %d KiB on Go's heap", total>>10, rounds, got>>10)
	if limit := total * rounds / 32; got > limit {
		t.Errorf("decoding %d KiB of files allocated %d KiB on Go's heap, want under %d KiB", total*rounds>>10, got>>10, limit>>10)
	}
}

// TestGlycinNetworkFileReadStopsWhenCancelled returns the context's error,
// and the download limit's for a file over it, without decoding.
func TestGlycinNetworkFileReadStopsWhenCancelled(t *testing.T) {
	needGlycin(t)
	p := filepath.Join(t.TempDir(), "a.png")
	if err := os.WriteFile(p, encodedPNG(t, 64, 48, color.NRGBA{255, 0, 0, 255}), 0o600); err != nil {
		t.Fatal(err)
	}
	lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(p, false)})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile = %v, %v", ok, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := glycinDecodeNetworkFile(ctx, lf, decodeRequest{}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("glycinDecodeNetworkFile after cancel = %v, want context.Canceled", err)
	}
	imageload.SetDownloadLimit(lf.Size - 1)
	t.Cleanup(func() { imageload.SetDownloadLimit(0) })
	if _, err := glycinDecodeNetworkFile(t.Context(), lf, decodeRequest{}, nil); !errors.Is(err, imageload.ErrResponseTooLarge) {
		t.Fatalf("glycinDecodeNetworkFile over limit = %v, want ErrResponseTooLarge", err)
	}
}
