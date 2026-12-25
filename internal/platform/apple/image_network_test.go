//go:build darwin

package apple

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// TestNetworkVolumeDetection sees a temporary directory as local, and the
// directory NSGO_TEST_NETWORK_DIR names (a mounted SMB, AFP or NFS share) as
// not, when it is set.
func TestNetworkVolumeDetection(t *testing.T) {
	if onNetworkVolume(t.TempDir()) {
		t.Errorf("onNetworkVolume(TempDir) = true, want false")
	}
	if dir := os.Getenv("NSGO_TEST_NETWORK_DIR"); dir != "" && !onNetworkVolume(dir) {
		t.Errorf("onNetworkVolume(%s) = false, want true", dir)
	}
}

// TestNetworkFileDecodesOffTheGoHeap decodes files the way a network volume's
// are, from one plain read into CoreFoundation memory: to the same sizes as
// ImageIO reading them from their paths, with their bytes kept off Go's heap.
func TestNetworkFileDecodesOffTheGoHeap(t *testing.T) {
	dir := t.TempDir()
	type spec struct {
		path string
		size int64
		w, h int
	}
	var files []spec
	var total uint64
	for i, name := range []string{"a.jpg", "b.jpg", "c.png"} {
		p := filepath.Join(dir, name)
		var sz int64
		if filepath.Ext(name) == ".png" {
			sz = writeNoisyPNG(t, p, 768, 768, uint64(i+7)*0x9e3779b97f4a7c15)
			files = append(files, spec{p, sz, 768, 768})
		} else {
			sz = writeNoisyJPEG(t, p, 1600, 1200, uint64(i+11)*0xbf58476d1ce4e5b9)
			files = append(files, spec{p, sz, 1600, 1200})
		}
		total += uint64(sz)
	}
	resolve := func(p string) imageload.LocalFile {
		lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(p, false)})
		if err != nil || !ok {
			t.Fatalf("ResolveLocalFile(%s) = %v, %v", p, ok, err)
		}
		return lf
	}
	full := request{mode: driver.Contain, scale: 1, ratio: 1}
	thumb := request{mode: driver.Cover, view: CGSize{Width: 32, Height: 32}, ratio: 2, scale: 1}

	ensureImageIO()
	if d, err := decodeNetworkFile(t.Context(), resolve(files[0].path), thumb, nil); err != nil {
		t.Fatalf("decodeNetworkFile warm: %v", err)
	} else {
		d.release()
	}

	samples := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}}
	allocs := func() uint64 { metrics.Read(samples); return samples[0].Value.Uint64() }
	const rounds = 3
	runtime.GC()
	a0 := allocs()
	for range rounds {
		for _, f := range files {
			lf := resolve(f.path)
			var loaded int64
			d, err := decodeNetworkFile(t.Context(), lf, full, func(n, _ int64) { loaded = n })
			if err != nil {
				t.Fatalf("decodeNetworkFile(%s): %v", f.path, err)
			}
			if int(d.width) != f.w || int(d.height) != f.h {
				d.release()
				t.Fatalf("decodeNetworkFile(%s) = %.0fx%.0f, want %dx%d", f.path, d.width, d.height, f.w, f.h)
			}
			d.release()
			if loaded != f.size {
				t.Fatalf("progress reached %d of %d bytes", loaded, f.size)
			}
			viaURL, err := decodeFile(t.Context(), lf, full, nil)
			if err != nil {
				t.Fatalf("decodeFile(%s): %v", f.path, err)
			}
			if viaURL.width != float64(f.w) || viaURL.height != float64(f.h) {
				t.Errorf("decodeFile(%s) = %.0fx%.0f, want %dx%d", f.path, viaURL.width, viaURL.height, f.w, f.h)
			}
			viaURL.release()
		}
	}
	got := allocs() - a0
	t.Logf("network-style decode: %d KiB of files (%d rounds), %d KiB on Go's heap", total>>10, rounds, got>>10)
	if limit := total * rounds / 32; got > limit {
		t.Errorf("decoding %d KiB of files allocated %d KiB on Go's heap, want under %d KiB", total*rounds>>10, got>>10, limit>>10)
	}
}

// TestNetworkFileReadStopsWhenCancelled returns the context's error and opens
// or reads nothing once the load is cancelled.
func TestNetworkFileReadStopsWhenCancelled(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.jpg")
	writeNoisyJPEG(t, p, 640, 480, 3)
	lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(p, false)})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile = %v, %v", ok, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	ensureImageIO()
	if _, err := decodeNetworkFile(ctx, lf, request{mode: driver.Contain, scale: 1, ratio: 1}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("decodeNetworkFile after cancel = %v, want context.Canceled", err)
	}
	missing := imageload.LocalFile{Path: filepath.Join(t.TempDir(), "missing.jpg"), Size: 1024}
	if _, err := decodeNetworkFile(ctx, missing, request{mode: driver.Contain, scale: 1, ratio: 1}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("decodeNetworkFile(missing) after cancel = %v, want context.Canceled", err)
	}
}

// TestNetworkFileEnforcesDownloadLimit refuses files larger than
// imageload.DownloadLimit without reading them.
func TestNetworkFileEnforcesDownloadLimit(t *testing.T) {
	p := filepath.Join(t.TempDir(), "big.jpg")
	sz := writeNoisyJPEG(t, p, 640, 480, 5)
	lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(p, false)})
	if err != nil || !ok {
		t.Fatalf("ResolveLocalFile = %v, %v", ok, err)
	}
	imageload.SetDownloadLimit(sz - 1)
	t.Cleanup(func() { imageload.SetDownloadLimit(0) })
	ensureImageIO()
	if _, err := decodeNetworkFile(t.Context(), lf, request{mode: driver.Contain, scale: 1, ratio: 1}, nil); !errors.Is(err, imageload.ErrResponseTooLarge) {
		t.Fatalf("decodeNetworkFile over limit = %v, want ErrResponseTooLarge", err)
	}
}
