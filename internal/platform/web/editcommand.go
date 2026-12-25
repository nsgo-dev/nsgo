//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// inputEdits is the edit actions v's field can take, which its
// EventContextMenu reports: Cut and Copy with a selection, Paste where the
// page may read the clipboard, as browsers say what it holds only once read,
// Undo and Redo as the browser's history has them, and Select All with text.
func (s *surface) inputEdits(v *view) driver.EditAction {
	in, el := v.input, v.inner
	if in == nil || !el.Truthy() {
		return 0
	}
	c := in.fs.Config
	editable := !c.Readonly && !c.Disabled
	var acts driver.EditAction
	value := el.Get("value").String()
	if ss, se := el.Get("selectionStart"), el.Get("selectionEnd"); ss.Type() == js.TypeNumber && se.Type() == js.TypeNumber && ss.Int() != se.Int() && !c.Masked {
		acts |= driver.EditCopy
		if editable {
			acts |= driver.EditCut
		}
	}
	if clip := js.Global().Get("navigator").Get("clipboard"); editable && clip.Truthy() && clip.Get("readText").Truthy() {
		acts |= driver.EditPaste
	}
	if editable && el.Equal(s.doc.Get("activeElement")) {
		if s.commandEnabled("undo") {
			acts |= driver.EditUndo
		}
		if s.commandEnabled("redo") {
			acts |= driver.EditRedo
		}
	}
	if value != "" {
		acts |= driver.EditSelectAll
	}
	return acts
}

// commandEnabled is the document's queryCommandEnabled, false where a
// browser lacks it or throws.
func (s *surface) commandEnabled(name string) (ok bool) {
	if s.doc.Get("queryCommandEnabled").Type() != js.TypeFunction {
		return false
	}
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	return s.doc.Call("queryCommandEnabled", name).Bool()
}

// editCommand is ItemEditCommand: runs act on v's field as the browser's
// own menu would. Cut and Copy write the selection with the Clipboard API,
// Paste reads it and goes as a paste would, reported with EventPaste and
// inserted unless the field only reports pastes, and Undo and Redo run the
// browser's own history.
func (s *surface) editCommand(v *view, act driver.EditAction) {
	in, el := v.input, v.inner
	if in == nil || !el.Truthy() || s.inputEdits(v)&act == 0 {
		return
	}
	switch act {
	case driver.EditCut, driver.EditCopy:
		value := el.Get("value").String()
		start, end := el.Get("selectionStart").Int(), el.Get("selectionEnd").Int()
		s.setClipboard(value[driver.UTF16Offset(value, min(start, end)):driver.UTF16Offset(value, max(start, end))], "", nil)
		if act == driver.EditCut {
			s.insertInput(v, "")
		}
	case driver.EditPaste:
		then(js.Global().Get("navigator").Get("clipboard").Call("readText"), func(text js.Value) {
			if text.Type() != js.TypeString || v.input != in {
				return
			}
			p := &driver.PasteEvent{Text: text.String()}
			if in.fs.Events.Has(driver.EventPaste) {
				s.send(v, driver.Event{Kind: driver.EventPaste, Data: p})
			}
			if c := in.config; p.Text != "" && (c == nil || c.PasteBehavior == driver.PasteInsert) {
				if !in.fs.Config.Multiline {
					p.Text = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(p.Text)
				}
				s.insertInput(v, p.Text)
			}
		}, func(js.Value) {})
	case driver.EditSelectAll:
		el.Call("select")
		s.fieldSelection(v)
	case driver.EditUndo, driver.EditRedo:
		if !el.Equal(s.doc.Get("activeElement")) {
			el.Call("focus", map[string]any{"preventScroll": true})
		}
		name := "undo"
		if act == driver.EditRedo {
			name = "redo"
		}
		s.doc.Call("execCommand", name, false, nil)
	}
}
