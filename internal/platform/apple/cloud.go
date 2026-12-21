//go:build darwin

package apple

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// CloudStorageAvailable is Environment.CloudStorage on Apple platforms: true when NSFileManager.defaultManager.ubiquityIdentityToken is non-nil, meaning the user is signed into iCloud and the app has iCloud access. This check never blocks on network I/O.
func CloudStorageAvailable() bool {
	fmClass := ffi.GetClass("NSFileManager")
	if fmClass == 0 {
		return false
	}
	fm := ffi.GetID(objc.ID(fmClass), ffi.RegisterName("defaultManager"))
	if fm == 0 {
		return false
	}
	return ffi.GetID(fm, ffi.RegisterName("ubiquityIdentityToken")) != 0
}
