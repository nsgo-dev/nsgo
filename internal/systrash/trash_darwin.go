//go:build darwin && !ios

package systrash

import (
	"errors"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const supported = true

var errUnsupported error

// loadFoundation loads Foundation.framework, which an app's backend loads as
// well but a process without one does not.
var loadFoundation = sync.OnceFunc(func() {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		panic(err)
	}
})

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func sel(name string) objc.SEL { return objc.RegisterName(name) }

func goString(ns objc.ID) string {
	if ns == 0 {
		return ""
	}
	return objc.Send[string](ns, sel("UTF8String"))
}

func move(path string) (string, error) {
	loadFoundation()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))

	nsPath := class("NSString").Send(sel("stringWithUTF8String:"), path)
	if nsPath == 0 {
		return "", errors.New("macOS could not move " + path + " to the Trash")
	}
	u := class("NSURL").Send(sel("fileURLWithPath:"), nsPath)
	fm := class("NSFileManager").Send(sel("defaultManager"))
	var result, nsErr objc.ID
	ok := objc.Send[bool](fm, sel("trashItemAtURL:resultingItemURL:error:"), u, unsafe.Pointer(&result), unsafe.Pointer(&nsErr))
	const featureUnsupported = 3328 // NSFeatureUnsupportedError: the volume has no Trash
	if ok {
		if result != 0 {
			return goString(result.Send(sel("path"))), nil
		}
		return "", nil
	}
	if nsErr == 0 {
		return "", errors.New("macOS could not move " + path + " to the Trash")
	}
	if goString(nsErr.Send(sel("domain"))) == "NSCocoaErrorDomain" && objc.Send[int](nsErr, sel("code")) == featureUnsupported {
		return "", ErrNoTrash
	}
	return "", errors.New(goString(nsErr.Send(sel("localizedDescription"))))
}
