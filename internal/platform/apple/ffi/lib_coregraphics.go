//go:build darwin

package ffi

import "unsafe"

// CoreGraphics' functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreGraphicsCalls interface {
	//c0:fn symCGBitmapContextCreateImage
	CGBitmapContextCreateImage(ctx uintptr) uintptr
	//c0:fn symCGContextDrawImage
	CGContextDrawImage(ctx uintptr, r CGRect, image uintptr)
	//c0:fn symCGContextDrawLayerInRect
	CGContextDrawLayerInRect(ctx uintptr, r CGRect, layer uintptr)
	//c0:fn symCGContextDrawPDFPage
	CGContextDrawPDFPage(ctx uintptr, page uintptr)
	//c0:fn symCGDataProviderCopyData
	CGDataProviderCopyData(a0 uintptr) uintptr
	//c0:fn symCGDataProviderCreateWithCFData
	CGDataProviderCreateWithCFData(data uintptr) uintptr
	//c0:fn symCGFontCreateWithDataProvider
	CGFontCreateWithDataProvider(provider uintptr) uintptr
	//c0:fn symCGImageCreate
	CGImageCreate(w int, h int, bits int, pixelBits int, row int, space uintptr, info uint32, provider uintptr, decode uintptr, interpolate bool, intent int32) uintptr
	//c0:fn symCGImageCreateCopyWithColorSpace
	CGImageCreateCopyWithColorSpace(image uintptr, space uintptr) uintptr
	//c0:fn symCGLayerCreateWithContext
	CGLayerCreateWithContext(ctx uintptr, w float64, h float64, aux uintptr) uintptr
	//c0:fn symCGLayerGetContext
	CGLayerGetContext(layer uintptr) uintptr
	//c0:fn symCGPDFDocumentCreateWithProvider
	CGPDFDocumentCreateWithProvider(provider uintptr) uintptr
	//c0:fn symCGPDFDocumentGetPage
	CGPDFDocumentGetPage(doc uintptr, number uintptr) uintptr
	//c0:fn symCGPDFPageGetBoxRect
	CGPDFPageGetBoxRect(page uintptr, box int32) CGRect
}

// CoreGraphics' functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreGraphicsLeaves interface {
	// CoreGraphics draws into a context and changes its state, path and clip
	// in C alone: NSGo draws only colors, gradients and paths, none of which
	// call Go.
	//c0:fn symCGContextAddArc
	CGContextAddArc(ctx uintptr, x float64, y float64, r float64, a0 float64, a1 float64, clockwise int32)
	//c0:fn symCGContextAddCurveToPoint
	CGContextAddCurveToPoint(ctx uintptr, x1 float64, y1 float64, x2 float64, y2 float64, x float64, y float64)
	//c0:fn symCGContextAddEllipseInRect
	CGContextAddEllipseInRect(ctx uintptr, r CGRect)
	//c0:fn symCGContextAddLineToPoint
	CGContextAddLineToPoint(ctx uintptr, x float64, y float64)
	//c0:fn symCGContextAddLines
	CGContextAddLines(ctx uintptr, points *CGPoint, count uintptr)
	//c0:fn symCGContextAddPath
	CGContextAddPath(ctx uintptr, path uintptr)
	//c0:fn symCGContextAddQuadCurveToPoint
	CGContextAddQuadCurveToPoint(ctx uintptr, cx float64, cy float64, x float64, y float64)
	//c0:fn symCGContextAddRect
	CGContextAddRect(ctx uintptr, r CGRect)
	//c0:fn symCGContextAddRects
	CGContextAddRects(ctx uintptr, rects *CGRect, count uintptr)
	//c0:fn symCGContextBeginPath
	CGContextBeginPath(ctx uintptr)
	//c0:fn symCGContextBeginTransparencyLayer
	CGContextBeginTransparencyLayer(ctx uintptr, aux uintptr)
	//c0:fn symCGContextBeginTransparencyLayerWithRect
	CGContextBeginTransparencyLayerWithRect(ctx uintptr, r CGRect, aux uintptr)
	//c0:fn symCGContextClearRect
	CGContextClearRect(ctx uintptr, r CGRect)
	//c0:fn symCGContextClip
	CGContextClip(ctx uintptr)
	//c0:fn symCGContextClipToMask
	CGContextClipToMask(ctx uintptr, r CGRect, mask uintptr)
	//c0:fn symCGContextClipToRect
	CGContextClipToRect(ctx uintptr, r CGRect)
	//c0:fn symCGContextClosePath
	CGContextClosePath(ctx uintptr)
	//c0:fn symCGContextConcatCTM
	CGContextConcatCTM(ctx uintptr, m AffineTransform)
	//c0:fn symCGContextCopyPath
	CGContextCopyPath(ctx uintptr) uintptr
	//c0:fn symCGContextDrawConicGradient
	CGContextDrawConicGradient(ctx uintptr, gradient uintptr, x float64, y float64, angle float64)
	//c0:fn symCGContextDrawLinearGradient
	CGContextDrawLinearGradient(ctx uintptr, gradient uintptr, x0 float64, y0 float64, x1 float64, y1 float64, options uint32)
	//c0:fn symCGContextDrawRadialGradient
	CGContextDrawRadialGradient(ctx uintptr, gradient uintptr, x0 float64, y0 float64, r0 float64, x1 float64, y1 float64, r1 float64, options uint32)
	//c0:fn symCGContextEOClip
	CGContextEOClip(ctx uintptr)
	//c0:fn symCGContextEOFillPath
	CGContextEOFillPath(ctx uintptr)
	//c0:fn symCGContextEndTransparencyLayer
	CGContextEndTransparencyLayer(ctx uintptr)
	//c0:fn symCGContextFillPath
	CGContextFillPath(ctx uintptr)
	//c0:fn symCGContextFillRect
	CGContextFillRect(ctx uintptr, r CGRect)
	//c0:fn symCGContextGetCTM
	CGContextGetCTM(ctx uintptr) AffineTransform
	//c0:fn symCGContextGetClipBoundingBox
	CGContextGetClipBoundingBox(ctx uintptr) CGRect
	//c0:fn symCGContextGetPathBoundingBox
	CGContextGetPathBoundingBox(ctx uintptr) CGRect
	//c0:fn symCGContextIsPathEmpty
	CGContextIsPathEmpty(ctx uintptr) bool
	//c0:fn symCGContextMoveToPoint
	CGContextMoveToPoint(ctx uintptr, x float64, y float64)
	//c0:fn symCGContextReplacePathWithStrokedPath
	CGContextReplacePathWithStrokedPath(ctx uintptr)
	//c0:fn symCGContextRestoreGState
	CGContextRestoreGState(a0 uintptr)
	//c0:fn symCGContextRotateCTM
	CGContextRotateCTM(ctx uintptr, a float64)
	//c0:fn symCGContextSaveGState
	CGContextSaveGState(a0 uintptr)
	//c0:fn symCGContextScaleCTM
	CGContextScaleCTM(ctx uintptr, x float64, y float64)
	//c0:fn symCGContextSetAllowsFontSmoothing
	CGContextSetAllowsFontSmoothing(ctx uintptr, allow bool)
	//c0:fn symCGContextSetAllowsFontSubpixelQuantization
	CGContextSetAllowsFontSubpixelQuantization(ctx uintptr, allows int32)
	//c0:fn symCGContextSetAlpha
	CGContextSetAlpha(ctx uintptr, a float64)
	//c0:fn symCGContextSetBlendMode
	CGContextSetBlendMode(ctx uintptr, mode int32)
	//c0:fn symCGContextSetFillColorWithColor
	CGContextSetFillColorWithColor(ctx uintptr, color uintptr)
	//c0:fn symCGContextSetInterpolationQuality
	CGContextSetInterpolationQuality(ctx uintptr, quality int32)
	//c0:fn symCGContextSetLineCap
	CGContextSetLineCap(ctx uintptr, c int32)
	//c0:fn symCGContextSetLineDash
	CGContextSetLineDash(ctx uintptr, phase float64, lengths *float64, count uintptr)
	//c0:fn symCGContextSetLineJoin
	CGContextSetLineJoin(ctx uintptr, j int32)
	//c0:fn symCGContextSetLineWidth
	CGContextSetLineWidth(ctx uintptr, w float64)
	//c0:fn symCGContextSetMiterLimit
	CGContextSetMiterLimit(ctx uintptr, l float64)
	//c0:fn symCGContextSetShadowWithColor
	CGContextSetShadowWithColor(ctx uintptr, offset CGSize, blur float64, color uintptr)
	//c0:fn symCGContextSetShouldSmoothFonts
	CGContextSetShouldSmoothFonts(ctx uintptr, smooth bool)
	//c0:fn symCGContextSetShouldSubpixelQuantizeFonts
	CGContextSetShouldSubpixelQuantizeFonts(ctx uintptr, should int32)
	//c0:fn symCGContextSetStrokeColorWithColor
	CGContextSetStrokeColorWithColor(ctx uintptr, color uintptr)
	//c0:fn symCGContextSetTextDrawingMode
	CGContextSetTextDrawingMode(ctx uintptr, mode int32)
	//c0:fn symCGContextSetTextMatrix
	CGContextSetTextMatrix(ctx uintptr, m AffineTransform)
	//c0:fn symCGContextSetTextPosition
	CGContextSetTextPosition(ctx uintptr, x float64, y float64)
	//c0:fn symCGContextStrokePath
	CGContextStrokePath(ctx uintptr)
	//c0:fn symCGContextTranslateCTM
	CGContextTranslateCTM(ctx uintptr, x float64, y float64)

	// CoreGraphics paths are built and read in C alone.
	//c0:fn symCGPathAddCurveToPoint
	CGPathAddCurveToPoint(path uintptr, m uintptr, x1 float64, y1 float64, x2 float64, y2 float64, x float64, y float64)
	//c0:fn symCGPathAddLineToPoint
	CGPathAddLineToPoint(path uintptr, m uintptr, x float64, y float64)
	//c0:fn symCGPathAddPath
	CGPathAddPath(path uintptr, m *AffineTransform, sub uintptr)
	//c0:fn symCGPathAddRects
	CGPathAddRects(path uintptr, m *AffineTransform, rects *CGRect, count uintptr)
	//c0:fn symCGPathCloseSubpath
	CGPathCloseSubpath(path uintptr)
	//c0:fn symCGPathCreateMutable
	CGPathCreateMutable() uintptr
	//c0:fn symCGPathCreateWithRect
	CGPathCreateWithRect(rect CGRect, transform uintptr) uintptr
	//c0:fn symCGPathCreateWithRoundedRect
	CGPathCreateWithRoundedRect(r CGRect, rw float64, rh float64, transform uintptr) uintptr
	//c0:fn symCGPathMoveToPoint
	CGPathMoveToPoint(path uintptr, m uintptr, x float64, y float64)
	//c0:fn symCGPathRelease
	CGPathRelease(a0 uintptr)

	// CoreGraphics colors, color spaces and gradients are created and read
	// in C alone.
	//c0:fn symCGColorSpaceCreateDeviceRGB
	CGColorSpaceCreateDeviceRGB() uintptr
	//c0:fn symCGColorSpaceCreateWithName
	CGColorSpaceCreateWithName(name uintptr) uintptr
	//c0:fn symCGColorSpaceGetModel
	CGColorSpaceGetModel(space uintptr) int32
	//c0:fn symCGColorSpaceGetName
	CGColorSpaceGetName(cs uintptr) uintptr
	//c0:fn symCGGradientCreateWithColorComponents
	CGGradientCreateWithColorComponents(space uintptr, components *float64, locations *float64, count uintptr) uintptr

	// Bitmap contexts and images are created and read in C alone.
	//c0:fn symCGBitmapContextCreate
	CGBitmapContextCreate(data uintptr, w uintptr, h uintptr, bits uintptr, row uintptr, space uintptr, info uint32) uintptr
	//c0:fn symCGBitmapContextGetBitmapInfo
	CGBitmapContextGetBitmapInfo(ctx uintptr) uint32
	//c0:fn symCGBitmapContextGetBitsPerComponent
	CGBitmapContextGetBitsPerComponent(ctx uintptr) uintptr
	//c0:fn symCGBitmapContextGetBitsPerPixel
	CGBitmapContextGetBitsPerPixel(ctx uintptr) uintptr
	//c0:fn symCGBitmapContextGetBytesPerRow
	CGBitmapContextGetBytesPerRow(ctx uintptr) uintptr
	//c0:fn symCGBitmapContextGetColorSpace
	CGBitmapContextGetColorSpace(ctx uintptr) uintptr
	//c0:fn symCGBitmapContextGetData
	CGBitmapContextGetData(ctx uintptr) unsafe.Pointer
	//c0:fn symCGBitmapContextGetHeight
	CGBitmapContextGetHeight(ctx uintptr) uintptr
	//c0:fn symCGBitmapContextGetWidth
	CGBitmapContextGetWidth(ctx uintptr) uintptr
	//c0:fn symCGImageCreateWithImageInRect
	CGImageCreateWithImageInRect(image uintptr, r CGRect) uintptr
	//c0:fn symCGImageGetAlphaInfo
	CGImageGetAlphaInfo(a0 uintptr) uint32
	//c0:fn symCGImageGetBitsPerComponent
	CGImageGetBitsPerComponent(a0 uintptr) int
	//c0:fn symCGImageGetBytesPerRow
	CGImageGetBytesPerRow(a0 uintptr) int
	//c0:fn symCGImageGetColorSpace
	CGImageGetColorSpace(a0 uintptr) uintptr
	//c0:fn symCGImageGetDataProvider
	CGImageGetDataProvider(a0 uintptr) uintptr
	//c0:fn symCGImageGetHeight
	CGImageGetHeight(a0 uintptr) int
	//c0:fn symCGImageGetWidth
	CGImageGetWidth(a0 uintptr) int
}

// HasCGBitmapContextCreate reports whether CGBitmapContextCreate exists, once LoadCoreGraphics has run.
func HasCGBitmapContextCreate() bool { return symCGBitmapContextCreate != 0 }

// HasCGContextDrawConicGradient reports whether CGContextDrawConicGradient exists, once LoadCoreGraphics has run.
func HasCGContextDrawConicGradient() bool { return symCGContextDrawConicGradient != 0 }

// HasCGContextGetClipBoundingBox reports whether CGContextGetClipBoundingBox exists, once LoadCoreGraphics has run.
func HasCGContextGetClipBoundingBox() bool { return symCGContextGetClipBoundingBox != 0 }

// HasCGContextSetFillColorWithColor reports whether CGContextSetFillColorWithColor exists, once LoadCoreGraphics has run.
func HasCGContextSetFillColorWithColor() bool { return symCGContextSetFillColorWithColor != 0 }

// HasCGContextSetStrokeColorWithColor reports whether CGContextSetStrokeColorWithColor exists, once LoadCoreGraphics has run.
func HasCGContextSetStrokeColorWithColor() bool { return symCGContextSetStrokeColorWithColor != 0 }

// HasCGImageCreateWithImageInRect reports whether CGImageCreateWithImageInRect exists, once LoadCoreGraphics has run.
func HasCGImageCreateWithImageInRect() bool { return symCGImageCreateWithImageInRect != 0 }

// HasCGImageGetBytesPerRow reports whether CGImageGetBytesPerRow exists, once LoadCoreGraphics has run.
func HasCGImageGetBytesPerRow() bool { return symCGImageGetBytesPerRow != 0 }

var (
	symCGBitmapContextCreate                      uintptr
	symCGBitmapContextCreateImage                 uintptr
	symCGBitmapContextGetBitmapInfo               uintptr
	symCGBitmapContextGetBitsPerComponent         uintptr
	symCGBitmapContextGetBitsPerPixel             uintptr
	symCGBitmapContextGetBytesPerRow              uintptr
	symCGBitmapContextGetColorSpace               uintptr
	symCGBitmapContextGetData                     uintptr
	symCGBitmapContextGetHeight                   uintptr
	symCGBitmapContextGetWidth                    uintptr
	symCGColorSpaceCreateDeviceRGB                uintptr
	symCGColorSpaceCreateWithName                 uintptr
	symCGColorSpaceGetModel                       uintptr
	symCGColorSpaceGetName                        uintptr
	symCGContextAddArc                            uintptr
	symCGContextAddCurveToPoint                   uintptr
	symCGContextAddEllipseInRect                  uintptr
	symCGContextAddLineToPoint                    uintptr
	symCGContextAddLines                          uintptr
	symCGContextAddPath                           uintptr
	symCGContextAddQuadCurveToPoint               uintptr
	symCGContextAddRect                           uintptr
	symCGContextAddRects                          uintptr
	symCGContextBeginPath                         uintptr
	symCGContextBeginTransparencyLayer            uintptr
	symCGContextBeginTransparencyLayerWithRect    uintptr
	symCGContextClearRect                         uintptr
	symCGContextClip                              uintptr
	symCGContextClipToMask                        uintptr
	symCGContextClipToRect                        uintptr
	symCGContextClosePath                         uintptr
	symCGContextConcatCTM                         uintptr
	symCGContextCopyPath                          uintptr
	symCGContextDrawConicGradient                 uintptr
	symCGContextDrawImage                         uintptr
	symCGContextDrawLayerInRect                   uintptr
	symCGContextDrawLinearGradient                uintptr
	symCGContextDrawPDFPage                       uintptr
	symCGContextDrawRadialGradient                uintptr
	symCGContextEOClip                            uintptr
	symCGContextEOFillPath                        uintptr
	symCGContextEndTransparencyLayer              uintptr
	symCGContextFillPath                          uintptr
	symCGContextFillRect                          uintptr
	symCGContextGetCTM                            uintptr
	symCGContextGetClipBoundingBox                uintptr
	symCGContextGetPathBoundingBox                uintptr
	symCGContextIsPathEmpty                       uintptr
	symCGContextMoveToPoint                       uintptr
	symCGContextReplacePathWithStrokedPath        uintptr
	symCGContextRestoreGState                     uintptr
	symCGContextRotateCTM                         uintptr
	symCGContextSaveGState                        uintptr
	symCGContextScaleCTM                          uintptr
	symCGContextSetAllowsFontSmoothing            uintptr
	symCGContextSetAllowsFontSubpixelQuantization uintptr
	symCGContextSetAlpha                          uintptr
	symCGContextSetBlendMode                      uintptr
	symCGContextSetFillColorWithColor             uintptr
	symCGContextSetInterpolationQuality           uintptr
	symCGContextSetLineCap                        uintptr
	symCGContextSetLineDash                       uintptr
	symCGContextSetLineJoin                       uintptr
	symCGContextSetLineWidth                      uintptr
	symCGContextSetMiterLimit                     uintptr
	symCGContextSetShadowWithColor                uintptr
	symCGContextSetShouldSmoothFonts              uintptr
	symCGContextSetShouldSubpixelQuantizeFonts    uintptr
	symCGContextSetStrokeColorWithColor           uintptr
	symCGContextSetTextDrawingMode                uintptr
	symCGContextSetTextMatrix                     uintptr
	symCGContextSetTextPosition                   uintptr
	symCGContextStrokePath                        uintptr
	symCGContextTranslateCTM                      uintptr
	symCGDataProviderCopyData                     uintptr
	symCGDataProviderCreateWithCFData             uintptr
	symCGFontCreateWithDataProvider               uintptr
	symCGGradientCreateWithColorComponents        uintptr
	symCGImageCreate                              uintptr
	symCGImageCreateCopyWithColorSpace            uintptr
	symCGImageCreateWithImageInRect               uintptr
	symCGImageGetAlphaInfo                        uintptr
	symCGImageGetBitsPerComponent                 uintptr
	symCGImageGetBytesPerRow                      uintptr
	symCGImageGetColorSpace                       uintptr
	symCGImageGetDataProvider                     uintptr
	symCGImageGetHeight                           uintptr
	symCGImageGetWidth                            uintptr
	symCGLayerCreateWithContext                   uintptr
	symCGLayerGetContext                          uintptr
	symCGPDFDocumentCreateWithProvider            uintptr
	symCGPDFDocumentGetPage                       uintptr
	symCGPDFPageGetBoxRect                        uintptr
	symCGPathAddCurveToPoint                      uintptr
	symCGPathAddLineToPoint                       uintptr
	symCGPathAddPath                              uintptr
	symCGPathAddRects                             uintptr
	symCGPathCloseSubpath                         uintptr
	symCGPathCreateMutable                        uintptr
	symCGPathCreateWithRect                       uintptr
	symCGPathCreateWithRoundedRect                uintptr
	symCGPathMoveToPoint                          uintptr
	symCGPathRelease                              uintptr
)

func init() {
	coreGraphicsLib.bind(&symCGBitmapContextCreate, "CGBitmapContextCreate")
	coreGraphicsLib.bind(&symCGBitmapContextCreateImage, "CGBitmapContextCreateImage")
	coreGraphicsLib.bind(&symCGBitmapContextGetBitmapInfo, "CGBitmapContextGetBitmapInfo")
	coreGraphicsLib.bind(&symCGBitmapContextGetBitsPerComponent, "CGBitmapContextGetBitsPerComponent")
	coreGraphicsLib.bind(&symCGBitmapContextGetBitsPerPixel, "CGBitmapContextGetBitsPerPixel")
	coreGraphicsLib.bind(&symCGBitmapContextGetBytesPerRow, "CGBitmapContextGetBytesPerRow")
	coreGraphicsLib.bind(&symCGBitmapContextGetColorSpace, "CGBitmapContextGetColorSpace")
	coreGraphicsLib.bind(&symCGBitmapContextGetData, "CGBitmapContextGetData")
	coreGraphicsLib.bind(&symCGBitmapContextGetHeight, "CGBitmapContextGetHeight")
	coreGraphicsLib.bind(&symCGBitmapContextGetWidth, "CGBitmapContextGetWidth")
	coreGraphicsLib.bind(&symCGColorSpaceCreateDeviceRGB, "CGColorSpaceCreateDeviceRGB")
	coreGraphicsLib.bind(&symCGColorSpaceCreateWithName, "CGColorSpaceCreateWithName")
	coreGraphicsLib.bind(&symCGColorSpaceGetModel, "CGColorSpaceGetModel")
	coreGraphicsLib.bind(&symCGColorSpaceGetName, "CGColorSpaceGetName")
	coreGraphicsLib.bind(&symCGContextAddArc, "CGContextAddArc")
	coreGraphicsLib.bind(&symCGContextAddCurveToPoint, "CGContextAddCurveToPoint")
	coreGraphicsLib.bind(&symCGContextAddEllipseInRect, "CGContextAddEllipseInRect")
	coreGraphicsLib.bind(&symCGContextAddLineToPoint, "CGContextAddLineToPoint")
	coreGraphicsLib.bind(&symCGContextAddLines, "CGContextAddLines")
	coreGraphicsLib.bind(&symCGContextAddPath, "CGContextAddPath")
	coreGraphicsLib.bind(&symCGContextAddQuadCurveToPoint, "CGContextAddQuadCurveToPoint")
	coreGraphicsLib.bind(&symCGContextAddRect, "CGContextAddRect")
	coreGraphicsLib.bind(&symCGContextAddRects, "CGContextAddRects")
	coreGraphicsLib.bind(&symCGContextBeginPath, "CGContextBeginPath")
	coreGraphicsLib.bind(&symCGContextBeginTransparencyLayer, "CGContextBeginTransparencyLayer")
	coreGraphicsLib.bind(&symCGContextBeginTransparencyLayerWithRect, "CGContextBeginTransparencyLayerWithRect")
	coreGraphicsLib.bind(&symCGContextClearRect, "CGContextClearRect")
	coreGraphicsLib.bind(&symCGContextClip, "CGContextClip")
	coreGraphicsLib.bind(&symCGContextClipToMask, "CGContextClipToMask")
	coreGraphicsLib.bind(&symCGContextClipToRect, "CGContextClipToRect")
	coreGraphicsLib.bind(&symCGContextClosePath, "CGContextClosePath")
	coreGraphicsLib.bind(&symCGContextConcatCTM, "CGContextConcatCTM")
	coreGraphicsLib.bind(&symCGContextCopyPath, "CGContextCopyPath")
	coreGraphicsLib.bind(&symCGContextDrawConicGradient, "CGContextDrawConicGradient")
	coreGraphicsLib.bind(&symCGContextDrawImage, "CGContextDrawImage")
	coreGraphicsLib.bind(&symCGContextDrawLayerInRect, "CGContextDrawLayerInRect")
	coreGraphicsLib.bind(&symCGContextDrawLinearGradient, "CGContextDrawLinearGradient")
	coreGraphicsLib.bind(&symCGContextDrawPDFPage, "CGContextDrawPDFPage")
	coreGraphicsLib.bind(&symCGContextDrawRadialGradient, "CGContextDrawRadialGradient")
	coreGraphicsLib.bind(&symCGContextEOClip, "CGContextEOClip")
	coreGraphicsLib.bind(&symCGContextEOFillPath, "CGContextEOFillPath")
	coreGraphicsLib.bind(&symCGContextEndTransparencyLayer, "CGContextEndTransparencyLayer")
	coreGraphicsLib.bind(&symCGContextFillPath, "CGContextFillPath")
	coreGraphicsLib.bind(&symCGContextFillRect, "CGContextFillRect")
	coreGraphicsLib.bind(&symCGContextGetCTM, "CGContextGetCTM")
	coreGraphicsLib.bind(&symCGContextGetClipBoundingBox, "CGContextGetClipBoundingBox")
	coreGraphicsLib.bind(&symCGContextGetPathBoundingBox, "CGContextGetPathBoundingBox")
	coreGraphicsLib.bind(&symCGContextIsPathEmpty, "CGContextIsPathEmpty")
	coreGraphicsLib.bind(&symCGContextMoveToPoint, "CGContextMoveToPoint")
	coreGraphicsLib.bind(&symCGContextReplacePathWithStrokedPath, "CGContextReplacePathWithStrokedPath")
	coreGraphicsLib.bind(&symCGContextRestoreGState, "CGContextRestoreGState")
	coreGraphicsLib.bind(&symCGContextRotateCTM, "CGContextRotateCTM")
	coreGraphicsLib.bind(&symCGContextSaveGState, "CGContextSaveGState")
	coreGraphicsLib.bind(&symCGContextScaleCTM, "CGContextScaleCTM")
	coreGraphicsLib.bind(&symCGContextSetAllowsFontSmoothing, "CGContextSetAllowsFontSmoothing")
	coreGraphicsLib.bind(&symCGContextSetAllowsFontSubpixelQuantization, "CGContextSetAllowsFontSubpixelQuantization")
	coreGraphicsLib.bind(&symCGContextSetAlpha, "CGContextSetAlpha")
	coreGraphicsLib.bind(&symCGContextSetBlendMode, "CGContextSetBlendMode")
	coreGraphicsLib.bind(&symCGContextSetFillColorWithColor, "CGContextSetFillColorWithColor")
	coreGraphicsLib.bind(&symCGContextSetInterpolationQuality, "CGContextSetInterpolationQuality")
	coreGraphicsLib.bind(&symCGContextSetLineCap, "CGContextSetLineCap")
	coreGraphicsLib.bind(&symCGContextSetLineDash, "CGContextSetLineDash")
	coreGraphicsLib.bind(&symCGContextSetLineJoin, "CGContextSetLineJoin")
	coreGraphicsLib.bind(&symCGContextSetLineWidth, "CGContextSetLineWidth")
	coreGraphicsLib.bind(&symCGContextSetMiterLimit, "CGContextSetMiterLimit")
	coreGraphicsLib.bind(&symCGContextSetShadowWithColor, "CGContextSetShadowWithColor")
	coreGraphicsLib.bind(&symCGContextSetShouldSmoothFonts, "CGContextSetShouldSmoothFonts")
	coreGraphicsLib.bind(&symCGContextSetShouldSubpixelQuantizeFonts, "CGContextSetShouldSubpixelQuantizeFonts")
	coreGraphicsLib.bind(&symCGContextSetStrokeColorWithColor, "CGContextSetStrokeColorWithColor")
	coreGraphicsLib.bind(&symCGContextSetTextDrawingMode, "CGContextSetTextDrawingMode")
	coreGraphicsLib.bind(&symCGContextSetTextMatrix, "CGContextSetTextMatrix")
	coreGraphicsLib.bind(&symCGContextSetTextPosition, "CGContextSetTextPosition")
	coreGraphicsLib.bind(&symCGContextStrokePath, "CGContextStrokePath")
	coreGraphicsLib.bind(&symCGContextTranslateCTM, "CGContextTranslateCTM")
	coreGraphicsLib.bind(&symCGDataProviderCopyData, "CGDataProviderCopyData")
	coreGraphicsLib.bind(&symCGDataProviderCreateWithCFData, "CGDataProviderCreateWithCFData")
	coreGraphicsLib.bind(&symCGFontCreateWithDataProvider, "CGFontCreateWithDataProvider")
	coreGraphicsLib.bind(&symCGGradientCreateWithColorComponents, "CGGradientCreateWithColorComponents")
	coreGraphicsLib.bind(&symCGImageCreate, "CGImageCreate")
	coreGraphicsLib.bind(&symCGImageCreateCopyWithColorSpace, "CGImageCreateCopyWithColorSpace")
	coreGraphicsLib.bind(&symCGImageCreateWithImageInRect, "CGImageCreateWithImageInRect")
	coreGraphicsLib.bind(&symCGImageGetAlphaInfo, "CGImageGetAlphaInfo")
	coreGraphicsLib.bind(&symCGImageGetBitsPerComponent, "CGImageGetBitsPerComponent")
	coreGraphicsLib.bind(&symCGImageGetBytesPerRow, "CGImageGetBytesPerRow")
	coreGraphicsLib.bind(&symCGImageGetColorSpace, "CGImageGetColorSpace")
	coreGraphicsLib.bind(&symCGImageGetDataProvider, "CGImageGetDataProvider")
	coreGraphicsLib.bind(&symCGImageGetHeight, "CGImageGetHeight")
	coreGraphicsLib.bind(&symCGImageGetWidth, "CGImageGetWidth")
	coreGraphicsLib.bind(&symCGLayerCreateWithContext, "CGLayerCreateWithContext")
	coreGraphicsLib.bind(&symCGLayerGetContext, "CGLayerGetContext")
	coreGraphicsLib.bind(&symCGPDFDocumentCreateWithProvider, "CGPDFDocumentCreateWithProvider")
	coreGraphicsLib.bind(&symCGPDFDocumentGetPage, "CGPDFDocumentGetPage")
	coreGraphicsLib.bind(&symCGPDFPageGetBoxRect, "CGPDFPageGetBoxRect")
	coreGraphicsLib.bind(&symCGPathAddCurveToPoint, "CGPathAddCurveToPoint")
	coreGraphicsLib.bind(&symCGPathAddLineToPoint, "CGPathAddLineToPoint")
	coreGraphicsLib.bind(&symCGPathAddPath, "CGPathAddPath")
	coreGraphicsLib.bind(&symCGPathAddRects, "CGPathAddRects")
	coreGraphicsLib.bind(&symCGPathCloseSubpath, "CGPathCloseSubpath")
	coreGraphicsLib.bind(&symCGPathCreateMutable, "CGPathCreateMutable")
	coreGraphicsLib.bind(&symCGPathCreateWithRect, "CGPathCreateWithRect")
	coreGraphicsLib.bind(&symCGPathCreateWithRoundedRect, "CGPathCreateWithRoundedRect")
	coreGraphicsLib.bind(&symCGPathMoveToPoint, "CGPathMoveToPoint")
	coreGraphicsLib.bind(&symCGPathRelease, "CGPathRelease")
}
