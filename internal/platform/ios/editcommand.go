//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// An input that asks for its context menus (EventContextMenu) has them in
// place of UIKit's edit menu, from iOS 16: as a long press, a tap on the
// selection or a pointer's secondary click asks the editor's delegate for
// the menu, it reports the menu with the selection's top as where it opens
// and gives UIKit an empty one, which shows nothing. Selecting and the
// selection's handles stay UIKit's.

// editMenuMethods are the input delegate's UITextFieldDelegate and
// UITextViewDelegate edit menu methods.
func editMenuMethods() []objc.MethodDef {
	menu := func(self objc.ID, cmd objc.SEL, editor objc.ID, r apple.NSRange, suggested objc.ID) objc.ID {
		if v := views[self]; v != nil && v.input != nil && v.input.reportMenu(v) {
			return ffi.GetIDOfID(objc.ID(apple.Class("UIMenu")), sel("menuWithChildren:"), ffi.GetID(objc.ID(apple.Class("NSArray")), sel("array")))
		}
		return 0 // UIKit's own
	}
	return []objc.MethodDef{
		{Cmd: sel("textField:editMenuForCharactersInRange:suggestedActions:"), Fn: menu},
		{Cmd: sel("textView:editMenuForTextInRange:suggestedActions:"), Fn: menu},
	}
}

// reportMenu reports the context menu UIKit is about to open on the input
// to the app, when it asks for it, and whether it did.
func (in *input) reportMenu(v *view) bool {
	if !v.events.Has(driver.EventContextMenu) || in.field == 0 {
		return false
	}
	f := in.field
	var rect apple.CGRect
	if r := ffi.GetID(f, sel("selectedTextRange")); r != 0 {
		if ffi.GetBool(r, sel("isEmpty")) {
			rect = ffi.GetRectOfID(f, sel("nsgoCaretRectForPosition:"), ffi.GetID(r, sel("start")))
		} else {
			rect = ffi.GetRectOfID(f, sel("firstRectForRange:"), r)
		}
	}
	at := apple.CGPoint{X: rect.Origin.X + rect.Size.Width/2, Y: rect.Origin.Y}
	root := v.surface.native
	for n := v.native; n != 0 && n != root; n = ffi.GetID(n, selSuperview) {
		if m := views[n]; m != nil && m.native == n && m.kind == driver.KindModal {
			root = n
			break
		}
	}
	p := ffi.GetPointOfPointID(f, sel("convertPoint:toView:"), at, v.native)
	page := ffi.GetPointOfPointID(f, sel("convertPoint:toView:"), at, root)
	v.report(driver.Event{Kind: driver.EventContextMenu, Point: driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)},
		Page: driver.Point{X: driver.Points(page.X), Y: driver.Points(page.Y)}, Count: uint32(in.edits())})
	return true
}

// edits is the edit actions the input can take, as UIKit's menu offers
// them: Cut and Copy with a selection, Paste with something on the
// pasteboard it takes, checked without reading it so iOS shows no paste
// banner, Undo and Redo as its editor's undo manager has them, and Select
// All with text.
func (in *input) edits() driver.EditAction {
	c := &in.fs.Config
	editable := !c.Readonly && !c.Disabled
	var acts driver.EditAction
	set := func(a driver.EditAction, on bool) {
		if on {
			acts |= a
		}
	}
	r, ok := in.selection()
	copies := ok && r.Start != r.End && !c.Masked
	set(driver.EditCopy, copies)
	set(driver.EditCut, copies && editable)
	if pb := generalPasteboard(); editable && pb != 0 {
		has := ffi.GetBool(pb, sel("hasStrings"))
		if in.fs.Events.Has(driver.EventPaste) {
			has = has || ffi.GetBool(pb, sel("hasImages")) || ffi.GetBool(pb, sel("hasURLs"))
		}
		set(driver.EditPaste, has)
	}
	if um := ffi.GetID(in.field, sel("undoManager")); um != 0 {
		set(driver.EditUndo, editable && ffi.GetBool(um, sel("canUndo")))
		set(driver.EditRedo, editable && ffi.GetBool(um, sel("canRedo")))
	}
	set(driver.EditSelectAll, in.text() != "")
	return acts
}

var editSelectors = map[driver.EditAction]objc.SEL{driver.EditCut: sel("cut:"), driver.EditCopy: sel("copy:"),
	driver.EditPaste: sel("paste:"), driver.EditSelectAll: sel("selectAll:")}

// editCommand is ItemEditCommand: the input's editor runs act as its edit
// menu would; Paste goes through its paste:, which reports it.
func (in *input) editCommand(act driver.EditAction) {
	if in == nil || in.field == 0 || in.edits()&act == 0 {
		return
	}
	switch act {
	case driver.EditUndo, driver.EditRedo:
		um := ffi.GetID(in.field, sel("undoManager"))
		if um == 0 {
			return
		}
		if act == driver.EditUndo {
			ffi.Send(um, sel("undo"))
		} else {
			ffi.Send(um, sel("redo"))
		}
	default:
		if s, ok := editSelectors[act]; ok {
			ffi.SendID(in.field, s, objc.ID(0))
		}
	}
}
