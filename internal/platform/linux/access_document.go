//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A custom editor's field (core.Input.AccessibilityDocument) is a one-line
// GtkEntry whose GtkText holds only a few characters around the caret. AT-SPI
// reads a GtkEntry, which GTK presents in place of its GtkText, through
// GtkEditable, which says only what the GtkText holds. So one-line fields are
// NsgoEntry, a GtkEntry that is also a GtkAccessibleText (GTK 4.14+), which
// AT-SPI reads instead: a field with a document answers from it, in its
// characters, as GTK counts them; any other answers from its GtkText's own
// implementation and tells AT-SPI of its edits, caret and selection as GTK
// tells them for a GtkEditable (gtkatspitext.c).
//
// A field with a document tells AT-SPI of the document's changes only, as
// one removal and one insertion, and of its caret and selection: the
// GtkText's own edits, which move the few characters it holds, are not told.

// GtkAccessibleTextInterface's slots after GTypeInterface, on 64-bit
// targets; get_extents and get_offset since GTK 4.16, the setters since 4.22.
const (
	slotGetContents          = 16
	slotGetContentsAt        = 24
	slotGetCaretPosition     = 32
	slotGetSelection         = 40
	slotGetAttributes        = 48
	slotGetDefaultAttributes = 56
	slotGetExtents           = 64
	slotGetOffset            = 72
	slotSetCaretPosition     = 80
	slotSetSelection         = 88
)

var accessText struct {
	once sync.Once
	// entryType is NsgoEntry, 0 when GTK has no GtkAccessibleText.
	entryType uintptr
	// textIface is GtkText's GtkAccessibleText, which a field with no document answers from.
	textIface uintptr
	fields    map[uintptr]*view
	// bounds are what each field with no document last told of its caret and selection bound.
	bounds map[uintptr][2]int32
	// shownEntry answers from shown while its removal is told, as GTK reads the removed text as the event goes out.
	shownEntry uintptr
	shown      *driver.AccessibilityDocument

	updateCaret    func(uintptr)
	updateSelected func(uintptr)
	updateContents func(uintptr, int32, uint32, uint32)

	cbInit, cbInserted, cbDeleted, cbNotify uintptr
}

// registerEntryType registers NsgoEntry once, where GTK has GtkAccessibleText.
func registerEntryType() uintptr {
	a := &accessText
	a.once.Do(func() {
		if ffi.Sym.GtkGetMinorVersion == 0 || ffi.GtkGetMinorVersion() < 14 {
			return
		}
		textType, err1 := purego.Dlsym(gtkLib, "gtk_text_get_type")
		entryType, err2 := purego.Dlsym(gtkLib, "gtk_entry_get_type")
		ifaceType, err3 := purego.Dlsym(gtkLib, "gtk_accessible_text_get_type")
		if err1 != nil || err2 != nil || err3 != nil {
			return
		}
		bindSym(&ffi.Sym.GTypeInterfacePeek, gobjectLib, "g_type_interface_peek")
		bindSym(&ffi.Sym.GMalloc0, glibLib, "g_malloc0")
		bindSym(&ffi.Sym.GBytesNew, glibLib, "g_bytes_new")
		bindSym(&ffi.Sym.GUtf8Strlen, glibLib, "g_utf8_strlen")
		bindSym(&ffi.Sym.GtkAccessibleTextUpdateCaretPosition, gtkLib, "gtk_accessible_text_update_caret_position")
		a.updateCaret = ffi.GtkAccessibleTextUpdateCaretPosition
		bindSym(&ffi.Sym.GtkAccessibleTextUpdateSelectionBound, gtkLib, "gtk_accessible_text_update_selection_bound")
		a.updateSelected = ffi.GtkAccessibleTextUpdateSelectionBound
		bindSym(&ffi.Sym.GtkAccessibleTextUpdateContents, gtkLib, "gtk_accessible_text_update_contents")
		a.updateContents = ffi.GtkAccessibleTextUpdateContents
		textGType := ffi.Call(textType)
		entryGType := ffi.Call(entryType)
		ifaceGType := ffi.Call(ifaceType)
		a.textIface = ffi.GTypeInterfacePeek(ffi.GTypeClassRef(textGType), ifaceGType)
		if a.textIface == 0 {
			return
		}
		var q gTypeQuery
		gTypeQueryFn(entryGType, &q)
		t := ffi.GTypeRegisterStaticSimple(entryGType, cstr("NsgoEntry"), q.classSize, 0, q.instanceSize, 0, 0)
		if t == 0 {
			return
		}
		a.cbInit = ffi.EntryTextInit(entryTextInit)
		a.cbInserted = ffi.EntryTextInserted(entryTextInserted)
		a.cbDeleted = ffi.EntryTextDeleted(entryTextDeleted)
		a.cbNotify = ffi.EntryTextNotify(entryTextNotify)
		gTypeAddInterfaceStatic(t, ifaceGType, &gInterfaceInfo{init: a.cbInit})
		a.fields = map[uintptr]*view{}
		a.bounds = map[uintptr][2]int32{}
		a.entryType = t
	})
	return a.entryType
}

func entryTextInit(iface, data uintptr) {
	slots := []struct{ offset, fn uintptr }{
		{slotGetContents, ffi.AccessTextContents(accessTextContents)},
		{slotGetContentsAt, ffi.AccessTextContentsAt(accessTextContentsAt)},
		{slotGetCaretPosition, ffi.AccessTextCaret(accessTextCaret)},
		{slotGetSelection, ffi.AccessTextSelection(accessTextSelection)},
		{slotGetAttributes, ffi.AccessTextAttributes(accessTextAttributes)},
		{slotGetDefaultAttributes, ffi.AccessTextDefaultAttributes(accessTextDefaultAttributes)},
	}
	if ffi.GtkGetMinorVersion() >= 16 {
		slots = append(slots, struct{ offset, fn uintptr }{slotGetExtents, ffi.AccessTextExtents(func(text uintptr, start uint32, end uint32, out unsafe.Pointer) int32 {
			return accessTextExtents(text, start, end, (*grapheneRect)(out))
		})},
			struct{ offset, fn uintptr }{slotGetOffset, ffi.AccessTextOffset(func(text uintptr, point unsafe.Pointer, offset *uint32) int32 {
				return accessTextOffset(text, (*graphenePoint)(point), offset)
			})})
	}
	if ffi.GtkGetMinorVersion() >= 22 {
		slots = append(slots, struct{ offset, fn uintptr }{slotSetCaretPosition, ffi.AccessTextSetCaret(accessTextSetCaret)},
			struct{ offset, fn uintptr }{slotSetSelection, ffi.AccessTextSetSelection(func(text uintptr, i uintptr, r unsafe.Pointer) int32 {
				return accessTextSetSelection(text, i, (*gtkTextRange)(r))
			})})
	}
	for _, s := range slots {
		setSlot(iface, s.offset, s.fn)
	}
}

// newEntry makes a one-line field's GtkEntry: an NsgoEntry where GTK has GtkAccessibleText.
func newEntry() uintptr {
	if t := registerEntryType(); t != 0 {
		return ffi.GObjectNew(t, nil, 0, 0)
	}
	return ffi.GtkEntryNew()
}

// trackAccessText makes entry, v's NsgoEntry, answer AT-SPI for v, and text, its GtkText, tell its edits.
func trackAccessText(v *view, entry, text uintptr) {
	if accessText.entryType == 0 || entry == 0 || text == 0 {
		return
	}
	accessText.fields[entry] = v
	var start, end int32
	ffi.GtkEditableGetSelectionBounds(text, &start, &end)
	accessText.bounds[entry] = [2]int32{start, end}
	const connectAfter = 1
	ffi.GSignalConnectData(text, cstr("insert-text"), accessText.cbInserted, entry, 0, connectAfter)
	ffi.GSignalConnectData(text, cstr("delete-text"), accessText.cbDeleted, entry, 0, 0)
	ffi.GSignalConnectData(text, cstr("notify"), accessText.cbNotify, entry, 0, 0)
}

// untrackAccessText forgets v's NsgoEntry.
func untrackAccessText(v *view) {
	if e := v.entry; e != 0 && accessText.fields[e] == v {
		delete(accessText.fields, e)
		delete(accessText.bounds, e)
	}
}

// accessDocument returns the document entry's view reports, and the view; nil for none.
func accessDocument(entry uintptr) (*driver.AccessibilityDocument, *view) {
	v := accessText.fields[entry]
	if v == nil || v.deleted || v.win == nil || v.win.closing.Load() {
		return nil, nil
	}
	if accessText.shownEntry == entry {
		return accessText.shown, v
	}
	return v.viewProps().Document, v
}

// entryText returns entry's GtkText, which answers for a field with no document.
func entryText(entry uintptr) uintptr {
	if entry == 0 {
		return 0
	}
	return ffi.GtkEditableGetDelegate(entry)
}

// textSlot calls GtkText's own implementation of a slot on entry's GtkText.
func textSlot(slot, entry uintptr, args ...uintptr) uintptr {
	text := entryText(entry)
	fn := *(*uintptr)(cPointer(accessText.textIface + slot))
	if text == 0 || fn == 0 {
		return 0
	}
	var a [6]uintptr
	a[0] = text
	n := 1 + copy(a[1:], args)
	return ffi.Call(fn, a[:n]...)
}

// entryTextInserted tells AT-SPI of what text, a field's GtkText with no document, took in, after it did, as GTK does for a GtkEditable.
func entryTextInserted(text, inserted uintptr, length int32, position *int32, entry uintptr) {
	if d, _ := accessDocument(entry); d != nil || length == 0 || position == nil {
		return
	}
	n := int32(ffi.GUtf8Strlen(inserted, int(length)))
	accessText.updateContents(entry, contentChangeInsert, uint32(*position-n), uint32(*position))
}

// entryTextDeleted tells AT-SPI of what text, a field's GtkText with no document, is about to remove.
func entryTextDeleted(text uintptr, start, end int32, entry uintptr) {
	if d, _ := accessDocument(entry); d != nil || start == end {
		return
	}
	if end < 0 {
		end = int32(ffi.GUtf8Strlen(ffi.GtkEditableGetText(text), -1))
	}
	accessText.updateContents(entry, contentChangeRemove, uint32(start), uint32(end))
}

// entryTextNotify tells AT-SPI of a field's caret and selection as its GtkText moves them, for a field with no document.
func entryTextNotify(text, pspec, entry uintptr) {
	if d, _ := accessDocument(entry); d != nil {
		return
	}
	var start, end int32
	ffi.GtkEditableGetSelectionBounds(text, &start, &end)
	was, ok := accessText.bounds[entry]
	if !ok || was == [2]int32{start, end} {
		return
	}
	accessText.bounds[entry] = [2]int32{start, end}
	if start != was[0] {
		accessText.updateCaret(entry)
	}
	if was[0] != was[1] || start != end {
		accessText.updateSelected(entry)
	}
}

// accessDocumentChanged tells AT-SPI how v's document went from old.
func accessDocumentChanged(v *view, old *driver.AccessibilityDocument) {
	d, text := v.viewProps().Document, v.entry
	if text == 0 || d == nil || accessText.fields[text] != v {
		return
	}
	if old != nil && old.Text != d.Text {
		start, removed, inserted := textChange(old.Text, d.Text)
		if removed > 0 {
			// GTK reads the removed text as the event goes out.
			accessText.shownEntry, accessText.shown = text, old
			accessText.updateContents(text, contentChangeRemove, uint32(start), uint32(start+removed))
			accessText.shownEntry, accessText.shown = 0, nil
		}
		if inserted > 0 {
			accessText.updateContents(text, contentChangeInsert, uint32(start), uint32(start+inserted))
		}
	}
	if old == nil || old.Selection != d.Selection || old.Text != d.Text {
		accessText.updateCaret(text)
		if old == nil || old.Selection != d.Selection {
			accessText.updateSelected(text)
		}
	}
}

// documentFor returns text's document, nil when it has none.
func documentFor(text uintptr) (*driver.AccessibilityDocument, *view) {
	return accessDocument(text)
}

// newBytes returns a GBytes of s with a NUL after it, as GtkText gives.
func newBytes(s string) uintptr {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return ffi.GBytesNew(unsafe.Pointer(&b[0]), uintptr(len(b)))
}

func accessTextContents(text uintptr, start, end uint32) uintptr {
	d, _ := documentFor(text)
	if d == nil {
		return textSlot(slotGetContents, text, uintptr(start), uintptr(end))
	}
	to := int(end)
	if end == ^uint32(0) {
		to = -1
	}
	return newBytes(charsSlice(d.Text, int(start), to))
}

func accessTextContentsAt(text uintptr, offset uint32, granularity int32, start, end *uint32) uintptr {
	d, _ := documentFor(text)
	if d == nil {
		return textSlot(slotGetContentsAt, text, uintptr(offset), uintptr(granularity), uintptr(unsafe.Pointer(start)), uintptr(unsafe.Pointer(end)))
	}
	a, b := textAt(d.Text, int(offset), int(granularity))
	*start, *end = uint32(a), uint32(b)
	return newBytes(charsSlice(d.Text, a, b))
}

// documentSelection returns d's selection in characters.
func documentSelection(d *driver.AccessibilityDocument) (start, end int) {
	start, end = min(d.Selection.Start, d.Selection.End), max(d.Selection.Start, d.Selection.End)
	return charsOfUnits(d.Text, max(start, 0)), charsOfUnits(d.Text, max(end, 0))
}

func accessTextCaret(text uintptr) uint32 {
	d, _ := documentFor(text)
	if d == nil {
		return uint32(textSlot(slotGetCaretPosition, text))
	}
	_, end := documentSelection(d)
	return uint32(end)
}

// gtkTextRange is GtkAccessibleTextRange.
type gtkTextRange struct{ start, length uintptr }

func accessTextSelection(text uintptr, n *uintptr, ranges *uintptr) int32 {
	d, _ := documentFor(text)
	if d == nil {
		return int32(textSlot(slotGetSelection, text, uintptr(unsafe.Pointer(n)), uintptr(unsafe.Pointer(ranges))))
	}
	start, end := documentSelection(d)
	if start == end {
		return 0
	}
	*n = 1
	if ranges != nil {
		p := ffi.GMalloc0(unsafe.Sizeof(gtkTextRange{}))
		*(*gtkTextRange)(cPointer(p)) = gtkTextRange{start: uintptr(start), length: uintptr(end - start)}
		*ranges = p
	}
	return 1
}

// accessTextAttributes gives a document no attributes: empty, not NULL, lists, as AT-SPI's GetAttributeValue reads them unchecked.
func accessTextAttributes(text uintptr, offset uint32, n, ranges, names, values *uintptr) int32 {
	d, _ := documentFor(text)
	if d == nil {
		return int32(textSlot(slotGetAttributes, text, uintptr(offset), uintptr(unsafe.Pointer(n)),
			uintptr(unsafe.Pointer(ranges)), uintptr(unsafe.Pointer(names)), uintptr(unsafe.Pointer(values))))
	}
	*n = 0
	if ranges != nil {
		*ranges = 0
	}
	if names != nil {
		*names = ffi.GMalloc0(unsafe.Sizeof(uintptr(0)))
	}
	if values != nil {
		*values = ffi.GMalloc0(unsafe.Sizeof(uintptr(0)))
	}
	return 0
}

func accessTextDefaultAttributes(entry uintptr, names, values *uintptr) {
	if d, _ := documentFor(entry); d == nil {
		textSlot(slotGetDefaultAttributes, entry, uintptr(unsafe.Pointer(names)), uintptr(unsafe.Pointer(values)))
		return
	}
	if names != nil {
		*names = ffi.GMalloc0(unsafe.Sizeof(uintptr(0)))
	}
	if values != nil {
		*values = ffi.GMalloc0(unsafe.Sizeof(uintptr(0)))
	}
}

// accessTextExtents gives the box of the document's characters start to end, both in it, in the entry's coordinates: where the runs show them, else the editor's box.
func accessTextExtents(text uintptr, start, end uint32, out *grapheneRect) int32 {
	d, v := documentFor(text)
	if d == nil {
		// GtkText's box is in its coordinates, the field's in the entry's.
		if textSlot(slotGetExtents, text, uintptr(start), uintptr(end), uintptr(unsafe.Pointer(out))) == 0 {
			return 0
		}
		var at graphenePoint
		if gtkWidgetComputePoint(entryText(text), text, &graphenePoint{out.x, out.y}, &at) != 0 {
			out.x, out.y = at.x, at.y
		}
		return 1
	}
	w := v.win
	r := driver.TextRange{Start: unitsOfChars(d.Text, int(start)), End: unitsOfChars(d.Text, int(max(end, start))+1)}
	box, ok := w.documentBounds(d, r)
	if !ok {
		host := v.parent
		if host == nil {
			host = v
		}
		if box, ok = w.surfaceBounds(host); !ok {
			return 0
		}
	}
	var at graphenePoint
	if gtkWidgetComputePoint(w.surface, text, &graphenePoint{float32(box.Origin.X), float32(box.Origin.Y)}, &at) == 0 {
		return 0
	}
	*out = grapheneRect{at.x, at.y, float32(box.Size.Width), float32(box.Size.Height)}
	return 1
}

// documentBounds is the union of where the document's range r shows, in the surface's coordinates; false when no run shows it.
func (w *window) documentBounds(d *driver.AccessibilityDocument, r driver.TextRange) (driver.Bounds, bool) {
	var out driver.Bounds
	found := false
	for _, p := range d.Pieces(r) {
		t := w.view(p.View)
		if t == nil || t.deleted {
			continue
		}
		at, shown := w.surfaceBounds(t)
		if !shown {
			continue
		}
		boxes := []driver.Bounds{{Size: at.Size}}
		if t.text != nil {
			boxes = driver.PieceRects(t.text, t.content, p)
		}
		for _, b := range boxes {
			b.Origin.X += at.Origin.X
			b.Origin.Y += at.Origin.Y
			if !found {
				out, found = b, true
				continue
			}
			out = unionBounds(out, b)
		}
	}
	return out, found
}

func unionBounds(a, b driver.Bounds) driver.Bounds {
	x0, y0 := min(a.Origin.X, b.Origin.X), min(a.Origin.Y, b.Origin.Y)
	x1, y1 := max(a.Origin.X+a.Size.Width, b.Origin.X+b.Size.Width), max(a.Origin.Y+a.Size.Height, b.Origin.Y+b.Size.Height)
	return driver.Bounds{Origin: driver.Point{X: x0, Y: y0}, Size: driver.Size{Width: x1 - x0, Height: y1 - y0}}
}

// accessTextOffset finds no document offset by point: the runs place ranges, not points.
func accessTextOffset(text uintptr, point *graphenePoint, offset *uint32) int32 {
	if d, _ := documentFor(text); d == nil {
		at := *point
		gtkWidgetComputePoint(text, entryText(text), point, &at)
		return int32(textSlot(slotGetOffset, text, uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(offset))))
	}
	return 0
}

// accessTextSetCaret and accessTextSetSelection leave a document's selection to its editor.
func accessTextSetCaret(text uintptr, offset uint32) int32 {
	if d, _ := documentFor(text); d == nil {
		return int32(textSlot(slotSetCaretPosition, text, uintptr(offset)))
	}
	return 0
}

func accessTextSetSelection(text uintptr, i uintptr, r *gtkTextRange) int32 {
	if d, _ := documentFor(text); d == nil {
		return int32(textSlot(slotSetSelection, text, i, uintptr(unsafe.Pointer(r))))
	}
	return 0
}
