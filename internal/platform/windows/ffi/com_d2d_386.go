//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func BrushSetColor(self uintptr, color unsafe.Pointer) {
	comCall(self, 8, uintptr(color))
}

func CollectionFindFamilyName(self uintptr, familyName *uint16, index *uint32, exists *int32) {
	comCall(self, 5, uintptr(unsafe.Pointer(familyName)), uintptr(unsafe.Pointer(index)), uintptr(unsafe.Pointer(exists)))
}

func CollectionGetFontFamily(self uintptr, index uintptr, fontFamily unsafe.Pointer) uintptr {
	return comCall(self, 4, index, uintptr(fontFamily))
}

func ColorEnumGetCurrentRun(self uintptr, colorGlyphRun unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(colorGlyphRun))
}

func ColorEnumMoveNext(self uintptr, hasRun *int32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(hasRun)))
}

func CommandListClose(self uintptr) uintptr {
	return comCall(self, 5)
}

func D2DDeviceCreateDeviceContext(self uintptr, options uintptr, deviceContext unsafe.Pointer) uintptr {
	return comCall(self, 4, options, uintptr(deviceContext))
}

func D2DFactoryCreateDevice(self uintptr, dxgiDevice uintptr, d2dDevice unsafe.Pointer) uintptr {
	return comCall(self, 17, dxgiDevice, uintptr(d2dDevice))
}

func D2DFactoryCreatePathGeometry(self uintptr, pathGeometry unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(pathGeometry))
}

func D2DFactoryCreateRoundedRectangleGeometry(self uintptr, roundedRectangle unsafe.Pointer, roundedRectangleGeometry unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(roundedRectangle), uintptr(roundedRectangleGeometry))
}

func D2DFactoryCreateStrokeStyle(self uintptr, strokeStyleProperties unsafe.Pointer, dashes unsafe.Pointer, dashesCount uintptr, strokeStyle unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(strokeStyleProperties), uintptr(dashes), dashesCount, uintptr(strokeStyle))
}

func D2DFactoryCreateTransformedGeometry(self uintptr, sourceGeometry uintptr, transform unsafe.Pointer, transformedGeometry unsafe.Pointer) uintptr {
	return comCall(self, 9, sourceGeometry, uintptr(transform), uintptr(transformedGeometry))
}

func DCCreateBitmap(self uintptr, size SizeU, sourceData *byte, pitch uintptr, bitmapProperties unsafe.Pointer, bitmap unsafe.Pointer) uintptr {
	return comCall(self, 57, uintptr(size.Width), uintptr(size.Height), uintptr(unsafe.Pointer(sourceData)), pitch, uintptr(bitmapProperties), uintptr(bitmap))
}

func DCCreateBitmapFromDxgiSurface(self uintptr, surface uintptr, bitmapProperties unsafe.Pointer, bitmap unsafe.Pointer) uintptr {
	return comCall(self, 62, surface, uintptr(bitmapProperties), uintptr(bitmap))
}

func DCCreateColorContext(self uintptr, space uintptr, profile *byte, profileSize uintptr, colorContext unsafe.Pointer) uintptr {
	return comCall(self, 59, space, uintptr(unsafe.Pointer(profile)), profileSize, uintptr(colorContext))
}

func DCCreateCommandList(self uintptr, commandList unsafe.Pointer) uintptr {
	return comCall(self, 67, uintptr(commandList))
}

func DCCreateEffect(self uintptr, effectId unsafe.Pointer, effect unsafe.Pointer) uintptr {
	return comCall(self, 63, uintptr(effectId), uintptr(effect))
}

func DCCreateSpriteBatch(self uintptr, spriteBatch unsafe.Pointer) uintptr {
	return comCall(self, 106, uintptr(spriteBatch))
}

func DCDrawImage(self uintptr, image uintptr, targetOffset unsafe.Pointer, imageRectangle unsafe.Pointer, interpolationMode uintptr, compositeMode uintptr) {
	comCall(self, 83, image, uintptr(targetOffset), uintptr(imageRectangle), interpolationMode, compositeMode)
}

func DCDrawSpriteBatch(self uintptr, spriteBatch uintptr, startIndex uintptr, spriteCount uintptr, bitmap uintptr, interpolationMode uintptr, spriteOptions uintptr) {
	comCall(self, 107, spriteBatch, startIndex, spriteCount, bitmap, interpolationMode, spriteOptions)
}

func DCPushLayer(self uintptr, layerParameters unsafe.Pointer, layer uintptr) {
	comCall(self, 86, uintptr(layerParameters), layer)
}

func DCSetTarget(self uintptr, image uintptr) {
	comCall(self, 74, image)
}

func DW2CreateFontFallbackBuilder(self uintptr, fontFallbackBuilder unsafe.Pointer) uintptr {
	return comCall(self, 27, uintptr(fontFallbackBuilder))
}

func DW2GetSystemFontFallback(self uintptr, fontFallback unsafe.Pointer) uintptr {
	return comCall(self, 26, uintptr(fontFallback))
}

func DW2TranslateColorGlyphRun(self uintptr, baselineOriginX float32, baselineOriginY float32, glyphRun unsafe.Pointer, glyphRunDescription unsafe.Pointer, measuringMode uintptr, worldToDeviceTransform uintptr, colorPaletteIndex uintptr, colorLayers unsafe.Pointer) uintptr {
	return comCall(self, 28, uintptr(math.Float32bits(baselineOriginX)), uintptr(math.Float32bits(baselineOriginY)), uintptr(glyphRun), uintptr(glyphRunDescription), measuringMode, worldToDeviceTransform, colorPaletteIndex, uintptr(colorLayers))
}

func DWCreateEllipsisTrimmingSign(self uintptr, textFormat uintptr, trimmingSign unsafe.Pointer) {
	comCall(self, 20, textFormat, uintptr(trimmingSign))
}

func DWCreateTextFormat(self uintptr, fontFamilyName *uint16, fontCollection uintptr, fontWeight uintptr, fontStyle uintptr, fontStretch uintptr, fontSize float32, localeName *uint16, textFormat unsafe.Pointer) uintptr {
	return comCall(self, 15, uintptr(unsafe.Pointer(fontFamilyName)), fontCollection, fontWeight, fontStyle, fontStretch, uintptr(math.Float32bits(fontSize)), uintptr(unsafe.Pointer(localeName)), uintptr(textFormat))
}

func DWCreateTextLayout(self uintptr, stringArg *uint16, stringLength uintptr, textFormat uintptr, maxWidth float32, maxHeight float32, textLayout unsafe.Pointer) uintptr {
	return comCall(self, 18, uintptr(unsafe.Pointer(stringArg)), stringLength, textFormat, uintptr(math.Float32bits(maxWidth)), uintptr(math.Float32bits(maxHeight)), uintptr(textLayout))
}

func DWCreateTypography(self uintptr, typography unsafe.Pointer) uintptr {
	return comCall(self, 16, uintptr(typography))
}

func DWGetSystemFontCollection(self uintptr, fontCollection unsafe.Pointer, checkForUpdates uintptr) uintptr {
	return comCall(self, 3, uintptr(fontCollection), checkForUpdates)
}

func DXGIDeviceGetAdapter(self uintptr, pAdapter unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(pAdapter))
}

func DXGIDeviceSetMaxFrameLatency(self uintptr, maxLatency uintptr) {
	comCall(self, 12, maxLatency)
}

func DXGIFactoryCreateSwapChainForHwnd(self uintptr, pDevice uintptr, hWnd uintptr, pDesc unsafe.Pointer, pFullscreenDesc uintptr, pRestrictToOutput uintptr, ppSwapChain unsafe.Pointer) uintptr {
	return comCall(self, 15, pDevice, hWnd, uintptr(pDesc), pFullscreenDesc, pRestrictToOutput, uintptr(ppSwapChain))
}

func DXGIFactoryMakeWindowAssociation(self uintptr, windowHandle uintptr, flags uintptr) {
	comCall(self, 8, windowHandle, flags)
}

func DXGIGetParent(self uintptr, riid unsafe.Pointer, ppParent unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(riid), uintptr(ppParent))
}

func EffectGetOutput(self uintptr, outputImage unsafe.Pointer) {
	comCall(self, 18, uintptr(outputImage))
}

func EffectSetInput(self uintptr, index uintptr, input uintptr, invalidate uintptr) {
	comCall(self, 14, index, input, invalidate)
}

func EffectSetValue(self uintptr, index uintptr, typ uintptr, data unsafe.Pointer, dataSize uintptr) {
	comCall(self, 9, index, typ, uintptr(data), dataSize)
}

func FallbackAddMapping(self uintptr, ranges unsafe.Pointer, rangesCount uintptr, targetFamilyNames **uint16, targetFamilyNamesCount uintptr, fontCollection uintptr, localeName uintptr, baseFamilyName uintptr, scale float32) uintptr {
	return comCall(self, 3, uintptr(ranges), rangesCount, uintptr(unsafe.Pointer(targetFamilyNames)), targetFamilyNamesCount, fontCollection, localeName, baseFamilyName, uintptr(math.Float32bits(scale)))
}

func FallbackAddMappings(self uintptr, fontFallback uintptr) {
	comCall(self, 4, fontFallback)
}

func FallbackCreateFontFallback(self uintptr, fontFallback unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(fontFallback))
}

func FamilyGetFirstMatchingFont(self uintptr, weight uintptr, stretch uintptr, style uintptr, matchingFont unsafe.Pointer) uintptr {
	return comCall(self, 7, weight, stretch, style, uintptr(matchingFont))
}

func FontGetMetrics(self uintptr, fontMetrics unsafe.Pointer) {
	comCall(self, 11, uintptr(fontMetrics))
}

func FormatSetFontAxisValues(self uintptr, fontAxisValues unsafe.Pointer, fontAxisValueCount uintptr) {
	comCall(self, 38, uintptr(fontAxisValues), fontAxisValueCount)
}

func FormatSetFontFallback(self uintptr, fontFallback uintptr) {
	comCall(self, 34, fontFallback)
}

func FormatSetLineSpacing(self uintptr, lineSpacingMethod uintptr, lineSpacing float32, baseline float32) {
	comCall(self, 10, lineSpacingMethod, uintptr(math.Float32bits(lineSpacing)), uintptr(math.Float32bits(baseline)))
}

func FormatSetParagraphAlignment(self uintptr, paragraphAlignment uintptr) {
	comCall(self, 4, paragraphAlignment)
}

func FormatSetReadingDirection(self uintptr, readingDirection uintptr) {
	comCall(self, 6, readingDirection)
}

func FormatSetTextAlignment(self uintptr, textAlignment uintptr) {
	comCall(self, 3, textAlignment)
}

func FormatSetTrimming(self uintptr, trimmingOptions unsafe.Pointer, trimmingSign uintptr) {
	comCall(self, 9, uintptr(trimmingOptions), trimmingSign)
}

func FormatSetWordWrapping(self uintptr, wordWrapping uintptr) {
	comCall(self, 5, wordWrapping)
}

func LayoutGetLineMetrics(self uintptr, lineMetrics unsafe.Pointer, maxLineCount uintptr, actualLineCount *uint32) {
	comCall(self, 59, uintptr(lineMetrics), maxLineCount, uintptr(unsafe.Pointer(actualLineCount)))
}

func LayoutGetMetrics(self uintptr, textMetrics unsafe.Pointer) {
	comCall(self, 60, uintptr(textMetrics))
}

func LayoutGetOverhangMetrics(self uintptr, overhangs unsafe.Pointer) uintptr {
	return comCall(self, 61, uintptr(overhangs))
}

func LayoutHitTestPoint(self uintptr, pointX float32, pointY float32, isTrailingHit *int32, isInside *int32, hitTestMetrics unsafe.Pointer) {
	comCall(self, 64, uintptr(math.Float32bits(pointX)), uintptr(math.Float32bits(pointY)), uintptr(unsafe.Pointer(isTrailingHit)), uintptr(unsafe.Pointer(isInside)), uintptr(hitTestMetrics))
}

func LayoutHitTestTextPosition(self uintptr, textPosition uintptr, isTrailingHit uintptr, pointX *float32, pointY *float32, hitTestMetrics unsafe.Pointer) {
	comCall(self, 65, textPosition, isTrailingHit, uintptr(unsafe.Pointer(pointX)), uintptr(unsafe.Pointer(pointY)), uintptr(hitTestMetrics))
}

func LayoutHitTestTextRange(self uintptr, textPosition uintptr, textLength uintptr, originX float32, originY float32, hitTestMetrics unsafe.Pointer, maxHitTestMetricsCount uintptr, actualHitTestMetricsCount *uint32) uintptr {
	return comCall(self, 66, textPosition, textLength, uintptr(math.Float32bits(originX)), uintptr(math.Float32bits(originY)), uintptr(hitTestMetrics), maxHitTestMetricsCount, uintptr(unsafe.Pointer(actualHitTestMetricsCount)))
}

func LayoutSetCharacterSpacing(self uintptr, leadingSpacing float32, trailingSpacing float32, minimumAdvanceWidth float32, textRange TextRange) {
	comCall(self, 69, uintptr(math.Float32bits(leadingSpacing)), uintptr(math.Float32bits(trailingSpacing)), uintptr(math.Float32bits(minimumAdvanceWidth)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetDrawingEffect(self uintptr, drawingEffect uintptr, textRange TextRange) {
	comCall(self, 38, drawingEffect, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontAxisValues(self uintptr, fontAxisValues uintptr, fontAxisValueCount uintptr, textRange TextRange) {
	comCall(self, 84, fontAxisValues, fontAxisValueCount, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontFamilyName(self uintptr, fontFamilyName *uint16, textRange TextRange) {
	comCall(self, 31, uintptr(unsafe.Pointer(fontFamilyName)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontSize(self uintptr, fontSize float32, textRange TextRange) {
	comCall(self, 35, uintptr(math.Float32bits(fontSize)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontStyle(self uintptr, fontStyle uintptr, textRange TextRange) {
	comCall(self, 33, fontStyle, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetFontWeight(self uintptr, fontWeight uintptr, textRange TextRange) {
	comCall(self, 32, fontWeight, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetInlineObject(self uintptr, inlineObject uintptr, textRange TextRange) {
	comCall(self, 39, inlineObject, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetLocaleName(self uintptr, localeName *uint16, textRange TextRange) {
	comCall(self, 41, uintptr(unsafe.Pointer(localeName)), uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetMaxHeight(self uintptr, maxHeight float32) {
	comCall(self, 29, uintptr(math.Float32bits(maxHeight)))
}

func LayoutSetMaxWidth(self uintptr, maxWidth float32) {
	comCall(self, 28, uintptr(math.Float32bits(maxWidth)))
}

func LayoutSetTypography(self uintptr, typography uintptr, textRange TextRange) {
	comCall(self, 40, typography, uintptr(textRange.Start), uintptr(textRange.Length))
}

func MultithreadSetProtected(self uintptr, bMTProtect uintptr) {
	comCall(self, 5, bMTProtect)
}

func PathOpen(self uintptr, geometrySink unsafe.Pointer) uintptr {
	return comCall(self, 17, uintptr(geometrySink))
}

func RTBeginDraw(self uintptr) {
	comCall(self, 48)
}

func RTClear(self uintptr, clearColor unsafe.Pointer) {
	comCall(self, 47, uintptr(clearColor))
}

func RTCreateSolidColorBrush(self uintptr, color unsafe.Pointer, brushProperties uintptr, solidColorBrush unsafe.Pointer) {
	comCall(self, 8, uintptr(color), brushProperties, uintptr(solidColorBrush))
}

func RTDrawBitmap(self uintptr, bitmap uintptr, destinationRectangle unsafe.Pointer, opacity float32, interpolationMode uintptr, sourceRectangle unsafe.Pointer) {
	comCall(self, 26, bitmap, uintptr(destinationRectangle), uintptr(math.Float32bits(opacity)), interpolationMode, uintptr(sourceRectangle))
}

func RTDrawGeometry(self uintptr, geometry uintptr, brush uintptr, strokeWidth float32, strokeStyle uintptr) {
	comCall(self, 22, geometry, brush, uintptr(math.Float32bits(strokeWidth)), strokeStyle)
}

func RTDrawGlyphRun(self uintptr, baselineOrigin Point2F, glyphRun unsafe.Pointer, foregroundBrush uintptr, measuringMode uintptr) {
	comCall(self, 29, uintptr(math.Float32bits(baselineOrigin.X)), uintptr(math.Float32bits(baselineOrigin.Y)), uintptr(glyphRun), foregroundBrush, measuringMode)
}

func RTDrawRectangle(self uintptr, rect unsafe.Pointer, brush uintptr, strokeWidth float32, strokeStyle uintptr) {
	comCall(self, 16, uintptr(rect), brush, uintptr(math.Float32bits(strokeWidth)), strokeStyle)
}

func RTDrawRoundedRectangle(self uintptr, roundedRect unsafe.Pointer, brush uintptr, strokeWidth float32, strokeStyle uintptr) {
	comCall(self, 18, uintptr(roundedRect), brush, uintptr(math.Float32bits(strokeWidth)), strokeStyle)
}

func RTDrawText(self uintptr, stringArg *uint16, stringLength uintptr, textFormat uintptr, layoutRect unsafe.Pointer, defaultFillBrush uintptr, options uintptr, measuringMode uintptr) {
	comCall(self, 27, uintptr(unsafe.Pointer(stringArg)), stringLength, textFormat, uintptr(layoutRect), defaultFillBrush, options, measuringMode)
}

func RTDrawTextLayout(self uintptr, origin Point2F, textLayout uintptr, defaultFillBrush uintptr, options uintptr) {
	comCall(self, 28, uintptr(math.Float32bits(origin.X)), uintptr(math.Float32bits(origin.Y)), textLayout, defaultFillBrush, options)
}

func RTEndDraw(self uintptr, tag1 uintptr, tag2 uintptr) uintptr {
	return comCall(self, 49, tag1, tag2)
}

func RTFillEllipse(self uintptr, ellipse unsafe.Pointer, brush uintptr) {
	comCall(self, 21, uintptr(ellipse), brush)
}

func RTFillGeometry(self uintptr, geometry uintptr, brush uintptr, opacityBrush uintptr) {
	comCall(self, 23, geometry, brush, opacityBrush)
}

func RTFillRectangle(self uintptr, rect unsafe.Pointer, brush uintptr) {
	comCall(self, 17, uintptr(rect), brush)
}

func RTFillRoundedRectangle(self uintptr, roundedRect unsafe.Pointer, brush uintptr) {
	comCall(self, 19, uintptr(roundedRect), brush)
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

func RTPushAxisAlignedClip(self uintptr, clipRect unsafe.Pointer, antialiasMode uintptr) {
	comCall(self, 45, uintptr(clipRect), antialiasMode)
}

func RTSetAntialiasMode(self uintptr, antialiasMode uintptr) {
	comCall(self, 32, antialiasMode)
}

func RTSetDpi(self uintptr, dpiX float32, dpiY float32) {
	comCall(self, 51, uintptr(math.Float32bits(dpiX)), uintptr(math.Float32bits(dpiY)))
}

func RTSetTransform(self uintptr, transform unsafe.Pointer) {
	comCall(self, 30, uintptr(transform))
}

func SinkAddArc(self uintptr, arc unsafe.Pointer) {
	comCall(self, 14, uintptr(arc))
}

func SinkAddBeziers(self uintptr, beziers unsafe.Pointer, beziersCount uintptr) {
	comCall(self, 7, uintptr(beziers), beziersCount)
}

func SinkAddLines(self uintptr, points unsafe.Pointer, pointsCount uintptr) {
	comCall(self, 6, uintptr(points), pointsCount)
}

func SinkBeginFigure(self uintptr, startPoint Point2F, figureBegin uintptr) {
	comCall(self, 5, uintptr(math.Float32bits(startPoint.X)), uintptr(math.Float32bits(startPoint.Y)), figureBegin)
}

func SinkClose(self uintptr) uintptr {
	return comCall(self, 9)
}

func SinkEndFigure(self uintptr, figureEnd uintptr) {
	comCall(self, 8, figureEnd)
}

func SinkSetFillMode(self uintptr, fillMode uintptr) {
	comCall(self, 3, fillMode)
}

func SpriteBatchAdd(self uintptr, spriteCount uintptr, destinationRectangles unsafe.Pointer, sourceRectangles unsafe.Pointer, colors unsafe.Pointer, transforms unsafe.Pointer, destinationRectanglesStride uintptr, sourceRectanglesStride uintptr, colorsStride uintptr, transformsStride uintptr) uintptr {
	return comCall(self, 4, spriteCount, uintptr(destinationRectangles), uintptr(sourceRectangles), uintptr(colors), uintptr(transforms), destinationRectanglesStride, sourceRectanglesStride, colorsStride, transformsStride)
}

func SwapGetBuffer(self uintptr, buffer uintptr, riid unsafe.Pointer, ppSurface unsafe.Pointer) uintptr {
	return comCall(self, 9, buffer, uintptr(riid), uintptr(ppSurface))
}

func SwapPresent(self uintptr, syncInterval uintptr, flags uintptr) uintptr {
	return comCall(self, 8, syncInterval, flags)
}

func SwapPresent1(self uintptr, syncInterval uintptr, presentFlags uintptr, pPresentParameters unsafe.Pointer) uintptr {
	return comCall(self, 22, syncInterval, presentFlags, uintptr(pPresentParameters))
}

func SwapResizeBuffers(self uintptr, bufferCount uintptr, width uintptr, height uintptr, newFormat uintptr, swapChainFlags uintptr) uintptr {
	return comCall(self, 13, bufferCount, width, height, newFormat, swapChainFlags)
}

func SwapSetBackgroundColor(self uintptr, pColor unsafe.Pointer) uintptr {
	return comCall(self, 25, uintptr(pColor))
}

func TypographyAddFontFeature(self uintptr, fontFeature TextRange) {
	comCall(self, 3, uintptr(fontFeature.Start), uintptr(fontFeature.Length))
}
