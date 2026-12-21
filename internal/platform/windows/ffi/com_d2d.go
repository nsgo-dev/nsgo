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
	D2DFactoryCreateDevice(self uintptr, dxgi uintptr, device unsafe.Pointer) uintptr
	//c0:slot 15
	DXGIFactoryCreateSwapChainForHwnd(self uintptr, d3d uintptr, hwnd uintptr, desc unsafe.Pointer, a3 uintptr, a4 uintptr, swap unsafe.Pointer) uintptr
	//c0:slot 8
	DXGIFactoryMakeWindowAssociation(self uintptr, hwnd uintptr, dxgiMWANoAltEnter uintptr)
	//c0:slot 59
	LayoutGetLineMetrics(self uintptr, line unsafe.Pointer, count uintptr, count2 *uint32)
	//c0:slot 60
	LayoutGetMetrics(self uintptr, m unsafe.Pointer)
	//c0:slot 61
	LayoutGetOverhangMetrics(self uintptr, emojiOverhang unsafe.Pointer) uintptr
	//c0:slot 64
	LayoutHitTestPoint(self uintptr, x float32, a1 float32, trailing *int32, inside *int32, m unsafe.Pointer)
	//c0:slot 65
	LayoutHitTestTextPosition(self uintptr, pos uintptr, trailing uintptr, x *float32, y *float32, m unsafe.Pointer)
	//c0:slot 66
	LayoutHitTestTextRange(self uintptr, from uintptr, n uintptr, ox float32, oy float32, buf unsafe.Pointer, a5 uintptr, count *uint32) uintptr
	//c0:slot 38
	LayoutSetDrawingEffect(self uintptr, brush uintptr, textRange TextRange)
	//c0:slot 39
	LayoutSetInlineObject(self uintptr, inlines uintptr, textRange TextRange)
	//c0:slot 28
	RTDrawTextLayout(self uintptr, point Point2F, layout uintptr, brush uintptr, d2dDrawTextEnableColorFont uintptr)
	//c0:slot 49
	RTEndDraw(self uintptr, a0 uintptr, a1 uintptr) uintptr
	//c0:slot 9
	SwapGetBuffer(self uintptr, a0 uintptr, iidDXGISurface unsafe.Pointer, surface unsafe.Pointer) uintptr
	//c0:slot 8
	SwapPresent(self uintptr, sync uintptr, a1 uintptr) uintptr
	//c0:slot 22
	SwapPresent1(self uintptr, sync uintptr, a1 uintptr, params unsafe.Pointer) uintptr
	//c0:slot 13
	SwapResizeBuffers(self uintptr, a0 uintptr, width uintptr, height uintptr, formatUnknown uintptr, a4 uintptr) uintptr
	//c0:slot 25
	SwapSetBackgroundColor(self uintptr, color unsafe.Pointer) uintptr
}

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type d2dDirect3d interface {
	//c0:slot 7
	DXGIDeviceGetAdapter(self uintptr, adapter unsafe.Pointer) uintptr
	//c0:slot 12
	DXGIDeviceSetMaxFrameLatency(self uintptr, a0 uintptr)
	//c0:slot 6
	DXGIGetParent(self uintptr, iidDXGIFactory2 unsafe.Pointer, factory unsafe.Pointer) uintptr
	//c0:slot 5
	MultithreadSetProtected(self uintptr, a0 uintptr)
}

// Leaves: Direct2D draws, fills, clips, transforms and makes resources on its own targets, as NSGo implements no Direct2D effect, geometry, sink, brush or bitmap, and a target's text is drawn only by DrawTextLayout and IDWriteTextLayout::Draw, which reenter.
//
//c0:com noreenter
type d2dDrawing interface {
	//c0:slot 8
	BrushSetColor(self uintptr, col unsafe.Pointer)
	//c0:slot 5
	CommandListClose(self uintptr) uintptr
	//c0:slot 4
	D2DDeviceCreateDeviceContext(self uintptr, optionsNone uintptr, dc unsafe.Pointer) uintptr
	//c0:slot 10
	D2DFactoryCreatePathGeometry(self uintptr, geometry unsafe.Pointer) uintptr
	//c0:slot 6
	D2DFactoryCreateRoundedRectangleGeometry(self uintptr, rr unsafe.Pointer, g unsafe.Pointer) uintptr
	//c0:slot 11
	D2DFactoryCreateStrokeStyle(self uintptr, props unsafe.Pointer, d unsafe.Pointer, a2 uintptr, dashStyles unsafe.Pointer) uintptr
	//c0:slot 9
	D2DFactoryCreateTransformedGeometry(self uintptr, geometry uintptr, at unsafe.Pointer, moved unsafe.Pointer) uintptr
	//c0:slot 57
	DCCreateBitmap(self uintptr, size SizeU, pix *byte, row uintptr, props unsafe.Pointer, target unsafe.Pointer) uintptr
	//c0:slot 62
	DCCreateBitmapFromDxgiSurface(self uintptr, surface uintptr, props unsafe.Pointer, bitmap unsafe.Pointer) uintptr
	//c0:slot 59
	DCCreateColorContext(self uintptr, d2dColorSpaceCustom uintptr, icc *byte, a2 uintptr, cc unsafe.Pointer) uintptr
	//c0:slot 67
	DCCreateCommandList(self uintptr, list unsafe.Pointer) uintptr
	//c0:slot 63
	DCCreateEffect(self uintptr, clsid unsafe.Pointer, e unsafe.Pointer) uintptr
	//c0:slot 106
	DCCreateSpriteBatch(self uintptr, batch unsafe.Pointer) uintptr
	//c0:slot 83
	DCDrawImage(self uintptr, out uintptr, at unsafe.Pointer, area unsafe.Pointer, d2dInterpolationLinear uintptr, compositeCopy uintptr)
	//c0:slot 107
	DCDrawSpriteBatch(self uintptr, batch uintptr, a1 uintptr, a2 uintptr, bitmap uintptr, a4 uintptr, a5 uintptr)
	//c0:slot 86
	DCPushLayer(self uintptr, params unsafe.Pointer, a1 uintptr)
	//c0:slot 74
	DCSetTarget(self uintptr, target uintptr)
	//c0:slot 18
	EffectGetOutput(self uintptr, out unsafe.Pointer)
	//c0:slot 14
	EffectSetInput(self uintptr, a0 uintptr, list uintptr, a2 uintptr)
	//c0:slot 9
	EffectSetValue(self uintptr, standardDeviation uintptr, d2dPropertyFloat uintptr, sigma unsafe.Pointer, a3 uintptr)
	//c0:slot 17
	PathOpen(self uintptr, sink unsafe.Pointer) uintptr
	//c0:slot 48
	RTBeginDraw(self uintptr)
	//c0:slot 47
	RTClear(self uintptr, clear unsafe.Pointer)
	//c0:slot 8
	RTCreateSolidColorBrush(self uintptr, col unsafe.Pointer, a1 uintptr, brush unsafe.Pointer)
	//c0:slot 26
	RTDrawBitmap(self uintptr, bmp uintptr, dst unsafe.Pointer, alpha float32, d2dInterpolationLinear uintptr, src unsafe.Pointer)
	//c0:slot 22
	RTDrawGeometry(self uintptr, g uintptr, b uintptr, width float32, style uintptr)
	//c0:slot 29
	RTDrawGlyphRun(self uintptr, point Point2F, glyphRun unsafe.Pointer, brush uintptr, measuringMode uintptr)
	//c0:slot 16
	RTDrawRectangle(self uintptr, line unsafe.Pointer, a1 uintptr, bw float32, a3 uintptr)
	//c0:slot 18
	RTDrawRoundedRectangle(self uintptr, rr unsafe.Pointer, a1 uintptr, bw float32, a3 uintptr)
	//c0:slot 27
	RTDrawText(self uintptr, text *uint16, a1 uintptr, format uintptr, r unsafe.Pointer, a4 uintptr, a5 uintptr, a6 uintptr)
	//c0:slot 21
	RTFillEllipse(self uintptr, disc unsafe.Pointer, a1 uintptr)
	//c0:slot 23
	RTFillGeometry(self uintptr, g uintptr, b uintptr, a2 uintptr)
	//c0:slot 17
	RTFillRectangle(self uintptr, r unsafe.Pointer, brush uintptr)
	//c0:slot 19
	RTFillRoundedRectangle(self uintptr, rr unsafe.Pointer, brush uintptr)
	//c0:slot 33
	RTGetAntialiasMode(self uintptr) uintptr
	//c0:slot 46
	RTPopAxisAlignedClip(self uintptr)
	//c0:slot 41
	RTPopLayer(self uintptr)
	//c0:slot 45
	RTPushAxisAlignedClip(self uintptr, r unsafe.Pointer, d2dAntialiasAliased uintptr)
	//c0:slot 32
	RTSetAntialiasMode(self uintptr, aa uintptr)
	//c0:slot 51
	RTSetDpi(self uintptr, a0 float32, a1 float32)
	//c0:slot 30
	RTSetTransform(self uintptr, t unsafe.Pointer)
	//c0:slot 14
	SinkAddArc(self uintptr, a unsafe.Pointer)
	//c0:slot 7
	SinkAddBeziers(self uintptr, b unsafe.Pointer, a1 uintptr)
	//c0:slot 6
	SinkAddLines(self uintptr, pts unsafe.Pointer, a1 uintptr)
	//c0:slot 5
	SinkBeginFigure(self uintptr, point Point2F, d2dFigureFilled uintptr)
	//c0:slot 9
	SinkClose(self uintptr) uintptr
	//c0:slot 8
	SinkEndFigure(self uintptr, d2dFigureClosed uintptr)
	//c0:slot 3
	SinkSetFillMode(self uintptr, mode uintptr)
	//c0:slot 4
	SpriteBatchAdd(self uintptr, a0 uintptr, dest unsafe.Pointer, source unsafe.Pointer, tint unsafe.Pointer, xform unsafe.Pointer, stride uintptr, stride2 uintptr, tintStride uintptr, xformStride uintptr) uintptr
}

// Leaves: DirectWrite's factories, formats, typographies, fonts, families, collections and fallbacks involve no NSGo object; NSGo's are only a layout's inline objects and drawing effects.
//
//c0:com noreenter
type d2dFonts interface {
	//c0:slot 5
	CollectionFindFamilyName(self uintptr, name *uint16, index *uint32, exists *int32)
	//c0:slot 4
	CollectionGetFontFamily(self uintptr, i uintptr, family unsafe.Pointer) uintptr
	//c0:slot 4
	ColorEnumGetCurrentRun(self uintptr, run unsafe.Pointer) uintptr
	//c0:slot 3
	ColorEnumMoveNext(self uintptr, hasRun *int32) uintptr
	//c0:slot 27
	DW2CreateFontFallbackBuilder(self uintptr, builder unsafe.Pointer) uintptr
	//c0:slot 26
	DW2GetSystemFontFallback(self uintptr, system unsafe.Pointer) uintptr
	//c0:slot 28
	DW2TranslateColorGlyphRun(self uintptr, x float32, y float32, glyphRunPtr unsafe.Pointer, desc unsafe.Pointer, measuringMode uintptr, a5 uintptr, a6 uintptr, enum unsafe.Pointer) uintptr
	//c0:slot 20
	DWCreateEllipsisTrimmingSign(self uintptr, format uintptr, sign unsafe.Pointer)
	//c0:slot 15
	DWCreateTextFormat(self uintptr, a0 *uint16, fonts uintptr, a2 uintptr, a3 uintptr, dwStretchNormal uintptr, a5 float32, a6 *uint16, format unsafe.Pointer) uintptr
	//c0:slot 18
	DWCreateTextLayout(self uintptr, units *uint16, n uintptr, format uintptr, unbounded float32, box float32, layout unsafe.Pointer) uintptr
	//c0:slot 16
	DWCreateTypography(self uintptr, t unsafe.Pointer) uintptr
	//c0:slot 3
	DWGetSystemFontCollection(self uintptr, c unsafe.Pointer, a1 uintptr) uintptr
	//c0:slot 3
	FallbackAddMapping(self uintptr, all unsafe.Pointer, a1 uintptr, targets **uint16, a3 uintptr, fonts uintptr, a5 uintptr, a6 uintptr, a7 float32) uintptr
	//c0:slot 4
	FallbackAddMappings(self uintptr, system uintptr)
	//c0:slot 5
	FallbackCreateFontFallback(self uintptr, fallback unsafe.Pointer) uintptr
	//c0:slot 7
	FamilyGetFirstMatchingFont(self uintptr, a0 uintptr, dwStretchNormal uintptr, dwStyleNormal uintptr, f unsafe.Pointer) uintptr
	//c0:slot 11
	FontGetMetrics(self uintptr, fm unsafe.Pointer)
	//c0:slot 38
	FormatSetFontAxisValues(self uintptr, vals unsafe.Pointer, a1 uintptr)
	//c0:slot 34
	FormatSetFontFallback(self uintptr, fallback uintptr)
	//c0:slot 10
	FormatSetLineSpacing(self uintptr, dwLineSpacingUniform uintptr, lineHeight float32, baseline float32)
	//c0:slot 4
	FormatSetParagraphAlignment(self uintptr, dwParagraphCenter uintptr)
	//c0:slot 6
	FormatSetReadingDirection(self uintptr, dwReadingRTL uintptr)
	//c0:slot 3
	FormatSetTextAlignment(self uintptr, dwAlignCenter uintptr)
	//c0:slot 9
	FormatSetTrimming(self uintptr, trim unsafe.Pointer, sign uintptr)
	//c0:slot 5
	FormatSetWordWrapping(self uintptr, dwNoWrap uintptr)
	//c0:slot 3
	TypographyAddFontFeature(self uintptr, textRange TextRange)
}

// Leaves: a text layout's setters of values store them, and DirectWrite lays the text out, asking its inline objects, only when the layout is read or drawn; setting an inline object or a drawing effect takes a reference to it, which may be NSGo's, and reenters.
//
//c0:com noreenter
type d2dLayoutsetters interface {
	//c0:slot 69
	LayoutSetCharacterSpacing(self uintptr, indent float32, ls float32, a2 float32, textRange TextRange)
	//c0:slot 84
	LayoutSetFontAxisValues(self uintptr, ptr uintptr, a1 uintptr, textRange TextRange)
	//c0:slot 31
	LayoutSetFontFamilyName(self uintptr, name *uint16, textRange TextRange)
	//c0:slot 35
	LayoutSetFontSize(self uintptr, sz float32, textRange TextRange)
	//c0:slot 33
	LayoutSetFontStyle(self uintptr, a0 uintptr, textRange TextRange)
	//c0:slot 32
	LayoutSetFontWeight(self uintptr, a0 uintptr, textRange TextRange)
	//c0:slot 41
	LayoutSetLocaleName(self uintptr, locale *uint16, textRange TextRange)
	//c0:slot 29
	LayoutSetMaxHeight(self uintptr, unboundedHeight float32)
	//c0:slot 28
	LayoutSetMaxWidth(self uintptr, limit float32)
	//c0:slot 40
	LayoutSetTypography(self uintptr, t uintptr, textRange TextRange)
}
