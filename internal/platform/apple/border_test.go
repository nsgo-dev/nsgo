//go:build darwin

package apple

import (
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// The from value must outlive the set that replaces and releases the layer's own (#995).
func TestAnimateKeepsTheFromValueAliveAcrossSet(t *testing.T) {
	var retainCount func(uintptr) int
	purego.RegisterLibFunc(&retainCount, load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"), "CFGetRetainCount")
	layer := ffi.GetID(objc.ID(ffi.GetClass("CAShapeLayer")), selNew)
	defer ffi.Send(layer, selRelease)
	path := cgPath(driver.RoundedRect(nil, 0, 0, 10, 10, driver.Corners{}, false, false))
	ffi.SendUintptr(layer, sel("setPath:"), path)
	Release(path)
	old := uintptr(ffi.GetID(layer, sel("path")))
	next := cgPath(driver.RoundedRect(nil, 0, 0, 20, 20, driver.Corners{}, false, false))
	defer Release(next)
	tr := driver.Transition{Duration: time.Second}
	var held int
	animate(layer, "path", &tr, false, func() {
		held = retainCount(old)
		ffi.SendUintptr(layer, sel("setPath:"), next)
	})
	if held < 2 {
		t.Fatalf("the from path had %d references before set replaced it, so set freed it", held)
	}
	anim := ffi.GetIDOfID(layer, sel("animationForKey:"), NSString("nsgo.path"))
	if anim == 0 || ffi.GetID(anim, sel("fromValue")) != objc.ID(old) {
		t.Fatal("the path animation does not start from the old path")
	}
}

func TestMoveBordersAboveBackdropLayer(t *testing.T) {
	layer := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	backdrop := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(layer, selRelease)
	defer ffi.Send(backdrop, selRelease)
	ffi.SendID(layer, sel("addSublayer:"), backdrop)
	setBorders(layer, &driver.ViewStyle{Borders: driver.Edges{Top: 1}, BorderColors: driver.EdgeColors{Top: driver.RGB(0xff0000)}}, &driver.Transition{}, 0)
	r := rings[layer]
	if r == nil || r.sides[0] == 0 {
		t.Fatal("per-side border did not create a ring")
	}
	MoveBorders(layer, backdrop)
	if ffi.GetID(r.sides[0], sel("superlayer")) != backdrop {
		t.Fatal("border remained under the backdrop")
	}
	MoveBorders(layer, 0)
	if ffi.GetID(r.sides[0], sel("superlayer")) != layer {
		t.Fatal("border did not return to the view layer")
	}
	setBorders(layer, &driver.ViewStyle{}, &driver.Transition{}, 0)
}

func TestForgetBordersReleasesSideLayers(t *testing.T) {
	var retainCount func(objc.ID) int
	purego.RegisterLibFunc(&retainCount, load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"), "CFGetRetainCount")
	layer := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(layer, selRelease)
	setBorders(layer, &driver.ViewStyle{Borders: driver.Edges{Top: 1, Bottom: 2}, BorderColors: driver.EdgeColors{Top: driver.RGB(0xff0000), Bottom: driver.RGB(0x0000ff)}}, &driver.Transition{}, 0)
	r := rings[layer]
	if r == nil || r.sides[0] == 0 || r.sides[2] == 0 {
		t.Fatal("per-side border did not create its side layers")
	}
	sides := []objc.ID{r.sides[0], r.sides[2]}
	before := make([]int, len(sides))
	for i, side := range sides {
		ffi.Send(side, sel("retain"))
		defer ffi.Send(side, selRelease)
		before[i] = retainCount(side)
	}
	ForgetBorders(layer)
	if rings[layer] != nil {
		t.Fatal("ForgetBorders kept the ring")
	}
	for i, side := range sides {
		if ffi.GetID(side, sel("superlayer")) != 0 {
			t.Errorf("side %d stayed in the layer tree", i)
		}
		// The layer tree's reference and the ring's are both gone.
		if after := retainCount(side); after > before[i]-2 {
			t.Errorf("side %d kept %d references, had %d with the ring's and the tree's", i, after, before[i])
		}
	}
}
