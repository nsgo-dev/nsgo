//go:build darwin

package apple

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// TestNetworkFileDecodeSpeed compares decoding JPEGs on a network volume from
// their paths (ImageIO's own reads) and from one plain read, on files not read
// for a while: the decode, a second reader of the same file afterwards, and
// small reads of other files made meanwhile (as a grid's thumbnails are).
// NSGO_TEST_NETWORK_JPEGS names a directory of at least 24 such JPEGs.
func TestNetworkFileDecodeSpeed(t *testing.T) {
	dir := os.Getenv("NSGO_TEST_NETWORK_JPEGS")
	if dir == "" {
		t.Skip("NSGO_TEST_NETWORK_JPEGS not set")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		if strings.EqualFold(filepath.Ext(e.Name()), ".jpg") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	// NSGO_TEST_NETWORK_RANGE="from:to" picks files[from:to], for files not read before.
	if r := os.Getenv("NSGO_TEST_NETWORK_RANGE"); r != "" {
		var from, to int
		if _, err := fmt.Sscanf(r, "%d:%d", &from, &to); err == nil && 0 <= from && from < to && to <= len(files) {
			files = files[from:to]
		}
	}
	if len(files) < 24 {
		t.Skipf("%d JPEGs in %s, want 24", len(files), dir)
	}
	ensureImageIO()
	stage := request{mode: driver.Contain, view: CGSize{Width: 1600, Height: 1000}, ratio: 2, scale: 1}
	type result struct{ decode, second, small []float64 }
	res := map[string]*result{"path": {}, "plain": {}}
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	// Small reads go to files and offsets never read before in this run.
	pool := files[len(files)/2:]
	next := 0
	var poolMu sync.Mutex
	smallTarget := func() (string, int64, bool) {
		poolMu.Lock()
		defer poolMu.Unlock()
		if next >= len(pool)*12 {
			return "", 0, false
		}
		f, off := pool[next%len(pool)], int64(next/len(pool))*(1<<20)
		next++
		return f, off, true
	}
	const batch = 3 // photos decoded at once, as decoding ahead does
	decodes := files[:len(files)/2]
	for b := 0; b+batch <= len(decodes); b += batch {
		mode := "path"
		if (b/batch)%2 == 1 {
			mode = "plain"
		}
		var small []float64
		stop := make(chan struct{})
		var bg sync.WaitGroup
		bg.Go(func() {
			buf := make([]byte, 64<<10)
			for {
				select {
				case <-stop:
					return
				default:
				}
				p, off, ok := smallTarget()
				if !ok {
					return
				}
				f, err := os.Open(p)
				if err != nil {
					return
				}
				t0 := time.Now()
				_, _ = f.ReadAt(buf, off)
				small = append(small, ms(time.Since(t0)))
				f.Close()
			}
		})
		var wg sync.WaitGroup
		durs := make([]float64, batch)
		errs := make([]error, batch)
		for i := range batch {
			p := decodes[b+i]
			wg.Go(func() {
				lf, ok, err := imageload.ResolveLocalFile(t.Context(), driver.ImageSource{URI: driver.CanonicalFileURL(p, false)})
				if err != nil {
					errs[i] = err
					return
				}
				if !ok {
					errs[i] = fmt.Errorf("ResolveLocalFile(%s) returned ok=false", p)
					return
				}
				t0 := time.Now()
				var d decoded
				if mode == "path" {
					d, err = decodeFileViaURL(lf, stage)
				} else {
					d, err = decodeNetworkFile(t.Context(), lf, stage, nil)
				}
				durs[i] = ms(time.Since(t0))
				errs[i] = err
				if err == nil {
					d.release()
				}
			})
		}
		wg.Wait()
		close(stop)
		bg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Fatalf("%s decode %s: %v", mode, decodes[b+i], err)
			}
		}
		r := res[mode]
		r.decode = append(r.decode, durs...)
		r.small = append(r.small, small...)
		// A second reader of each: its bytes again, as an inspector reads them.
		for i := range batch {
			t1 := time.Now()
			if _, err := os.ReadFile(decodes[b+i]); err != nil {
				t.Fatal(err)
			}
			r.second = append(r.second, ms(time.Since(t1)))
		}
	}
	med := func(v []float64) float64 {
		if len(v) == 0 {
			return 0
		}
		s := slices.Clone(v)
		slices.Sort(s)
		return s[len(s)/2]
	}
	p95 := func(v []float64) float64 {
		if len(v) == 0 {
			return 0
		}
		s := slices.Clone(v)
		slices.Sort(s)
		return s[len(s)*95/100]
	}
	for _, mode := range []string{"path", "plain"} {
		r := res[mode]
		t.Logf("%-5s decode p50 %6.1f ms (max %6.1f) · second read p50 %6.1f ms · small reads meanwhile p50 %5.1f p95 %5.1f ms (n=%d)",
			mode, med(r.decode), slices.Max(r.decode), med(r.second), med(r.small), p95(r.small), len(r.small))
	}
}

// decodeFileViaURL decodes lf from its path through ImageIO, as decodeFile
// does for a file on a local volume.
func decodeFileViaURL(lf imageload.LocalFile, r request) (decoded, error) {
	u := cfFileURL(lf.Path)
	if u == 0 {
		return decoded{}, fmt.Errorf("cfFileURL(%s) failed", lf.Path)
	}
	defer Release(u)
	src := ffi.CGImageSourceCreateWithURL(u, 0)
	if src == 0 {
		return decoded{}, fmt.Errorf("CGImageSourceCreateWithURL(%s) failed", lf.Path)
	}
	defer Release(src)
	return decodeImageSource(src, r)
}
