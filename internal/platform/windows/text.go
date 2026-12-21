//go:build windows

package windows

// The DirectWrite text engine (engine goroutine) and text drawing (main
// thread).
//
// Prepare shapes the text once into an IDWriteTextLayout of DirectWrite's
// shared factory, which is free-threaded; Measure breaks it again at each
// width asked. Layout makes a layout of its own at the final width and
// hands it to the main thread, which draws it with Direct2D's
// DrawTextLayout: DirectWrite's font fallback picks faces for what the
// text's font lacks, and color fonts draw emoji in color. Span colors are
// drawing effects, brushes set on the layout when it is first drawn on a
// device. Span backgrounds and decorations are boxes found by hit testing,
// at layout, and drawn by the painter, as NSH's text.rs draws them, so a
// struck-through space is struck too.
//
// Line heights are DirectWrite's own (each line as tall as its fonts and
// attachments) unless the text sets LineHeight. Then lines are laid out on
// that uniform pitch, the baseline centering the text's font in it, and a
// line whose attachments reach past it grows: it is drawn moved down by
// what the lines above it grew, clipped to its band.
//
// Attachments are inline objects of their size: DirectWrite gives them
// their place in the line and the engine their view.

import (
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/icu"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

const (
	// unbounded is the width of a layout with no limit: small enough that
	// positions in centered or trailing text keep their fractions.
	unbounded = 1 << 14
	// unboundedHeight is the height of a layout with no limit.
	unboundedHeight = 1e7
)

// drawnText is a TextLayout of this backend, drawn by it.
type drawnText interface {
	driver.TextLayout
	inkBounds(box driver.Bounds) rectF
	drawBackgrounds(p *painter, x, y float32, tint *driver.Color)
	draw(p *painter, x, y float32)
}

// faceMetrics are what a font's lines and decorations are placed by, in
// ems.
type faceMetrics struct {
	ascent, descent, xHeight      float32
	capHeight                     float32
	underline, underlineThickness float32 // the position above the baseline
	strike, strikeThickness       float32
}

// defaultFaceMetrics stand for a font DirectWrite cannot find.
var defaultFaceMetrics = faceMetrics{ascent: 1.07, descent: 0.26, xHeight: 0.5, capHeight: 0.7,
	underline: -0.1, underlineThickness: 0.05, strike: 0.3, strikeThickness: 0.05}

type faceKey struct {
	family   string
	language string
	weight   driver.FontWeight
	italic   bool
}

var (
	facesMu sync.Mutex
	faces   = map[faceKey]faceMetrics{}
	// theSystemFonts is DirectWrite's collection of the system's fonts, or
	// nil.
	theSystemFonts = sync.OnceValue(func() *comObject {
		f := dwriteFactory()
		if f == nil {
			return nil
		}
		var c *comObject
		if failed(ffi.DWGetSystemFontCollection(f.ptr(), unsafe.Pointer(&c), 0)) {
			return nil
		}
		return c
	})
)

var (
	fallbacksMu sync.Mutex
	// fallbacks holds an IDWriteFontFallback per FontFamily list of more than one family, which formats share and keep until the app's fonts change.
	fallbacks = map[string]*comObject{}
)

// unicodeRange is a DWRITE_UNICODE_RANGE.
type unicodeRange struct {
	first, last uint32
}

// fallbackNames returns the Windows family each family of list names, in order.
func fallbackNames(list string) []string {
	families := driver.FontFamilies(list)
	names := make([]string, 0, len(families))
	for _, f := range families {
		switch f.Kind {
		case driver.FamilyMonospace:
			names = append(names, "Consolas")
		case driver.FamilySerif:
			names = append(names, "Times New Roman")
		case driver.FamilySystem, driver.FamilyRounded:
			names = append(names, defaultFontName)
		default:
			names = append(names, f.Name)
		}
	}
	return names
}

// fontFallback returns a font fallback that sets each character in the first family of list that has it, then where the system's fallback would, or nil for a list of one family or a Windows without IDWriteFactory2: DirectWrite's own fallback follows the system's locale rather than the list. The caller releases it.
func fontFallback(list string) *comObject {
	names := fallbackNames(list)
	if len(names) < 2 {
		return nil
	}
	fallbacksMu.Lock()
	defer fallbacksMu.Unlock()
	if f, ok := fallbacks[list]; ok {
		f.addRef()
		return f
	}
	factory := dwriteFactory()
	if factory == nil {
		return nil
	}
	f2 := factory.query(&iidDWriteFactory2)
	if f2 == nil {
		return nil
	}
	defer f2.release()
	var builder, system, fallback *comObject
	defer releaseAll(&builder, &system)
	if failed(ffi.DW2CreateFontFallbackBuilder(f2.ptr(), unsafe.Pointer(&builder))) {
		return nil
	}
	fonts := fontCollection()
	if fonts != nil {
		defer fonts.release()
	}
	all := unicodeRange{first: 0, last: 0x10ffff}
	targets := make([]*uint16, len(names))
	for i, name := range names {
		targets[i] = wide(name)
	}
	if failed(ffi.FallbackAddMapping(builder.ptr(), unsafe.Pointer(&all), 1, &targets[0], uintptr(len(targets)), fonts.ptr(), 0, 0, 1)) {
		return nil
	}
	// A custom fallback replaces the system's, which still covers what no family of the list has, such as emoji.
	if !failed(ffi.DW2GetSystemFontFallback(f2.ptr(), unsafe.Pointer(&system))) {
		ffi.FallbackAddMappings(builder.ptr(), system.ptr())
	}
	if failed(ffi.FallbackCreateFontFallback(builder.ptr(), unsafe.Pointer(&fallback))) {
		return nil
	}
	fallbacks[list] = fallback
	fallback.addRef()
	return fallback
}

const maxTypographies = 256

var (
	typographiesMu sync.Mutex
	// typographies holds an IDWriteTypography per resolved feature set, which
	// texts share and AddRef when borrowing.
	typographies = map[string]*comObject{}
)

// typography returns an AddRef'd IDWriteTypography that applies f's OpenType
// features (merged from Variant and Features), or nil when it has none. The
// caller releases it.
func typography(f driver.Font) *comObject {
	feats := driver.ResolvedFontFeatures(f)
	if len(feats) == 0 {
		return nil
	}
	key := driver.FontFeaturesKey(f)
	typographiesMu.Lock()
	defer typographiesMu.Unlock()
	if t, ok := typographies[key]; ok {
		if t != nil {
			t.addRef()
		}
		return t
	}
	var t *comObject
	if factory := dwriteFactory(); factory == nil || failed(ffi.DWCreateTypography(factory.ptr(), unsafe.Pointer(&t))) {
		t = nil
	}
	for _, feat := range feats {
		// A DWRITE_FONT_FEATURE is a tag and a parameter, passed by value
		// as a text range's start and length are.
		name := driver.FontTagLE(feat.Tag)
		param := uint32(max(feat.Value, 0))
		if t != nil {
			ffi.TypographyAddFontFeature(t.ptr(), ffi.TextRange{Start: name, Length: param})
		}
	}
	if len(typographies) >= maxTypographies {
		for k, old := range typographies {
			old.release()
			delete(typographies, k)
		}
	}
	if t != nil {
		t.addRef()
	}
	typographies[key] = t
	return t
}

// axisValues converts f's resolved variable font axes into DirectWrite's
// DWRITE_FONT_AXIS_VALUE array.
func axisValues(f driver.Font) []fontAxisValue {
	axes := driver.ResolvedFontAxes(f)
	if len(axes) == 0 {
		return nil
	}
	out := make([]fontAxisValue, len(axes))
	for i, a := range axes {
		out[i] = fontAxisValue{axisTag: driver.FontTagLE(a.Tag), value: a.Value}
	}
	return out
}

// fontName returns the family DirectWrite is asked for.
func fontName(family string) string {
	switch family {
	case "":
		return defaultFontName
	case driver.FontMonospace:
		return "Consolas"
	}
	return firstInstalled(family)
}

// familiesMu guards families.
var (
	familiesMu sync.Mutex
	families   = map[string]string{}
)

// firstInstalled is the first family of a fontFamily list the system has,
// else the first: DirectWrite takes one family.
func firstInstalled(list string) string {
	familiesMu.Lock()
	defer familiesMu.Unlock()
	if name, ok := families[list]; ok {
		return name
	}
	names := fallbackNames(list)
	if len(names) == 0 {
		return defaultFontName
	}
	name := names[0]
	if len(names) > 1 {
		if c := systemFonts(); c != nil {
			defer c.release()
			for _, n := range names {
				var index uint32
				var exists int32
				ffi.CollectionFindFamilyName(c.ptr(), wide(n), &index, &exists)
				if exists != 0 {
					name = n
					break
				}
			}
		}
	}
	families[list] = name
	return name
}

func fontWeight(w driver.FontWeight) uintptr {
	if w == 0 {
		return 400
	}
	return uintptr(w)
}

func fontStyle(italic bool) uintptr {
	if italic {
		return dwStyleItalic
	}
	return dwStyleNormal
}

// systemFonts is the font collection text looks families up in, held for
// the caller, which releases it: the system's, with the app's fonts when
// it registered any, or nil.
func systemFonts() *comObject {
	if c := fontCollection(); c != nil {
		return c
	}
	c := theSystemFonts()
	if c != nil {
		c.addRef()
	}
	return c
}

// metricsOf returns the metrics of the face font is set in, the default
// family's when the system has no such family.
func metricsOf(font driver.Font) faceMetrics {
	key := faceKey{fontName(font.Family), font.Language, font.Weight, font.Italic}
	facesMu.Lock()
	defer facesMu.Unlock()
	if m, ok := faces[key]; ok {
		return m
	}
	m := defaultFaceMetrics
	if c := systemFonts(); c != nil {
		defer c.release()
		var index uint32
		var exists int32
		name := wide(key.family)
		ffi.CollectionFindFamilyName(c.ptr(), name, &index, &exists)
		if exists == 0 {
			ffi.CollectionFindFamilyName(c.ptr(), wide(defaultFontName), &index, &exists)
		}
		var family, f *comObject
		if exists != 0 && !failed(ffi.CollectionGetFontFamily(c.ptr(), uintptr(index), unsafe.Pointer(&family))) {
			if !failed(ffi.FamilyGetFirstMatchingFont(family.ptr(), fontWeight(key.weight), dwStretchNormal, fontStyle(key.italic), unsafe.Pointer(&f))) {
				var fm fontMetrics
				ffi.FontGetMetrics(f.ptr(), unsafe.Pointer(&fm))
				if em := float32(fm.designUnitsPerEm); em > 0 {
					m = faceMetrics{
						ascent: float32(fm.ascent) / em, descent: float32(fm.descent) / em, xHeight: float32(fm.xHeight) / em,
						capHeight: float32(fm.capHeight) / em,
						underline: float32(fm.underlinePosition) / em, underlineThickness: float32(fm.underlineThickness) / em,
						strike: float32(fm.strikethroughPosition) / em, strikeThickness: float32(fm.strikethroughThickness) / em,
					}
					if m.xHeight <= 0 {
						m.xHeight = 0.5
					}
				}
				f.release()
			}
			family.release()
		}
	}
	faces[key] = m
	return m
}

// textFormats caches immutable configured IDWriteTextFormat objects keyed by
// their font, paragraph, wrapping, spacing, and trimming configuration.
const maxTextFormats = 256

var (
	textFormatsMu sync.Mutex
	textFormats   = map[formatKey]*comObject{}
)

func clearTextFormats() {
	textFormatsMu.Lock()
	for k, f := range textFormats {
		f.release()
		delete(textFormats, k)
	}
	textFormatsMu.Unlock()
}

// cachedTextFormat returns an AddRef'd configured IDWriteTextFormat for key, or nil.
func cachedTextFormat(key formatKey, axes map[string]float32) *comObject {
	textFormatsMu.Lock()
	if f := textFormats[key]; f != nil {
		f.addRef()
		textFormatsMu.Unlock()
		return f
	}
	textFormatsMu.Unlock()

	font := driver.Font{
		Family:   key.family,
		Language: key.language,
		Weight:   key.weight,
		Italic:   key.italic,
		Size:     driver.Points(key.size),
		Axes:     axes,
	}
	format := textFormat(font)
	if format == nil {
		return nil
	}
	align := uintptr(dwAlignLeading)
	switch key.align {
	case driver.TextAlignCenter:
		align = dwAlignCenter
	case driver.TextAlignEnd:
		align = dwAlignTrailing
	case driver.TextAlignJustify:
		align = dwAlignJustified
	}
	ffi.FormatSetTextAlignment(format.ptr(), align)
	if key.rtl {
		// Leading and trailing alignments follow it.
		ffi.FormatSetReadingDirection(format.ptr(), dwReadingRTL)
	}
	if key.wrap != 0 {
		ffi.FormatSetWordWrapping(format.ptr(), uintptr(key.wrap))
	}
	if key.step > 0 {
		ffi.FormatSetLineSpacing(format.ptr(), dwLineSpacingUniform, key.step, key.baseline)
	}
	if key.trim {
		var sign *comObject
		ffi.DWCreateEllipsisTrimmingSign(dwriteFactory().ptr(), format.ptr(), unsafe.Pointer(&sign))
		trim := trimming{granularity: dwTrimmingCharacter}
		ffi.FormatSetTrimming(format.ptr(), unsafe.Pointer(&trim), sign.ptr())
		sign.release()
	}

	textFormatsMu.Lock()
	if existing := textFormats[key]; existing != nil {
		existing.addRef()
		textFormatsMu.Unlock()
		format.release()
		return existing
	}
	if len(textFormats) >= maxTextFormats {
		for k, f := range textFormats {
			f.release()
			delete(textFormats, k)
		}
	}
	format.addRef()
	textFormats[key] = format
	textFormatsMu.Unlock()
	return format
}

// textFormat returns a format of font, or nil.
func textFormat(font driver.Font) *comObject {
	f := dwriteFactory()
	if f == nil {
		return nil
	}
	var format *comObject
	fonts := fontCollection()
	if fonts != nil {
		// The format holds the collection itself.
		defer fonts.release()
	}
	if failed(ffi.DWCreateTextFormat(f.ptr(), wide(fontName(font.Family)), fonts.ptr(), fontWeight(font.Weight), fontStyle(font.Italic), dwStretchNormal, max(float32(font.Size), 0.1), wide(font.Language), unsafe.Pointer(&format))) {
		return nil
	}
	if fallback := fontFallback(font.Family); fallback != nil {
		// The format holds the fallback itself.
		if format1 := format.query(&iidDWriteTextFormat1); format1 != nil {
			ffi.FormatSetFontFallback(format1.ptr(), fallback.ptr())
			format1.release()
		}
		fallback.release()
	}
	if vals := axisValues(font); len(vals) > 0 {
		if format3 := format.query(&iidDWriteTextFormat3); format3 != nil {
			ffi.FormatSetFontAxisValues(format3.ptr(), unsafe.Pointer(&vals[0]), uintptr(len(vals)))
			format3.release()
		}
	}
	return format
}

// inlineObject is an attachment's placeholder: an IDWriteInlineObject of
// the attachment's size that draws nothing, as its view is drawn as a
// child of the text's. DirectWrite holds it by reference counting.
type inlineObject struct {
	vtbl    *[7]uintptr
	refs    int32
	metrics inlineMetrics
}

var (
	inlineVtbl = [7]uintptr{
		ffi.InlineQueryInterface(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *unsafe.Pointer) uintptr {
			return inlineQueryInterface((*inlineObject)(a0), (*guid)(a1), a2)
		}),
		ffi.InlineAddRef(func(a0 unsafe.Pointer) uintptr { return inlineAddRef((*inlineObject)(a0)) }),
		ffi.InlineRelease(func(a0 unsafe.Pointer) uintptr { return inlineRelease((*inlineObject)(a0)) }),
		ffi.InlineDraw(func(a0 unsafe.Pointer, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr, a7 uintptr) uintptr {
			return inlineDraw((*inlineObject)(a0), a1, a2, a3, a4, a5, a6, a7)
		}),
		ffi.InlineGetMetrics(func(a0 unsafe.Pointer, a1 unsafe.Pointer) uintptr {
			return inlineGetMetrics((*inlineObject)(a0), (*inlineMetrics)(a1))
		}),
		ffi.InlineGetOverhang(func(a0 unsafe.Pointer, a1 unsafe.Pointer) uintptr {
			return inlineGetOverhang((*inlineObject)(a0), (*overhangMetrics)(a1))
		}),
		ffi.InlineGetBreakConditions(func(a0 unsafe.Pointer, a1 *uint32, a2 *uint32) uintptr {
			return inlineGetBreakConditions((*inlineObject)(a0), a1, a2)
		}),
	}
	inlinesMu sync.Mutex
	inlines   = map[*inlineObject]struct{}{}
)

// newInline returns a placeholder holding one reference, the caller's.
func newInline(m inlineMetrics) *inlineObject {
	o := &inlineObject{vtbl: &inlineVtbl, refs: 1, metrics: m}
	inlinesMu.Lock()
	inlines[o] = struct{}{}
	inlinesMu.Unlock()
	return o
}

func (o *inlineObject) ptr() uintptr { return uintptr(unsafe.Pointer(o)) }

func inlineQueryInterface(o *inlineObject, iid *guid, out *unsafe.Pointer) uintptr {
	if *iid == iidUnknown || *iid == iidDWriteInline {
		*out = unsafe.Pointer(o)
		inlineAddRef(o)
		return sOK
	}
	*out = nil
	return eNoInterface
}

func inlineAddRef(o *inlineObject) uintptr {
	inlinesMu.Lock()
	defer inlinesMu.Unlock()
	o.refs++
	return uintptr(o.refs)
}

func inlineRelease(o *inlineObject) uintptr {
	inlinesMu.Lock()
	defer inlinesMu.Unlock()
	if o.refs--; o.refs == 0 {
		delete(inlines, o)
	}
	return uintptr(o.refs)
}

// inlineDraw draws nothing. Its float arguments are not where a Go
// callback reads them, but it reads none.
func inlineDraw(o *inlineObject, context, renderer, a, b, c, d, e uintptr) uintptr { return sOK }

func inlineGetMetrics(o *inlineObject, out *inlineMetrics) uintptr {
	*out = o.metrics
	return sOK
}

func inlineGetOverhang(o *inlineObject, out *overhangMetrics) uintptr {
	*out = overhangMetrics{}
	return sOK
}

func inlineGetBreakConditions(o *inlineObject, before, after *uint32) uintptr {
	*before, *after = 0, 0 // DWRITE_BREAK_CONDITION_NEUTRAL
	return sOK
}

// textRun is a range of the text in one style, in UTF-16 units.
type textRun struct {
	start, end uint32
	style      driver.TextStyle
	bg         driver.TextBackground
	hidden     bool
}

// textAttachment is an attachment's place and extents, in points.
type textAttachment struct {
	pos          uint32 // its UTF-16 offset
	size         driver.Size
	top          float32 // how far its top is above the baseline
	above, below float32
}

// preparedText is text shaped once, measured on the engine goroutine.
type preparedText struct {
	w           *window
	units       []uint16
	offsets     []int // each unit's UTF-8 offset, and the text's length last
	origUTF16   []int // each unit's original UTF-16 offset when word joiners were inserted, else nil
	keepAll     bool
	style       driver.TextStyle
	runs        []textRun
	attachments []textAttachment
	maxLines    int
	ellipsize   driver.EllipsizeMode
	shadow      driver.TextShadow
	hasHidden   bool
	// cut is the text, kept when it ellipsizes at its head or middle,
	// which DirectWrite's trimming cannot: Layout cuts it, its last line's
	// rest when it has several (rest).
	cut  *driver.AttributedText
	rest bool
	// step is the uniform line height, 0 for DirectWrite's own, and
	// baseline where the baseline is in each of its lines.
	step, baseline float32
	layout         *comObject // the engine's, for measuring
	inlines        []*inlineObject
	plain          string
	emojiOnly      bool
}

// WordRange implements driver.WordBreaker with icu.dll.
func (*window) WordRange(text string, offset int) (int, int) {
	return icu.WordRange(text, offset)
}

// NextWord implements driver.WordBreaker with icu.dll.
func (*window) NextWord(text string, offset int, dir int) int {
	return icu.NextWord(text, offset, dir)
}

// Prepare implements core.TextEngine on the engine goroutine.
func (w *window) Prepare(t *driver.AttributedText) driver.PreparedText {
	pt := &preparedText{w: w, style: t.Style, maxLines: t.MaxLines, ellipsize: t.Ellipsize, shadow: t.Shadow, hasHidden: t.HasHidden()}
	if len(t.Spans) == 0 && len(t.Attachments) == 0 && !pt.hasHidden && pt.shadow.Color == 0 && driver.IsEmojiOnly(t.Text) {
		pt.plain = t.Text
		pt.emojiOnly = true
	}
	if t.Ellipsize == driver.EllipsizeHead || t.Ellipsize == driver.EllipsizeMiddle {
		switch {
		case t.MaxLines == 1 && !strings.ContainsAny(t.Text, "\n\r"):
			c := *t
			pt.cut = &c
		case t.MaxLines > 1:
			c := *t
			pt.cut, pt.rest = &c, true
		}
	}
	type rawRun struct {
		start, end int
		style      driver.TextStyle
		bg         driver.TextBackground
		hidden     bool
	}
	var rawRuns []rawRun
	var keepAllRanges [][2]int
	at := 0
	addRaw := func(start, end int, style driver.TextStyle, bg driver.TextBackground, hidden bool) {
		if end > start {
			rawRuns = append(rawRuns, rawRun{start, end, style, bg, hidden})
			if driver.KeepAllWords(style.Font.Language) {
				for _, r := range driver.KeepAllWordRanges(t.Text[start:end]) {
					keepAllRanges = append(keepAllRanges, [2]int{start + r[0], start + r[1]})
				}
			}
		}
	}
	for _, sp := range t.Spans {
		start, end := min(max(sp.Start, at), len(t.Text)), min(max(sp.End, at), len(t.Text))
		addRaw(at, start, t.Style, driver.TextBackground{}, false)
		addRaw(start, end, sp.Style, sp.Background, sp.Hidden)
		at = max(at, end)
	}
	addRaw(at, len(t.Text), t.Style, driver.TextBackground{}, false)
	pt.units, pt.offsets, pt.origUTF16 = encodeKeepAllText(t.Text, keepAllRanges)
	pt.keepAll = len(keepAllRanges) > 0
	// unit returns the UTF-16 offset of byte offset b.
	unit := func(b int) uint32 {
		lo, hi := 0, len(pt.offsets)-1
		for lo < hi {
			mid := (lo + hi) / 2
			if pt.offsets[mid] < b {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		return uint32(lo)
	}
	for _, r := range rawRuns {
		pt.runs = append(pt.runs, textRun{unit(r.start), unit(r.end), r.style, r.bg, r.hidden})
	}
	for _, a := range t.Attachments {
		if a.Offset < 0 || a.Offset >= len(t.Text) {
			continue
		}
		if r, _ := utf8.DecodeRuneInString(t.Text[a.Offset:]); r != driver.AttachmentRune {
			continue
		}
		font := pt.runAt(unit(a.Offset)).style.Font
		m := metricsOf(font)
		size := float32(font.Size)
		extent := driver.FontExtent{Ascent: driver.Points(m.ascent * size), Descent: driver.Points(m.descent * size),
			XHeight: driver.Points(m.xHeight * size)}
		above, below := a.Extent(extent)
		pt.attachments = append(pt.attachments, textAttachment{pos: unit(a.Offset), size: a.Size,
			top: float32(a.Ascent(extent)), above: float32(above), below: float32(below)})
	}
	if t.Style.LineHeight > 0 {
		m := metricsOf(t.Style.Font)
		size := float32(t.Style.Font.Size)
		pt.step = float32(t.Style.LineHeight)
		// The font centered in the line.
		pt.baseline = (pt.step-(m.ascent+m.descent)*size)/2 + m.ascent*size
	}
	for _, a := range pt.attachments {
		pt.inlines = append(pt.inlines, newInline(inlineMetrics{width: float32(a.size.Width),
			height: a.above + a.below, baseline: a.above}))
	}
	return pt
}

// runAt returns the run holding unit i.
func (pt *preparedText) runAt(i uint32) *textRun {
	for k := range pt.runs {
		if i < pt.runs[k].end {
			return &pt.runs[k]
		}
	}
	if n := len(pt.runs); n > 0 {
		return &pt.runs[n-1]
	}
	return &textRun{style: pt.style}
}

// build returns a layout of the text with no width limit, or nil.
func (pt *preparedText) build() *comObject {
	var wrap uint32
	if pt.maxLines == 1 {
		// A text limited to one line does not wrap: it is truncated.
		wrap = dwNoWrap
	} else if pt.keepAll {
		// Keep Korean words whole between spaces while breaking a single word that overflows the line.
		wrap = dwEmergencyBreak
	}
	base := pt.style.Font
	baseAxesKey := driver.FontAxesKey(base)
	key := formatKey{
		family:   base.Family,
		language: base.Language,
		weight:   base.Weight,
		italic:   base.Italic,
		axes:     baseAxesKey,
		size:     max(float32(base.Size), 0.1),
		align:    pt.style.Align,
		rtl:      pt.style.RTL,
		wrap:     wrap,
		step:     pt.step,
		baseline: pt.baseline,
		trim:     pt.maxLines > 0 && pt.ellipsize != driver.EllipsizeClip,
	}
	format := cachedTextFormat(key, base.Axes)
	if format == nil {
		return nil
	}
	defer format.release()
	units := pt.units
	if len(units) == 0 {
		units = []uint16{0}
	}
	var layout *comObject
	if failed(ffi.DWCreateTextLayout(dwriteFactory().ptr(), &units[0], uintptr(len(pt.units)), format.ptr(), unbounded, unboundedHeight, unsafe.Pointer(&layout))) {
		return nil
	}
	var spacing, layout4 *comObject
	baseSize := max(float32(base.Size), 0.1)
	for _, r := range pt.runs {
		n := r.end - r.start
		f := r.style.Font
		if f.Family != base.Family {
			name := wide(fontName(f.Family))
			ffi.LayoutSetFontFamilyName(layout.ptr(), name, ffi.TextRange{Start: r.start, Length: n})
		}
		if f.Weight != base.Weight {
			ffi.LayoutSetFontWeight(layout.ptr(), fontWeight(f.Weight), ffi.TextRange{Start: r.start, Length: n})
		}
		if f.Italic != base.Italic {
			ffi.LayoutSetFontStyle(layout.ptr(), fontStyle(f.Italic), ffi.TextRange{Start: r.start, Length: n})
		}
		if sz := max(float32(f.Size), 0.1); sz != baseSize {
			ffi.LayoutSetFontSize(layout.ptr(), sz, ffi.TextRange{Start: r.start, Length: n})
		}
		if f.Language != base.Language {
			// The format has the text's own; a span in another language picks its glyphs and fallback by its own.
			locale := wide(f.Language)
			ffi.LayoutSetLocaleName(layout.ptr(), locale, ffi.TextRange{Start: r.start, Length: n})
		}
		if driver.FontAxesKey(f) != baseAxesKey {
			if layout4 == nil {
				layout4 = layout.query(&iidDWriteTextLayout4)
			}
			if layout4 != nil {
				vals := axisValues(f)
				var ptr uintptr
				if len(vals) > 0 {
					ptr = uintptr(unsafe.Pointer(&vals[0]))
				}
				ffi.LayoutSetFontAxisValues(layout4.ptr(), ptr, uintptr(len(vals)), ffi.TextRange{Start: r.start, Length: n})
			}
		}
		if ls := float32(r.style.LetterSpacing); ls != 0 {
			if spacing == nil {
				spacing = layout.query(&iidDWriteTextLayout1)
			}
			if spacing != nil {
				ffi.LayoutSetCharacterSpacing(spacing.ptr(), 0, ls, 0, ffi.TextRange{Start: r.start, Length: n})
			}
		}
		if t := typography(f); t != nil {
			ffi.LayoutSetTypography(layout.ptr(), t.ptr(), ffi.TextRange{Start: r.start, Length: n})
			t.release()
		}
	}
	// DirectWrite has no first-line indent: the first character of each
	// paragraph takes it as leading spacing, which DirectWrite breaks,
	// aligns and hit-tests with, so no offset moves.
	if indent := float32(pt.style.Indent); indent > 0 {
		if spacing == nil {
			spacing = layout.query(&iidDWriteTextLayout1)
		}
		if spacing != nil {
			for _, at := range paragraphStarts(pt.units) {
				n := uint32(1)
				if utf16.IsSurrogate(rune(pt.units[at])) && int(at)+1 < len(pt.units) {
					n = 2
				}
				ls := float32(pt.runAt(at).style.LetterSpacing)
				ffi.LayoutSetCharacterSpacing(spacing.ptr(), indent, ls, 0, ffi.TextRange{Start: at, Length: n})
			}
		}
	}
	spacing.release()
	layout4.release()
	for i, a := range pt.attachments {
		ffi.LayoutSetInlineObject(layout.ptr(), pt.inlines[i].ptr(), ffi.TextRange{Start: a.pos, Length: 1})
	}
	return layout
}

// paragraphStarts returns the first unit of each paragraph of units
// that holds a character: the text's start and each unit after a line
// break.
func paragraphStarts(units []uint16) []uint32 {
	var out []uint32
	start := true
	for i, u := range units {
		switch {
		case u == '\n' || u == '\r' || u == 0x2029:
			start = true
		case start:
			out = append(out, uint32(i))
			start = false
		}
	}
	return out
}

// lineMetricsOf returns layout's lines.
func lineMetricsOf(layout *comObject) []lineMetrics {
	var count uint32
	ffi.LayoutGetLineMetrics(layout.ptr(), nil, 0, &count)
	if count == 0 {
		return nil
	}
	lines := make([]lineMetrics, count)
	ffi.LayoutGetLineMetrics(layout.ptr(), unsafe.Pointer(&lines[0]), uintptr(count), &count)
	return lines[:min(int(count), len(lines))]
}

// lineBox is a line where it is drawn: its units, its top and baseline,
// and how far it moves down from where DirectWrite put it.
type lineBox struct {
	start, end        uint32 // end includes trailing spaces and the line break
	trailing, newline uint32
	top, height       float32
	baseline          float32
	shift             float32
	dwTop, dwHeight   float32
}

// stack places the lines of a layout.
func (pt *preparedText) stack(lines []lineMetrics) []lineBox {
	boxes := make([]lineBox, len(lines))
	var start uint32
	var top, dwTop float32
	k := 0 // the next attachment
	run := 0
	for i, l := range lines {
		b := lineBox{start: start, end: start + l.length, trailing: l.trailingWhitespace, newline: l.newline,
			top: top, height: l.height, baseline: top + l.baseline, dwTop: dwTop, dwHeight: l.height}
		if pt.step > 0 {
			above, below := pt.baseline, pt.step-pt.baseline
			for ; k < len(pt.attachments) && pt.attachments[k].pos < b.end; k++ {
				above = max(above, pt.attachments[k].above)
				below = max(below, pt.attachments[k].below)
			}
			b.height, b.baseline = above+below, top+above
		}
		for run < len(pt.runs) && pt.runs[run].end <= start {
			run++
		}
		for _, r := range pt.runs[run:] {
			if r.start >= b.end {
				break
			}
			shift := float32(r.style.BaselineShift)
			if shift == 0 {
				continue
			}
			m := metricsOf(r.style.Font)
			size := float32(r.style.Font.Size)
			above := max(b.baseline-top, m.ascent*size+shift)
			below := max(top+b.height-b.baseline, m.descent*size-shift)
			b.height, b.baseline = above+below, top+above
		}
		b.shift = b.baseline - (dwTop + l.baseline)
		boxes[i] = b
		start, top, dwTop = b.end, top+b.height, dwTop+l.height
	}
	return boxes
}

// shown returns how many of n lines show.
func (pt *preparedText) shown(n int) int {
	if pt.maxLines > 0 {
		return min(n, pt.maxLines)
	}
	return n
}

// inkWidth returns how wide units from start to end are drawn in layout.
func inkWidth(layout *comObject, start, end uint32) (left, right float32) {
	left, right = float32(math.Inf(1)), float32(math.Inf(-1))
	if end <= start {
		return 0, 0
	}
	var buf [16]hitTestMetrics
	var count uint32
	ffi.LayoutHitTestTextRange(layout.ptr(), uintptr(start), uintptr(end-start), 0, 0, unsafe.Pointer(&buf[0]), uintptr(len(buf)), &count)
	for _, m := range buf[:min(int(count), len(buf))] {
		left, right = min(left, m.left), max(right, m.left+m.width)
	}
	if right < left {
		return 0, 0
	}
	return left, right
}

// spanEdges returns where units from start to end begin and end on their
// line, trailing spaces included, which hit testing a range leaves out.
func spanEdges(layout *comObject, start, end uint32) (left, right float32) {
	if end <= start {
		return 0, 0
	}
	edge := func(pos uint32, trailing uintptr) float32 {
		var x, y float32
		var m hitTestMetrics
		ffi.LayoutHitTestTextPosition(layout.ptr(), uintptr(pos), trailing, &x, &y, unsafe.Pointer(&m))
		return x
	}
	a, b := edge(start, 0), edge(end-1, 1)
	return min(a, b), max(a, b)
}

func (pt *preparedText) Measure(maxWidth driver.Points) driver.Size {
	if pt.layout == nil {
		pt.layout = pt.build()
		if pt.layout == nil {
			return driver.Size{}
		}
	}
	limit := float32(unbounded)
	if !maxWidth.IsAuto() {
		limit = max(float32(maxWidth), 0)
	}
	ffi.LayoutSetMaxHeight(pt.layout.ptr(), unboundedHeight)
	ffi.LayoutSetMaxWidth(pt.layout.ptr(), limit)
	raw := lineMetricsOf(pt.layout)
	boxes := pt.stack(raw)
	shown := pt.shown(len(boxes))
	var width, height float32
	for _, b := range boxes[:shown] {
		height += b.height
	}
	if shown < len(boxes) {
		var preWidth, dwHeight float32
		for _, b := range boxes[:shown] {
			l, r := spanEdges(pt.layout, b.start, b.end-b.newline)
			preWidth = max(preWidth, r-l)
			dwHeight += b.dwHeight
		}
		var trimmedWidth float32
		var trimmedLines uint32
		if pt.ellipsize != driver.EllipsizeClip {
			// Apply the same height limit Layout uses so GetMetrics reflects
			// DirectWrite's truncation before resetting the shared layout.
			ffi.LayoutSetMaxHeight(pt.layout.ptr(), dwHeight+0.01)
			var m textMetrics
			ffi.LayoutGetMetrics(pt.layout.ptr(), unsafe.Pointer(&m))
			ffi.LayoutSetMaxHeight(pt.layout.ptr(), unboundedHeight)
			trimmedWidth, trimmedLines = m.widthWithTrailing, m.lineCount
		}
		softWrap := shown > 0 && boxes[shown-1].newline == 0
		width = limitedMeasureWidth(limitedMeasureInput{
			preWidth:     preWidth,
			trimmedWidth: trimmedWidth,
			trimmedLines: int(trimmedLines),
			shown:        shown,
			limit:        limit,
			bounded:      limit < unbounded,
			softWrap:     softWrap,
			ellipsize:    pt.ellipsize,
			useCut:       pt.cut != nil,
		})
	} else {
		var m textMetrics
		ffi.LayoutGetMetrics(pt.layout.ptr(), unsafe.Pointer(&m))
		firstTrimmed := len(raw) > 0 && raw[0].trimmed != 0
		width = singlePassMeasureWidth(m.widthWithTrailing, limit, limit < unbounded, pt.cut != nil, firstTrimmed)
	}
	return driver.Size{Width: driver.Points(width), Height: driver.Points(height)}
}

// textScale returns the pixels per point a layout's hairlines snap to:
// the window's, or 1 for TextEngine's text, which has no window.
func (w *window) textScale() float64 {
	if w == nil || w.scale <= 0 {
		return 1
	}
	return w.scale
}

// Layout lays the text out at size in a layout of its own, which the
// main thread draws and releases.
func (pt *preparedText) Layout(size driver.Size) driver.TextLayout {
	// The most characters that fit around the ellipsis, as a text of
	// their own.
	fits := func(c *driver.AttributedText) bool {
		p := pt.w.Prepare(c)
		defer p.Release()
		return p.Measure(driver.Auto).Width <= size.Width+0.01
	}
	var cut driver.AttributedText
	switch {
	case pt.cut == nil:
	case pt.rest:
		// The lines before the last as they wrap, the rest cut.
		whole := *pt.cut
		whole.MaxLines = 0
		p := pt.w.Prepare(&whole)
		l := p.Layout(size).(*textLayout)
		lines := l.TextLines()
		l.Release()
		p.Release()
		if len(lines) > pt.cut.MaxLines {
			cut = pt.cut.CutRest(lines[pt.cut.MaxLines-1].Start, fits)
		}
	case pt.Measure(driver.Auto).Width > size.Width:
		cut = pt.cut.CutToFit(fits)
	}
	if cut.Text != "" {
		p := pt.w.Prepare(&cut)
		defer p.Release()
		l := p.Layout(size).(*textLayout)
		// Attachments by the app's indices: those cut out are hidden.
		if len(pt.cut.Attachments) > 0 {
			boxes := make([]attachmentBox, len(pt.cut.Attachments))
			for k, o := range cut.Origin {
				if k < len(l.attachments) && o < len(boxes) {
					boxes[o] = l.attachments[k]
				}
			}
			l.attachments = boxes
		}
		return l
	}
	l := &textLayout{color: pt.style.Color, offsets: pt.offsets, origUTF16: pt.origUTF16, attachments: make([]attachmentBox, len(pt.attachments)),
		shadow: pt.shadow, hasHidden: pt.hasHidden, runs: pt.runs, style: pt.style}
	layout := pt.layout
	if layout != nil {
		pt.layout = nil
		ffi.LayoutSetMaxHeight(layout.ptr(), unboundedHeight)
	} else {
		layout = pt.build()
	}
	if layout == nil {
		return l
	}
	l.layout = layout
	l.carets.Set(l.caretLines)
	// A little over the width, so that rounding does not wrap what fit.
	ffi.LayoutSetMaxWidth(layout.ptr(), max(float32(size.Width), 0)+0.01)
	boxes := pt.stack(lineMetricsOf(layout))
	shown := pt.shown(len(boxes))
	if shown < len(boxes) {
		// DirectWrite trims what does not fit its height and ends the
		// last line that does with the ellipsis.
		var h float32
		for _, b := range boxes[:shown] {
			h += b.dwHeight
		}
		ffi.LayoutSetMaxHeight(layout.ptr(), h+0.01)
	}
	l.lines = boxes[:shown]
	if pt.maxLines > 0 && pt.ellipsize == driver.EllipsizeClip && len(l.lines) > 0 {
		last := l.lines[len(l.lines)-1]
		l.clip = rectF{0, 0, float32(size.Width), last.top + last.height}
	}
	for i, b := range l.lines {
		if n := len(l.groups); n > 0 && l.groups[n-1].shift == b.shift {
			l.groups[n-1].to = i + 1
		} else {
			l.groups = append(l.groups, lineGroup{from: i, to: i + 1, shift: b.shift})
		}
	}
	for i, a := range pt.attachments {
		line := -1
		for k, b := range l.lines {
			if a.pos >= b.start && a.pos < b.end {
				line = k
			}
		}
		if line < 0 {
			continue
		}
		var x, y float32
		var m hitTestMetrics
		ffi.LayoutHitTestTextPosition(layout.ptr(), uintptr(a.pos), 0, &x, &y, unsafe.Pointer(&m))
		if m.isTrimmed != 0 {
			continue
		}
		l.attachments[i] = attachmentBox{shown: true, box: driver.Bounds{
			Origin: driver.Point{X: driver.Points(x), Y: driver.Points(l.lines[line].baseline - a.top)}, Size: a.size}}
	}
	thin := float32(1 / pt.w.textScale())
	// An underline clears the descenders of the fonts its runs are drawn
	// in, fallback fonts included, read once a layout has one.
	var drawn []runDescent
	read := false
	faces := func() []runDescent {
		if !read {
			drawn, read = runFontDescents(layout), true
		}
		return drawn
	}
	for _, r := range pt.runs {
		if r.hidden {
			l.hidden = append(l.hidden, textRange{r.start, r.end - r.start})
			continue
		}
		// A distinct effect splits a shifted run even when its color matches its neighbors.
		if r.style.BaselineShift != 0 || visible(r.style.Color) && r.style.Color != l.color {
			l.colors = append(l.colors, colorRange{r.start, r.end - r.start, r.style.Color, float32(r.style.BaselineShift)})
		}
		bg := visible(r.bg.Color)
		deco := r.style.Decoration & (driver.TextDecorationUnderline | driver.TextDecorationLineThrough)
		lineColor := r.style.Color
		if r.style.DecorationColor != 0 {
			lineColor = r.style.DecorationColor
		}
		if !bg && deco == 0 {
			continue
		}
		m := metricsOf(r.style.Font)
		size := float32(r.style.Font.Size)
		for i, b := range l.lines {
			if bg {
				// Hanging spaces at the line's end are not painted.
				from := max(r.start, b.start)
				x0, x1 := inkWidth(layout, from, min(r.end, b.end-b.trailing-b.newline))
				if x0, x1 = l.unindentRange(i, from, x0, x1); x1 > x0 {
					top, bottom := r.bg.VerticalBounds(driver.Points((m.ascent + m.descent) * size))
					if bottom > top {
						y := b.baseline - m.ascent*size - float32(r.style.BaselineShift)
						box := rectF{x0, y + float32(top), x1, y + float32(bottom)}
						radius := max(0, min(float32(r.bg.Radius), (box.bottom-box.top)/2))
						l.backgrounds = append(l.backgrounds, backgroundBox{box, r.bg.Color, radius})
					}
				}
			}
			if deco == 0 {
				continue
			}
			from, to := max(r.start, b.start), min(r.end, b.end-b.newline)
			x0, x1 := spanEdges(layout, from, to)
			x0, x1 = l.unindentRange(i, from, x0, x1)
			if x1 <= x0 {
				continue
			}
			line := func(position, thickness float32, under bool) {
				t := max(thickness*size, thin)
				if dt := float32(r.style.DecorationThickness); dt > 0 {
					t = dt
				}
				y := b.baseline - float32(r.style.BaselineShift)
				if under {
					top := r.style.UnderlineTop(float64(-position*size-t/2), float64(t), float64(runsDescent(faces(), from, to, m.descent*size)))
					y += float32(top) + t/2
				} else {
					y -= position * size
				}
				l.decorations = append(l.decorations, decoration{rectF{x0, y - t/2, x1, y + t/2}, lineColor, r.style.DecorationStyle})
			}
			if deco&driver.TextDecorationUnderline != 0 {
				line(m.underline, m.underlineThickness, true)
			}
			if deco&driver.TextDecorationLineThrough != 0 {
				line(m.strike, m.strikeThickness, false)
			}
		}
	}
	for _, h := range l.hidden {
		ffi.LayoutSetDrawingEffect(layout.ptr(), hiddenEffectObj.ptr(), ffi.TextRange{Start: h.start, Length: h.length})
	}
	if pt.emojiOnly && len(l.lines) == 1 && len(l.groups) == 1 && len(l.colors) == 0 && len(l.backgrounds) == 0 && len(l.decorations) == 0 {
		l.emojiOnly = true
		l.emojiText = pt.plain
		ffi.LayoutGetMetrics(layout.ptr(), unsafe.Pointer(&l.emojiMetrics))
		ffi.LayoutGetOverhangMetrics(layout.ptr(), unsafe.Pointer(&l.emojiOverhang))
	}
	return l
}

func (pt *preparedText) Release() {
	releaseAll(&pt.layout)
	for _, o := range pt.inlines {
		inlineRelease(o)
	}
	pt.inlines = nil
}

// runsDescent returns the deepest descent of the fonts runs draws the
// units from start to end in, or fallback when none of them is drawn.
func runsDescent(runs []runDescent, start, end uint32, fallback float32) float32 {
	deepest, found := float32(0), false
	for _, r := range runs {
		if r.start < end && start < r.end {
			deepest, found = max(deepest, r.descent), true
		}
	}
	if !found {
		return fallback
	}
	return deepest
}

// colorRange is a span's color, set as a drawing effect.
type colorRange struct {
	start, length uint32
	color         driver.Color
	shift         float32
}

// backgroundBox is a span's background on one line, in the text's points.
type backgroundBox struct {
	r      rectF
	color  driver.Color
	radius float32
}

// decoration is an underline or a strikethrough on one line: its line's
// box, centered on it.
type decoration struct {
	r     rectF
	color driver.Color
	style driver.TextDecorationStyle
}

// draw paints d moved by x, y in its style: a solid line fills its box,
// the others are drawn along its middle.
func (d decoration) draw(p *painter, x, y float32) {
	r := rectF{d.r.left + x, d.r.top + y, d.r.right + x, d.r.bottom + y}
	t := r.bottom - r.top
	switch d.style {
	case driver.DecorationDouble:
		p.fillRect(rectF{r.left, r.top - t, r.right, r.bottom - t}, d.color)
		p.fillRect(rectF{r.left, r.top + t, r.right, r.bottom + t}, d.color)
	case driver.DecorationDotted, driver.DecorationDashed:
		on, step := t, 2*t
		if d.style == driver.DecorationDashed {
			dash, gap := driver.DecorationDashes(float64(r.right-r.left), float64(t))
			on, step = float32(dash), float32(dash+gap)
		}
		for a := r.left; a < r.right; a += step {
			p.fillRect(rectF{a, r.top, min(a+on, r.right), r.bottom}, d.color)
		}
	case driver.DecorationWavy:
		// A band along a sine, a wavelength four thicknesses long.
		amp, wave := max(t, 1), 4*max(t, 1)
		mid := (r.top + r.bottom) / 2
		var top, bottom []pointF
		for a := r.left; ; a += wave / 8 {
			a = min(a, r.right)
			dy := amp * float32(math.Sin(float64(2*math.Pi*(a-r.left)/wave)))
			top = append(top, pointF{a, mid + dy - t/2})
			bottom = append(bottom, pointF{a, mid + dy + t/2})
			if a >= r.right {
				break
			}
		}
		for _, b := range slices.Backward(bottom) {
			top = append(top, b)
		}
		if g := p.polygon(top); g != nil {
			p.fillGeometry(g, d.color)
			g.release()
		}
	default:
		p.fillRect(r, d.color)
	}
}

type attachmentBox struct {
	box   driver.Bounds // in the content box, in points
	shown bool
}

// lineGroup is lines drawn together, moved down by shift.
type lineGroup struct {
	from, to int
	shift    float32
}

// textLayout is text laid out at its final size, drawn on the main
// thread.
type textLayout struct {
	layout      *comObject
	color       driver.Color
	offsets     []int
	origUTF16   []int
	lines       []lineBox
	groups      []lineGroup
	colors      []colorRange
	shifts      map[*comObject]float32
	hidden      []textRange
	hasHidden   bool
	backgrounds []backgroundBox
	decorations []decoration
	attachments []attachmentBox
	// runs and style are the text's, for the fonts of its lines.
	runs  []textRun
	style driver.TextStyle
	// clip, when not empty, cuts the lines a clipped text shows.
	clip rectF
	// shadow is drawn behind the glyphs: their outline recorded, then
	// shaded by an effect, in shadowGeneration.
	shadow                   driver.TextShadow
	shadowList, shadowEffect *comObject
	shadowImage              *comObject
	shadowGeneration         uint64
	// The brushes of colors, set as drawing effects in generation.
	brushes    []*comObject
	generation uint64
	// carets hit-tests the lines, read from the layout when first asked.
	carets driver.LazyCarets
	// Pure single-line color emoji metadata for the GPU emoji bitmap atlas.
	emojiOnly     bool
	emojiText     string
	emojiMetrics  textMetrics
	emojiOverhang overhangMetrics
}

// HitTest implements driver.TextHitTester.
func (l *textLayout) HitTest(p driver.Point) driver.Caret { return l.carets.HitTest(p) }

// CaretRect implements driver.TextHitTester.
func (l *textLayout) CaretRect(c driver.Caret) (driver.Bounds, bool) { return l.carets.CaretRect(c) }

// RangeRects implements driver.TextHitTester.
func (l *textLayout) RangeRects(start, end int, out []driver.Bounds) []driver.Bounds {
	return l.carets.RangeRects(start, end, out)
}

func (l *textLayout) orig(u uint32) int {
	if l.origUTF16 == nil {
		return int(u)
	}
	if int(u) >= len(l.origUTF16) {
		return l.origUTF16[len(l.origUTF16)-1]
	}
	return l.origUTF16[u]
}

// caretLines reads where the lines' clusters are from DirectWrite: each
// cluster's box and bidi level at its first unit, line by line, without
// the line's break, its y the line's box.
func (l *textLayout) caretLines() driver.CaretLayout {
	out := make(driver.CaretLayout, 0, len(l.lines))
	indent := max(l.style.Indent, 0)
	for i, b := range l.lines {
		cl := driver.CaretLine{Start: l.orig(b.start), End: l.orig(b.end),
			Box: driver.Bounds{Origin: driver.Point{Y: driver.Points(b.top)}, Size: driver.Size{Height: driver.Points(b.height)}}}
		left, right := spanEdges(l.layout, b.start, b.end-b.trailing-b.newline)
		cl.Box.Origin.X, cl.Box.Size.Width = driver.Points(left), driver.Points(right-left)
		for pos := b.start; pos < b.end-b.newline; {
			var x, y float32
			var m hitTestMetrics
			ffi.LayoutHitTestTextPosition(l.layout.ptr(), uintptr(pos), 0, &x, &y, unsafe.Pointer(&m))
			end := max(m.position+m.length, pos+1)
			if cs, ce := l.orig(pos), l.orig(end); ce > cs {
				cl.Clusters = append(cl.Clusters, driver.CaretCluster{Start: cs, End: ce,
					Left: driver.Points(m.left), Right: driver.Points(m.left + m.width), RTL: m.bidiLevel&1 != 0})
			}
			pos = end
		}
		cl.RTL = l.style.RTL
		if l.opensParagraph(i) {
			unindent(&cl, indent)
		}
		out = append(out, cl)
	}
	return out
}

// opensParagraph says whether line i opens a paragraph with an indent, which DirectWrite counts as leading spacing in the box of the line's first character.
func (l *textLayout) opensParagraph(i int) bool {
	return l.style.Indent > 0 && (i == 0 || l.lines[i-1].newline > 0)
}

// unindentRange takes the indent out of the edges left and right of the units from start on line i when start is the first character of a paragraph, whose box holds the indent, so its backgrounds, decorations and bounds start past it.
func (l *textLayout) unindentRange(i int, start uint32, left, right float32) (float32, float32) {
	indent := float32(l.style.Indent)
	if !l.opensParagraph(i) || start != l.lines[i].start || right-left <= indent {
		return left, right
	}
	var x, y float32
	var m hitTestMetrics
	ffi.LayoutHitTestTextPosition(l.layout.ptr(), uintptr(start), 0, &x, &y, unsafe.Pointer(&m))
	if m.bidiLevel&1 != 0 {
		return left, right - indent
	}
	return left + indent, right
}

// unindent takes the indent a paragraph's first line opens with, which
// DirectWrite counts in its first character's box as leading spacing,
// out of that character and the line, so its caret and selection start
// past the indent.
func unindent(cl *driver.CaretLine, indent driver.Points) {
	for j := range cl.Clusters {
		c := &cl.Clusters[j]
		if c.Start != cl.Start || c.Right-c.Left <= indent {
			continue
		}
		if c.RTL {
			c.Right -= indent
		} else {
			c.Left += indent
		}
		if cl.Box.Size.Width > indent {
			cl.Box.Size.Width -= indent
			if !cl.RTL {
				cl.Box.Origin.X += indent
			}
		}
		return
	}
}

// Attachment implements core.AttachmentLayout.
func (l *textLayout) Attachment(i int) (driver.Bounds, bool) {
	if i < 0 || i >= len(l.attachments) {
		return driver.Bounds{}, false
	}
	return l.attachments[i].box, l.attachments[i].shown
}

// Release implements core.TextLayout on the main thread.
func (l *textLayout) Release() {
	l.carets.Drop()
	releaseAll(&l.layout, &l.shadowImage, &l.shadowEffect, &l.shadowList)
	for i := range l.brushes {
		releaseAll(&l.brushes[i])
	}
	l.brushes = nil
}

// effects sets the spans' colors as brushes of the current device.
func (l *textLayout) effects(p *painter) {
	if l.generation == gfxGeneration && len(l.brushes) == len(l.colors) {
		return
	}
	for i := range l.brushes {
		releaseAll(&l.brushes[i])
	}
	l.brushes = l.brushes[:0]
	clear(l.shifts)
	for _, c := range l.colors {
		col := colorOf(c.color)
		var brush *comObject
		ffi.RTCreateSolidColorBrush(p.dc.ptr(), unsafe.Pointer(&col), 0, unsafe.Pointer(&brush))
		l.brushes = append(l.brushes, brush)
		if c.shift != 0 && brush != nil {
			if l.shifts == nil {
				l.shifts = make(map[*comObject]float32)
			}
			l.shifts[brush] = c.shift
		}
		ffi.LayoutSetDrawingEffect(l.layout.ptr(), brush.ptr(), ffi.TextRange{Start: c.start, Length: c.length})
	}
	l.generation = gfxGeneration
}

// inkBounds returns the area l paints in its view when placed at box:
// its lines, span backgrounds, decoration lines (with room for double
// and wavy lines) and text shadow.
func (l *textLayout) inkBounds(box driver.Bounds) rectF {
	x, y := float32(box.Origin.X), float32(box.Origin.Y)
	r := noArea
	for _, bg := range l.backgrounds {
		r = union(r, rectF{x + bg.r.left, y + bg.r.top, x + bg.r.right, y + bg.r.bottom})
	}
	drawn := noArea
	textBottom := y + float32(box.Size.Height)
	if len(l.lines) > 0 {
		last := l.lines[len(l.lines)-1]
		textBottom = max(textBottom, y+last.top+last.height)
	}
	textBox := rectF{x, y, x + float32(box.Size.Width), textBottom}
	if !textBox.empty() {
		drawn = union(drawn, textBox)
	}
	// The decorations of the lines a clip shows are drawn whole.
	decorated := noArea
	for _, d := range l.decorations {
		dr := rectF{x + d.r.left, y + d.r.top, x + d.r.right, y + d.r.bottom}
		t := dr.bottom - dr.top
		pad := float32(0)
		switch d.style {
		case driver.DecorationDouble:
			pad = t
		case driver.DecorationWavy:
			pad = max(t, 1)
		}
		decorated = union(decorated, rectF{dr.left, dr.top - pad, dr.right, dr.bottom + pad})
	}
	if visible(l.shadow.Color) && !textBox.empty() {
		// drawShadow blurs by standardDeviation = Radius/2; 2*Radius is 4 sigma.
		blur := 2 * max(float32(l.shadow.Radius), 0)
		dx, dy := float32(l.shadow.Offset.X), float32(l.shadow.Offset.Y)
		drawn = union(drawn, rectF{textBox.left + dx - blur, textBox.top + dy - blur,
			textBox.right + dx + blur, textBox.bottom + dy + blur})
	}
	if !l.clip.empty() && !drawn.empty() {
		drawn = drawn.intersect(rectF{x + l.clip.left, y + l.clip.top, x + l.clip.right, y + l.clip.bottom})
	}
	for _, a := range [2]rectF{drawn, decorated} {
		if !a.empty() {
			r = union(r, a)
		}
	}
	return r
}

// drawBackgrounds paints the span boxes before the selection.
func (l *textLayout) drawBackgrounds(p *painter, x, y float32, tint *driver.Color) {
	if l.layout == nil {
		return
	}
	for _, b := range l.backgrounds {
		c := b.color
		if tint != nil {
			c = tint.Faded(float32(c&0xff) / 255)
		}
		p.fillRounded(rectF{b.r.left + x, b.r.top + y, b.r.right + x, b.r.bottom + y}, b.radius, c)
	}
}

// draw paints the glyphs and their decorations at x, y in the view.
func (l *textLayout) draw(p *painter, x, y float32) {
	if l.layout == nil {
		return
	}
	l.effects(p)
	if !l.clip.empty() {
		p.pushClipRect(rectF{l.clip.left + x, l.clip.top + y, l.clip.right + x, l.clip.bottom + y})
	}
	if l.shadow.Color != 0 {
		l.drawShadow(p, x, y)
	}
	for _, g := range l.groups {
		clip := len(l.groups) > 1
		if clip {
			first, last := l.lines[g.from], l.lines[g.to-1]
			p.pushClipRect(rectF{-unbounded, y + first.top, unbounded, y + last.top + last.height})
		}
		if l.hasHidden || len(l.shifts) != 0 {
			ctx := textDrawContext{shifts: l.shifts, dc: p.dc, defaultBrush: p.solid(l.color), scale: float32(p.scale), colorFont: true}
			ffi.LayoutDraw(l.layout.ptr(), unsafe.Pointer(&ctx), unsafe.Pointer(&textRendererObj), x, y+g.shift)
			runtime.KeepAlive(&ctx)
		} else if len(l.groups) == 1 && l.drawEmojiAtlas(p, x, y+g.shift) {
			// Drawn from the GPU color emoji atlas (or fast COLRv0 while deferred).
		} else {
			ffi.RTDrawTextLayout(p.dc.ptr(), ffi.Point2F{X: x, Y: y + g.shift}, l.layout.ptr(), p.solid(l.color).ptr(), d2dDrawTextEnableColorFont)
		}
		if clip {
			p.pop()
		}
	}
	if !l.clip.empty() {
		p.pop()
	}
	// The lines shown keep their decorations whole: an underline below
	// the last one's descenders reaches past the clip.
	for _, d := range l.decorations {
		d.draw(p, x, y)
	}
	runtime.KeepAlive(l)
}

// drawShadow draws the shadow of the glyphs: the layout recorded on the
// second context, shaded in the shadow's color by Direct2D's shadow
// effect, its blur a standard deviation half the radius, as Core
// Graphics blurs.
func (l *textLayout) drawShadow(p *painter, x, y float32) {
	if l.shadowImage == nil || l.shadowGeneration != gfxGeneration {
		releaseAll(&l.shadowImage, &l.shadowEffect, &l.shadowList)
		l.shadowGeneration = gfxGeneration
		bake := p.g.bake
		if failed(ffi.DCCreateCommandList(bake.ptr(), unsafe.Pointer(&l.shadowList))) {
			return
		}
		ffi.DCSetTarget(bake.ptr(), l.shadowList.ptr())
		ffi.RTSetDpi(bake.ptr(), 96*p.scale, 96*p.scale)
		ffi.RTBeginDraw(bake.ptr())
		t := identity.d2d()
		ffi.RTSetTransform(bake.ptr(), unsafe.Pointer(&t))
		col := colorOf(driver.RGB(0))
		var brush *comObject
		ffi.RTCreateSolidColorBrush(bake.ptr(), unsafe.Pointer(&col), 0, unsafe.Pointer(&brush))
		if brush != nil {
			for _, g := range l.groups {
				if l.hasHidden || len(l.shifts) != 0 {
					ctx := textDrawContext{shifts: l.shifts, dc: bake, defaultBrush: brush, scale: float32(p.scale), shadow: true}
					ffi.LayoutDraw(l.layout.ptr(), unsafe.Pointer(&ctx), unsafe.Pointer(&textRendererObj), 0, g.shift)
					runtime.KeepAlive(&ctx)
				} else {
					ffi.RTDrawTextLayout(bake.ptr(), ffi.Point2F{X: 0, Y: g.shift}, l.layout.ptr(), brush.ptr(), d2dDrawTextEnableColorFont)
				}
			}
			brush.release()
		}
		hr := ffi.RTEndDraw(bake.ptr(), 0, 0)
		ffi.DCSetTarget(bake.ptr(), 0)
		if failed(hr) || failed(ffi.CommandListClose(l.shadowList.ptr())) ||
			failed(ffi.DCCreateEffect(p.dc.ptr(), unsafe.Pointer(&clsidShadow), unsafe.Pointer(&l.shadowEffect))) {
			releaseAll(&l.shadowEffect, &l.shadowList)
			return
		}
		const standardDeviation, color = 0, 1
		sigma := max(float32(l.shadow.Radius)/2, 0)
		c := colorOf(l.shadow.Color)
		ffi.EffectSetValue(l.shadowEffect.ptr(), standardDeviation, d2dPropertyFloat, unsafe.Pointer(&sigma), 4)
		ffi.EffectSetValue(l.shadowEffect.ptr(), color, d2dPropertyVector4, unsafe.Pointer(&c), 16)
		ffi.EffectSetInput(l.shadowEffect.ptr(), 0, l.shadowList.ptr(), 1)
		ffi.EffectGetOutput(l.shadowEffect.ptr(), unsafe.Pointer(&l.shadowImage))
		if l.shadowImage == nil {
			return
		}
	}
	at := pointF{x + float32(l.shadow.Offset.X), y + float32(l.shadow.Offset.Y)}
	ffi.DCDrawImage(p.dc.ptr(), l.shadowImage.ptr(), unsafe.Pointer(&at), nil, d2dInterpolationLinear, 0)
}

// fonts returns the metrics and size of the font unit i is set in.
func (l *textLayout) fonts(i uint32) (faceMetrics, float32) {
	f := l.style.Font
	for _, r := range l.runs {
		if i >= r.start && i < r.end {
			f = r.style.Font
			break
		}
	}
	return metricsOf(f), float32(f.Size)
}

// TextLines implements core.LineLayout: each line's units, box and the
// metrics of the font it starts in.
func (l *textLayout) TextLines() []driver.TextLine {
	out := make([]driver.TextLine, 0, len(l.lines))
	end := len(l.offsets) - 1
	for i, b := range l.lines {
		left, right := float32(0), float32(0)
		if l.layout != nil {
			left, right = spanEdges(l.layout, b.start, b.end-b.trailing-b.newline)
			left, right = l.unindentRange(i, b.start, left, right)
		}
		m, size := l.fonts(b.start)
		out = append(out, driver.TextLine{
			Start: l.offsets[min(int(b.start), end)], End: l.offsets[min(int(b.end), end)],
			Bounds: driver.Bounds{Origin: driver.Point{X: driver.Points(left), Y: driver.Points(b.top)},
				Size: driver.Size{Width: driver.Points(right - left), Height: driver.Points(b.height)}},
			Ascender: driver.Points(b.baseline - b.top), Descender: driver.Points(b.top + b.height - b.baseline),
			CapHeight: driver.Points(m.capHeight * size), XHeight: driver.Points(m.xHeight * size),
		})
	}
	return out
}

// indexAt returns the UTF-8 offset of the character at x, y, in points
// from the content's origin, or -1.
func (l *textLayout) indexAt(x, y float32) int {
	if l.layout == nil {
		return -1
	}
	for i, b := range l.lines {
		if y < b.top || y >= b.top+b.height {
			continue
		}
		var trailing, inside int32
		var m hitTestMetrics
		ffi.LayoutHitTestPoint(l.layout.ptr(), x, y-b.shift, &trailing, &inside, unsafe.Pointer(&m))
		if inside == 0 || int(m.position) >= len(l.offsets) {
			return -1
		}
		// The indent in a paragraph's first character's box is blank.
		if indent := float32(l.style.Indent); m.position == b.start && l.opensParagraph(i) {
			if m.bidiLevel&1 != 0 && x > m.left+m.width-indent || m.bidiLevel&1 == 0 && x < m.left+indent {
				return -1
			}
		}
		return l.offsets[m.position]
	}
	return -1
}
