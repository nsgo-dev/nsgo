//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// An input that asks for its context menus (EventContextMenu) has them in
// place of AppKit's: its field, the field editor editing it, or its text
// view reports the secondary click and Control-click it hears and offers
// no menu.

// contextMenuMethods are the methods of a class whose instances find
// their input with find.
func contextMenuMethods(find func(objc.ID) *input) []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("rightMouseDown:"), Fn: func(self objc.ID, cmd objc.SEL, event objc.ID) {
			if !find(self).reportMenu(event) {
				apple.SuperID(self, cmd, event)
			}
		}},
		{Cmd: sel("menuForEvent:"), Fn: func(self objc.ID, cmd objc.SEL, event objc.ID) objc.ID {
			if find(self).reportMenu(event) {
				return 0
			}
			return apple.SuperGetIDOfID(self, cmd, event)
		}},
	}
}

// reportMenu reports event, a secondary click, to the input when it asks
// for its menus, and whether it did. The input takes the focus first, as
// it does for AppKit's menu.
func (in *input) reportMenu(event objc.ID) bool {
	if in == nil {
		return false
	}
	v := views[in.field]
	if v == nil || v.input != in || !v.events.Has(driver.EventContextMenu) {
		return false
	}
	if !in.focused || in.editor() == 0 {
		in.focus()
	}
	ev := v.pointer(driver.EventContextMenu, event)
	ev.Count = uint32(in.edits())
	v.report(ev)
	return true
}

// edits is the edit actions the input can take, as AppKit's menu offers
// them: Cut and Copy with a selection, Paste with something on the
// pasteboard it takes, Undo and Redo as its editor's undo manager has
// them, and Select All with text.
func (in *input) edits() driver.EditAction {
	c := &in.fs.Config
	editable := !c.Readonly && !c.Disabled
	var acts driver.EditAction
	set := func(a driver.EditAction, on bool) {
		if on {
			acts |= a
		}
	}
	e := in.editor()
	selected := in.fs.Selection()
	if e != 0 {
		if r := ffi.GetRange(e, selSelectedRange); r.Location != nsNotFound {
			selected = driver.TextRange{Start: int(r.Location), End: int(r.Location + r.Length)}
		}
		if um := ffi.GetID(e, selUndoManager); um != 0 {
			set(driver.EditUndo, editable && ffi.GetBool(um, selCanUndo))
			set(driver.EditRedo, editable && ffi.GetBool(um, selCanRedo))
		}
	}
	copies := selected.Start != selected.End && !c.Masked
	set(driver.EditCopy, copies)
	set(driver.EditCut, copies && editable)
	if editable {
		pb := generalPasteboard()
		if in.fs.Events.Has(driver.EventPaste) {
			types := ffi.GetID(pb, selPasteboardTypes)
			set(driver.EditPaste, types != 0 && ffi.GetUint(types, sel("count")) > 0)
		} else {
			set(driver.EditPaste, ffi.GetIDOfID(pb, sel("stringForType:"), apple.NSString(pasteboardText)) != 0)
		}
	}
	set(driver.EditSelectAll, in.text() != "")
	return acts
}

var (
	selUndoManager     = sel("undoManager")
	selCanUndo         = sel("canUndo")
	selCanRedo         = sel("canRedo")
	selPasteboardTypes = sel("types")
	editSelectors      = map[driver.EditAction]objc.SEL{driver.EditCut: sel("cut:"), driver.EditCopy: sel("copy:"),
		driver.EditPaste: sel("paste:"), driver.EditSelectAll: sel("selectAll:")}
)

// editCommand is ItemEditCommand: the input's editor runs act as its menu
// would, a field taking the focus first, as a field edits only in the
// field editor. Paste goes through the editor's paste:, which reports it.
func (in *input) editCommand(act driver.EditAction) {
	if in == nil || in.edits()&act == 0 {
		return
	}
	if in.editor() == 0 {
		in.focus()
	}
	e := in.editor()
	if e == 0 {
		return
	}
	switch act {
	case driver.EditUndo, driver.EditRedo:
		um := ffi.GetID(e, selUndoManager)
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
			ffi.SendInt(e, s, 0)
		}
	}
}
