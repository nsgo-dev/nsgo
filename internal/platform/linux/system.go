//go:build linux && !android

package linux

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/picked"
)

// The services GTK performs: the clipboard's images and files, opening
// URLs (GtkUriLauncher) and files (GtkFileLauncher), the photo, file and
// folder pickers and the save
// dialog (GtkFileDialog), context menus (GtkPopoverMenu), the app's appearance
// and the menu bar that hides.

var (
	gtkPopoverSetPointingTo  func(popover uintptr, rect *gdkRectangle)
	gtkPopoverSetPosition    func(popover uintptr, position int32)
	cbAsync, cbPopoverClosed uintptr

	// asyncs are the callbacks of the asynchronous calls in flight, by
	// the data their C callback gets.
	asyncs    sync.Map // uintptr -> func(source, result uintptr)
	nextAsync uintptr
)

func bindSystem() {
	gtk := func(fn *uintptr, name string) { bindSym(fn, gtkLib, name) }
	bindSym(&ffi.Sym.GBytesNew, glibLib, "g_bytes_new")
	bindSym(&ffi.Sym.GListModelGetNItems, gioLib, "g_list_model_get_n_items")
	bindSym(&ffi.Sym.GListModelGetItem, gioLib, "g_list_model_get_item")
	bindSym(&ffi.Sym.GObjectSet, gobjectLib, "g_object_set")
	gtk(&ffi.Sym.GtkGetMinorVersion, "gtk_get_minor_version")
	gtk(&ffi.Sym.GdkTextureNewFromBytes, "gdk_texture_new_from_bytes")
	gtk(&ffi.Sym.GdkClipboardSetTexture, "gdk_clipboard_set_texture")
	gtk(&ffi.Sym.GdkClipboardGetContent, "gdk_clipboard_get_content")
	gtk(&ffi.Sym.GtkUriLauncherNew, "gtk_uri_launcher_new")
	gtk(&ffi.Sym.GtkUriLauncherLaunch, "gtk_uri_launcher_launch")
	gtk(&ffi.Sym.GtkUriLauncherLaunchFinish, "gtk_uri_launcher_launch_finish")
	gtk(&ffi.Sym.GtkFileLauncherNew, "gtk_file_launcher_new")
	gtk(&ffi.Sym.GtkFileLauncherLaunch, "gtk_file_launcher_launch")
	gtk(&ffi.Sym.GtkFileLauncherLaunchFinish, "gtk_file_launcher_launch_finish")
	gtk(&ffi.Sym.GtkFileLauncherOpenContainingFolder, "gtk_file_launcher_open_containing_folder")
	gtk(&ffi.Sym.GtkFileLauncherOpenContainingFolderFinish, "gtk_file_launcher_open_containing_folder_finish")
	bindSym(&ffi.Sym.GFileTrash, gioLib, "g_file_trash")
	bindSym(&ffi.Sym.GIoErrorQuark, gioLib, "g_io_error_quark")
	gtk(&ffi.Sym.GtkFileDialogNew, "gtk_file_dialog_new")
	gtk(&ffi.Sym.GtkFileDialogSetModal, "gtk_file_dialog_set_modal")
	gtk(&ffi.Sym.GtkFileDialogSetTitle, "gtk_file_dialog_set_title")
	gtk(&ffi.Sym.GtkFileDialogSetAcceptLabel, "gtk_file_dialog_set_accept_label")
	gtk(&ffi.Sym.GtkFileDialogSetInitialFolder, "gtk_file_dialog_set_initial_folder")
	gtk(&ffi.Sym.GtkFileDialogSetDefaultFilter, "gtk_file_dialog_set_default_filter")
	gtk(&ffi.Sym.GtkFileDialogOpen, "gtk_file_dialog_open")
	gtk(&ffi.Sym.GtkFileDialogOpenFinish, "gtk_file_dialog_open_finish")
	gtk(&ffi.Sym.GtkFileDialogOpenMultiple, "gtk_file_dialog_open_multiple")
	gtk(&ffi.Sym.GtkFileDialogOpenMultipleFinish, "gtk_file_dialog_open_multiple_finish")
	gtk(&ffi.Sym.GtkFileDialogSelectFolder, "gtk_file_dialog_select_folder")
	gtk(&ffi.Sym.GtkFileDialogSelectFolderFinish, "gtk_file_dialog_select_folder_finish")
	gtk(&ffi.Sym.GtkFileDialogSelectMultipleFolders, "gtk_file_dialog_select_multiple_folders")
	gtk(&ffi.Sym.GtkFileDialogSelectMultipleFoldersFinish, "gtk_file_dialog_select_multiple_folders_finish")
	gtk(&ffi.Sym.GtkFileFilterNew, "gtk_file_filter_new")
	gtk(&ffi.Sym.GtkFileFilterSetName, "gtk_file_filter_set_name")
	gtk(&ffi.Sym.GtkFileFilterAddSuffix, "gtk_file_filter_add_suffix")
	gtk(&ffi.Sym.GtkFileFilterAddMimeType, "gtk_file_filter_add_mime_type")
	gtk(&ffi.Sym.GtkFileDialogSetInitialName, "gtk_file_dialog_set_initial_name")
	gtk(&ffi.Sym.GtkFileDialogSave, "gtk_file_dialog_save")
	gtk(&ffi.Sym.GtkFileDialogSaveFinish, "gtk_file_dialog_save_finish")
	gtk(&ffi.Sym.GtkDialogErrorQuark, "gtk_dialog_error_quark")
	gtk(&ffi.Sym.GtkPopoverMenuNewFromModel, "gtk_popover_menu_new_from_model")
	gtk(&ffi.Sym.GtkPopoverMenuNewFromModelFull, "gtk_popover_menu_new_from_model_full")
	gtk(&ffi.Sym.GtkPopoverSetPointingTo, "gtk_popover_set_pointing_to")
	gtkPopoverSetPointingTo = func(popover uintptr, rect *gdkRectangle) { ffi.GtkPopoverSetPointingTo(popover, unsafe.Pointer(rect)) }
	gtk(&ffi.Sym.GtkPopoverSetHasArrow, "gtk_popover_set_has_arrow")
	gtk(&ffi.Sym.GtkPopoverSetPosition, "gtk_popover_set_position")
	gtkPopoverSetPosition = ffi.GtkPopoverSetPosition
	gtk(&ffi.Sym.GtkPopoverPopup, "gtk_popover_popup")
	gtk(&ffi.Sym.GtkPopoverPopdown, "gtk_popover_popdown")
	cbAsync = ffi.AsyncCallback(asyncCallback)
	cbPopoverClosed = ffi.PopoverClosedCallback(popoverClosedCallback)
}

// async returns the data of an asynchronous call whose answer fn takes.
func async(fn func(source, result uintptr)) uintptr {
	nextAsync++
	asyncs.Store(nextAsync, fn)
	return nextAsync
}

func asyncCallback(source, result, data uintptr) {
	if fn, ok := asyncs.LoadAndDelete(data); ok {
		fn.(func(source, result uintptr))(source, result)
	}
}

// clipboard returns the display's clipboard.
func displayClipboard() uintptr { return ffi.GdkDisplayGetClipboard(ffi.GdkDisplayGetDefault()) }

// gTypeString is G_TYPE_STRING: fundamental type 16, shifted.
const gTypeString = 16 << 2

// readClipboard answers an ItemReadClipboard; GDK reads asynchronously.
func (w *window) readClipboard(it *driver.MountItem) {
	ev := driver.Event{Kind: driver.EventClipboard, Count: it.Count}
	answer := func() {
		if !w.closing.Load() {
			w.engine.Dispatch(ev)
		}
	}
	clip := displayClipboard()
	if clip == 0 {
		answer()
		return
	}
	formats := ffi.GdkClipboardGetFormats(clip)
	files := gdkContentFormatsContainGtype(formats, ffi.GdkFileListGetType())
	switch it.Clipboard {
	case driver.ClipboardReadHasText:
		ev.Finished = gdkContentFormatsContainGtype(formats, gTypeString)
		answer()
	case driver.ClipboardReadHasImage:
		ev.Finished = !files && gdkContentFormatsContainGtype(formats, ffi.GdkTextureGetType())
		answer()
	case driver.ClipboardReadText:
		ffi.GdkClipboardReadTextAsync(clip, 0, cbAsync, async(func(source, result uintptr) {
			if p := ffi.GdkClipboardReadTextFinish(source, result, 0); p != 0 {
				ev.Text = goString(p)
				gFree(p)
			}
			answer()
		}))
	case driver.ClipboardReadFiles:
		if !files {
			answer()
			return
		}
		ffi.GdkClipboardReadValueAsync(clip, ffi.GdkFileListGetType(), 0, 0, cbAsync, async(func(source, result uintptr) {
			if value := ffi.GdkClipboardReadValueFinish(source, result, 0); value != 0 {
				ev.URIs = fileURIs(value)
			}
			answer()
		}))
	case driver.ClipboardReadImage:
		if files || !gdkContentFormatsContainGtype(formats, ffi.GdkTextureGetType()) {
			answer()
			return
		}
		ffi.GdkClipboardReadTextureAsync(clip, 0, cbAsync, async(func(source, result uintptr) {
			if texture := ffi.GdkClipboardReadTextureFinish(source, result, 0); texture != 0 {
				ev.Data = driver.ClipboardPNG(texturePNG(texture))
				gObjectUnref(texture)
			} else {
				ev.Data = driver.ReadClipboardImage(nil, driver.Size{}, errors.New("GDK read no texture"))
			}
			answer()
		}))
	}
}

// texturePNG returns texture encoded as a PNG.
func texturePNG(texture uintptr) []byte {
	b := ffi.GdkTextureSaveToPngBytes(texture)
	if b == 0 {
		return nil
	}
	defer ffi.GBytesUnref(b)
	var n uintptr
	p := ffi.GBytesGetData(b, &n)
	if p == 0 || n == 0 {
		return nil
	}
	return bytes.Clone(unsafe.Slice((*byte)(cPointer(p)), n))
}

// setClipboardImage puts the image data encodes on the clipboard as a
// texture, which GDK offers other apps as PNG and the formats they ask.
func setClipboardImage(data []byte) {
	clip := displayClipboard()
	if clip == 0 || len(data) == 0 {
		return
	}
	b := ffi.GBytesNew(unsafe.Pointer(&data[0]), uintptr(len(data)))
	defer ffi.GBytesUnref(b)
	texture := ffi.GdkTextureNewFromBytes(b, 0)
	if texture == 0 {
		return
	}
	ffi.GdkClipboardSetTexture(clip, texture)
	gObjectUnref(texture)
}

// setClipboardFiles puts the files at paths on the clipboard as a GdkFileList, which GTK offers as text/uri-list and through the file transfer portal, together with x-special/gnome-copied-files, the copy GNOME's Files, Nemo, Caja and Thunar paste.
func setClipboardFiles(paths []string) error {
	clip := displayClipboard()
	if clip == 0 || len(paths) == 0 {
		return errors.New("GDK has no clipboard to put files on")
	}
	files := make([]uintptr, len(paths))
	copied := []byte("copy")
	for i, path := range paths {
		files[i] = ffi.GFileNewForPath(cstr(path))
		copied = append(append(copied, '\n'), fileURL(path)...)
	}
	var value gValue
	gValueInit(&value, ffi.GdkFileListGetType())
	gValueTakeBoxed(&value, ffi.GdkFileListNewFromArray(&files[0], uintptr(len(files))))
	for _, f := range files {
		gObjectUnref(f)
	}
	list := gdkContentProviderNewForValue(&value)
	gValueUnset(&value)
	b := ffi.GBytesNew(unsafe.Pointer(&copied[0]), uintptr(len(copied)))
	gnome := ffi.GdkContentProviderNewForBytes(cstr("x-special/gnome-copied-files"), b)
	ffi.GBytesUnref(b)
	// The union takes ownership of each provider; the file list comes first, so this app reads the files back as a GdkFileList.
	providers := []uintptr{list, gnome}
	content := ffi.GdkContentProviderNewUnion(&providers[0], uintptr(len(providers)))
	runtime.KeepAlive(providers)
	defer gObjectUnref(content)
	if ffi.GdkClipboardSetContent(clip, content) == 0 {
		return errors.New("GDK refused the files for the clipboard")
	}
	return nil
}

// openURL opens u with GtkUriLauncher, through the desktop portal where
// there is one, and reports whether it opened.
func (w *window) openURL(u string, id uint32) {
	w.launchURI(u, func(ok bool) { w.engine.Dispatch(driver.Event{Kind: driver.EventOpenURL, Count: id, Finished: ok}) })
}

// launchURI opens u with the app the desktop picks, and answers whether it launched; a closing window hears nothing.
func (w *window) launchURI(u string, answer func(ok bool)) {
	launcher := ffi.GtkUriLauncherNew(cstr(u))
	if launcher == 0 {
		answer(false)
		return
	}
	ffi.GtkUriLauncherLaunch(launcher, w.toplevel(), 0, cbAsync, async(func(source, result uintptr) {
		ok := ffi.GtkUriLauncherLaunchFinish(source, result, 0) != 0
		gObjectUnref(source)
		if !w.closing.Load() {
			answer(ok)
		}
	}))
}

// openFile opens f in the app associated with its type, through the
// desktop portal where there is one, which may ask the user for one. No
// app for it, or the user choosing none, answers false.
func (w *window) openFile(f driver.SharedFile, id uint32) {
	file := ffi.GFileNewForPath(cstr(f.Path))
	launcher := ffi.GtkFileLauncherNew(file)
	gObjectUnref(file)
	if launcher == 0 {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: "GTK could not open " + f.Path})
		return
	}
	ffi.GtkFileLauncherLaunch(launcher, w.toplevel(), 0, cbAsync, async(func(source, result uintptr) {
		var gerr uintptr
		ev := driver.Event{Kind: driver.EventFiles, Count: id}
		ev.Finished = ffi.GtkFileLauncherLaunchFinish(source, result, uintptr(unsafe.Pointer(&gerr))) != 0
		gObjectUnref(source)
		if gerr != 0 {
			e := (*gError)(cPointer(gerr))
			const notSupported = 15 // G_IO_ERROR_NOT_SUPPORTED: no app for the type
			if e.domain != ffi.GIoErrorQuark() || e.code != notSupported {
				if err := dialogError(gerr); err != nil {
					ev.Text = err.Error()
				}
				gerr = 0
			}
			if gerr != 0 {
				ffi.GErrorFree(gerr)
			}
		}
		if !w.closing.Load() {
			w.engine.Dispatch(ev)
		}
	}))
}

func (w *window) revealFile(f driver.SharedFile, id uint32) {
	file := ffi.GFileNewForPath(cstr(f.Path))
	launcher := ffi.GtkFileLauncherNew(file)
	gObjectUnref(file)
	if launcher == 0 {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: "GTK could not reveal " + f.Path})
		return
	}
	ffi.GtkFileLauncherOpenContainingFolder(launcher, w.toplevel(), 0, cbAsync, async(func(source, result uintptr) {
		var gerr uintptr
		ev := driver.Event{Kind: driver.EventFiles, Count: id}
		ev.Finished = ffi.GtkFileLauncherOpenContainingFolderFinish(source, result, uintptr(unsafe.Pointer(&gerr))) != 0
		gObjectUnref(source)
		// dialogError frees the error.
		if err := dialogError(gerr); err != nil {
			ev.Text = err.Error()
		}
		if !w.closing.Load() {
			w.engine.Dispatch(ev)
		}
	}))
}

func (w *window) trashFile(f driver.SharedFile, id uint32) {
	file := ffi.GFileNewForPath(cstr(f.Path))
	var gerr uintptr
	ok := ffi.GFileTrash(file, 0, uintptr(unsafe.Pointer(&gerr))) != 0
	gObjectUnref(file)
	// g_file_trash reports no path in the trash, so trashedAt stays empty.
	ev := driver.Event{Kind: driver.EventFiles, Count: id, Finished: ok}
	if !ok && gerr != 0 {
		const notSupported = 15 // G_IO_ERROR_NOT_SUPPORTED
		e := (*gError)(cPointer(gerr))
		if e.domain == ffi.GIoErrorQuark() && e.code == notSupported {
			ev.Text = driver.NoTrash
			ffi.GErrorFree(gerr)
		} else if err := dialogError(gerr); err != nil { // dialogError frees the error
			ev.Text = err.Error()
		}
	} else if !ok {
		ev.Text = "GTK could not move " + f.Path + " to the Trash"
	}
	if !w.closing.Load() {
		w.engine.Dispatch(ev)
	}
}

// pickImages shows GtkFileDialog for the images r asks for, then reads
// and prepares the ones chosen off the main thread.
func (w *window) pickImages(r driver.PickRequest, id uint32) {
	if t := w.opts.test; t != nil && t.options.PickImages != nil {
		t.options.PickImages(r, func(files []driver.PickedFile) {
			w.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Data: driver.FinishPick(r, files, nil)})
		})
		return
	}
	w.withFileChooser(func(why string) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Text: why})
	}, func() { w.showPickImages(r, id) }, nil)
}

func (w *window) showPickImages(r driver.PickRequest, id uint32) {
	dialog := ffi.GtkFileDialogNew()
	if dialog == 0 {
		w.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id})
		return
	}
	filter := ffi.GtkFileFilterNew()
	ffi.GtkFileFilterSetName(filter, cstr("Images"))
	for _, ext := range r.DialogExtensions() {
		ffi.GtkFileFilterAddSuffix(filter, cstr(ext))
	}
	ffi.GtkFileDialogSetDefaultFilter(dialog, filter)
	gObjectUnref(filter)
	w.openDialog(dialog, r.Limit > 1, false, func(paths []string, _ error) {
		go func() {
			files := picked.ReadFiles(r, paths)
			w.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Data: files})
		}()
	})
}

// pickFiles shows GtkFileDialog for the files r offers and answers with
// their paths.
func (w *window) pickFiles(r driver.FilesRequest, id uint32) {
	if t := w.opts.test; t != nil && t.options.PickFiles != nil {
		t.options.PickFiles(r, func(files []driver.File) {
			w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Data: files})
		})
		return
	}
	w.withFileChooser(func(why string) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: why})
	}, func() { w.showPickFiles(r, id) }, nil)
}

func (w *window) showPickFiles(r driver.FilesRequest, id uint32) {
	dialog := ffi.GtkFileDialogNew()
	if dialog == 0 {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: "no file dialog"})
		return
	}
	configureFileDialog(dialog, r.Title, r.Button, r.Start)
	if len(r.Types) > 0 {
		filter := ffi.GtkFileFilterNew()
		name := r.TypesName
		if name == "" {
			name = "Files"
		}
		ffi.GtkFileFilterSetName(filter, cstr(name))
		for _, t := range r.Types {
			if ext, ok := strings.CutPrefix(t, "."); ok {
				ffi.GtkFileFilterAddSuffix(filter, cstr(ext))
			} else {
				ffi.GtkFileFilterAddMimeType(filter, cstr(t))
			}
		}
		ffi.GtkFileDialogSetDefaultFilter(dialog, filter)
		gObjectUnref(filter)
	}
	w.openDialog(dialog, r.Limit > 1, false, func(paths []string, err error) {
		ev := driver.Event{Kind: driver.EventFiles, Count: id}
		if err != nil {
			ev.Text = err.Error()
		}
		var files []driver.File
		for _, p := range paths {
			files = append(files, driver.File{Path: p})
		}
		ev.Data = files
		w.engine.Dispatch(ev)
	})
}

// pickDirectories shows GtkFileDialog for folders and answers with
// their paths.
func (w *window) pickDirectories(r driver.DirectoriesRequest, id uint32) {
	if t := w.opts.test; t != nil && t.options.PickDirectories != nil {
		t.options.PickDirectories(r, func(dirs []driver.Directory) {
			w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Data: dirs})
		})
		return
	}
	w.withFileChooser(func(why string) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: why})
	}, func() { w.showPickDirectories(r, id) }, func() { w.portalPickDirectories(r, id) })
}

func (w *window) showPickDirectories(r driver.DirectoriesRequest, id uint32) {
	dialog := ffi.GtkFileDialogNew()
	if dialog == 0 {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: "no file dialog"})
		return
	}
	configureFileDialog(dialog, r.Title, r.Button, r.Start)
	w.openDialog(dialog, r.Limit > 1, true, func(paths []string, err error) {
		ev := driver.Event{Kind: driver.EventFiles, Count: id}
		if err != nil {
			ev.Text = err.Error()
		}
		var dirs []driver.Directory
		for _, p := range paths {
			d := driver.Directory{Path: p}
			if r.Persist {
				d.Token = p
			}
			dirs = append(dirs, d)
		}
		ev.Data = dirs
		w.engine.Dispatch(ev)
	})
}

// openDirectory reopens a persisted folder path on Linux.
func (w *window) openDirectory(token string, id uint32) {
	ev := driver.Event{Kind: driver.EventFiles, Count: id}
	if !filepath.IsAbs(token) {
		ev.Text = "linux: directory token is not an absolute path"
		w.engine.Dispatch(ev)
		return
	}
	info, err := os.Stat(token)
	if err != nil {
		ev.Text = err.Error()
	} else if !info.IsDir() {
		ev.Text = "linux: persisted path is not a directory"
	} else {
		ev.Data = driver.Directory{Name: filepath.Base(token), Path: token, Token: token}
	}
	w.engine.Dispatch(ev)
}

// configureFileDialog gives a GtkFileDialog the request's title, accept label and initial folder, leaving GTK's own where a hint is empty or the folder does not exist.
func configureFileDialog(dialog uintptr, title, button, start string) {
	if title != "" {
		ffi.GtkFileDialogSetTitle(dialog, cstr(title))
	}
	if button != "" {
		ffi.GtkFileDialogSetAcceptLabel(dialog, cstr(button))
	}
	if folder := dialogStartFolder(start); folder != 0 {
		ffi.GtkFileDialogSetInitialFolder(dialog, folder)
		gObjectUnref(folder)
	}
}

func dialogStartFolder(start string) uintptr {
	if start != "" {
		if info, err := os.Stat(start); err == nil && info.IsDir() {
			return ffi.GFileNewForPath(cstr(start))
		}
	}
	return 0
}

// showSaveFile shows GtkFileDialog's save dialog suggesting r's name, then
// writes the file where the user chose off the main thread.
func (w *window) showSaveFile(r driver.SaveRequest, id uint32) {
	w.withFileChooser(func(why string) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: why})
	}, func() { w.showSaveDialog(r, id) }, func() { w.portalSaveFile(r, id) })
}

func (w *window) showSaveDialog(r driver.SaveRequest, id uint32) {
	ev := driver.Event{Kind: driver.EventFiles, Count: id}
	dialog := ffi.GtkFileDialogNew()
	if dialog == 0 {
		ev.Text = "no file dialog"
		w.engine.Dispatch(ev)
		return
	}
	ffi.GtkFileDialogSetModal(dialog, 1)
	configureFileDialog(dialog, "", "", r.Start)
	ffi.GtkFileDialogSetInitialName(dialog, cstr(r.Name))
	ffi.GtkFileDialogSave(dialog, w.toplevel(), 0, cbAsync, async(func(source, result uintptr) {
		var gerr uintptr
		file := ffi.GtkFileDialogSaveFinish(source, result, uintptr(unsafe.Pointer(&gerr)))
		gObjectUnref(dialog)
		if file == 0 {
			if err := dialogError(gerr); err != nil {
				ev.Text = err.Error()
			}
			w.engine.Dispatch(ev)
			return
		}
		path := filePath(file)
		gObjectUnref(file)
		if path == "" {
			ev.Text = "the chosen file has no path"
			w.engine.Dispatch(ev)
			return
		}
		go w.saves.Save(r, id, path, w.engine.Dispatch)
	}))
}

// openDialog shows dialog, modal, for one file or folder or several and
// calls done with the paths chosen: none when the user cancelled, err
// when it failed.
func (w *window) openDialog(dialog uintptr, multiple, folders bool, done func(paths []string, err error)) {
	ffi.GtkFileDialogSetModal(dialog, 1)
	finish := func(paths []string, gerr uintptr) {
		gObjectUnref(dialog)
		done(paths, dialogError(gerr))
	}
	open, openFinish := ffi.GtkFileDialogOpen, ffi.GtkFileDialogOpenFinish
	openMultiple, openMultipleFinish := ffi.GtkFileDialogOpenMultiple, ffi.GtkFileDialogOpenMultipleFinish
	if folders {
		open, openFinish = ffi.GtkFileDialogSelectFolder, ffi.GtkFileDialogSelectFolderFinish
		openMultiple, openMultipleFinish = ffi.GtkFileDialogSelectMultipleFolders, ffi.GtkFileDialogSelectMultipleFoldersFinish
	}
	if multiple {
		openMultiple(dialog, w.toplevel(), 0, cbAsync, async(func(source, result uintptr) {
			var paths []string
			var gerr uintptr
			if list := openMultipleFinish(source, result, uintptr(unsafe.Pointer(&gerr))); list != 0 {
				for i := range ffi.GListModelGetNItems(list) {
					if file := ffi.GListModelGetItem(list, i); file != 0 {
						if p := filePath(file); p != "" {
							paths = append(paths, p)
						}
						gObjectUnref(file)
					}
				}
				gObjectUnref(list)
			}
			finish(paths, gerr)
		}))
		return
	}
	open(dialog, w.toplevel(), 0, cbAsync, async(func(source, result uintptr) {
		var paths []string
		var gerr uintptr
		if file := openFinish(source, result, uintptr(unsafe.Pointer(&gerr))); file != 0 {
			if p := filePath(file); p != "" {
				paths = append(paths, p)
			}
			gObjectUnref(file)
		}
		finish(paths, gerr)
	}))
}

// filePath returns a GFile's local path, "" for one without.
func filePath(file uintptr) string {
	p := ffi.GFileGetPath(file)
	if p == 0 {
		return ""
	}
	defer gFree(p)
	return goString(p)
}

// dialogError returns what a file dialog's GError says failed and frees
// it: nil for none, or for a dialog the user cancelled or dismissed.
func dialogError(gerr uintptr) error {
	if gerr == 0 {
		return nil
	}
	defer ffi.GErrorFree(gerr)
	e := (*gError)(cPointer(gerr))
	const cancelled, dismissed = 1, 2 // GTK_DIALOG_ERROR_*
	if e.domain == ffi.GtkDialogErrorQuark() && (e.code == cancelled || e.code == dismissed) {
		return nil
	}
	return errors.New(goString(e.message))
}

// popupMenu shows entries as a GtkPopoverMenu pointing at p, one at a
// time, and reports it closed.
func (w *window) popupMenu(entries []driver.MenuEntry, p driver.Point, id uint32) {
	w.showPopupMenu(entries, p, id, false)
}

// showPopupMenu shares the native menu and action path between a context menu and the keyboard's application-menu popup. Keyboard menus select their first item.
func (w *window) showPopupMenu(entries []driver.MenuEntry, p driver.Point, id uint32, keyboard bool) {
	if w.popover != 0 {
		ffi.GtkPopoverPopdown(w.popover) // reports the one before closed
	}
	if keyboard {
		w.menuFocus, w.menuFocusPending = gtkWindowGetFocus(w.toplevel()), true
		if w.menuFocus != 0 {
			ffi.GObjectRefSink(w.menuFocus)
		}
	}
	group := ffi.GSimpleActionGroupNew()
	w.building = menuBuild{group: group, prefix: "popup.", refs: map[uintptr]menuRef{}}
	menu := w.buildSubmenu(entries)
	w.popupRefs = w.building.refs
	w.building = menuBuild{}
	ffi.GtkWidgetInsertActionGroup(w.toplevel(), cstr("popup"), group)
	gObjectUnref(group)
	if menu == 0 {
		w.restoreMenuFocus()
		if id != 0 {
			w.engine.Dispatch(driver.Event{Kind: driver.EventMenuClosed, Count: id})
		}
		return
	}
	var popover uintptr
	if keyboard {
		const nested = 1 // GTK_POPOVER_MENU_NESTED
		popover = ffi.GtkPopoverMenuNewFromModelFull(menu, nested)
	} else {
		popover = ffi.GtkPopoverMenuNewFromModel(menu)
	}
	gObjectUnref(menu)
	showMenuIcons(popover)
	if w.dir != 0 {
		directTree(popover, w.dir)
	}
	ffi.GtkWidgetSetParent(popover, w.surface)
	ffi.GtkPopoverSetHasArrow(popover, 0)
	const bottom = 3 // GTK_POS_BOTTOM
	gtkPopoverSetPosition(popover, bottom)
	gtkPopoverSetPointingTo(popover, &gdkRectangle{int32(p.X), int32(p.Y), 1, 1})
	w.popover, w.popoverID = popover, id
	gSignalConnect(popover, "closed", cbPopoverClosed, w.handle)
	ffi.GtkPopoverPopup(popover)
	if keyboard {
		ffi.GtkWidgetGrabFocus(popover)
	}
}

// popoverClosedCallback reports a context menu closed, after the action
// of an item chosen, and drops it once GTK is done with it.
func popoverClosedCallback(popover, data uintptr) {
	w := windowOf(data)
	if w == nil {
		return
	}
	id := w.popoverID
	if w.popover == popover {
		w.popover, w.popoverID = 0, 0
		if id == 0 {
			w.restoreMenuFocus()
		}
	}
	if !w.post(func() {
		ffi.GtkWidgetUnparent(popover)
		if !w.closing.Load() && id != 0 {
			w.engine.Dispatch(driver.Event{Kind: driver.EventMenuClosed, Count: id})
		}
	}) {
		ffi.GtkWidgetUnparent(popover)
	}
}

// colorScheme reports whether GTK has gtk-interface-color-scheme, 4.20
// and later, where gtk-application-prefer-dark-theme is deprecated.
func colorScheme() bool { return ffi.GtkGetMinorVersion() >= 20 }

// The values of GtkInterfaceColorScheme.
const (
	schemeDefault = 1
	schemeDark    = 2
	schemeLight   = 3
)

// contrastMore is GTK_INTERFACE_CONTRAST_MORE, the value of gtk-interface-contrast, 4.20 and later, when the session asks for more contrast.
const contrastMore = 2

// setAppearance has GTK draw the widgets it hosts, its dialogs and menus
// in a, or as the session's settings say.
func (w *window) setAppearance(a driver.Appearance) {
	settings := gtkSettingsGetDefault()
	if settings == 0 || a == w.appearance {
		return
	}
	dark := w.shownDark()
	w.appearance = a
	name := "gtk-application-prefer-dark-theme"
	if colorScheme() {
		name = "gtk-interface-color-scheme"
	}
	switch {
	case a == driver.AppearanceSystem:
		// A value the app sets outranks the session's for good: GTK stops taking the session's changes into it. Resetting the setting has it follow the session again, as writing back the value read before would not.
		ffi.GtkSettingsResetProperty(settings, cstr(name))
	case colorScheme():
		scheme := int32(schemeLight)
		if a == driver.AppearanceDark {
			scheme = schemeDark
		}
		ffi.GObjectSetInt(settings, cstr(name), scheme, 0)
	default:
		ffi.GObjectSetInt(settings, cstr(name), boolInt(a == driver.AppearanceDark), 0)
	}
	if w.shownDark() != dark {
		if w.menuBar != 0 && menuHasTemplateIcon(w.chrome.menu) {
			w.showMenuBar()
		}
		w.refreshMaterial()
		w.followCaptionLook()
	}
}

// setFrame sizes the window and positions it on X11 when Move is set. A Wayland toplevel keeps the position its compositor chooses.
func (w *window) setFrame(f driver.WindowFrame) {
	var width, height int32
	ffi.GtkWindowGetDefaultSize(w.win, &width, &height)
	if f.Width > 0 {
		width = int32(f.Width)
	}
	if f.Height > 0 {
		height = int32(f.Height)
	}
	position, placed := w.framePosition()
	if f.Move {
		position, placed = driver.Point{X: f.X, Y: f.Y}, w.canPlace()
	}
	w.frameState.resize = nil
	var minWidth, minHeight int32
	if placed {
		ffi.GtkWidgetMeasure(w.win, gtkOrientationH, -1, &minWidth, nil, nil, nil)
		ffi.GtkWidgetMeasure(w.win, gtkOrientationV, max(width, minWidth), &minHeight, nil, nil, nil)
	}
	wantWidth, wantHeight := max(width, minWidth), max(height, minHeight)
	if placed && ffi.GtkWidgetGetMapped(w.win) != 0 &&
		(gtkWidgetGetWidth(w.win) != wantWidth || gtkWidgetGetHeight(w.win) != wantHeight) {
		// GTK's native resize may shift a decorated window's outer corner according to its gravity. Restore the requested corner once the actual size arrives, including when only a dimension was given.
		w.frameState.resize = &frameResize{position: position, size: driver.Size{Width: driver.Points(wantWidth), Height: driver.Points(wantHeight)}}
	}
	ffi.GtkWindowSetDefaultSize(w.win, width, height)
	if f.Move {
		if w.kind == driver.SurfacePanel {
			w.panelFramed = true
			w.panelOrigin = driver.Point{X: f.X, Y: f.Y}
			w.anchorBounds, w.panelSide, w.panelAlign = driver.Bounds{}, driver.WindowPlaceDefault, driver.WindowAlignCenter
		}
		w.setFramePosition(driver.Point{X: f.X, Y: f.Y})
	}
}

func (w *window) minimize() {
	if !w.chrome.constraints.NoMinimize {
		ffi.GtkWindowMinimize(w.win)
	}
}

func (w *window) toggleMaximize() {
	if gtkWindowIsMaximized(w.win) != 0 {
		ffi.GtkWindowUnmaximize(w.win)
	} else if !w.chrome.constraints.NoMaximize {
		ffi.GtkWindowMaximize(w.win)
	}
}

// setMaximized maximizes the window, or restores it, unless it already is so. GTK maximizes a window it has not mapped yet as it maps it, and gtk_window_is_maximized reports it at once, so a window opened maximized never shows at its size first and its environment says so from the start.
func (w *window) setMaximized(on bool) {
	if w.win == 0 || (gtkWindowIsMaximized(w.win) != 0) == on {
		return
	}
	if !on {
		ffi.GtkWindowUnmaximize(w.win)
	} else if !w.chrome.constraints.NoMaximize {
		ffi.GtkWindowMaximize(w.win)
	}
}

// windowFixedSize reports whether constraints forbid resizing the window.
func windowFixedSize(c driver.WindowConstraints) bool {
	return c.NoResize || c.MaxWidth > 0 && c.MaxWidth == c.MinWidth && c.MaxHeight > 0 && c.MaxHeight == c.MinHeight
}

// setConstraints limits the surface's size, which the window's follows around its menu bar and title bar. A fixed window takes its natural size from the request; nonfixed X11 maximums use WM_NORMAL_HINTS.
func (w *window) setConstraints(c driver.WindowConstraints) {
	if w.win == 0 {
		return
	}
	w.chrome.constraints = c
	size := c.Clamp(driver.Size{Width: w.lastWidth, Height: w.lastHeight})
	ffi.GtkWindowSetDefaultSize(w.win, int32(size.Width), int32(size.Height))
	fixed := windowFixedSize(c)
	request := func(p driver.Points) int32 {
		if p > 0 {
			return int32(p)
		}
		return -1 // no minimum
	}
	if fixed {
		ffi.GtkWidgetSetSizeRequest(w.surface, int32(size.Width), int32(size.Height))
	} else {
		ffi.GtkWidgetSetSizeRequest(w.surface, request(c.MinWidth), request(c.MinHeight))
	}
	ffi.GtkWindowSetResizable(w.win, boolInt(!fixed))
	w.updateWindowLimits()
	w.updatePointerCursor()
	if w.captionButtons() {
		w.snapCaptionFade(time.Now(), w.currentCaptionLook())
	}
	w.redrawCaption()
}

// The keyvals of the menu bar's keys.
const (
	gdkAltL = 0xffe9
	gdkAltR = 0xffea
	gdkF10  = 0xffc7
)

// menuBarKey follows the keys that show an auto-hiding menu bar: Alt
// pressed and released alone toggles it; Alt with another key and F10
// show it for the menu they open. It reports whether it took the key.
func (w *window) menuBarKey(keyval uint32, state uint32, pressed, repeat bool) bool {
	if w.menuPopups() {
		return w.menuPopupKey(keyval, state, pressed, repeat)
	}
	c := &w.chrome
	if c.menuBar != driver.MenuBarAutoHide || c.menu == nil {
		return false
	}
	alt := keyval == gdkAltL || keyval == gdkAltR
	switch {
	case pressed && alt:
		c.altAlone = true
	case !pressed && alt:
		alone := c.altAlone
		c.altAlone = false
		if alone {
			c.revealed = !c.revealed
			w.showMenuBar()
			return true
		}
	case pressed:
		c.altAlone = false
		if (keyval == gdkF10 || state&gdkAlt != 0) && !c.revealed {
			c.revealed = true
			w.showMenuBar()
		}
	}
	return false
}

// hideMenuBar hides a shown auto-hiding menu bar after a press in the
// window.
func (w *window) hideMenuBar() {
	if c := &w.chrome; c.menuBar == driver.MenuBarAutoHide && c.revealed {
		c.revealed = false
		w.showMenuBar()
	}
}

// osVersion returns the kernel's major and minor version.
func osVersion() driver.OSVersion {
	var u syscall.Utsname
	if syscall.Uname(&u) != nil {
		return driver.OSVersion{}
	}
	var b strings.Builder
	for _, c := range u.Release {
		if c == 0 {
			break
		}
		b.WriteByte(byte(c))
	}
	major, rest, _ := strings.Cut(b.String(), ".")
	minor, _, _ := strings.Cut(rest, ".")
	v := driver.OSVersion{}
	v.Major, _ = strconv.Atoi(major)
	v.Minor, _ = strconv.Atoi(strings.TrimRightFunc(minor, func(r rune) bool { return r < '0' || r > '9' }))
	return v
}
