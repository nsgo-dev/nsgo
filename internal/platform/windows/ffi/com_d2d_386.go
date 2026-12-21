//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func BrushSetColor(self uintptr, col unsafe.Pointer) {
	comCall(self, 8, uintptr(col))
}

func CollectionFindFamilyName(self uintptr, name *uint16, index *uint32, exists *int32) {
	comCall(self, 5, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(index)), uintptr(unsafe.Pointer(exists)))
}

func CollectionGetFontFamily(self uintptr, i uintptr, family unsafe.Pointer) uintptr {
	return comCall(self, 4, i, uintptr(family))
}

func ColorEnumGetCurrentRun(self uintptr, run unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(run))
}

func ColorEnumMoveNext(self uintptr, hasRun *int32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(hasRun)))
}

func CommandListClose(self uintptr) uintptr {
	return comCall(self, 5)
}

func D2DDeviceCreateDeviceContext(self uintptr, optionsNone uintptr, dc unsafe.Pointer) uintptr {
	return comCall(self, 4, optionsNone, uintptr(dc))
}

func D2DFactoryCreateDevice(self uintptr, dxgi uintptr, device unsafe.Pointer) uintptr {
	return comCall(self, 17, dxgi, uintptr(device))
}

func D2DFactoryCreatePathGeometry(self uintptr, geometry unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(geometry))
}

func D2DFactoryCreateRoundedRectangleGeometry(self uintptr, rr unsafe.Pointer, g unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(rr), uintptr(g))
}

func D2DFactoryCreateStrokeStyle(self uintptr, props unsafe.Pointer, d unsafe.Pointer, a2 uintptr, dashStyles unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(props), uintptr(d), a2, uintptr(dashStyles))
}

func D2DFactoryCreateTransformedGeometry(self uintptr, geometry uintptr, at unsafe.Pointer, moved unsafe.Pointer) uintptr {
	return comCall(self, 9, geometry, uintptr(at), uintptr(moved))
}

func DCCreateBitmap(self uintptr, size SizeU, pix *byte, row uintptr, props unsafe.Pointer, target unsafe.Pointer) uintptr {
	return comCall(self, 57, uintptr(size.Width), uintptr(size.Height), uintptr(unsafe.Pointer(pix)), row, uintptr(props), uintptr(target))
}

func DCCreateBitmapFromDxgiSurface(self uintptr, surface uintptr, props unsafe.Pointer, bitmap unsafe.Pointer) uintptr {
	return comCall(self, 62, surface, uintptr(props), uintptr(bitmap))
}

func DCCreateColorContext(self uintptr, d2dColorSpaceCustom uintptr, icc *byte, a2 uintptr, cc unsafe.Pointer) uintptr {
	return comCall(self, 59, d2dColorSpaceCustom, uintptr(unsafe.Pointer(icc)), a2, uintptr(cc))
}

func DCCreateCommandList(self uintptr, list unsafe.Pointer) uintptr {
	return comCall(self, 67, uintptr(list))
}

func DCCreateEffect(self uintptr, clsid unsafe.Pointer, e unsafe.Pointer) uintptr {
	return comCall(self, 63, uintptr(clsid), uintptr(e))
}

func DCCreateSpriteBatch(self uintptr, batch unsafe.Pointer) uintptr {
	return comCall(self, 106, uintptr(batch))
}

func DCDrawImage(self uintptr, out uintptr, at unsafe.Pointer, area unsafe.Pointer, d2dInterpolationLinear uintptr, compositeCopy uintptr) {
	comCall(self, 83, out, uintptr(at), uintptr(area), d2dInterpolationLinear, compositeCopy)
}

func DCDrawSpriteBatch(self uintptr, batch uintptr, a1 uintptr, a2 uintptr, bitmap uintptr, a4 uintptr, a5 uintptr) {
	comCall(self, 107, batch, a1, a2, bitmap, a4, a5)
}

func DCPushLayer(self uintptr, params unsafe.Pointer, a1 uintptr) {
	comCall(self, 86, uintptr(params), a1)
}

func DCSetTarget(self uintptr, target uintptr) {
	comCall(self, 74, target)
}

func DW2CreateFontFallbackBuilder(self uintptr, builder unsafe.Pointer) uintptr {
	return comCall(self, 27, uintptr(builder))
}

func DW2GetSystemFontFallback(self uintptr, system unsafe.Pointer) uintptr {
	return comCall(self, 26, uintptr(system))
}

func DW2TranslateColorGlyphRun(self uintptr, x float32, y float32, glyphRunPtr unsafe.Pointer, desc unsafe.Pointer, measuringMode uintptr, a5 uintptr, a6 uintptr, enum unsafe.Pointer) uintptr {
	return comCall(self, 28, uintptr(math.Float32bits(x)), uintptr(math.Float32bits(y)), uintptr(glyphRunPtr), uintptr(desc), measuringMode, a5, a6, uintptr(enum))
}

func DWCreateEllipsisTrimmingSign(self uintptr, format uintptr, sign unsafe.Pointer) {
	comCall(self, 20, format, uintptr(sign))
}

func DWCreateTextFormat(self uintptr, a0 *uint16, fonts uintptr, a2 uintptr, a3 uintptr, dwStretchNormal uintptr, a5 float32, a6 *uint16, format unsafe.Pointer) uintptr {
	return comCall(self, 15, uintptr(unsafe.Pointer(a0)), fonts, a2, a3, dwStretchNormal, uintptr(math.Float32bits(a5)), uintptr(unsafe.Pointer(a6)), uintptr(format))
}

func DWCreateTextLayout(self uintptr, units *uint16, n uintptr, format uintptr, unbounded float32, box float32, layout unsafe.Pointer) uintptr {
	return comCall(self, 18, uintptr(unsafe.Pointer(units)), n, format, uintptr(math.Float32bits(unbounded)), uintptr(math.Float32bits(box)), uintptr(layout))
}

func DWCreateTypography(self uintptr, t unsafe.Pointer) uintptr {
	return comCall(self, 16, uintptr(t))
}

func DWGetSystemFontCollection(self uintptr, c unsafe.Pointer, a1 uintptr) uintptr {
	return comCall(self, 3, uintptr(c), a1)
}

func DXGIDeviceGetAdapter(self uintptr, adapter unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(adapter))
}

func DXGIDeviceSetMaxFrameLatency(self uintptr, a0 uintptr) {
	comCall(self, 12, a0)
}

func DXGIFactoryCreateSwapChainForHwnd(self uintptr, d3d uintptr, hwnd uintptr, desc unsafe.Pointer, a3 uintptr, a4 uintptr, swap unsafe.Pointer) uintptr {
	return comCall(self, 15, d3d, hwnd, uintptr(desc), a3, a4, uintptr(swap))
}

func DXGIFactoryMakeWindowAssociation(self uintptr, hwnd uintptr, dxgiMWANoAltEnter uintptr) {
	comCall(self, 8, hwnd, dxgiMWANoAltEnter)
}

func DXGIGetParent(self uintptr, iidDXGIFactory2 unsafe.Pointer, factory unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(iidDXGIFactory2), uintptr(factory))
}

func EffectGetOutput(self uintptr, out unsafe.Pointer) {
	comCall(self, 18, uintptr(out))
}

func EffectSetInput(self uintptr, a0 uintptr, list uintptr, a2 uintptr) {
	comCall(self, 14, a0, list, a2)
}

func EffectSetValue(self uintptr, standardDeviation uintptr, d2dPropertyFloat uintptr, sigma unsafe.Pointer, a3 uintptr) {
	comCall(self, 9, standardDeviation, d2dPropertyFloat, uintptr(sigma), a3)
}

func FallbackAddMapping(self uintptr, all unsafe.Pointer, a1 uintptr, targets **uint16, a3 uintptr, fonts uintptr, a5 uintptr, a6 uintptr, a7 float32) uintptr {
	return comCall(self, 3, uintptr(all), a1, uintptr(unsafe.Pointer(targets)), a3, fonts, a5, a6, uintptr(math.Float32bits(a7)))
}

func FallbackAddMappings(self uintptr, system uintptr) {
	comCall(self, 4, system)
}

func FallbackCreateFontFallback(self uintptr, fallback unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(fallback))
}

func FamilyGetFirstMatchingFont(self uintptr, a0 uintptr, dwStretchNormal uintptr, dwStyleNormal uintptr, f unsafe.Pointer) uintptr {
	return comCall(self, 7, a0, dwStretchNormal, dwStyleNormal, uintptr(f))
}

func FontGetMetrics(self uintptr, fm unsafe.Pointer) {
	comCall(self, 11, uintptr(fm))
}

func FormatSetFontAxisValues(self uintptr, vals unsafe.Pointer, a1 uintptr) {
	comCall(self, 38, uintptr(vals), a1)
}

func FormatSetFontFallback(self uintptr, fallback uintptr) {
	comCall(self, 34, fallback)
}

func FormatSetLineSpacing(self uintptr, dwLineSpacingUniform uintptr, lineHeight float32, baseline float32) {
	comCall(self, 10, dwLineSpacingUniform, uintptr(math.Float32bits(lineHeight)), uintptr(math.Float32bits(baseline)))
}

func FormatSetParagraphAlignment(self uintptr, dwParagraphCenter uintptr) {
	comCall(self, 4, dwParagraphCenter)
}

func FormatSetReadingDirection(self uintptr, dwReadingRTL uintptr) {
	comCall(self, 6, dwReadingRTL)
}

func FormatSetTextAlignment(self uintptr, dwAlignCenter uintptr) {
	comCall(self, 3, dwAlignCenter)
}

func FormatSetTrimming(self uintptr, trim unsafe.Pointer, sign uintptr) {
	comCall(self, 9, uintptr(trim), sign)
}

func FormatSetWordWrapping(self uintptr, dwNoWrap uintptr) {
	comCall(self, 5, dwNoWrap)
}

func LayoutGetLineMetrics(self uintptr, line unsafe.Pointer, count uintptr, count2 *uint32) {
	comCall(self, 59, uintptr(line), count, uintptr(unsafe.Pointer(count2)))
}

func LayoutGetMetrics(self uintptr, m unsafe.Pointer) {
	comCall(self, 60, uintptr(m))
}

func LayoutGetOverhangMetrics(self uintptr, emojiOverhang unsafe.Pointer) uintptr {
	return comCall(self, 61, uintptr(emojiOverhang))
}

func LayoutHitTestPoint(self uintptr, x float32, a1 float32, trailing *int32, inside *int32, m unsafe.Pointer) {
	comCall(self, 64, uintptr(math.Float32bits(x)), uintptr(math.Float32bits(a1)), uintptr(unsafe.Pointer(trailing)), uintptr(unsafe.Pointer(inside)), uintptr(m))
}

func LayoutHitTestTextPosition(self uintptr, pos uintptr, trailing uintptr, x *float32, y *float32, m unsafe.Pointer) {
	comCall(self, 65, pos, trailing, uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(y)), uintptr(m))
}

func LayoutHitTestTextRange(self uintptr, from uintptr, n uintptr, ox float32, oy float32, buf unsafe.Pointer, a5 uintptr, count *uint32) uintptr {
	return comCall(self, 66, from, n, uintptr(math.Float32bits(ox)), uintptr(math.Float32bits(oy)), uintptr(buf), a5, uintptr(unsafe.Pointer(count)))
}

func LayoutSetCharacterSpacing(self uintptr, indent float32, ls float32, a2 float32, textRange TextRange) {
	comCall(self, 69, uintptr(math.Float32bits(indent)), uintptr(math.Float32bits(ls)), uintptr(math.Float32bits(a2)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetDrawingEffect(self uintptr, brush uintptr, textRange TextRange) {
	comCall(self, 38, brush, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontAxisValues(self uintptr, ptr uintptr, a1 uintptr, textRange TextRange) {
	comCall(self, 84, ptr, a1, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontFamilyName(self uintptr, name *uint16, textRange TextRange) {
	comCall(self, 31, uintptr(unsafe.Pointer(name)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontSize(self uintptr, sz float32, textRange TextRange) {
	comCall(self, 35, uintptr(math.Float32bits(sz)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontStyle(self uintptr, a0 uintptr, textRange TextRange) {
	comCall(self, 33, a0, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontWeight(self uintptr, a0 uintptr, textRange TextRange) {
	comCall(self, 32, a0, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetInlineObject(self uintptr, inlines uintptr, textRange TextRange) {
	comCall(self, 39, inlines, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetLocaleName(self uintptr, locale *uint16, textRange TextRange) {
	comCall(self, 41, uintptr(unsafe.Pointer(locale)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetMaxHeight(self uintptr, unboundedHeight float32) {
	comCall(self, 29, uintptr(math.Float32bits(unboundedHeight)))
}

func LayoutSetMaxWidth(self uintptr, limit float32) {
	comCall(self, 28, uintptr(math.Float32bits(limit)))
}

func LayoutSetTypography(self uintptr, t uintptr, textRange TextRange) {
	comCall(self, 40, t, uintptr(textRange.Start), uintptr(textRange.Length))
}

func MultithreadSetProtected(self uintptr, a0 uintptr) {
	comCall(self, 5, a0)
}

func PathOpen(self uintptr, sink unsafe.Pointer) uintptr {
	return comCall(self, 17, uintptr(sink))
}

func RTBeginDraw(self uintptr) {
	comCall(self, 48)
}

func RTClear(self uintptr, clear unsafe.Pointer) {
	comCall(self, 47, uintptr(clear))
}

func RTCreateSolidColorBrush(self uintptr, col unsafe.Pointer, a1 uintptr, brush unsafe.Pointer) {
	comCall(self, 8, uintptr(col), a1, uintptr(brush))
}

func RTDrawBitmap(self uintptr, bmp uintptr, dst unsafe.Pointer, alpha float32, d2dInterpolationLinear uintptr, src unsafe.Pointer) {
	comCall(self, 26, bmp, uintptr(dst), uintptr(math.Float32bits(alpha)), d2dInterpolationLinear, uintptr(src))
}

func RTDrawGeometry(self uintptr, g uintptr, b uintptr, width float32, style uintptr) {
	comCall(self, 22, g, b, uintptr(math.Float32bits(width)), style)
}

func RTDrawGlyphRun(self uintptr, point Point2F, glyphRun unsafe.Pointer, brush uintptr, measuringMode uintptr) {
	comCall(self, 29, uintptr(math.Float32bits(point.X)), uintptr(math.Float32bits(point.Y)), uintptr(glyphRun), brush, measuringMode)
}

func RTDrawRectangle(self uintptr, line unsafe.Pointer, a1 uintptr, bw float32, a3 uintptr) {
	comCall(self, 16, uintptr(line), a1, uintptr(math.Float32bits(bw)), a3)
}

func RTDrawRoundedRectangle(self uintptr, rr unsafe.Pointer, a1 uintptr, bw float32, a3 uintptr) {
	comCall(self, 18, uintptr(rr), a1, uintptr(math.Float32bits(bw)), a3)
}

func RTDrawText(self uintptr, text *uint16, a1 uintptr, format uintptr, r unsafe.Pointer, a4 uintptr, a5 uintptr, a6 uintptr) {
	comCall(self, 27, uintptr(unsafe.Pointer(text)), a1, format, uintptr(r), a4, a5, a6)
}

func RTDrawTextLayout(self uintptr, point Point2F, layout uintptr, brush uintptr, d2dDrawTextEnableColorFont uintptr) {
	comCall(self, 28, uintptr(math.Float32bits(point.X)), uintptr(math.Float32bits(point.Y)), layout, brush, d2dDrawTextEnableColorFont)
}

func RTEndDraw(self uintptr, a0 uintptr, a1 uintptr) uintptr {
	return comCall(self, 49, a0, a1)
}

func RTFillEllipse(self uintptr, disc unsafe.Pointer, a1 uintptr) {
	comCall(self, 21, uintptr(disc), a1)
}

func RTFillGeometry(self uintptr, g uintptr, b uintptr, a2 uintptr) {
	comCall(self, 23, g, b, a2)
}

func RTFillRectangle(self uintptr, r unsafe.Pointer, brush uintptr) {
	comCall(self, 17, uintptr(r), brush)
}

func RTFillRoundedRectangle(self uintptr, rr unsafe.Pointer, brush uintptr) {
	comCall(self, 19, uintptr(rr), brush)
}

func RTGetAntialiasMode(self uintptr) uintptr {
	return comCall(self, 33)
}

func RTPopAxisAlignedClip(self uintptr) {
	comCall(self, 46)
}

func RTPopLayer(self uintptr) {
	comCall(self, 41)
}

func RTPushAxisAlignedClip(self uintptr, r unsafe.Pointer, d2dAntialiasAliased uintptr) {
	comCall(self, 45, uintptr(r), d2dAntialiasAliased)
}

func RTSetAntialiasMode(self uintptr, aa uintptr) {
	comCall(self, 32, aa)
}

func RTSetDpi(self uintptr, a0 float32, a1 float32) {
	comCall(self, 51, uintptr(math.Float32bits(a0)), uintptr(math.Float32bits(a1)))
}

func RTSetTransform(self uintptr, t unsafe.Pointer) {
	comCall(self, 30, uintptr(t))
}

func SinkAddArc(self uintptr, a unsafe.Pointer) {
	comCall(self, 14, uintptr(a))
}

func SinkAddBeziers(self uintptr, b unsafe.Pointer, a1 uintptr) {
	comCall(self, 7, uintptr(b), a1)
}

func SinkAddLines(self uintptr, pts unsafe.Pointer, a1 uintptr) {
	comCall(self, 6, uintptr(pts), a1)
}

func SinkBeginFigure(self uintptr, point Point2F, d2dFigureFilled uintptr) {
	comCall(self, 5, uintptr(math.Float32bits(point.X)), uintptr(math.Float32bits(point.Y)), d2dFigureFilled)
}

func SinkClose(self uintptr) uintptr {
	return comCall(self, 9)
}

func SinkEndFigure(self uintptr, d2dFigureClosed uintptr) {
	comCall(self, 8, d2dFigureClosed)
}

func SinkSetFillMode(self uintptr, mode uintptr) {
	comCall(self, 3, mode)
}

func SpriteBatchAdd(self uintptr, a0 uintptr, dest unsafe.Pointer, source unsafe.Pointer, tint unsafe.Pointer, xform unsafe.Pointer, stride uintptr, stride2 uintptr, tintStride uintptr, xformStride uintptr) uintptr {
	return comCall(self, 4, a0, uintptr(dest), uintptr(source), uintptr(tint), uintptr(xform), stride, stride2, tintStride, xformStride)
}

func SwapGetBuffer(self uintptr, a0 uintptr, iidDXGISurface unsafe.Pointer, surface unsafe.Pointer) uintptr {
	return comCall(self, 9, a0, uintptr(iidDXGISurface), uintptr(surface))
}

func SwapPresent(self uintptr, sync uintptr, a1 uintptr) uintptr {
	return comCall(self, 8, sync, a1)
}

func SwapPresent1(self uintptr, sync uintptr, a1 uintptr, params unsafe.Pointer) uintptr {
	return comCall(self, 22, sync, a1, uintptr(params))
}

func SwapResizeBuffers(self uintptr, a0 uintptr, width uintptr, height uintptr, formatUnknown uintptr, a4 uintptr) uintptr {
	return comCall(self, 13, a0, width, height, formatUnknown, a4)
}

func SwapSetBackgroundColor(self uintptr, color unsafe.Pointer) uintptr {
	return comCall(self, 25, uintptr(color))
}

func TypographyAddFontFeature(self uintptr, textRange TextRange) {
	comCall(self, 3, uintptr(textRange.Start), uintptr(textRange.Length))
}
