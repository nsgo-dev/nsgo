//go:build darwin

package apple

import (
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The from value must outlive the set that replaces and releases the layer's own (#995).
func TestAnimateKeepsTheFromValueAliveAcrossSet(t *testing.T) {
	var retainCount func(uintptr) int
	purego.RegisterLibFunc(&retainCount, load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"), "CFGetRetainCount")
	layer := objc.ID(objc.GetClass("CAShapeLayer")).Send(selNew)
	defer layer.Send(selRelease)
	path := cgPath(driver.RoundedRect(nil, 0, 0, 10, 10, driver.Corners{}, false, false))
	layer.Send(sel("setPath:"), path)
	Release(path)
	old := uintptr(layer.Send(sel("path")))
	next := cgPath(driver.RoundedRect(nil, 0, 0, 20, 20, driver.Corners{}, false, false))
	defer Release(next)
	tr := driver.Transition{Duration: time.Second}
	var held int
	animate(layer, "path", &tr, false, func() {
		held = retainCount(old)
		layer.Send(sel("setPath:"), next)
	})
	if held < 2 {
		t.Fatalf("the from path had %d references before set replaced it, so set freed it", held)
	}
	anim := layer.Send(sel("animationForKey:"), NSString("nsgo.path"))
	if anim == 0 || anim.Send(sel("fromValue")) != objc.ID(old) {
		t.Fatal("the path animation does not start from the old path")
	}
}

// A border is over the children and the backdrop, as the layer's own is.
func TestSideBordersAreOverChildren(t *testing.T) {
	for name, style := range map[string]driver.BorderStyle{"solid": 0, "dashed": driver.BorderDashed} {
		layer := objc.ID(objc.GetClass("CALayer")).Send(selNew)
		defer layer.Send(selRelease)
		layer.Send(sel("setBounds:"), CGRect{Size: CGSize{Width: 40, Height: 40}})
		child := objc.ID(objc.GetClass("CALayer")).Send(selNew)
		defer child.Send(selRelease)
		vs := driver.ViewStyle{Opacity: 1, BorderStyle: style, Borders: driver.Edges{Top: 4}, BorderColors: driver.EdgeColors{Top: driver.RGB(0xff0000)}}
		StyleLayer(layer, nil, &vs, 0)
		defer ForgetDecor(layer)
		layer.Send(sel("addSublayer:"), child)
		sides := layer.Send(sel("sublayers"))
		over := 0
		for i := range objc.Send[int](sides, sel("count")) {
			if l := sides.Send(sel("objectAtIndex:"), i); l != child && objc.Send[float64](l, sel("zPosition")) > 0 {
				over++
			}
		}
		if over != 1 {
			t.Errorf("%s: %d layers over the child, want the top side's", name, over)
		}
	}
}

func TestForgetBordersReleasesSideLayers(t *testing.T) {
	var retainCount func(objc.ID) int
	purego.RegisterLibFunc(&retainCount, load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"), "CFGetRetainCount")
	layer := objc.ID(objc.GetClass("CALayer")).Send(selNew)
	defer layer.Send(selRelease)
	setBorders(layer, &driver.ViewStyle{Borders: driver.Edges{Top: 1, Bottom: 2}, BorderColors: driver.EdgeColors{Top: driver.RGB(0xff0000), Bottom: driver.RGB(0x0000ff)}}, &driver.Transition{}, 0)
	r := rings[layer]
	if r == nil || r.sides[0] == 0 || r.sides[2] == 0 {
		t.Fatal("per-side border did not create its side layers")
	}
	sides := []objc.ID{r.sides[0], r.sides[2]}
	before := make([]int, len(sides))
	for i, side := range sides {
		side.Send(sel("retain"))
		defer side.Send(selRelease)
		before[i] = retainCount(side)
	}
	ForgetBorders(layer)
	if rings[layer] != nil {
		t.Fatal("ForgetBorders kept the ring")
	}
	for i, side := range sides {
		if side.Send(sel("superlayer")) != 0 {
			t.Errorf("side %d stayed in the layer tree", i)
		}
		// The layer tree's reference and the ring's are both gone.
		if after := retainCount(side); after > before[i]-2 {
			t.Errorf("side %d kept %d references, had %d with the ring's and the tree's", i, after, before[i])
		}
	}
}
