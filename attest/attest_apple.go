//go:build darwin && !nsgowatch

package attest

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	deviceCheckPath      = "/System/Library/Frameworks/DeviceCheck.framework/DeviceCheck"
	nsUTF8StringEncoding = 4

	// DCError values from DeviceCheck/DCError.h.
	dcErrorUnknownSystemFailure = 0
	dcErrorFeatureUnsupported   = 1
	dcErrorInvalidInput         = 2
	dcErrorInvalidKey           = 3
	dcErrorServerUnavailable    = 4
)

func sel(name string) objc.SEL { return ffi.RegisterName(name) }

func responds(obj objc.ID, s objc.SEL) bool {
	return obj != 0 && ffi.GetBoolOfSel(obj, sel("respondsToSelector:"), s)
}

var (
	dcOnce        sync.Once
	dcLoaded      bool
	dcErrorDomain string
)

func loadDeviceCheck() bool {
	dcOnce.Do(func() {
		lib, err := purego.Dlopen(deviceCheckPath, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		dcLoaded = ffi.GetClass("DCAppAttestService") != 0 || ffi.GetClass("DCDevice") != 0
		if addr, err := purego.Dlsym(lib, "DCErrorDomain"); err == nil && addr != 0 {
			if dom := objc.ID(**(**uintptr)(unsafe.Pointer(&addr))); dom != 0 {
				dcErrorDomain = goString(dom)
			}
		}
	})
	return dcLoaded
}

func withAutoreleasePool(fn func()) {
	cls := ffi.GetClass("NSAutoreleasePool")
	if cls == 0 {
		fn()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.GetID(ffi.GetID(objc.ID(cls), sel("alloc")), sel("init"))
	defer ffi.Send(pool, sel("drain"))
	fn()
}

// newNSString returns a retained NSString containing s. Callers release it.
func newNSString(s string) objc.ID {
	cls := ffi.GetClass("NSString")
	if cls == 0 {
		return 0
	}
	alloc := ffi.GetID(objc.ID(cls), sel("alloc"))
	if len(s) == 0 {
		return ffi.GetID(alloc, sel("init"))
	}
	b := []byte(s)
	id := ffi.GetIDOfPtrUintUint(alloc, sel("initWithBytes:length:encoding:"), unsafe.Pointer(unsafe.SliceData(b)), uint(len(b)), uint(nsUTF8StringEncoding))
	runtime.KeepAlive(b)
	return id
}

// newNSData returns a retained NSData copying b. Callers release it.
func newNSData(b []byte) objc.ID {
	cls := ffi.GetClass("NSData")
	if cls == 0 {
		return 0
	}
	alloc := ffi.GetID(objc.ID(cls), sel("alloc"))
	if len(b) == 0 {
		return ffi.GetID(alloc, sel("init"))
	}
	id := ffi.GetIDOfPtrUint(alloc, sel("initWithBytes:length:"), unsafe.Pointer(unsafe.SliceData(b)), uint(len(b)))
	runtime.KeepAlive(b)
	return id
}

func goString(ns objc.ID) string {
	if ns == 0 || !responds(ns, sel("UTF8String")) {
		return ""
	}
	p := (*byte)(ffi.GetPtr(ns, sel("UTF8String")))
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func goBytes(data objc.ID) []byte {
	if data == 0 || !responds(data, sel("length")) || !responds(data, sel("bytes")) {
		return nil
	}
	n := ffi.GetUint(data, sel("length"))
	if n == 0 {
		return nil
	}
	p := (*byte)(ffi.GetPtr(data, sel("bytes")))
	if p == nil {
		return nil
	}
	out := make([]byte, n)
	copy(out, unsafe.Slice(p, n))
	return out
}

func mapDCError(domain string, code int, desc string) error {
	base := ErrUnavailable
	if domain == "" || dcErrorDomain == "" || domain == dcErrorDomain {
		switch code {
		case dcErrorFeatureUnsupported:
			base = ErrUnsupported
		case dcErrorInvalidInput:
			base = ErrInvalidInput
		case dcErrorInvalidKey:
			base = ErrInvalidKey
		case dcErrorUnknownSystemFailure, dcErrorServerUnavailable:
			base = ErrUnavailable
		}
	}
	if desc != "" {
		return fmt.Errorf("%w: %s", base, desc)
	}
	return base
}

func nsError(err objc.ID) error {
	if err == 0 {
		return nil
	}
	domain := ""
	if responds(err, sel("domain")) {
		domain = goString(ffi.GetID(err, sel("domain")))
	}
	code := dcErrorUnknownSystemFailure
	if responds(err, sel("code")) {
		code = ffi.GetInt(err, sel("code"))
	}
	desc := ""
	if responds(err, sel("localizedDescription")) {
		desc = goString(ffi.GetID(err, sel("localizedDescription")))
	}
	return mapDCError(domain, code, desc)
}

func appAttestService() objc.ID {
	cls := ffi.GetClass("DCAppAttestService")
	if cls == 0 || !responds(objc.ID(cls), sel("sharedService")) {
		return 0
	}
	return ffi.GetID(objc.ID(cls), sel("sharedService"))
}

func currentDevice() objc.ID {
	cls := ffi.GetClass("DCDevice")
	if cls == 0 || !responds(objc.ID(cls), sel("currentDevice")) {
		return 0
	}
	return ffi.GetID(objc.ID(cls), sel("currentDevice"))
}

func isObjCSupported(obj objc.ID) bool {
	return obj != 0 && responds(obj, sel("isSupported")) && ffi.GetBool(obj, sel("isSupported"))
}

func platformAppleSupported() bool {
	return true
}

func platformSupported() bool {
	if !loadDeviceCheck() {
		return false
	}
	supported := false
	withAutoreleasePool(func() {
		supported = isObjCSupported(appAttestService()) || isObjCSupported(currentDevice())
	})
	return supported
}

func platformGenerateKey(done func(string, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done("", ErrUnsupported)
			return
		}
		svc := appAttestService()
		if !isObjCSupported(svc) || !responds(svc, sel("generateKeyWithCompletionHandler:")) {
			done("", ErrUnsupported)
			return
		}
		var once sync.Once
		finish := func(keyID string, err error) {
			once.Do(func() { done(keyID, err) })
		}
		block := objcblock.New(func(_ objc.Block, keyID, err objc.ID) {
			if err != 0 {
				finish("", nsError(err))
				return
			}
			finish(goString(keyID), nil)
		})
		ffi.SendBlock(svc, sel("generateKeyWithCompletionHandler:"), block)
		ffi.BlockRelease(block)
	})
}

func platformAttestKey(keyID string, clientDataHash []byte, done func([]byte, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done(nil, ErrUnsupported)
			return
		}
		svc := appAttestService()
		if !isObjCSupported(svc) || !responds(svc, sel("attestKey:clientDataHash:completionHandler:")) {
			done(nil, ErrUnsupported)
			return
		}
		nsKey := newNSString(keyID)
		defer ffi.Send(nsKey, sel("release"))
		nsHash := newNSData(clientDataHash)
		defer ffi.Send(nsHash, sel("release"))
		var once sync.Once
		finish := func(data []byte, err error) {
			once.Do(func() { done(data, err) })
		}
		block := objcblock.New(func(_ objc.Block, data, err objc.ID) {
			if err != 0 {
				finish(nil, nsError(err))
				return
			}
			finish(goBytes(data), nil)
		})
		ffi.SendIDIDBlock(svc, sel("attestKey:clientDataHash:completionHandler:"), nsKey, nsHash, block)
		ffi.BlockRelease(block)
	})
}

func platformAssert(keyID string, clientDataHash []byte, done func([]byte, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done(nil, ErrUnsupported)
			return
		}
		svc := appAttestService()
		if !isObjCSupported(svc) || !responds(svc, sel("generateAssertion:clientDataHash:completionHandler:")) {
			done(nil, ErrUnsupported)
			return
		}
		nsKey := newNSString(keyID)
		defer ffi.Send(nsKey, sel("release"))
		nsHash := newNSData(clientDataHash)
		defer ffi.Send(nsHash, sel("release"))
		var once sync.Once
		finish := func(data []byte, err error) {
			once.Do(func() { done(data, err) })
		}
		block := objcblock.New(func(_ objc.Block, data, err objc.ID) {
			if err != 0 {
				finish(nil, nsError(err))
				return
			}
			finish(goBytes(data), nil)
		})
		ffi.SendIDIDBlock(svc, sel("generateAssertion:clientDataHash:completionHandler:"), nsKey, nsHash, block)
		ffi.BlockRelease(block)
	})
}

func platformDeviceToken(done func([]byte, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done(nil, ErrUnsupported)
			return
		}
		dev := currentDevice()
		if !isObjCSupported(dev) || !responds(dev, sel("generateTokenWithCompletionHandler:")) {
			done(nil, ErrUnsupported)
			return
		}
		var once sync.Once
		finish := func(token []byte, err error) {
			once.Do(func() { done(token, err) })
		}
		block := objcblock.New(func(_ objc.Block, data, err objc.ID) {
			if err != 0 {
				finish(nil, nsError(err))
				return
			}
			finish(goBytes(data), nil)
		})
		ffi.SendBlock(dev, sel("generateTokenWithCompletionHandler:"), block)
		ffi.BlockRelease(block)
	})
}

func platformIntegrityToken(_ string, done func(string, error)) {
	done("", ErrUnsupported)
}
