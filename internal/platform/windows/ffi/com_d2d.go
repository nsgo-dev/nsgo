//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of d2d.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type d2dMethods interface {
	//c0:slot 17
	D2DFactoryCreateDevice(self uintptr, dxgiDevice uintptr, d2dDevice unsafe.Pointer) uintptr
	//c0:slot 15
	DXGIFactoryCreateSwapChainForHwnd(self uintptr, pDevice uintptr, hWnd uintptr, pDesc unsafe.Pointer, pFullscreenDesc uintptr, pRestrictToOutput uintptr, ppSwapChain unsafe.Pointer) uintptr
	//c0:slot 8
	DXGIFactoryMakeWindowAssociation(self uintptr, windowHandle uintptr, flags uintptr)
	//c0:slot 59
	LayoutGetLineMetrics(self uintptr, lineMetrics unsafe.Pointer, maxLineCount uintptr, actualLineCount *uint32)
	//c0:slot 60
	LayoutGetMetrics(self uintptr, textMetrics unsafe.Pointer)
	//c0:slot 61
	LayoutGetOverhangMetrics(self uintptr, overhangs unsafe.Pointer) uintptr
	//c0:slot 64
	LayoutHitTestPoint(self uintptr, pointX float32, pointY float32, isTrailingHit *int32, isInside *int32, hitTestMetrics unsafe.Pointer)
	//c0:slot 65
	LayoutHitTestTextPosition(self uintptr, textPosition uintptr, isTrailingHit uintptr, pointX *float32, pointY *float32, hitTestMetrics unsafe.Pointer)
	//c0:slot 66
	LayoutHitTestTextRange(self uintptr, textPosition uintptr, textLength uintptr, originX float32, originY float32, hitTestMetrics unsafe.Pointer, maxHitTestMetricsCount uintptr, actualHitTestMetricsCount *uint32) uintptr
	//c0:slot 38
	LayoutSetDrawingEffect(self uintptr, drawingEffect uintptr, textRange TextRange)
	//c0:slot 39
	LayoutSetInlineObject(self uintptr, inlineObject uintptr, textRange TextRange)
	//c0:slot 28
	RTDrawTextLayout(self uintptr, origin Point2F, textLayout uintptr, defaultFillBrush uintptr, options uintptr)
	//c0:slot 49
	RTEndDraw(self uintptr, tag1 uintptr, tag2 uintptr) uintptr
	//c0:slot 9
	SwapGetBuffer(self uintptr, buffer uintptr, riid unsafe.Pointer, ppSurface unsafe.Pointer) uintptr
	//c0:slot 8
	SwapPresent(self uintptr, syncInterval uintptr, flags uintptr) uintptr
	//c0:slot 22
	SwapPresent1(self uintptr, syncInterval uintptr, presentFlags uintptr, pPresentParameters unsafe.Pointer) uintptr
	//c0:slot 13
	SwapResizeBuffers(self uintptr, bufferCount uintptr, width uintptr, height uintptr, newFormat uintptr, swapChainFlags uintptr) uintptr
	//c0:slot 25
	SwapSetBackgroundColor(self uintptr, pColor unsafe.Pointer) uintptr
}

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type d2dDirect3d interface {
	//c0:slot 7
	DXGIDeviceGetAdapter(self uintptr, pAdapter unsafe.Pointer) uintptr
	//c0:slot 12
	DXGIDeviceSetMaxFrameLatency(self uintptr, maxLatency uintptr)
	//c0:slot 6
	DXGIGetParent(self uintptr, riid unsafe.Pointer, ppParent unsafe.Pointer) uintptr
	//c0:slot 5
	MultithreadSetProtected(self uintptr, bMTProtect uintptr)
}

// Leaves: Direct2D draws, fills, clips, transforms and makes resources on its own targets, as NSGo implements no Direct2D effect, geometry, sink, brush or bitmap, and a target's text is drawn only by DrawTextLayout and IDWriteTextLayout::Draw, which reenter.
//
//c0:com noreenter
type d2dDrawing interface {
	//c0:slot 8
	BrushSetColor(self uintptr, color unsafe.Pointer)
	//c0:slot 5
	CommandListClose(self uintptr) uintptr
	//c0:slot 4
	D2DDeviceCreateDeviceContext(self uintptr, options uintptr, deviceContext unsafe.Pointer) uintptr
	//c0:slot 10
	D2DFactoryCreatePathGeometry(self uintptr, pathGeometry unsafe.Pointer) uintptr
	//c0:slot 6
	D2DFactoryCreateRoundedRectangleGeometry(self uintptr, roundedRectangle unsafe.Pointer, roundedRectangleGeometry unsafe.Pointer) uintptr
	//c0:slot 11
	D2DFactoryCreateStrokeStyle(self uintptr, strokeStyleProperties unsafe.Pointer, dashes unsafe.Pointer, dashesCount uintptr, strokeStyle unsafe.Pointer) uintptr
	//c0:slot 9
	D2DFactoryCreateTransformedGeometry(self uintptr, sourceGeometry uintptr, transform unsafe.Pointer, transformedGeometry unsafe.Pointer) uintptr
	//c0:slot 57
	DCCreateBitmap(self uintptr, size SizeU, sourceData *byte, pitch uintptr, bitmapProperties unsafe.Pointer, bitmap unsafe.Pointer) uintptr
	//c0:slot 62
	DCCreateBitmapFromDxgiSurface(self uintptr, surface uintptr, bitmapProperties unsafe.Pointer, bitmap unsafe.Pointer) uintptr
	//c0:slot 59
	DCCreateColorContext(self uintptr, space uintptr, profile *byte, profileSize uintptr, colorContext unsafe.Pointer) uintptr
	//c0:slot 67
	DCCreateCommandList(self uintptr, commandList unsafe.Pointer) uintptr
	//c0:slot 63
	DCCreateEffect(self uintptr, effectId unsafe.Pointer, effect unsafe.Pointer) uintptr
	//c0:slot 106
	DCCreateSpriteBatch(self uintptr, spriteBatch unsafe.Pointer) uintptr
	//c0:slot 83
	DCDrawImage(self uintptr, image uintptr, targetOffset unsafe.Pointer, imageRectangle unsafe.Pointer, interpolationMode uintptr, compositeMode uintptr)
	//c0:slot 107
	DCDrawSpriteBatch(self uintptr, spriteBatch uintptr, startIndex uintptr, spriteCount uintptr, bitmap uintptr, interpolationMode uintptr, spriteOptions uintptr)
	//c0:slot 86
	DCPushLayer(self uintptr, layerParameters unsafe.Pointer, layer uintptr)
	//c0:slot 74
	DCSetTarget(self uintptr, image uintptr)
	//c0:slot 18
	EffectGetOutput(self uintptr, outputImage unsafe.Pointer)
	//c0:slot 14
	EffectSetInput(self uintptr, index uintptr, input uintptr, invalidate uintptr)
	//c0:slot 9
	EffectSetValue(self uintptr, index uintptr, typ uintptr, data unsafe.Pointer, dataSize uintptr)
	//c0:slot 17
	PathOpen(self uintptr, geometrySink unsafe.Pointer) uintptr
	//c0:slot 48
	RTBeginDraw(self uintptr)
	//c0:slot 47
	RTClear(self uintptr, clearColor unsafe.Pointer)
	//c0:slot 8
	RTCreateSolidColorBrush(self uintptr, color unsafe.Pointer, brushProperties uintptr, solidColorBrush unsafe.Pointer)
	//c0:slot 26
	RTDrawBitmap(self uintptr, bitmap uintptr, destinationRectangle unsafe.Pointer, opacity float32, interpolationMode uintptr, sourceRectangle unsafe.Pointer)
	//c0:slot 22
	RTDrawGeometry(self uintptr, geometry uintptr, brush uintptr, strokeWidth float32, strokeStyle uintptr)
	//c0:slot 29
	RTDrawGlyphRun(self uintptr, baselineOrigin Point2F, glyphRun unsafe.Pointer, foregroundBrush uintptr, measuringMode uintptr)
	//c0:slot 16
	RTDrawRectangle(self uintptr, rect unsafe.Pointer, brush uintptr, strokeWidth float32, strokeStyle uintptr)
	//c0:slot 18
	RTDrawRoundedRectangle(self uintptr, roundedRect unsafe.Pointer, brush uintptr, strokeWidth float32, strokeStyle uintptr)
	//c0:slot 27
	RTDrawText(self uintptr, stringArg *uint16, stringLength uintptr, textFormat uintptr, layoutRect unsafe.Pointer, defaultFillBrush uintptr, options uintptr, measuringMode uintptr)
	//c0:slot 21
	RTFillEllipse(self uintptr, ellipse unsafe.Pointer, brush uintptr)
	//c0:slot 23
	RTFillGeometry(self uintptr, geometry uintptr, brush uintptr, opacityBrush uintptr)
	//c0:slot 17
	RTFillRectangle(self uintptr, rect unsafe.Pointer, brush uintptr)
	//c0:slot 19
	RTFillRoundedRectangle(self uintptr, roundedRect unsafe.Pointer, brush uintptr)
	//c0:slot 33
	RTGetAntialiasMode(self uintptr) uintptr
	//c0:slot 46
	RTPopAxisAlignedClip(self uintptr)
	//c0:slot 41
	RTPopLayer(self uintptr)
	//c0:slot 45
	RTPushAxisAlignedClip(self uintptr, clipRect unsafe.Pointer, antialiasMode uintptr)
	//c0:slot 32
	RTSetAntialiasMode(self uintptr, antialiasMode uintptr)
	//c0:slot 51
	RTSetDpi(self uintptr, dpiX float32, dpiY float32)
	//c0:slot 30
	RTSetTransform(self uintptr, transform unsafe.Pointer)
	//c0:slot 14
	SinkAddArc(self uintptr, arc unsafe.Pointer)
	//c0:slot 7
	SinkAddBeziers(self uintptr, beziers unsafe.Pointer, beziersCount uintptr)
	//c0:slot 6
	SinkAddLines(self uintptr, points unsafe.Pointer, pointsCount uintptr)
	//c0:slot 5
	SinkBeginFigure(self uintptr, startPoint Point2F, figureBegin uintptr)
	//c0:slot 9
	SinkClose(self uintptr) uintptr
	//c0:slot 8
	SinkEndFigure(self uintptr, figureEnd uintptr)
	//c0:slot 3
	SinkSetFillMode(self uintptr, fillMode uintptr)
	//c0:slot 4
	SpriteBatchAdd(self uintptr, spriteCount uintptr, destinationRectangles unsafe.Pointer, sourceRectangles unsafe.Pointer, colors unsafe.Pointer, transforms unsafe.Pointer, destinationRectanglesStride uintptr, sourceRectanglesStride uintptr, colorsStride uintptr, transformsStride uintptr) uintptr
}

// Leaves: DirectWrite's factories, formats, typographies, fonts, families, collections and fallbacks involve no NSGo object; NSGo's are only a layout's inline objects and drawing effects.
//
//c0:com noreenter
type d2dFonts interface {
	//c0:slot 5
	CollectionFindFamilyName(self uintptr, familyName *uint16, index *uint32, exists *int32)
	//c0:slot 4
	CollectionGetFontFamily(self uintptr, index uintptr, fontFamily unsafe.Pointer) uintptr
	//c0:slot 4
	ColorEnumGetCurrentRun(self uintptr, colorGlyphRun unsafe.Pointer) uintptr
	//c0:slot 3
	ColorEnumMoveNext(self uintptr, hasRun *int32) uintptr
	//c0:slot 27
	DW2CreateFontFallbackBuilder(self uintptr, fontFallbackBuilder unsafe.Pointer) uintptr
	//c0:slot 26
	DW2GetSystemFontFallback(self uintptr, fontFallback unsafe.Pointer) uintptr
	//c0:slot 28
	DW2TranslateColorGlyphRun(self uintptr, baselineOriginX float32, baselineOriginY float32, glyphRun unsafe.Pointer, glyphRunDescription unsafe.Pointer, measuringMode uintptr, worldToDeviceTransform uintptr, colorPaletteIndex uintptr, colorLayers unsafe.Pointer) uintptr
	//c0:slot 20
	DWCreateEllipsisTrimmingSign(self uintptr, textFormat uintptr, trimmingSign unsafe.Pointer)
	//c0:slot 15
	DWCreateTextFormat(self uintptr, fontFamilyName *uint16, fontCollection uintptr, fontWeight uintptr, fontStyle uintptr, fontStretch uintptr, fontSize float32, localeName *uint16, textFormat unsafe.Pointer) uintptr
	//c0:slot 18
	DWCreateTextLayout(self uintptr, stringArg *uint16, stringLength uintptr, textFormat uintptr, maxWidth float32, maxHeight float32, textLayout unsafe.Pointer) uintptr
	//c0:slot 16
	DWCreateTypography(self uintptr, typography unsafe.Pointer) uintptr
	//c0:slot 3
	DWGetSystemFontCollection(self uintptr, fontCollection unsafe.Pointer, checkForUpdates uintptr) uintptr
	//c0:slot 3
	FallbackAddMapping(self uintptr, ranges unsafe.Pointer, rangesCount uintptr, targetFamilyNames **uint16, targetFamilyNamesCount uintptr, fontCollection uintptr, localeName uintptr, baseFamilyName uintptr, scale float32) uintptr
	//c0:slot 4
	FallbackAddMappings(self uintptr, fontFallback uintptr)
	//c0:slot 5
	FallbackCreateFontFallback(self uintptr, fontFallback unsafe.Pointer) uintptr
	//c0:slot 7
	FamilyGetFirstMatchingFont(self uintptr, weight uintptr, stretch uintptr, style uintptr, matchingFont unsafe.Pointer) uintptr
	//c0:slot 11
	FontGetMetrics(self uintptr, fontMetrics unsafe.Pointer)
	//c0:slot 38
	FormatSetFontAxisValues(self uintptr, fontAxisValues unsafe.Pointer, fontAxisValueCount uintptr)
	//c0:slot 34
	FormatSetFontFallback(self uintptr, fontFallback uintptr)
	//c0:slot 10
	FormatSetLineSpacing(self uintptr, lineSpacingMethod uintptr, lineSpacing float32, baseline float32)
	//c0:slot 4
	FormatSetParagraphAlignment(self uintptr, paragraphAlignment uintptr)
	//c0:slot 6
	FormatSetReadingDirection(self uintptr, readingDirection uintptr)
	//c0:slot 3
	FormatSetTextAlignment(self uintptr, textAlignment uintptr)
	//c0:slot 9
	FormatSetTrimming(self uintptr, trimmingOptions unsafe.Pointer, trimmingSign uintptr)
	//c0:slot 5
	FormatSetWordWrapping(self uintptr, wordWrapping uintptr)
	//c0:slot 3
	TypographyAddFontFeature(self uintptr, fontFeature TextRange)
}

// Leaves: a text layout's setters of values store them, and DirectWrite lays the text out, asking its inline objects, only when the layout is read or drawn; setting an inline object or a drawing effect takes a reference to it, which may be NSGo's, and reenters.
//
//c0:com noreenter
type d2dLayoutsetters interface {
	//c0:slot 69
	LayoutSetCharacterSpacing(self uintptr, leadingSpacing float32, trailingSpacing float32, minimumAdvanceWidth float32, textRange TextRange)
	//c0:slot 84
	LayoutSetFontAxisValues(self uintptr, fontAxisValues uintptr, fontAxisValueCount uintptr, textRange TextRange)
	//c0:slot 31
	LayoutSetFontFamilyName(self uintptr, fontFamilyName *uint16, textRange TextRange)
	//c0:slot 35
	LayoutSetFontSize(self uintptr, fontSize float32, textRange TextRange)
	//c0:slot 33
	LayoutSetFontStyle(self uintptr, fontStyle uintptr, textRange TextRange)
	//c0:slot 32
	LayoutSetFontWeight(self uintptr, fontWeight uintptr, textRange TextRange)
	//c0:slot 41
	LayoutSetLocaleName(self uintptr, localeName *uint16, textRange TextRange)
	//c0:slot 29
	LayoutSetMaxHeight(self uintptr, maxHeight float32)
	//c0:slot 28
	LayoutSetMaxWidth(self uintptr, maxWidth float32)
	//c0:slot 40
	LayoutSetTypography(self uintptr, typography uintptr, textRange TextRange)
}
