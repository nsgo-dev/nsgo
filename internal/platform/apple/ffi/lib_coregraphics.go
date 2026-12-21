//go:build darwin

package ffi

import "unsafe"

// CoreGraphics' functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreGraphicsCalls interface {
	//c0:fn symCGBitmapContextCreateImage
	CGBitmapContextCreateImage(context uintptr) uintptr
	//c0:fn symCGContextDrawImage
	CGContextDrawImage(c uintptr, rect CGRect, image uintptr)
	//c0:fn symCGContextDrawLayerInRect
	CGContextDrawLayerInRect(context uintptr, rect CGRect, layer uintptr)
	//c0:fn symCGContextDrawPDFPage
	CGContextDrawPDFPage(c uintptr, page uintptr)
	//c0:fn symCGDataProviderCopyData
	CGDataProviderCopyData(provider uintptr) uintptr
	//c0:fn symCGDataProviderCreateWithCFData
	CGDataProviderCreateWithCFData(data uintptr) uintptr
	//c0:fn symCGFontCreateWithDataProvider
	CGFontCreateWithDataProvider(provider uintptr) uintptr
	//c0:fn symCGImageCreate
	CGImageCreate(width int, height int, bitsPerComponent int, bitsPerPixel int, bytesPerRow int, space uintptr, bitmapInfo uint32, provider uintptr, decode uintptr, shouldInterpolate bool, intent int32) uintptr
	//c0:fn symCGImageCreateCopyWithColorSpace
	CGImageCreateCopyWithColorSpace(image uintptr, space uintptr) uintptr
	//c0:fn symCGLayerCreateWithContext
	CGLayerCreateWithContext(ctx uintptr, w float64, h float64, aux uintptr) uintptr
	//c0:fn symCGLayerGetContext
	CGLayerGetContext(layer uintptr) uintptr
	//c0:fn symCGPDFDocumentCreateWithProvider
	CGPDFDocumentCreateWithProvider(provider uintptr) uintptr
	//c0:fn symCGPDFDocumentGetPage
	CGPDFDocumentGetPage(document uintptr, pageNumber uintptr) uintptr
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
	CGContextAddArc(c uintptr, x float64, y float64, radius float64, startAngle float64, endAngle float64, clockwise int32)
	//c0:fn symCGContextAddCurveToPoint
	CGContextAddCurveToPoint(c uintptr, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64)
	//c0:fn symCGContextAddEllipseInRect
	CGContextAddEllipseInRect(c uintptr, rect CGRect)
	//c0:fn symCGContextAddLineToPoint
	CGContextAddLineToPoint(c uintptr, x float64, y float64)
	//c0:fn symCGContextAddLines
	CGContextAddLines(c uintptr, points *CGPoint, count uintptr)
	//c0:fn symCGContextAddPath
	CGContextAddPath(c uintptr, path uintptr)
	//c0:fn symCGContextAddQuadCurveToPoint
	CGContextAddQuadCurveToPoint(c uintptr, cpx float64, cpy float64, x float64, y float64)
	//c0:fn symCGContextAddRect
	CGContextAddRect(c uintptr, rect CGRect)
	//c0:fn symCGContextAddRects
	CGContextAddRects(c uintptr, rects *CGRect, count uintptr)
	//c0:fn symCGContextBeginPath
	CGContextBeginPath(c uintptr)
	//c0:fn symCGContextBeginTransparencyLayer
	CGContextBeginTransparencyLayer(c uintptr, auxiliaryInfo uintptr)
	//c0:fn symCGContextBeginTransparencyLayerWithRect
	CGContextBeginTransparencyLayerWithRect(c uintptr, rect CGRect, auxInfo uintptr)
	//c0:fn symCGContextClearRect
	CGContextClearRect(c uintptr, rect CGRect)
	//c0:fn symCGContextClip
	CGContextClip(c uintptr)
	//c0:fn symCGContextClipToMask
	CGContextClipToMask(c uintptr, rect CGRect, mask uintptr)
	//c0:fn symCGContextClipToRect
	CGContextClipToRect(c uintptr, rect CGRect)
	//c0:fn symCGContextClosePath
	CGContextClosePath(c uintptr)
	//c0:fn symCGContextConcatCTM
	CGContextConcatCTM(c uintptr, transform AffineTransform)
	//c0:fn symCGContextCopyPath
	CGContextCopyPath(c uintptr) uintptr
	//c0:fn symCGContextDrawConicGradient
	optCGContextDrawConicGradient(ctx uintptr, gradient uintptr, x float64, y float64, angle float64)
	//c0:fn symCGContextDrawLinearGradient
	CGContextDrawLinearGradient(ctx uintptr, gradient uintptr, x0 float64, y0 float64, x1 float64, y1 float64, options uint32)
	//c0:fn symCGContextDrawRadialGradient
	CGContextDrawRadialGradient(ctx uintptr, gradient uintptr, x0 float64, y0 float64, r0 float64, x1 float64, y1 float64, r1 float64, options uint32)
	//c0:fn symCGContextEOClip
	CGContextEOClip(c uintptr)
	//c0:fn symCGContextEOFillPath
	CGContextEOFillPath(c uintptr)
	//c0:fn symCGContextEndTransparencyLayer
	CGContextEndTransparencyLayer(c uintptr)
	//c0:fn symCGContextFillPath
	CGContextFillPath(c uintptr)
	//c0:fn symCGContextFillRect
	CGContextFillRect(c uintptr, rect CGRect)
	//c0:fn symCGContextGetCTM
	CGContextGetCTM(c uintptr) AffineTransform
	//c0:fn symCGContextGetClipBoundingBox
	CGContextGetClipBoundingBox(c uintptr) CGRect
	//c0:fn symCGContextGetPathBoundingBox
	CGContextGetPathBoundingBox(c uintptr) CGRect
	//c0:fn symCGContextIsPathEmpty
	CGContextIsPathEmpty(c uintptr) bool
	//c0:fn symCGContextMoveToPoint
	CGContextMoveToPoint(c uintptr, x float64, y float64)
	//c0:fn symCGContextReplacePathWithStrokedPath
	CGContextReplacePathWithStrokedPath(c uintptr)
	//c0:fn symCGContextRestoreGState
	CGContextRestoreGState(c uintptr)
	//c0:fn symCGContextRotateCTM
	CGContextRotateCTM(c uintptr, angle float64)
	//c0:fn symCGContextSaveGState
	CGContextSaveGState(c uintptr)
	//c0:fn symCGContextScaleCTM
	CGContextScaleCTM(c uintptr, sx float64, sy float64)
	//c0:fn symCGContextSetAllowsFontSmoothing
	CGContextSetAllowsFontSmoothing(c uintptr, allowsFontSmoothing bool)
	//c0:fn symCGContextSetAllowsFontSubpixelQuantization
	CGContextSetAllowsFontSubpixelQuantization(c uintptr, allowsFontSubpixelQuantization int32)
	//c0:fn symCGContextSetAlpha
	CGContextSetAlpha(c uintptr, alpha float64)
	//c0:fn symCGContextSetBlendMode
	CGContextSetBlendMode(c uintptr, mode int32)
	//c0:fn symCGContextSetFillColorWithColor
	CGContextSetFillColorWithColor(c uintptr, color uintptr)
	//c0:fn symCGContextSetInterpolationQuality
	CGContextSetInterpolationQuality(c uintptr, quality int32)
	//c0:fn symCGContextSetLineCap
	CGContextSetLineCap(c uintptr, capArg int32)
	//c0:fn symCGContextSetLineDash
	CGContextSetLineDash(c uintptr, phase float64, lengths *float64, count uintptr)
	//c0:fn symCGContextSetLineJoin
	CGContextSetLineJoin(c uintptr, join int32)
	//c0:fn symCGContextSetLineWidth
	CGContextSetLineWidth(c uintptr, width float64)
	//c0:fn symCGContextSetMiterLimit
	CGContextSetMiterLimit(c uintptr, limit float64)
	//c0:fn symCGContextSetShadowWithColor
	CGContextSetShadowWithColor(c uintptr, offset CGSize, blur float64, color uintptr)
	//c0:fn symCGContextSetShouldSmoothFonts
	CGContextSetShouldSmoothFonts(c uintptr, shouldSmoothFonts bool)
	//c0:fn symCGContextSetShouldSubpixelQuantizeFonts
	CGContextSetShouldSubpixelQuantizeFonts(c uintptr, shouldSubpixelQuantizeFonts int32)
	//c0:fn symCGContextSetStrokeColorWithColor
	CGContextSetStrokeColorWithColor(c uintptr, color uintptr)
	//c0:fn symCGContextSetTextDrawingMode
	CGContextSetTextDrawingMode(c uintptr, mode int32)
	//c0:fn symCGContextSetTextMatrix
	CGContextSetTextMatrix(c uintptr, t AffineTransform)
	//c0:fn symCGContextSetTextPosition
	CGContextSetTextPosition(c uintptr, x float64, y float64)
	//c0:fn symCGContextStrokePath
	CGContextStrokePath(c uintptr)
	//c0:fn symCGContextTranslateCTM
	CGContextTranslateCTM(c uintptr, tx float64, ty float64)

	// CoreGraphics paths are built and read in C alone.
	//c0:fn symCGPathAddCurveToPoint
	CGPathAddCurveToPoint(path uintptr, m uintptr, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64)
	//c0:fn symCGPathAddLineToPoint
	CGPathAddLineToPoint(path uintptr, m uintptr, x float64, y float64)
	//c0:fn symCGPathAddPath
	CGPathAddPath(path1 uintptr, m *AffineTransform, path2 uintptr)
	//c0:fn symCGPathAddRects
	CGPathAddRects(path uintptr, m *AffineTransform, rects *CGRect, count uintptr)
	//c0:fn symCGPathCloseSubpath
	CGPathCloseSubpath(path uintptr)
	//c0:fn symCGPathCreateMutable
	CGPathCreateMutable() uintptr
	//c0:fn symCGPathCreateWithRect
	CGPathCreateWithRect(rect CGRect, transform uintptr) uintptr
	//c0:fn symCGPathCreateWithRoundedRect
	CGPathCreateWithRoundedRect(rect CGRect, cornerWidth float64, cornerHeight float64, transform uintptr) uintptr
	//c0:fn symCGPathMoveToPoint
	CGPathMoveToPoint(path uintptr, m uintptr, x float64, y float64)
	//c0:fn symCGPathRelease
	CGPathRelease(path uintptr)

	// CoreGraphics colors, color spaces and gradients are created and read
	// in C alone.
	//c0:fn symCGColorSpaceCreateDeviceRGB
	CGColorSpaceCreateDeviceRGB() uintptr
	//c0:fn symCGColorSpaceCreateWithName
	CGColorSpaceCreateWithName(name uintptr) uintptr
	//c0:fn symCGColorSpaceGetModel
	CGColorSpaceGetModel(space uintptr) int32
	//c0:fn symCGColorSpaceGetName
	CGColorSpaceGetName(space uintptr) uintptr
	//c0:fn symCGGradientCreateWithColorComponents
	CGGradientCreateWithColorComponents(space uintptr, components *float64, locations *float64, count uintptr) uintptr

	// Bitmap contexts and images are created and read in C alone.
	//c0:fn symCGBitmapContextCreate
	CGBitmapContextCreate(data uintptr, width uintptr, height uintptr, bitsPerComponent uintptr, bytesPerRow uintptr, space uintptr, bitmapInfo uint32) uintptr
	//c0:fn symCGBitmapContextGetBitmapInfo
	CGBitmapContextGetBitmapInfo(context uintptr) uint32
	//c0:fn symCGBitmapContextGetBitsPerComponent
	CGBitmapContextGetBitsPerComponent(context uintptr) uintptr
	//c0:fn symCGBitmapContextGetBitsPerPixel
	CGBitmapContextGetBitsPerPixel(context uintptr) uintptr
	//c0:fn symCGBitmapContextGetBytesPerRow
	CGBitmapContextGetBytesPerRow(context uintptr) uintptr
	//c0:fn symCGBitmapContextGetColorSpace
	CGBitmapContextGetColorSpace(context uintptr) uintptr
	//c0:fn symCGBitmapContextGetData
	CGBitmapContextGetData(context uintptr) unsafe.Pointer
	//c0:fn symCGBitmapContextGetHeight
	CGBitmapContextGetHeight(context uintptr) uintptr
	//c0:fn symCGBitmapContextGetWidth
	CGBitmapContextGetWidth(context uintptr) uintptr
	//c0:fn symCGImageCreateWithImageInRect
	CGImageCreateWithImageInRect(image uintptr, rect CGRect) uintptr
	//c0:fn symCGImageGetAlphaInfo
	CGImageGetAlphaInfo(image uintptr) uint32
	//c0:fn symCGImageGetBitsPerComponent
	CGImageGetBitsPerComponent(image uintptr) int
	//c0:fn symCGImageGetBytesPerRow
	CGImageGetBytesPerRow(image uintptr) int
	//c0:fn symCGImageGetColorSpace
	CGImageGetColorSpace(image uintptr) uintptr
	//c0:fn symCGImageGetDataProvider
	CGImageGetDataProvider(image uintptr) uintptr
	//c0:fn symCGImageGetHeight
	CGImageGetHeight(image uintptr) int
	//c0:fn symCGImageGetWidth
	CGImageGetWidth(image uintptr) int
}

// HasCGContextDrawConicGradient reports whether CGContextDrawConicGradient exists, once LoadCoreGraphics has run.
func HasCGContextDrawConicGradient() bool { return symCGContextDrawConicGradient != 0 }

// CGContextDrawConicGradient calls the function of that name, which only some systems have, as macOS 14 and iOS 17 have it: ask HasCGContextDrawConicGradient first.
func CGContextDrawConicGradient(ctx uintptr, gradient uintptr, x float64, y float64, angle float64) {
	need(symCGContextDrawConicGradient, "CGContextDrawConicGradient")
	optCGContextDrawConicGradient(ctx, gradient, x, y, angle)
}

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
