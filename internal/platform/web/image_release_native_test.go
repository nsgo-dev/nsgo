//go:build js && wasm && nsgotest

package web

import (
	"encoding/json"
	goimage "image"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestReleasedImagesAreCollected shows and lets go of a few hundred images each way the backend loads one and counts the nodes a forced collection leaves. Chromium 159 kept six for every <img> whose src was removed (#6422).
func TestReleasedImagesAreCollected(t *testing.T) {
	if js.Global().Get("nsgoTest").Type() != js.TypeFunction {
		t.Skip("requires the browser test host: run with nsgo test -target web")
	}
	const count = 200
	doc := js.Global().Get("document")
	nodes := func(t *testing.T) int {
		t.Helper()
		// Go's finalizers let go of the elements in a goroutine of their own.
		for range 3 {
			runtime.GC()
			time.Sleep(20 * time.Millisecond)
		}
		data, err := (&testSurface{}).ask(map[string]any{"op": "nodes"})
		if err != nil {
			t.Fatal(err)
		}
		var n int
		if err := json.Unmarshal(data, &n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	wait := func(t *testing.T, what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}
	views := func(t *testing.T, still bool) {
		s := &surface{doc: doc, animator: driver.NewAnimator(nil)}
		var views []*view
		for i, src := range canvastest.CacheSources(count) {
			v := s.create(driver.NodeID(i+1), driver.KindImage)
			s.setImage(v, &driver.ImageConfig{Source: src, Still: still})
			views = append(views, v)
		}
		wait(t, "the image views", func() bool {
			return !slices.ContainsFunc(views, func(v *view) bool { return !v.image.source.loaded })
		})
		for _, v := range views {
			if v.image.source.stillFrame.Truthy() != still {
				t.Fatalf("a view with Still %v has the wrong picture", still)
			}
			v.image.release()
			v.listeners.release()
		}
	}
	for _, tc := range []struct {
		name string
		show func(t *testing.T)
	}{
		{"image view", func(t *testing.T) { views(t, false) }},
		{"still image view", func(t *testing.T) { views(t, true) }},
		{"canvas image", func(t *testing.T) {
			s := &surface{doc: doc}
			v := &view{id: 1}
			var images []*canvasImage
			for _, src := range canvastest.CacheSources(count) {
				images = append(images, s.loadImage(src, v))
			}
			wait(t, "the canvas images", func() bool {
				return !slices.ContainsFunc(images, func(im *canvasImage) bool { return !im.loaded })
			})
			s.canvasImages.clear()
		}},
		{"rendered drawing", func(t *testing.T) {
			var rendered, failed atomic.Int32
			surf, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
				for _, src := range canvastest.CacheSources(count) {
					cx.RenderDrawing(cx.NewDrawing().DrawImage(src, 0, 0), core.Size{Width: 2, Height: 2}, 1, func(_ goimage.Image, err error) {
						if err != nil {
							failed.Add(1)
						}
						rendered.Add(1)
					})
				}
				return core.View{}
			}, testhost.Options{})
			if err != nil {
				t.Fatal(err)
			}
			wait(t, "the drawings", func() bool { surf.Sync(); return rendered.Load() == count })
			if n := failed.Load(); n != 0 {
				t.Fatalf("%d drawings failed", n)
			}
			surf.(*testSurface).s.close()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := nodes(t)
			tc.show(t)
			after := nodes(t)
			t.Logf("%d nodes before %d images, %d after", before, count, after)
			if after-before >= count {
				t.Errorf("%d released images left %d nodes", count, after-before)
			}
		})
	}
}

// TestReleasedImageReportsNothing empties an image's src each way a view does and hears only its loads: the browser answers an empty src with an error of its own.
func TestReleasedImageReportsNothing(t *testing.T) {
	if !js.Global().Get("document").Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	var (
		mu     sync.Mutex
		events []string
		scope  *core.Scope
		source *core.Signal[int]
		still  *core.Signal[bool]
	)
	report := func(kind string) {
		mu.Lock()
		events = append(events, kind)
		mu.Unlock()
	}
	sources := append(canvastest.CacheSources(2),
		core.ImageSource{Pixels: goimage.NewRGBA(goimage.Rect(0, 0, 2, 2))},
		core.ImageSource{URI: "data:image/png;base64,AAAA"})
	native, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		scope = cx
		source = core.NewSignal(cx, 0)
		still = core.NewSignal(cx, true)
		return core.Image{
			SourceFunc: func() core.ImageSource { return sources[source.Get()] },
			StillFunc:  still.Get,
			Style:      core.Style{Width: core.Pt(16), Height: core.Pt(16)},
			OnLoad:     func(core.Size) { report("load") },
			OnError:    func(error) { report("error") },
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	surf := native.(*testSurface)
	defer surf.s.engine.Close()
	var loads []string
	expect := func(what string, n int) {
		t.Helper()
		for range n {
			loads = append(loads, "load")
		}
		got := func() []string {
			mu.Lock()
			defer mu.Unlock()
			return slices.Clone(events)
		}
		for deadline := time.Now().Add(5 * time.Second); len(got()) < len(loads) && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
			surf.Sync()
		}
		// The error of an emptied src takes a task of its own.
		time.Sleep(100 * time.Millisecond)
		surf.Sync()
		if got := got(); !slices.Equal(got, loads) {
			t.Fatalf("%s: the image reported %v, want %v", what, got, loads)
		}
	}
	set := func(f func()) {
		scope.Post(f)
		surf.Sync()
	}
	expect("a captured still", 1)
	set(func() { still.Set(false) })
	expect("the same source moving again", 1)
	set(func() { source.Set(1) })
	expect("another source", 1)
	set(func() { source.Set(2) })
	expect("pixels in place of the source", 0)
	set(func() { source.Set(0) })
	expect("a source again", 1)
	set(func() { source.Set(3) })
	loads = append(loads, "error")
	expect("a broken source", 0)
}

// TestReleaseStopsAnImageLoad lets a picture go while its <img> loads: the load ends there, and no event of it counts.
func TestReleaseStopsAnImageLoad(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	s := &surface{doc: doc, animator: driver.NewAnimator(nil)}
	v := s.create(1, driver.KindImage)
	defer v.listeners.release()
	p := &v.image.source
	var heard []string
	for _, name := range []string{"load", "error"} {
		v.listeners.on(p.img, name, func(js.Value) {
			if name == "load" || p.loading() {
				heard = append(heard, name)
			}
		})
	}
	s.setImage(v, &driver.ImageConfig{Source: canvastest.CacheSources(1)[0]})
	// The browser starts a load in a microtask, which runs before the promise answers.
	if _, err := await(js.Global().Get("Promise").Call("resolve")); err != nil {
		t.Fatal(err)
	}
	if p.loaded {
		t.Skip("the image loaded before its release")
	}
	v.image.release()
	time.Sleep(100 * time.Millisecond)
	if len(heard) != 0 || p.loaded || hasSource(p.img) || !p.img.Get("complete").Bool() || p.img.Get("naturalWidth").Int() != 0 {
		t.Fatalf("a released load went on: heard %v, loaded %v, complete %v", heard, p.loaded, p.img.Get("complete"))
	}
}
