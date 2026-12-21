//go:build darwin

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestBackgroundTrimOncePerStay(t *testing.T) {
	var b BackgroundTrim
	n := 0
	trim := func() { n++ }
	steps := []struct {
		background bool
		want       int
	}{
		{false, 0}, // shown
		{true, 1},  // hidden: trims
		{true, 1},  // still hidden: no second trim
		{false, 1}, // shown again
		{true, 2},  // hidden again: trims again
	}
	for i, st := range steps {
		b.Sync(st.background, trim)
		if n != st.want {
			t.Fatalf("step %d (background %v): %d trims, want %d", i, st.background, n, st.want)
		}
	}
}

func TestTrimBackgroundCachesDropsDecodedImages(t *testing.T) {
	savedLimit := decodedCache.limit
	SetImageCacheLimit(driver.DefaultImageCacheLimit)
	decodedCache.clear()
	defer func() {
		decodedCache.clear()
		SetImageCacheLimit(savedLimit)
	}()
	src := driver.ImageSource{URI: "asset:/background.png"}
	key, ok := makeDecodedKey(src, request{mode: driver.Contain, view: CGSize{Width: 8, Height: 8}, ratio: 1, scale: 1})
	if !ok {
		t.Fatal("expected cache key")
	}
	d := makeTestCGImage(t, 8, 8)
	decodedCache.put(key, d)
	d.release()
	canvasImages := 0
	TrimBackgroundCaches(func() { canvasImages++ })
	if _, ok := decodedCache.get(key); ok {
		t.Error("the decoded image stayed in the background")
	}
	if canvasImages != 1 {
		t.Errorf("canvas images trimmed %d times, want 1", canvasImages)
	}
	if decodedCache.limit != driver.DefaultImageCacheLimit {
		t.Errorf("the limit became %d", decodedCache.limit)
	}
	TrimBackgroundCaches(nil)
}

func TestEffectTrimReleasesPicturesButNotRunningTransitions(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}
	root := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(root, selRelease)
	ffi.SendRect(root, sel("setFrame:"), Rect(0, 0, 10, 10))
	take := func(p *Picture) {
		t.Helper()
		if !p.Take(root, 0, 0, 10, 10, 1, 0) {
			t.Fatal("no picture")
		}
	}

	fx := &Effect{shader: &driver.Shader{Role: driver.ShaderEffect}}
	defer fx.Close()
	take(&fx.pics[0])
	take(&fx.pics[1])
	fx.Trim()
	for i := range 2 {
		if tex, _, _ := fx.pics[i].Texture(); tex != 0 || fx.pics[i].ctx != 0 {
			t.Errorf("picture %d kept its texture or bitmap", i)
		}
	}
	if !fx.stale {
		t.Error("a trimmed effect does not picture its view again on its next draw")
	}

	tr := &Effect{shader: &driver.Shader{Role: driver.ShaderTransition, Running: true}}
	defer tr.Close()
	take(&tr.pics[0])
	take(&tr.pics[2])
	tr.Trim()
	if tr.pics[0].ctx == 0 || tr.pics[2].ctx == 0 {
		t.Error("a running transition let its pictures go")
	}
}
