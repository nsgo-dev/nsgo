//go:build linux && !android

package systrash

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const supported = true

var errUnsupported error

type gError struct {
	domain  uint32
	code    int32
	message *byte
}

var gio struct {
	once sync.Once
	err  error

	fileNewForPath func(path string) uintptr
	fileTrash      func(file, cancellable uintptr, err **gError) int32
	ioErrorQuark   func() uint32
	objectUnref    func(object uintptr)
	errorFree      func(err *gError)
}

func loadGIO() error {
	gio.once.Do(func() {
		open := func(names ...string) uintptr {
			for _, name := range names {
				if lib, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
					return lib
				}
			}
			if gio.err == nil {
				gio.err = fmt.Errorf("%s not found", names[0])
			}
			return 0
		}
		lib := open("libgio-2.0.so.0", "libgio-2.0.so")
		gobject := open("libgobject-2.0.so.0", "libgobject-2.0.so")
		glib := open("libglib-2.0.so.0", "libglib-2.0.so")
		if gio.err != nil {
			return
		}
		purego.RegisterLibFunc(&gio.fileNewForPath, lib, "g_file_new_for_path")
		purego.RegisterLibFunc(&gio.fileTrash, lib, "g_file_trash")
		purego.RegisterLibFunc(&gio.ioErrorQuark, lib, "g_io_error_quark")
		purego.RegisterLibFunc(&gio.objectUnref, gobject, "g_object_unref")
		purego.RegisterLibFunc(&gio.errorFree, glib, "g_error_free")
	})
	return gio.err
}

func move(path string) (string, error) {
	if err := loadGIO(); err != nil {
		return "", fmt.Errorf("could not move %s to the Trash: %w", path, err)
	}
	file := gio.fileNewForPath(path)
	if file == 0 {
		return "", errors.New("GIO could not move " + path + " to the Trash")
	}
	defer gio.objectUnref(file)
	var gerr *gError
	ok := gio.fileTrash(file, 0, &gerr) != 0
	if ok {
		// g_file_trash reports no path in the trash, so trashedAt stays empty.
		return "", nil
	}
	if gerr == nil {
		return "", errors.New("GIO could not move " + path + " to the Trash")
	}
	defer gio.errorFree(gerr)
	const notSupported = 15 // G_IO_ERROR_NOT_SUPPORTED
	if gerr.domain == gio.ioErrorQuark() && gerr.code == notSupported {
		return "", ErrNoTrash
	}
	if msg := cGoString(gerr.message); msg != "" {
		return "", errors.New(msg)
	}
	return "", errors.New("GIO could not move " + path + " to the Trash")
}

func cGoString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}
