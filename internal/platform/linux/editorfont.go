//go:build linux && !android

package linux

import (
	"math"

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

// alignBuffer undoes in the text view's own layout, as alignRuns does in a Text's, the shifts Pango gives runs by their line's first script, so the caret, selection and line height follow the glyphs.
func (w *window) alignBuffer(v *view, text string, start, end *textIter) {
	for _, tag := range v.riseTags {
		gtkTextBufferRemoveTag(v.buffer, tag, start, end)
	}
	for _, r := range w.runRises(v.inputConfig(), text, textViewWidth(v.inputConfig())) {
		var a, b textIter
		gtkTextBufferGetIterAtOffset(v.buffer, &a, r.startChar)
		gtkTextBufferGetIterAtOffset(v.buffer, &b, r.startChar+r.charCount)
		gtkTextBufferApplyTag(v.buffer, v.riseTag(r.rise), &a, &b)
	}
}

// textViewWidth is the width a multiline input's text wraps at: allocateNative's whole pixels less the text view's margins.
func textViewWidth(in *driver.InputConfig) driver.Points {
	p := in.Padding
	return driver.Points(math.Ceil(float64(editorBounds(in).Size.Width)) - math.Round(float64(p.Left)) - math.Round(float64(p.Right)))
}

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
