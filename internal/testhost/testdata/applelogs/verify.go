//go:build darwin

package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Only this process's entries are queried; no other app's logs are read.
func verify() string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.GetID(objc.ID(ffi.GetClass("NSAutoreleasePool")), ffi.RegisterName("new"))
	defer ffi.Send(pool, ffi.RegisterName("drain"))
	if _, err := purego.Dlopen("/System/Library/Frameworks/OSLog.framework/OSLog", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return err.Error()
	}
	var stat syscall.Stat_t
	syscall.Fstat(int(os.Stderr.Fd()), &stat)
	var null syscall.Stat_t
	syscall.Stat(os.DevNull, &null)
	result := fmt.Sprintf("stderr /dev/null: %v\n", stat.Mode&syscall.S_IFMT == syscall.S_IFCHR && stat.Rdev == null.Rdev)
	for attempt := 0; attempt < 12; attempt++ {
		var failure objc.ID
		store := ffi.GetIDOfIntPtr(objc.ID(ffi.GetClass("OSLogStore")), ffi.RegisterName("storeWithScope:error:"), int(1), unsafe.Pointer(&failure))
		if store == 0 {
			return result + "store: " + apple.GoString(ffi.GetID(failure, ffi.RegisterName("localizedDescription")))
		}
		entries := ffi.GetIDOfUintIDIDPtr(store, ffi.RegisterName("entriesEnumeratorWithOptions:position:predicate:error:"), uint(0), objc.ID(0), objc.ID(0), unsafe.Pointer(&failure))
		if entries == 0 {
			return result + "enumerate: " + apple.GoString(ffi.GetID(failure, ffi.RegisterName("localizedDescription")))
		}
		var matches []string
		for entry := ffi.GetID(entries, ffi.RegisterName("nextObject")); entry != 0; entry = ffi.GetID(entries, ffi.RegisterName("nextObject")) {
			if !ffi.GetBoolOfClass(entry, ffi.RegisterName("isKindOfClass:"), ffi.GetClass("OSLogEntryLog")) {
				continue
			}
			if apple.GoString(ffi.GetID(entry, ffi.RegisterName("subsystem"))) != "dev.nsgo.test.applelogs1348" || apple.GoString(ffi.GetID(entry, ffi.RegisterName("category"))) != "nsgo" {
				continue
			}
			text := apple.GoString(ffi.GetID(entry, ffi.RegisterName("composedMessage")))
			if strings.Contains(text, "applelogs1348:") || strings.Contains(text, "--nsgo-lang") {
				matches = append(matches, text)
			}
		}
		joined := strings.Join(matches, "\n")
		if strings.Contains(joined, "WARN applelogs1348: 中文 100% %@ %s") && strings.Contains(joined, "ERROR applelogs1348: before\\0after") {
			return result + "PASS\n" + joined
		}
		time.Sleep(time.Second)
	}
	return result + "FAIL: stored fixture messages missing"
}
