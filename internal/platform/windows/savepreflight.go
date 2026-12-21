//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

var (
	iidFileDialogCustomize = parseGUID("E6FDD21A-163F-4975-9C8C-A69F1BA37034")
	iidOleWindow           = parseGUID("00000114-0000-0000-C000-000000000046")
)

const (
	saveRefusalControl = 0x1000
	dialogControlShown = 3 // CDCS_ENABLED | CDCS_VISIBLE
)

// saveDialogPreflight keeps the dialog open while the engine checks the
// path. It closes the dialog for the approved path only if the edit still
// matches the one the user submitted.
type saveDialogPreflight struct {
	w               *window
	customize       *comObject
	id, attempt     uint32
	pending, closed bool
	approved        string
	overwrite       string
	overwriteOK     bool
	refusal         driver.Event
}

func (p *saveDialogPreflight) fileOK(dialog *comObject) uintptr {
	const sFalse = 1 // keep the dialog open
	if p.closed || !p.w.modalAlive() {
		return sFalse
	}
	path, err := saveDialogPath(dialog)
	if p.approved != "" {
		if err == nil && path == p.approved {
			return sOK
		}
		p.approved = ""
		p.overwriteOK = false
		return sFalse
	}
	overwriteOK := p.overwrite != "" && p.overwrite == path
	p.overwrite = ""
	if err != nil || path == "" || p.pending {
		return sFalse
	}
	folder, name := saveDialogEdit(dialog)
	p.pending = true
	p.refusal = driver.Event{}
	ffi.FileDialogSetState(p.customize.ptr(), saveRefusalControl, 0)
	p.attempt++
	attempt := p.attempt
	eng := p.w.engine
	go func() {
		approved, reason := p.w.saves.Check(p.id, attempt, path, func(ev driver.Event) {
			if !p.w.isClosed() && eng != nil {
				eng.Dispatch(ev)
			}
		})
		if p.w.isClosed() {
			return
		}
		p.w.post(func() {
			if p.closed || !p.w.modalAlive() {
				return
			}
			p.pending = false
			if !approved {
				p.refusal = driver.Event{Kind: driver.EventFiles, Count: p.id, Data: path, Text: reason}
				if reason == "" {
					reason = "The app refused the save destination."
				}
				ffi.FileDialogSetLabel(p.customize.ptr(), saveRefusalControl, wide(reason))
				ffi.FileDialogSetState(p.customize.ptr(), saveRefusalControl, dialogControlShown)
				return
			}
			if currentFolder, currentName := saveDialogEdit(dialog); currentFolder == folder && currentName == name {
				p.approved = path
				p.overwriteOK = overwriteOK
				if !resubmitSaveDialog(dialog) {
					p.approved = ""
					p.overwriteOK = false
				}
			}
		})
	}()
	return sFalse
}

// An overwrite that reached OnFileOk already passed the shell's
// confirmation. A file that appeared during the check still needs it.
func (p *saveDialogPreflight) confirmOverwrite(item *comObject) uint32 {
	const (
		defaultOverwrite = 0 // FDEOR_DEFAULT
		acceptOverwrite  = 1 // FDEOR_ACCEPT
	)
	path, err := shellItemPath(item)
	if err == nil && path != "" {
		if p.approved == path && p.overwriteOK {
			return acceptOverwrite
		}
		p.overwrite = path
	}
	return defaultOverwrite
}

// Resubmit the native button command so the dialog can finish through
// OnFileOk and publish its result.
func resubmitSaveDialog(dialog *comObject) bool {
	window := dialog.query(&iidOleWindow)
	if window == nil {
		return false
	}
	defer window.release()
	var hwnd uintptr
	if failed(ffi.OleWindowGetWindow(window.ptr(), &hwnd)) || hwnd == 0 {
		return false
	}
	const idOK = 1
	posted, _ := ffi.PostMessageW(hwnd, wmCommand, idOK, 0)
	return posted != 0
}

func saveDialogEdit(dialog *comObject) (folderPath, name string) {
	var folder *comObject
	if !failed(ffi.FileDialogGetFolder(dialog.ptr(), unsafe.Pointer(&folder))) && folder != nil {
		folderPath, _ = shellItemPath(folder)
		folder.release()
	}
	var fileName *uint16
	if !failed(ffi.FileDialogGetFileName(dialog.ptr(), &fileName)) {
		name = takeString(fileName)
	}
	return folderPath, name
}
