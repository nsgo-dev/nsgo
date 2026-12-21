//go:build darwin

package ffi

import (
	"unsafe"
)

// CoreText's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreTextCalls interface {
	//c0:fn symCTFontManagerCopyAvailableFontFamilyNames
	CTFontManagerCopyAvailableFontFamilyNames() uintptr
	//c0:fn symCTFontManagerCreateFontDescriptorsFromData
	CTFontManagerCreateFontDescriptorsFromData(data uintptr) uintptr
	//c0:fn symCTFontManagerRegisterGraphicsFont
	CTFontManagerRegisterGraphicsFont(font uintptr, errorArg *uintptr) bool
	//c0:fn symCTFrameDraw
	CTFrameDraw(frame uintptr, context uintptr)
	//c0:fn symCTFrameGetLineOrigins
	CTFrameGetLineOrigins(frame uintptr, loc int, length int, origins *CGPoint)
	//c0:fn symCTFrameGetLines
	CTFrameGetLines(frame uintptr) uintptr
	//c0:fn symCTFramesetterCreateFrame
	CTFramesetterCreateFrame(fs uintptr, loc int, length int, path uintptr, attrs uintptr) uintptr
	//c0:fn symCTFramesetterCreateWithAttributedString
	CTFramesetterCreateWithAttributedString(attrString uintptr) uintptr
	//c0:fn symCTFramesetterCreateWithTypesetter
	CTFramesetterCreateWithTypesetter(typesetter uintptr) uintptr
	//c0:fn symCTFramesetterSuggestFrameSizeWithConstraints
	CTFramesetterSuggestFrameSizeWithConstraints(fs uintptr, loc int, length int, attrs uintptr, width float64, height float64, fit uintptr) CGSize
	//c0:fn symCTLineCreateTruncatedLine
	CTLineCreateTruncatedLine(line uintptr, width float64, truncationType uint32, truncationToken uintptr) uintptr
	//c0:fn symCTLineCreateWithAttributedString
	CTLineCreateWithAttributedString(attrString uintptr) uintptr
	//c0:fn symCTLineDraw
	CTLineDraw(line uintptr, context uintptr)
	//c0:fn symCTLineGetGlyphRuns
	CTLineGetGlyphRuns(line uintptr) uintptr
	//c0:fn symCTLineGetOffsetForStringIndex
	CTLineGetOffsetForStringIndex(line uintptr, charIndex int, secondaryOffset *float64) float64
	//c0:fn symCTLineGetPenOffsetForFlush
	CTLineGetPenOffsetForFlush(line uintptr, flushFactor float64, flushWidth float64) float64
	//c0:fn symCTLineGetStringIndexForPosition
	CTLineGetStringIndexForPosition(line uintptr, position CGPoint) int
	//c0:fn symCTLineGetStringRange
	CTLineGetStringRange(line uintptr) CFRange
	//c0:fn symCTLineGetTrailingWhitespaceWidth
	CTLineGetTrailingWhitespaceWidth(line uintptr) float64
	//c0:fn symCTLineGetTypographicBounds
	CTLineGetTypographicBounds(line uintptr, ascent *float64, descent *float64, leading *float64) float64
	//c0:fn symCTRunDelegateCreate
	CTRunDelegateCreate(callbacks unsafe.Pointer, refCon uintptr) uintptr
	//c0:fn symCTRunDraw
	CTRunDraw(run uintptr, ctx uintptr, loc int, length int)
	//c0:fn symCTTypesetterCreateWithAttributedStringAndOptions
	CTTypesetterCreateWithAttributedStringAndOptions(stringArg uintptr, options uintptr) uintptr
}

// CoreText's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreTextLeaves interface {
	// CoreText fonts and runs are created and read in C alone; a run
	// delegate is called while lines are laid out, never here.
	//c0:fn symCTFontCopyFamilyName
	CTFontCopyFamilyName(font uintptr) uintptr
	//c0:fn symCTFontCopyFontDescriptor
	CTFontCopyFontDescriptor(font uintptr) uintptr
	//c0:fn symCTFontCopyGraphicsFont
	CTFontCopyGraphicsFont(font uintptr, attributes *uintptr) uintptr
	//c0:fn symCTFontCopyPostScriptName
	CTFontCopyPostScriptName(font uintptr) uintptr
	//c0:fn symCTFontCreateCopyWithAttributes
	CTFontCreateCopyWithAttributes(font uintptr, size float64, matrix *AffineTransform, attributes uintptr) uintptr
	//c0:fn symCTFontCreatePathForGlyph
	CTFontCreatePathForGlyph(font uintptr, glyph uint16, matrix *AffineTransform) uintptr
	//c0:fn symCTFontCreateUIFontForLanguage
	CTFontCreateUIFontForLanguage(uiType uint32, size float64, language uintptr) uintptr
	//c0:fn symCTFontCreateWithFontDescriptor
	CTFontCreateWithFontDescriptor(descriptor uintptr, size float64, matrix uintptr) uintptr
	//c0:fn symCTFontCreateWithName
	CTFontCreateWithName(name uintptr, size float64, matrix uintptr) uintptr
	//c0:fn symCTFontDescriptorCopyAttribute
	CTFontDescriptorCopyAttribute(descriptor uintptr, attribute uintptr) uintptr
	//c0:fn symCTFontDescriptorCreateCopyWithAttributes
	CTFontDescriptorCreateCopyWithAttributes(original uintptr, attributes uintptr) uintptr
	//c0:fn symCTFontDescriptorCreateWithAttributes
	CTFontDescriptorCreateWithAttributes(attributes uintptr) uintptr
	//c0:fn symCTFontGetAscent
	CTFontGetAscent(font uintptr) float64
	//c0:fn symCTFontGetBoundingRectsForGlyphs
	CTFontGetBoundingRectsForGlyphs(font uintptr, orientation uint32, glyphs *uint16, boundingRects *CGRect, count int) CGRect
	//c0:fn symCTFontGetCapHeight
	CTFontGetCapHeight(font uintptr) float64
	//c0:fn symCTFontGetDescent
	CTFontGetDescent(font uintptr) float64
	//c0:fn symCTFontGetGlyphsForCharacters
	CTFontGetGlyphsForCharacters(font uintptr, characters *uint16, glyphs *uint16, count int) bool
	//c0:fn symCTFontGetLeading
	CTFontGetLeading(font uintptr) float64
	//c0:fn symCTFontGetMatrix
	CTFontGetMatrix(font uintptr) AffineTransform
	//c0:fn symCTFontGetSymbolicTraits
	CTFontGetSymbolicTraits(font uintptr) uint32
	//c0:fn symCTFontGetUnderlinePosition
	CTFontGetUnderlinePosition(font uintptr) float64
	//c0:fn symCTFontGetUnderlineThickness
	CTFontGetUnderlineThickness(font uintptr) float64
	//c0:fn symCTFontGetXHeight
	CTFontGetXHeight(font uintptr) float64
	//c0:fn symCTParagraphStyleCreate
	CTParagraphStyleCreate(settings unsafe.Pointer, settingCount uintptr) uintptr
	//c0:fn symCTRunGetAdvances
	CTRunGetAdvances(run uintptr, rangeArg CFRange, buffer *CGSize)
	//c0:fn symCTRunGetAttributes
	CTRunGetAttributes(run uintptr) uintptr
	//c0:fn symCTRunGetGlyphCount
	CTRunGetGlyphCount(run uintptr) int
	//c0:fn symCTRunGetGlyphs
	CTRunGetGlyphs(run uintptr, rangeArg CFRange, buffer *uint16)
	//c0:fn symCTRunGetPositions
	CTRunGetPositions(run uintptr, rangeArg CFRange, buffer *CGPoint)
	//c0:fn symCTRunGetStatus
	CTRunGetStatus(run uintptr) uint32
	//c0:fn symCTRunGetStringIndices
	CTRunGetStringIndices(run uintptr, rangeArg CFRange, buffer *int)
	//c0:fn symCTRunGetStringRange
	CTRunGetStringRange(run uintptr) CFRange
	//c0:fn symCTRunGetTypographicBounds
	CTRunGetTypographicBounds(run uintptr, loc int, length int, ascent *float64, descent *float64, leading *float64) float64
}

var (
	symCTFontCopyFamilyName                             uintptr
	symCTFontCopyFontDescriptor                         uintptr
	symCTFontCopyGraphicsFont                           uintptr
	symCTFontCopyPostScriptName                         uintptr
	symCTFontCreateCopyWithAttributes                   uintptr
	symCTFontCreatePathForGlyph                         uintptr
	symCTFontCreateUIFontForLanguage                    uintptr
	symCTFontCreateWithFontDescriptor                   uintptr
	symCTFontCreateWithName                             uintptr
	symCTFontDescriptorCopyAttribute                    uintptr
	symCTFontDescriptorCreateCopyWithAttributes         uintptr
	symCTFontDescriptorCreateWithAttributes             uintptr
	symCTFontGetAscent                                  uintptr
	symCTFontGetBoundingRectsForGlyphs                  uintptr
	symCTFontGetCapHeight                               uintptr
	symCTFontGetDescent                                 uintptr
	symCTFontGetGlyphsForCharacters                     uintptr
	symCTFontGetLeading                                 uintptr
	symCTFontGetMatrix                                  uintptr
	symCTFontGetSymbolicTraits                          uintptr
	symCTFontGetUnderlinePosition                       uintptr
	symCTFontGetUnderlineThickness                      uintptr
	symCTFontGetXHeight                                 uintptr
	symCTFontManagerCopyAvailableFontFamilyNames        uintptr
	symCTFontManagerCreateFontDescriptorsFromData       uintptr
	symCTFontManagerRegisterGraphicsFont                uintptr
	symCTFrameDraw                                      uintptr
	symCTFrameGetLineOrigins                            uintptr
	symCTFrameGetLines                                  uintptr
	symCTFramesetterCreateFrame                         uintptr
	symCTFramesetterCreateWithAttributedString          uintptr
	symCTFramesetterCreateWithTypesetter                uintptr
	symCTFramesetterSuggestFrameSizeWithConstraints     uintptr
	symCTLineCreateTruncatedLine                        uintptr
	symCTLineCreateWithAttributedString                 uintptr
	symCTLineDraw                                       uintptr
	symCTLineGetGlyphRuns                               uintptr
	symCTLineGetOffsetForStringIndex                    uintptr
	symCTLineGetPenOffsetForFlush                       uintptr
	symCTLineGetStringIndexForPosition                  uintptr
	symCTLineGetStringRange                             uintptr
	symCTLineGetTrailingWhitespaceWidth                 uintptr
	symCTLineGetTypographicBounds                       uintptr
	symCTParagraphStyleCreate                           uintptr
	symCTRunDelegateCreate                              uintptr
	symCTRunDraw                                        uintptr
	symCTRunGetAdvances                                 uintptr
	symCTRunGetAttributes                               uintptr
	symCTRunGetGlyphCount                               uintptr
	symCTRunGetGlyphs                                   uintptr
	symCTRunGetPositions                                uintptr
	symCTRunGetStatus                                   uintptr
	symCTRunGetStringIndices                            uintptr
	symCTRunGetStringRange                              uintptr
	symCTRunGetTypographicBounds                        uintptr
	symCTTypesetterCreateWithAttributedStringAndOptions uintptr
)

func init() {
	coreTextLib.bind(&symCTFontCopyFamilyName, "CTFontCopyFamilyName")
	coreTextLib.bind(&symCTFontCopyFontDescriptor, "CTFontCopyFontDescriptor")
	coreTextLib.bind(&symCTFontCopyGraphicsFont, "CTFontCopyGraphicsFont")
	coreTextLib.bind(&symCTFontCopyPostScriptName, "CTFontCopyPostScriptName")
	coreTextLib.bind(&symCTFontCreateCopyWithAttributes, "CTFontCreateCopyWithAttributes")
	coreTextLib.bind(&symCTFontCreatePathForGlyph, "CTFontCreatePathForGlyph")
	coreTextLib.bind(&symCTFontCreateUIFontForLanguage, "CTFontCreateUIFontForLanguage")
	coreTextLib.bind(&symCTFontCreateWithFontDescriptor, "CTFontCreateWithFontDescriptor")
	coreTextLib.bind(&symCTFontCreateWithName, "CTFontCreateWithName")
	coreTextLib.bind(&symCTFontDescriptorCopyAttribute, "CTFontDescriptorCopyAttribute")
	coreTextLib.bind(&symCTFontDescriptorCreateCopyWithAttributes, "CTFontDescriptorCreateCopyWithAttributes")
	coreTextLib.bind(&symCTFontDescriptorCreateWithAttributes, "CTFontDescriptorCreateWithAttributes")
	coreTextLib.bind(&symCTFontGetAscent, "CTFontGetAscent")
	coreTextLib.bind(&symCTFontGetBoundingRectsForGlyphs, "CTFontGetBoundingRectsForGlyphs")
	coreTextLib.bind(&symCTFontGetCapHeight, "CTFontGetCapHeight")
	coreTextLib.bind(&symCTFontGetDescent, "CTFontGetDescent")
	coreTextLib.bind(&symCTFontGetGlyphsForCharacters, "CTFontGetGlyphsForCharacters")
	coreTextLib.bind(&symCTFontGetLeading, "CTFontGetLeading")
	coreTextLib.bind(&symCTFontGetMatrix, "CTFontGetMatrix")
	coreTextLib.bind(&symCTFontGetSymbolicTraits, "CTFontGetSymbolicTraits")
	coreTextLib.bind(&symCTFontGetUnderlinePosition, "CTFontGetUnderlinePosition")
	coreTextLib.bind(&symCTFontGetUnderlineThickness, "CTFontGetUnderlineThickness")
	coreTextLib.bind(&symCTFontGetXHeight, "CTFontGetXHeight")
	coreTextLib.bind(&symCTFontManagerCopyAvailableFontFamilyNames, "CTFontManagerCopyAvailableFontFamilyNames")
	coreTextLib.bind(&symCTFontManagerCreateFontDescriptorsFromData, "CTFontManagerCreateFontDescriptorsFromData")
	coreTextLib.bind(&symCTFontManagerRegisterGraphicsFont, "CTFontManagerRegisterGraphicsFont")
	coreTextLib.bind(&symCTFrameDraw, "CTFrameDraw")
	coreTextLib.bind(&symCTFrameGetLineOrigins, "CTFrameGetLineOrigins")
	coreTextLib.bind(&symCTFrameGetLines, "CTFrameGetLines")
	coreTextLib.bind(&symCTFramesetterCreateFrame, "CTFramesetterCreateFrame")
	coreTextLib.bind(&symCTFramesetterCreateWithAttributedString, "CTFramesetterCreateWithAttributedString")
	coreTextLib.bind(&symCTFramesetterCreateWithTypesetter, "CTFramesetterCreateWithTypesetter")
	coreTextLib.bind(&symCTFramesetterSuggestFrameSizeWithConstraints, "CTFramesetterSuggestFrameSizeWithConstraints")
	coreTextLib.bind(&symCTLineCreateTruncatedLine, "CTLineCreateTruncatedLine")
	coreTextLib.bind(&symCTLineCreateWithAttributedString, "CTLineCreateWithAttributedString")
	coreTextLib.bind(&symCTLineDraw, "CTLineDraw")
	coreTextLib.bind(&symCTLineGetGlyphRuns, "CTLineGetGlyphRuns")
	coreTextLib.bind(&symCTLineGetOffsetForStringIndex, "CTLineGetOffsetForStringIndex")
	coreTextLib.bind(&symCTLineGetPenOffsetForFlush, "CTLineGetPenOffsetForFlush")
	coreTextLib.bind(&symCTLineGetStringIndexForPosition, "CTLineGetStringIndexForPosition")
	coreTextLib.bind(&symCTLineGetStringRange, "CTLineGetStringRange")
	coreTextLib.bind(&symCTLineGetTrailingWhitespaceWidth, "CTLineGetTrailingWhitespaceWidth")
	coreTextLib.bind(&symCTLineGetTypographicBounds, "CTLineGetTypographicBounds")
	coreTextLib.bind(&symCTParagraphStyleCreate, "CTParagraphStyleCreate")
	coreTextLib.bind(&symCTRunDelegateCreate, "CTRunDelegateCreate")
	coreTextLib.bind(&symCTRunDraw, "CTRunDraw")
	coreTextLib.bind(&symCTRunGetAdvances, "CTRunGetAdvances")
	coreTextLib.bind(&symCTRunGetAttributes, "CTRunGetAttributes")
	coreTextLib.bind(&symCTRunGetGlyphCount, "CTRunGetGlyphCount")
	coreTextLib.bind(&symCTRunGetGlyphs, "CTRunGetGlyphs")
	coreTextLib.bind(&symCTRunGetPositions, "CTRunGetPositions")
	coreTextLib.bind(&symCTRunGetStatus, "CTRunGetStatus")
	coreTextLib.bind(&symCTRunGetStringIndices, "CTRunGetStringIndices")
	coreTextLib.bind(&symCTRunGetStringRange, "CTRunGetStringRange")
	coreTextLib.bind(&symCTRunGetTypographicBounds, "CTRunGetTypographicBounds")
	coreTextLib.bind(&symCTTypesetterCreateWithAttributedStringAndOptions, "CTTypesetterCreateWithAttributedStringAndOptions")
}
