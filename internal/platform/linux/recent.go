//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// GtkRecentData mirrors GTK's public metadata structure. AppName is the stable app ID rather than a window title, so another app never shares its history.
type gtkRecentData struct {
	DisplayName, Description   *byte
	MimeType, AppName, AppExec *byte
	Groups                     uintptr
	Private                    int32
}

var (
	bindRecentFiles = sync.OnceFunc(func() {
		bindSym(&ffi.Sym.GtkRecentManagerGetDefault, gtkLib, "gtk_recent_manager_get_default")
		bindSym(&ffi.Sym.GtkRecentManagerAddFull, gtkLib, "gtk_recent_manager_add_full")
		bindSym(&ffi.Sym.GContentTypeGuess, gioLib, "g_content_type_guess")
		bindSym(&ffi.Sym.GContentTypeGetMimeType, gioLib, "g_content_type_get_mime_type")
		bindSym(&ffi.Sym.GBookmarkFileNew, glibLib, "g_bookmark_file_new")
		bindSym(&ffi.Sym.GBookmarkFileFree, glibLib, "g_bookmark_file_free")
		bindSym(&ffi.Sym.GBookmarkFileLoadFromFile, glibLib, "g_bookmark_file_load_from_file")
		bindSym(&ffi.Sym.GBookmarkFileGetUris, glibLib, "g_bookmark_file_get_uris")
		bindSym(&ffi.Sym.GBookmarkFileHasApplication, glibLib, "g_bookmark_file_has_application")
		bindSym(&ffi.Sym.GBookmarkFileRemoveApplication, glibLib, "g_bookmark_file_remove_application")
		bindSym(&ffi.Sym.GBookmarkFileGetApplications, glibLib, "g_bookmark_file_get_applications")
		bindSym(&ffi.Sym.GBookmarkFileRemoveItem, glibLib, "g_bookmark_file_remove_item")
		bindSym(&ffi.Sym.GBookmarkFileToData, glibLib, "g_bookmark_file_to_data")
	})
)

// recentFile runs in mount order on GTK's thread, including a clear between two adds. Emitting changed flushes GTK's pending write before accessing its XBEL, and reloads it after a selective clear; no private GtkRecentManager ABI is used.
func (w *window) recentFile(path string, clear bool) {
	if w.opts.ID == "" {
		return
	}
	bindRecentFiles()
	manager := ffi.GtkRecentManagerGetDefault()
	var err error
	// A file monitor may still be coalescing another application's update.
	ffi.GSignalEmitByName(manager, cstr("changed"))
	if clear {
		err = clearRecentApplications(settingString(manager, "filename"), w.opts.ID)
		ffi.GSignalEmitByName(manager, cstr("changed"))
	} else {
		var executable string
		executable, err = loginExecutable()
		if err == nil {
			err = addRecentFile(manager, path, w.opts.ID, executable)
			// Persist even when the app quits before GTK's 250 ms timer fires.
			ffi.GSignalEmitByName(manager, cstr("changed"))
		}
	}
	if err != nil {
		logging.Errorf("nsgo: recent files: %v", err)
	}
}

func addRecentFile(manager uintptr, path, appID, executable string) error {
	if !filepath.IsAbs(path) || strings.ContainsRune(path, 0) {
		return fmt.Errorf("document path must be absolute")
	}
	uri := linuxFileURI(path)
	contentType := ffi.GContentTypeGuess(cstr(path), 0, 0, nil)
	defer gFree(contentType)
	mime := ffi.GContentTypeGetMimeType(contentType)
	defer gFree(mime)
	// XBEL's exec uses shell quoting, then expands %u to the URI. Escape executable percent signs too; %f would insert an unquoted path with spaces.
	exec := desktopExecArg(executable) + " %u"
	data := gtkRecentData{MimeType: cstr(goString(mime)), AppName: cstr(appID), AppExec: cstr(exec)}
	if gtkRecentManagerAddFull(manager, cstr(uri), &data) == 0 {
		return fmt.Errorf("GTK could not record document")
	}
	return nil
}

// clearRecentApplications removes only appID's registration. GTK's public remove and purge calls remove other apps' registrations as well, so use GLib's public bookmark API on the same file. Unshared documents disappear altogether.
func clearRecentApplications(filename, appID string) error {
	bookmark := ffi.GBookmarkFileNew()
	defer ffi.GBookmarkFileFree(bookmark)
	var nativeError uintptr
	if ffi.GBookmarkFileLoadFromFile(bookmark, cstr(filename), &nativeError) == 0 {
		if nativeError != 0 {
			ffi.GErrorFree(nativeError)
		}
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("could not read recent documents")
	}
	var count uintptr
	uris := ffi.GBookmarkFileGetUris(bookmark, &count)
	defer ffi.GStrfreev(uris)
	changed := false
	for _, uri := range unsafe.Slice((*uintptr)(cPointer(uris)), count) {
		name := cstr(goString(uri))
		if ffi.GBookmarkFileHasApplication(bookmark, name, cstr(appID), nil) == 0 {
			continue
		}
		ffi.GBookmarkFileRemoveApplication(bookmark, name, cstr(appID), nil)
		var applications uintptr
		apps := ffi.GBookmarkFileGetApplications(bookmark, name, &applications, nil)
		ffi.GStrfreev(apps)
		if applications == 0 {
			ffi.GBookmarkFileRemoveItem(bookmark, name, nil)
		}
		changed = true
	}
	if !changed {
		return nil
	}
	var length uintptr
	data := ffi.GBookmarkFileToData(bookmark, &length, &nativeError)
	if nativeError != 0 {
		ffi.GErrorFree(nativeError)
		return fmt.Errorf("could not encode recent documents")
	}
	defer gFree(data)
	tmp, err := os.CreateTemp(filepath.Dir(filename), ".nsgo-recent-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(unsafe.Slice((*byte)(cPointer(data)), length))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filename)
}

func gtkRecentManagerAddFull(manager uintptr, uri *byte, data *gtkRecentData) int32 {
	return ffi.GtkRecentManagerAddFull(manager, uri, unsafe.Pointer(data))
}
