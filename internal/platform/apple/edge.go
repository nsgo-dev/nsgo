//go:build darwin

package apple

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var selSetHidden = sel("setHidden:")

// ScrollEdge is what macOS and iOS draw of a scroll edge effect over their
// blur, alike: the tint of the background the content scrolls over and a
// hard edge's hairline. Its layers are in the band's own space; the platform
// puts them over its blur.
type ScrollEdge struct {
	Tint, Line objc.ID
}

// Paint lays the layers out for edge e at side s, in a band of w by h
// points, y growing down.
func (p *ScrollEdge) Paint(e *driver.ScrollEdge, s driver.Side, w, h float64) {
	if p.Tint == 0 {
		p.Tint = ffi.GetID(objc.ID(Class("CAGradientLayer")), selNew)
		p.Line = ffi.GetID(objc.ID(Class("CALayer")), selNew)
	}
	x0, y0, x1, y1 := driver.EdgeLine(s)
	gradient := func(g objc.ID, stops ...driver.GradientStop) {
		ffi.SendRect(g, selSetFrame, CGRect{Size: CGSize{Width: w, Height: h}})
		paintGradient(g, &driver.GradientPaint{X0: x0, Y0: y0, X1: x1, Y1: y1, Stops: stops}, w, h)
	}
	soft := e.Drawn() == driver.EdgeEffectSoft
	if soft {
		gradient(p.Tint, e.SoftTint(driver.EdgeTint)...)
	} else {
		tint := e.Tint.Faded(driver.EdgeTint)
		gradient(p.Tint, driver.GradientStop{Color: tint}, driver.GradientStop{Color: tint, Offset: 1})
	}
	line := driver.HairlineRect(s, driver.Size{Width: driver.Points(w), Height: driver.Points(h)})
	ffi.SendRect(p.Line, selSetFrame, CGRect{Origin: CGPoint{X: float64(line.Origin.X), Y: float64(line.Origin.Y)},
		Size: CGSize{Width: float64(line.Size.Width), Height: float64(line.Size.Height)}})
	c := CGColor(e.Line)
	ffi.SendUintptr(p.Line, selSetBackgroundColor, c)
	Release(c)
	ffi.SendBool(p.Line, selSetHidden, soft)
}

// Show shows the tint and the hairline at strength k (driver.EdgeStrength)
// of what Paint drew.
func (p *ScrollEdge) Show(k float32) {
	ffi.SendFloat32(p.Tint, selSetOpacity, k)
	ffi.SendFloat32(p.Line, selSetOpacity, k)
}

// Release releases the layers.
func (p *ScrollEdge) Release() {
	for _, l := range []*objc.ID{&p.Tint, &p.Line} {
		if *l != 0 {
			ffi.Send(*l, selRemoveFromSuper)
			ffi.Send(*l, selRelease)
			*l = 0
		}
	}
}

// variableBlurSpread is how much wider Core Animation's variable blur
// spreads than its Gaussian blur, whose radius is the standard deviation,
// of the same radius: measured on macOS 27.
const variableBlurSpread = 2

// EdgeBlur returns a CABackdropLayer's filters for effect d at side s: a blur growing toward a soft side, or an even one. SetEdgeBlur sets its strength.
func EdgeBlur(s driver.Side, d driver.EdgeEffect) objc.ID {
	var f objc.ID
	if d != driver.EdgeEffectSoft {
		f = gaussianBackdropFilter(float64(driver.HardEdgeBlur))
	} else {
		f = ffi.GetIDOfID(objc.ID(Class("CAFilter")), sel("filterWithType:"), NSString("variableBlur"))
		ffi.SendIDID(f, sel("setValue:forKey:"), nsNumber(float64(driver.SoftEdgeBlur/variableBlurSpread)), NSString("inputRadius"))
		ffi.SendIDID(f, sel("setValue:forKey:"), fadeImage(s), NSString("inputMaskImage"))
		normalizeEdges(f)
	}
	ffi.SendID(f, sel("setName:"), NSString(edgeFilter))
	return ffi.GetIDOfID(objc.ID(Class("NSArray")), sel("arrayWithObject:"), f)
}

// edgeFilter names an edge's blur filter, whose radius SetEdgeBlur sets
// through its layer.
const edgeFilter = "edge"

// SetEdgeBlur sets the blur EdgeBlur made for effect d on backdrop to
// strength k (driver.EdgeStrength) of its whole radius.
func SetEdgeBlur(backdrop objc.ID, d driver.EdgeEffect, k float32) {
	r := float64(driver.HardEdgeBlur)
	if d == driver.EdgeEffectSoft {
		r = float64(driver.SoftEdgeBlur / variableBlurSpread)
	}
	ffi.SendIDID(backdrop, sel("setValue:forKeyPath:"), nsNumber(r*float64(k)), NSString("filters."+edgeFilter+".inputRadius"))
}

// GaussianBackdrop returns a CABackdropLayer's filters for an even blur of radius points, the standard deviation as CSS's blur() has it: hard scroll edges and backdrop blurs. The array is autoreleased.
func GaussianBackdrop(radius float64) objc.ID {
	return ffi.GetIDOfID(objc.ID(Class("NSArray")), sel("arrayWithObject:"), gaussianBackdropFilter(radius))
}

func gaussianBackdropFilter(radius float64) objc.ID {
	f := ffi.GetIDOfID(objc.ID(Class("CAFilter")), sel("filterWithType:"), NSString("gaussianBlur"))
	ffi.SendIDID(f, sel("setValue:forKey:"), nsNumber(radius), NSString("inputRadius"))
	normalizeEdges(f)
	return f
}

// colorMatrixType is the Objective-C type of QuartzCore's CAColorMatrix: twenty floats, the red, green, blue and alpha rows with each row's bias last, as driver.ColorMatrix lays them out.
var colorMatrixType = []byte("{CAColorMatrix=ffffffffffffffffffff}\x00")

// BackdropFilters returns a CABackdropLayer's filters for filters: their widest blur, then their color filters as one matrix, the order Windows draws them in; 0 when they change nothing. CAFilter's colorMatrix reads the matrix as a CAColorMatrix under inputColorMatrix and ignores Core Image's inputRVector keys. Drop shadows are left out, as CSS's backdrop-filter has no shadow to draw. The array is autoreleased.
func BackdropFilters(filters []driver.Filter) objc.ID {
	matrix, color, blur, _ := driver.SplitFilters(filters)
	if !color && blur <= 0 {
		return 0
	}
	list := ffi.GetID(objc.ID(Class("NSMutableArray")), sel("array"))
	if blur > 0 {
		ffi.SendID(list, selAddObject, gaussianBackdropFilter(float64(blur)))
	}
	if color {
		ffi.SendID(list, selAddObject, colorMatrixFilter(matrix))
	}
	return list
}

// layerFilters returns a layer's Core Animation filters on iOS: the color
// filters as one matrix, then the widest blur, the order macOS's Core Image
// filters take; 0 for none. The blur leaves its edges unnormalized, so
// what the layer draws spreads past its bounds and fades out, as CSS's
// filter: blur() does. The array is autoreleased.
func layerFilters(matrix driver.ColorMatrix, color bool, blur driver.Points) objc.ID {
	if !color && blur <= 0 {
		return 0
	}
	list := ffi.GetID(objc.ID(Class("NSMutableArray")), sel("array"))
	if color {
		ffi.SendID(list, selAddObject, colorMatrixFilter(matrix))
	}
	if blur > 0 {
		f := ffi.GetIDOfID(objc.ID(Class("CAFilter")), sel("filterWithType:"), NSString("gaussianBlur"))
		ffi.SendIDID(f, selSetValueForKey, nsNumber(float64(blur)), NSString("inputRadius"))
		ffi.SendID(list, selAddObject, f)
	}
	return list
}

// colorMatrixFilter returns an autoreleased CAFilter that draws through
// matrix.
func colorMatrixFilter(matrix driver.ColorMatrix) objc.ID {
	f := ffi.GetIDOfID(objc.ID(Class("CAFilter")), sel("filterWithType:"), NSString("colorMatrix"))
	// NSValue copies the bytes it is given.
	value := ffi.GetIDOfPtrPtr(objc.ID(Class("NSValue")), sel("valueWithBytes:objCType:"), unsafe.Pointer(&matrix), unsafe.Pointer(&colorMatrixType[0]))
	ffi.SendIDID(f, selSetValueForKey, value, NSString("inputColorMatrix"))
	return f
}

// nsNumber returns an autoreleased NSNumber of f.
func nsNumber(f float64) objc.ID {
	return ffi.GetIDOfFloat(objc.ID(Class("NSNumber")), sel("numberWithDouble:"), f)
}

// normalizeEdges makes what is past a backdrop's edges blur in as if it went on, as AppKit's edges have it, rather than as clear.
func normalizeEdges(f objc.ID) {
	ffi.SendIDID(f, sel("setValue:forKey:"), ffi.GetIDOfBool(objc.ID(Class("NSNumber")), sel("numberWithBool:"), true), NSString("inputNormalizeEdges"))
}

// fadeImages are the soft edges' masks, by side, made on first use.
var fadeImages [4]objc.ID

// fadeImage returns the soft edge's mask at side s, which the variable
// blur stretches over the band.
func fadeImage(s driver.Side) objc.ID {
	if fadeImages[s] == 0 {
		fadeImages[s] = objc.ID(FadeImage(s))
	}
	return fadeImages[s]
}

// FadeImage returns a new CGImage of a soft edge's fade at side s, 64
// pixels along the band and 1 across: opaque at the side, falling off as
// the square of the way across to clear at the other end, for a variable
// blur to stretch over its band as its mask. The caller releases it.
func FadeImage(s driver.Side) uintptr {
	const n = 64
	pix := make([]byte, 4*n)
	for i := range n {
		// The image's pixels run from its top or left.
		a := (float64(i) + 0.5) / n
		if s == driver.SideTop || s == driver.SideLeft {
			a = 1 - a
		}
		// Most of the blur is under the bars, as AppKit's: past them,
		// its tail blurs only a little.
		a *= a
		v := byte(a*255 + 0.5)
		pix[4*i], pix[4*i+1], pix[4*i+2], pix[4*i+3] = v, v, v, v
	}
	w, h := 1, n
	if s == driver.SideLeft || s == driver.SideRight {
		w, h = n, 1
	}
	data := ffi.CFDataCreate(0, &pix[0], len(pix))
	defer Release(data)
	provider := ffi.CGDataProviderCreateWithCFData(data)
	defer Release(provider)
	const premultipliedLast = 1
	return ffi.CGImageCreate(w, h, 8, 32, w*4, srgb, premultipliedLast, provider, 0, true, 0)
}
