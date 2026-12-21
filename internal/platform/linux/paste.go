//go:build linux && !android

package linux

import (
	"runtime"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// The caret and pastes of text inputs. The caret is GTK's own: the entry's text widget computes its extents, a text view its cursor locations. A paste is heard from the editor's paste-clipboard signal; GDK reads clipboards asynchronously, so the paste is reported after the text it inserts, with the clipboard's local files, else its image, its HTML (text/html), and its text.

type gdkRectangle struct{ x, y, w, h int32 }

// pasting is the paste being read.
type pasting struct {
	v       *view
	clip    uintptr
	ev      *driver.PasteEvent
	hasHTML bool
	html    []byte
}

var (
	cbPasteClipboard uintptr
)

func bindPaste() {
	gtk := func(fn *uintptr, name string) { bindSym(fn, gtkLib, name) }
	gtk(&ffi.Sym.GtkTextComputeCursorExtents, "gtk_text_compute_cursor_extents")
	gtk(&ffi.Sym.GtkEditableGetPosition, "gtk_editable_get_position")
	gtk(&ffi.Sym.GtkTextViewGetCursorLocations, "gtk_text_view_get_cursor_locations")
	gtk(&ffi.Sym.GtkTextViewBufferToWindowCoords, "gtk_text_view_buffer_to_window_coords")
	gtk(&ffi.Sym.GtkWidgetGetClipboard, "gtk_widget_get_clipboard")
	gtk(&ffi.Sym.GdkClipboardGetFormats, "gdk_clipboard_get_formats")
	gtk(&ffi.Sym.GdkContentFormatsContainGtype, "gdk_content_formats_contain_gtype")
	gtk(&ffi.Sym.GdkContentFormatsContainMimeType, "gdk_content_formats_contain_mime_type")
	gtk(&ffi.Sym.GdkTextureGetType, "gdk_texture_get_type")
	gtk(&ffi.Sym.GdkClipboardReadValueAsync, "gdk_clipboard_read_value_async")
	gtk(&ffi.Sym.GdkClipboardReadValueFinish, "gdk_clipboard_read_value_finish")
	gtk(&ffi.Sym.GdkClipboardReadTextureAsync, "gdk_clipboard_read_texture_async")
	gtk(&ffi.Sym.GdkClipboardReadTextureFinish, "gdk_clipboard_read_texture_finish")
	gtk(&ffi.Sym.GdkClipboardReadAsync, "gdk_clipboard_read_async")
	gtk(&ffi.Sym.GdkClipboardReadFinish, "gdk_clipboard_read_finish")
	gtk(&ffi.Sym.GdkTextureSaveToPngBytes, "gdk_texture_save_to_png_bytes")
	bindSym(&ffi.Sym.GInputStreamReadBytesAsync, gioLib, "g_input_stream_read_bytes_async")
	bindSym(&ffi.Sym.GInputStreamReadBytesFinish, gioLib, "g_input_stream_read_bytes_finish")
	bindSym(&ffi.Sym.GInputStreamCloseAsync, gioLib, "g_input_stream_close_async")
	bindSym(&ffi.Sym.GBytesGetData, glibLib, "g_bytes_get_data")
	bindSym(&ffi.Sym.GBytesUnref, glibLib, "g_bytes_unref")
	cbPasteClipboard = ffi.PasteClipboardCallback(pasteClipboardCallback)
}

// caretMoved reports where v's caret is, while its editor has the focus.
func (w *window) caretMoved(v *view) {
	if w.focus != v || v.entry == 0 || !v.events.Has(driver.EventCaretMove) {
		return
	}
	var at grapheneRect
	var from uintptr
	if v.textView != 0 {
		var strong, weak gdkRectangle
		gtkTextViewGetCursorLocations(v.textView, 0, &strong, &weak)
		var x, y int32
		ffi.GtkTextViewBufferToWindowCoords(v.textView, 1, strong.x, strong.y, &x, &y) // GTK_TEXT_WINDOW_WIDGET
		at, from = grapheneRect{float32(x), float32(y), float32(max(strong.w, 1)), float32(strong.h)}, v.textView
	} else if text := ffi.GtkEditableGetDelegate(v.entry); text != 0 {
		var weak grapheneRect
		gtkTextComputeCursorExtents(text, uintptr(ffi.GtkEditableGetPosition(v.entry)), &at, &weak)
		at.w, from = max(at.w, 1), text
	}
	ev := driver.Event{Kind: driver.EventCaretMove, ID: v.id}
	var out graphenePoint
	if at.h > 0 && gtkWidgetComputePoint(from, v.widget, &graphenePoint{at.x, at.y}, &out) != 0 {
		ev.Point = driver.Point{X: driver.Points(out.x), Y: driver.Points(out.y)}
		ev.Size = driver.Size{Width: driver.Points(at.w), Height: driver.Points(at.h)}
	}
	w.engine.Dispatch(ev)
}

// pasteClipboardCallback hears the user paste into an editor: it keeps
// the text out when the input only reports pastes, and reads the
// clipboard to report it.
func pasteClipboardCallback(widget uintptr, data uintptr) {
	w, v := editorOf(widget, data)
	if v == nil || !v.events.Has(driver.EventPaste) {
		return
	}
	if v.fs.Config.PasteBehavior == driver.PasteReport {
		ffi.GSignalStopEmissionByName(widget, cstr("paste-clipboard"))
	}
	clip := ffi.GtkWidgetGetClipboard(widget)
	if clip == 0 {
		return
	}
	formats := ffi.GdkClipboardGetFormats(clip)
	hasHTML := formats != 0 && hasPasteHTMLFormat(func(mime string) bool {
		return ffi.GdkContentFormatsContainMimeType(formats, cstr(mime)) != 0
	})
	p := &pasting{v: v, clip: clip, ev: &driver.PasteEvent{}, hasHTML: hasHTML}
	w.paste = p
	switch {
	case formats != 0 && gdkContentFormatsContainGtype(formats, ffi.GdkFileListGetType()):
		ffi.GdkClipboardReadValueAsync(clip, ffi.GdkFileListGetType(), 0, 0, cbAsync, async(func(source, result uintptr) {
			value := ffi.GdkClipboardReadValueFinish(source, result, 0)
			if w.closing.Load() || w.paste != p {
				return
			}
			if value != 0 {
				p.ev.URIs = fileURIs(value)
			}
			w.pasteHTMLOrText(p)
		}))
	case formats != 0 && gdkContentFormatsContainGtype(formats, ffi.GdkTextureGetType()):
		ffi.GdkClipboardReadTextureAsync(clip, 0, cbAsync, async(func(source, result uintptr) {
			texture := ffi.GdkClipboardReadTextureFinish(source, result, 0)
			if texture != 0 {
				defer gObjectUnref(texture)
			}
			if w.closing.Load() || w.paste != p {
				return
			}
			if texture != 0 {
				if b := texturePNG(texture); len(b) > 0 {
					p.ev.Files = []driver.PastedFile{{MIME: "image/png", Data: b}}
				}
			}
			w.pasteHTMLOrText(p)
		}))
	default:
		w.pasteHTMLOrText(p)
	}
}

// pasteHTMLOrText reads text/html asynchronously when offered, then reads plain text and dispatches EventPaste.
func (w *window) pasteHTMLOrText(p *pasting) {
	if w.closing.Load() || w.paste != p {
		return
	}
	if !p.hasHTML {
		w.readPasteText(p)
		return
	}
	mimes := stringArray(pasteHTMLMIMETypes)
	ffi.GdkClipboardReadAsync(p.clip, mimes.array(), 0, 0, cbAsync, async(func(source, result uintptr) {
		stream := ffi.GdkClipboardReadFinish(source, result, 0, 0)
		if stream == 0 {
			w.readPasteText(p)
			return
		}
		if w.closing.Load() || w.paste != p {
			closePasteStream(stream)
			return
		}
		w.readPasteHTMLChunk(p, stream)
	}))
	runtime.KeepAlive(mimes)
}

func (w *window) readPasteHTMLChunk(p *pasting, stream uintptr) {
	ffi.GInputStreamReadBytesAsync(stream, pasteHTMLChunk, 0, 0, cbAsync, async(func(source, result uintptr) {
		b := ffi.GInputStreamReadBytesFinish(source, result, 0)
		if b == 0 {
			closePasteStream(stream)
			w.readPasteText(p)
			return
		}
		var n uintptr
		ptr := ffi.GBytesGetData(b, &n)
		if w.closing.Load() || w.paste != p {
			ffi.GBytesUnref(b)
			closePasteStream(stream)
			return
		}
		if n == 0 {
			ffi.GBytesUnref(b)
			closePasteStream(stream)
			p.ev.HTML = decodeClipboardHTML(p.html)
			w.readPasteText(p)
			return
		}
		var capped bool
		if ptr != 0 {
			p.html, capped = appendPasteHTML(p.html, unsafe.Slice((*byte)(cPointer(ptr)), n))
		}
		ffi.GBytesUnref(b)
		if capped {
			closePasteStream(stream)
			p.ev.HTML = decodeClipboardHTML(p.html)
			w.readPasteText(p)
			return
		}
		w.readPasteHTMLChunk(p, stream)
	}))
}

func closePasteStream(stream uintptr) {
	ffi.GInputStreamCloseAsync(stream, 0, 0, 0, 0)
	gObjectUnref(stream)
}

func (w *window) readPasteText(p *pasting) {
	if w.closing.Load() || w.paste != p {
		return
	}
	ffi.GdkClipboardReadTextAsync(p.clip, 0, cbAsync, async(func(source, result uintptr) {
		s := ffi.GdkClipboardReadTextFinish(source, result, 0)
		if s != 0 {
			defer gFree(s)
		}
		if w.closing.Load() || w.paste != p {
			return
		}
		w.paste = nil
		if s != 0 {
			p.ev.Text = goString(s)
		}
		if !p.v.deleted {
			w.engine.Dispatch(driver.Event{Kind: driver.EventPaste, ID: p.v.id, Data: p.ev})
		}
	}))
}

func gdkContentFormatsContainGtype(a0 uintptr, a1 uintptr) bool {
	return ffi.GdkContentFormatsContainGtype(a0, a1) != 0
}

func gtkTextComputeCursorExtents(a0 uintptr, a1 uintptr, a2 *grapheneRect, a3 *grapheneRect) {
	ffi.GtkTextComputeCursorExtents(a0, a1, unsafe.Pointer(a2), unsafe.Pointer(a3))
}

func gtkTextViewGetCursorLocations(a0 uintptr, a1 uintptr, a2 *gdkRectangle, a3 *gdkRectangle) {
	ffi.GtkTextViewGetCursorLocations(a0, a1, unsafe.Pointer(a2), unsafe.Pointer(a3))
}
