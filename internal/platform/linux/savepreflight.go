//go:build linux && !android

package linux

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

var (
	cbSaveDialogResponse uintptr

	bindSavePreflight = sync.OnceFunc(func() {
		bindSym(&ffi.Sym.GDgettext, glibLib, "g_dgettext")
		bindSym(&ffi.Sym.GtkFileChooserDialogNew, gtkLib, "gtk_file_chooser_dialog_new")
		bindSym(&ffi.Sym.GtkFileChooserSetCurrentFolder, gtkLib, "gtk_file_chooser_set_current_folder")
		bindSym(&ffi.Sym.GtkFileChooserSetCurrentName, gtkLib, "gtk_file_chooser_set_current_name")
		bindSym(&ffi.Sym.GtkFileChooserGetFile, gtkLib, "gtk_file_chooser_get_file")
		bindSym(&ffi.Sym.GtkDialogAddButton, gtkLib, "gtk_dialog_add_button")
		bindSym(&ffi.Sym.GtkDialogGetContentArea, gtkLib, "gtk_dialog_get_content_area")
		bindSym(&ffi.Sym.GtkWindowSetModal, gtkLib, "gtk_window_set_modal")
		cbSaveDialogResponse = ffi.SaveDialogResponse(saveDialogResponse)
	})
)

func (w *window) saveFile(r driver.SaveRequest, id uint32) {
	if t := w.opts.test; t != nil && t.options.AnswerSave(r, id, &w.saves, w.engine.Dispatch) {
		return
	}
	// Without GTK's schema, showSaveFile asks the portal, a one-shot chooser.
	if !r.Preflight || !hasGSettingsSchema(gtkFileChooserSchema) {
		w.showSaveFile(r, id)
		return
	}
	bindSavePreflight()
	go func() {
		portal := fileChooserUsesPortal()
		w.post(func() {
			if !w.closing.Load() {
				if portal {
					w.showSaveFile(r, id)
				} else {
					w.showValidatingSaveFile(r, id)
				}
			}
		})
	}()
}

type saveDialogPreflight struct {
	r           driver.SaveRequest
	id, attempt uint32
	warning     uintptr
	pending     bool
	refusal     driver.Event
}

const (
	fileChooserSave = 1
	dialogAccept    = -3
	dialogCancel    = -6
)

// GtkFileDialog answers after it closes. When no portal is available,
// GTK's in-process chooser lets us keep the same dialog open on refusal.
func (w *window) showValidatingSaveFile(r driver.SaveRequest, id uint32) {
	if !hasGSettingsSchema(gtkFileChooserSchema) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: driver.NoFileChooser})
		return
	}
	domain := cstr("gtk40")
	dialog := ffi.GtkFileChooserDialogNew(ffi.GDgettext(domain, cstr("Save")), w.toplevel(), fileChooserSave, nil)
	ffi.GtkWindowSetModal(dialog, 1)
	ffi.GtkDialogAddButton(dialog, ffi.GDgettext(domain, cstr("_Cancel")), dialogCancel)
	ffi.GtkDialogAddButton(dialog, ffi.GDgettext(domain, cstr("_Save")), dialogAccept)
	if folder := dialogStartFolder(r.Start); folder != 0 {
		ffi.GtkFileChooserSetCurrentFolder(dialog, folder, 0)
		gObjectUnref(folder)
	}
	ffi.GtkFileChooserSetCurrentName(dialog, cstr(r.Name))
	warning := ffi.GtkLabelNew(nil)
	ffi.GtkLabelSetXalign(warning, 0)
	ffi.GtkLabelSetWrap(warning, 1)
	ffi.GtkWidgetSetVisible(warning, 0)
	ffi.GtkBoxAppend(ffi.GtkDialogGetContentArea(dialog), warning)
	if w.saveDialogs == nil {
		w.saveDialogs = make(map[uintptr]*saveDialogPreflight)
	}
	w.saveDialogs[dialog] = &saveDialogPreflight{r: r, id: id, warning: warning}
	gSignalConnect(dialog, "response", cbSaveDialogResponse, w.handle)
	ffi.GtkWindowPresent(dialog)
}

func saveDialogResponse(dialog uintptr, response int32, handle uintptr) {
	w := windowOf(handle)
	if w == nil || w.saveDialogs[dialog] == nil {
		return
	}
	p := w.saveDialogs[dialog]
	if response != dialogAccept {
		ev := p.refusal
		if ev.Data == nil {
			ev = driver.Event{Kind: driver.EventFiles, Count: p.id}
		}
		w.destroySaveDialog(dialog)
		w.engine.Dispatch(ev)
		return
	}
	if p.pending {
		return
	}
	path := saveDialogDestination(dialog)
	if path == "" {
		return
	}
	p.pending = true
	p.attempt++
	attempt := p.attempt
	ffi.GtkWidgetSetVisible(p.warning, 0)
	go func() {
		approved, reason := w.saves.Check(p.id, attempt, path, w.engine.Dispatch)
		w.post(func() {
			if w.saveDialogs[dialog] != p {
				return
			}
			p.pending = false
			if !approved {
				p.refusal = driver.Event{Kind: driver.EventFiles, Count: p.id, Data: path, Text: reason}
				ffi.GtkLabelSetText(p.warning, cstr(reason))
				ffi.GtkWidgetSetVisible(p.warning, 1)
				return
			}
			if saveDialogDestination(dialog) == path {
				w.destroySaveDialog(dialog)
				go func() { w.engine.Dispatch(driver.SaveResult(p.r, p.id, path)) }()
			}
		})
	}()
}

func saveDialogDestination(dialog uintptr) string {
	file := ffi.GtkFileChooserGetFile(dialog)
	if file == 0 {
		return ""
	}
	defer gObjectUnref(file)
	return filePath(file)
}

func (w *window) destroySaveDialog(dialog uintptr) {
	delete(w.saveDialogs, dialog)
	gtkWindowDestroy(dialog)
}

func (w *window) closeSaveDialogs() {
	for dialog := range w.saveDialogs {
		w.destroySaveDialog(dialog)
	}
}
