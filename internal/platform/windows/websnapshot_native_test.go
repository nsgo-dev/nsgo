//go:build windows

package windows

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebSnapshotWidth snapshots a page taller than its view with and without Width, for both the viewport and the whole document, checking sizes, non-enlargement and colors.
func TestWebSnapshotWidth(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if _, err := findWebView2(); err != nil {
		t.Skip(err)
	}
	const page = `<!doctype html><html style="scrollbar-width:none"><body style="margin:0"><div style="height:2000px;background:#f00"></div><div style="height:2000px;background:#00f"></div></body></html>`
	type shot struct {
		name string
		opts core.WebSnapshot
		img  image.Image
		err  error
	}
	results := make(chan []shot, 1)
	var ref core.Ref
	app := func(*core.Scope) core.Node {
		return core.WebView{Ref: &ref, Source: core.WebHTML(page, ""), Incognito: true, Style: core.Style{Width: core.Pt(200), Height: core.Pt(150)},
			OnLoad: func(core.WebNavigation) {
				var shots []shot
				pending := 0
				take := func(name string, opts core.WebSnapshot) {
					pending++
					ref.Snapshot(opts, func(data []byte, err error) {
						s := shot{name: name, opts: opts, err: err}
						if err == nil {
							s.img, s.err = png.Decode(bytes.NewReader(data))
						}
						shots = append(shots, s)
						if pending--; pending == 0 {
							results <- shots
						}
					})
				}
				take("viewport", core.WebSnapshot{})
				take("viewport, width 100", core.WebSnapshot{Width: 100})
				take("viewport, width -50", core.WebSnapshot{Width: -50})
				take("viewport, width 500", core.WebSnapshot{Width: 500})
				take("full page", core.WebSnapshot{FullPage: true})
				take("full page, width 100", core.WebSnapshot{FullPage: true, Width: 100})
				take("full page, width -50", core.WebSnapshot{FullPage: true, Width: -50})
				take("full page, width 500", core.WebSnapshot{FullPage: true, Width: 500})
			}}
	}
	const title = "Web snapshot width"
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer close(done)
		Run(app, Options{Title: title, Width: 200, Height: 150})
	}()
	hwnd := waitForWindow(t, title, done)
	if hwnd == 0 {
		return
	}
	t.Cleanup(func() {
		postMessageW.Call(hwnd, wmClose, 0, 0)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("the window did not close")
		}
	})
	var shots []shot
	select {
	case shots = <-results:
	case <-time.After(60 * time.Second):
		t.Fatal("the web view answered no snapshots")
	}
	byName := map[string]shot{}
	for _, s := range shots {
		if s.err != nil {
			t.Fatalf("%s: %v", s.name, s.err)
		}
		byName[s.name] = s
	}
	vp := byName["viewport"].img.Bounds()
	fp := byName["full page"].img.Bounds()
	scale := float64(vp.Dx()) / 200
	if scale <= 0 {
		t.Fatalf("viewport snapshot has empty bounds %v", vp)
	}
	for _, name := range []string{"viewport, width -50", "viewport, width 500"} {
		if got := byName[name].img.Bounds(); got != vp {
			t.Errorf("%s: %dx%d pixels, want viewport size %dx%d", name, got.Dx(), got.Dy(), vp.Dx(), vp.Dy())
		}
	}
	for _, name := range []string{"full page, width -50", "full page, width 500"} {
		if got := byName[name].img.Bounds(); got != fp {
			t.Errorf("%s: %dx%d pixels, want full-page size %dx%d", name, got.Dx(), got.Dy(), fp.Dx(), fp.Dy())
		}
	}
	if b := byName["viewport, width 100"].img.Bounds(); float64(b.Dx()) < 100*scale-2 || float64(b.Dx()) > 100*scale+2 {
		t.Errorf("viewport, width 100: %dx%d pixels, want width %g", b.Dx(), b.Dy(), 100*scale)
	} else if b.Dy() <= 0 || b.Dy() >= vp.Dy() {
		t.Errorf("viewport, width 100: height %d, want smaller than %d", b.Dy(), vp.Dy())
	}
	if b := byName["full page, width 100"].img.Bounds(); float64(b.Dx()) < 100*scale-2 || float64(b.Dx()) > 100*scale+2 {
		t.Errorf("full page, width 100: %dx%d pixels, want width %g", b.Dx(), b.Dy(), 100*scale)
	} else {
		wantH := float64(fp.Dy()) * float64(b.Dx()) / float64(fp.Dx())
		if dh := float64(b.Dy()) - wantH; dh < -3 || dh > 3 {
			t.Errorf("full page, width 100: %dx%d pixels, want proportional height %g", b.Dx(), b.Dy(), wantH)
		}
	}
	for _, s := range shots {
		b := s.img.Bounds()
		at := func(y int) string {
			r, g, bl, _ := s.img.At(b.Dx()/2, y).RGBA()
			return fmt.Sprintf("%02x%02x%02x", r>>8, g>>8, bl>>8)
		}
		if top := at(1); top != "ff0000" {
			t.Errorf("%s: top is #%s, want #ff0000", s.name, top)
		}
		if s.opts.FullPage {
			if above, below := at(b.Dy()/2-4), at(b.Dy()/2+4); above != "ff0000" || below != "0000ff" {
				t.Errorf("%s: middle goes from #%s to #%s, want #ff0000 to #0000ff", s.name, above, below)
			}
			if bottom := at(b.Dy() - 2); bottom != "0000ff" {
				t.Errorf("%s: bottom is #%s, want #0000ff", s.name, bottom)
			}
		}
	}
}
