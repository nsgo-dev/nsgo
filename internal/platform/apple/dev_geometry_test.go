//go:build darwin

package apple

import (
	"math"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestLayerBoundsIncludeTransforms(t *testing.T) {
	root := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(root, selRelease)
	child := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(child, selRelease)
	ffi.SendRect(root, sel("setBounds:"), Rect(0, 0, 300, 250))
	ffi.SendRect(child, sel("setBounds:"), Rect(0, 0, 40, 20))
	ffi.SendPoint(child, sel("setAnchorPoint:"), CGPoint{})
	ffi.SendPoint(child, sel("setPosition:"), CGPoint{X: 20, Y: 30})
	ffi.SendID(root, sel("addSublayer:"), child)
	ffi.SendTransform3D(child, sel("setTransform:"), transform3D{M11: 2, M22: 2, M33: 1, M44: 1, M41: -20, M42: -10})
	want := driver.Bounds{Origin: driver.Point{X: 0, Y: 20}, Size: driver.Size{Width: 80, Height: 40}}
	if got, ok := LayerBounds(child, root); !ok || got != want {
		t.Fatalf("native layer bounds = %v, %v; want %v", got, ok, want)
	}
}

func TestLayerGeometryAnimationIgnoresOpacity(t *testing.T) {
	layer := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(layer, selRelease)
	animation := func(path string) objc.ID {
		a := ffi.GetIDOfID(objc.ID(Class("CABasicAnimation")), sel("animationWithKeyPath:"), NSString(path))
		ffi.SendFloat(a, sel("setDuration:"), float64(10))
		return a
	}
	ffi.SendIDID(layer, selAddAnimation, animation("opacity"), NSString("fade"))
	if LayerGeometryAnimating(layer) {
		t.Fatal("an opacity-only animation keeps the geometry clock running")
	}
	ffi.SendIDID(layer, selAddAnimation, animation("transform"), NSString("move"))
	if !LayerGeometryAnimating(layer) {
		t.Fatal("a transform animation was not observed")
	}
}

func TestLayerGeometryEndingLeavesEndlessKeyframesOut(t *testing.T) {
	layer := ffi.GetID(objc.ID(ffi.GetClass("CALayer")), selNew)
	defer ffi.Send(layer, selRelease)
	animation := ffi.GetIDOfID(objc.ID(Class("CABasicAnimation")), sel("animationWithKeyPath:"), NSString("transform"))
	ffi.SendFloat(animation, sel("setDuration:"), float64(10))
	ffi.SendFloat32(animation, sel("setRepeatCount:"), float32(math.Inf(1)))
	ffi.SendIDID(layer, selAddAnimation, animation, NSString("endless"))
	if LayerGeometryEnding(layer) || !LayerGeometryAnimating(layer) {
		t.Fatal("endless geometry must run the display clock but leave app tests settled")
	}
	ffi.SendFloat32(animation, sel("setRepeatCount:"), float32(0))
	ffi.SendIDID(layer, selAddAnimation, animation, NSString("finite"))
	if !LayerGeometryEnding(layer) {
		t.Fatal("finite native transform animation must keep app tests settling")
	}
}
