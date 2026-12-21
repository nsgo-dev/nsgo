//go:build ios

package ios

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// Imported documents have the same lifetime as document-picker copies:
// app-owned temporary files, independent of a provider's security scope.
// Keep each URL until its coordinated import finishes, off UIKit's thread.
var fileOpens struct {
	sync.Mutex
	pending [][]objc.ID
	running bool
}

// launchFiles belongs to UIKit's thread, as launchLinks does. The core
// queues these files for the first OnOpenFiles handler after startup.
var launchFiles []string

func importContextFiles(contexts objc.ID) {
	var urls []objc.ID
	if contexts != 0 {
		apple.ForEach(contexts, func(context objc.ID) {
			u := ffi.GetID(context, sel("URL"))
			if u != 0 && ffi.GetBool(u, sel("isFileURL")) {
				urls = append(urls, ffi.GetID(u, sel("retain")))
			}
		})
	}
	if len(urls) == 0 {
		return
	}
	fileOpens.Lock()
	fileOpens.pending = append(fileOpens.pending, urls)
	if !fileOpens.running {
		fileOpens.running = true
		go importOpenedFiles()
	}
	fileOpens.Unlock()
}

func importOpenedFiles() {
	for {
		fileOpens.Lock()
		if len(fileOpens.pending) == 0 {
			fileOpens.running = false
			fileOpens.Unlock()
			return
		}
		urls := fileOpens.pending[0]
		fileOpens.pending[0] = nil
		fileOpens.pending = fileOpens.pending[1:]
		fileOpens.Unlock()
		var paths []string
		for _, u := range urls {
			path, err := importOpenedFile(u)
			ffi.Send(u, selRelease)
			if err != nil {
				logging.Errorf("nsgo: import an opened document: %v", err)
			} else {
				paths = append(paths, path)
			}
		}
		if len(paths) > 0 {
			apple.OnMain(func() {
				if runner == nil || runner.engine == nil {
					launchFiles = append(launchFiles, paths...)
				} else {
					runner.engine.Dispatch(driver.Event{Kind: driver.EventOpenFiles, Data: paths})
				}
			})
		}
	}
}

func (s *surface) sendLaunchFiles() {
	if len(launchFiles) > 0 {
		s.engine.Dispatch(driver.Event{Kind: driver.EventOpenFiles, Data: launchFiles})
		launchFiles = nil
	}
}

func importOpenedFile(url objc.ID) (path string, err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
	defer ffi.Send(pool, sel("drain"))
	if scoped := ffi.GetBool(url, sel("startAccessingSecurityScopedResource")); scoped {
		defer ffi.Send(url, sel("stopAccessingSecurityScopedResource"))
	}
	name := apple.GoString(ffi.GetID(url, sel("lastPathComponent")))
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
		return "", errors.New("the opened document has no file name")
	}
	coordinator := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSFileCoordinator")), selAlloc), sel("initWithFilePresenter:"), objc.ID(0))
	if coordinator == 0 {
		return "", errors.New("document coordination is unavailable")
	}
	defer ffi.Send(coordinator, selRelease)
	accessor := objcblock.New(func(_ objc.Block, resolved objc.ID) {
		path, err = copyOpenedFile(apple.GoString(ffi.GetID(resolved, sel("path"))), name)
	})
	defer ffi.BlockRelease(accessor)
	var nativeError objc.ID
	ffi.SendIDUintptrPtrBlock(coordinator, sel("coordinateReadingItemAtURL:options:error:byAccessor:"), url, uintptr(0), unsafe.Pointer(&nativeError), accessor)
	if nativeError != 0 {
		if path != "" {
			os.RemoveAll(filepath.Dir(path))
		}
		return "", fmt.Errorf("coordinate the document: %s", apple.GoString(ffi.GetID(nativeError, sel("localizedDescription"))))
	}
	if path == "" && err == nil {
		err = errors.New("the document coordinator provided no file")
	}
	return path, err
}

func copyOpenedFile(source, name string) (path string, err error) {
	file, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("the opened document is not a regular file")
	}
	dir, err := os.MkdirTemp("", "nsgo-open-file-")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	path = filepath.Join(dir, name)
	copy, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(copy, file)
	if closeErr := copy.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	return path, nil
}
