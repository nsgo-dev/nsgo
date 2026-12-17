//go:build linux && !android

package linux

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	pangoItemGetCharOffset       func(*pangoItem) int32
	gskRenderReplayNew           func() uintptr
	gskRenderReplayFree          func(uintptr)
	gskRenderReplaySetFontFilter func(uintptr, uintptr, uintptr, uintptr)
	gskRenderReplayFilterNode    func(uintptr, uintptr) uintptr
	pangoFontGetFontMap          func(uintptr) uintptr
	pangoFontMapReloadFont       func(uintptr, uintptr, float64, uintptr, uintptr) uintptr
	cbEditorFont                 = newCallback(editorFont)
)

func bindEditorFont() {
	if sym, err := purego.Dlsym(pangoLib, "pango_item_get_char_offset"); err == nil {
		purego.RegisterFunc(&pangoItemGetCharOffset, sym)
	}
	// GTK 4.22 introduced render replay. Earlier versions draw the original widget snapshot.
	if !tryBindSyscall(&gskRenderReplayNew, gtkLib, "gsk_render_replay_new") {
		return
	}
	bindSyscall(&gskRenderReplayFree, gtkLib, "gsk_render_replay_free")
	purego.RegisterLibFunc(&gskRenderReplaySetFontFilter, gtkLib, "gsk_render_replay_set_font_filter")
	bindSyscall(&gskRenderReplayFilterNode, gtkLib, "gsk_render_replay_filter_node")
	bindSyscall(&pangoFontGetFontMap, pangoLib, "pango_font_get_font_map")
	if sym, err := purego.Dlsym(pangoLib, "pango_font_map_reload_font"); err == nil {
		purego.RegisterFunc(&pangoFontMapReloadFont, sym)
	}
}

// GTK can rasterize hinted glyphs into unhinted bounds, cutting off the
// top of a capital at fractional scales. Keep its exact face and glyphs
// but reload with the same font options as a Text.
func editorFont(_, font, ctx uintptr) uintptr {
	if f := pangoFontMapReloadFont(pangoFontGetFontMap(font), font, 1, ctx, 0); f != 0 {
		return f
	}
	return gObjectRef(font)
}

// Replay only the native editor child, including GTK's caret and selection.
func (w *window) snapshotEditor(parent, c, snap uintptr) {
	sub := gtkSnapshotNew()
	gtkWidgetSnapshotChild(parent, c, sub)
	node := gtkSnapshotFreeToNode(sub)
	if node == 0 {
		return
	}
	defer gskRenderNodeUnref(node)
	replay := gskRenderReplayNew()
	defer gskRenderReplayFree(replay)
	gskRenderReplaySetFontFilter(replay, cbEditorFont, w.measureContext(false), 0)
	result := gskRenderReplayFilterNode(replay, node)
	if result == 0 {
		gtkSnapshotAppendNode(snap, node)
		return
	}
	gtkSnapshotAppendNode(snap, result)
	gskRenderNodeUnref(result)
}

// Pango aligns fallback fonts to the first script on each line. On a
// Han-first line that can raise Latin letters above the shared baseline
// used by placeRuns. Cancel that shift in the editor's own layout so the
// caret, selection and line height follow the glyphs.
func (w *window) alignBuffer(v *view, text string, start, end *textIter) {
	for _, tag := range v.riseTags {
		gtkTextBufferRemoveTag(v.buffer, tag, start, end)
	}
	if !strings.ContainsFunc(text, func(r rune) bool {
		return r >= 0x1100 && unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana)
	}) || !strings.ContainsFunc(text, latinOrDigit) {
		return
	}

	// Match allocateNative's whole-pixel width and the text view's margins.
	p := v.inputConfig().Padding
	width := math.Ceil(float64(editorBounds(v.inputConfig()).Size.Width)) - math.Round(float64(p.Left)) - math.Round(float64(p.Right))
	s := textSource{text: text, style: v.inputConfig().Style, ui: uiFontFamily()}
	layout := newLayout(w.measureContext(s.style.RTL), &s, driver.Points(width))
	defer gObjectUnref(layout)
	pangoLayoutSetWrap(layout, pangoWrapWordChar)
	iter := pangoLayoutGetIter(layout)
	defer pangoLayoutIterFree(iter)
	for more := true; more; more = pangoLayoutIterNextRun(iter) != 0 {
		rise := pangoLayoutIterGetRunBaseline(iter) - pangoLayoutIterGetBaseline(iter)
		if rise == 0 {
			continue
		}
		run := pangoLayoutIterGetRun(iter)
		if run == 0 {
			continue
		}
		item := (*pangoGlyphItem)(cPointer(run)).item
		if !strings.ContainsFunc(text[item.offset:item.offset+item.length], latinOrDigit) {
			continue
		}
		// GTK counts characters. Before Pango 1.54 only byte offsets are available.
		i := int32(-1)
		if pangoItemGetCharOffset != nil {
			i = pangoItemGetCharOffset(item)
		}
		if i < 0 {
			i = int32(utf8.RuneCountInString(text[:item.offset]))
		}
		var a, b textIter
		gtkTextBufferGetIterAtOffset(v.buffer, &a, i)
		gtkTextBufferGetIterAtOffset(v.buffer, &b, i+item.numChars)
		gtkTextBufferApplyTag(v.buffer, v.riseTag(rise), &a, &b)
	}
}

func latinOrDigit(r rune) bool { return unicode.Is(unicode.Latin, r) || unicode.IsDigit(r) }

func (v *view) riseTag(rise int32) uintptr {
	if tag := v.riseTags[rise]; tag != 0 {
		return tag
	}
	if v.riseTags == nil {
		v.riseTags = make(map[int32]uintptr)
	}
	tag := gtkTextTagNew(nil)
	gObjectSetBool(tag, cstr("rise"), rise, 0)
	gtkTextTagTableAdd(gtkTextBufferGetTagTable(v.buffer), tag)
	gObjectUnref(tag)
	v.riseTags[rise] = tag
	return tag
}
