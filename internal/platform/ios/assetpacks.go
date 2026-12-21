//go:build ios

package ios

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

type iosAssetPacks struct{}

func (iosAssetPacks) AssetPackReady(ctx context.Context, name string) (bool, error) {
	return iosAssetPackReady(ctx, name)
}

func (iosAssetPacks) OpenAssetPackFile(name, path string) (io.ReadCloser, error) {
	return openIOSAssetPackFile(name, path)
}

func init() {
	driver.AssetPackHost = iosAssetPacks{}
}

var (
	iosAssetPackManagerOnce sync.Once
	iosAssetPackManagerVal  objc.ID
)

func iosAssetPackManager() objc.ID {
	iosAssetPackManagerOnce.Do(func() {
		iosAssetPackManagerVal = func() objc.ID {
			bundle := ffi.GetID(objc.ID(apple.Class("NSBundle")), sel("mainBundle"))
			enabled := ffi.GetIDOfID(bundle, sel("objectForInfoDictionaryKey:"), apple.NSString("BAHasManagedAssetPacks"))
			if enabled == 0 || !ffi.GetBool(enabled, sel("boolValue")) {
				return 0
			}
			if _, err := purego.Dlopen("/System/Library/Frameworks/BackgroundAssets.framework/BackgroundAssets", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				return 0
			}
			return ffi.GetID(objc.ID(apple.Class("BAAssetPackManager")), sel("sharedManager"))
		}()
	})
	return iosAssetPackManagerVal
}

func iosAssetPackReady(ctx context.Context, name string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	type reply struct {
		ready bool
		err   error
	}
	result := make(chan reply, 1)
	apple.OnMain(func() {
		manager := iosAssetPackManager()
		if manager == 0 {
			result <- reply{err: errors.ErrUnsupported}
			return
		}
		if query := sel("assetPackIsAvailableLocallyWithIdentifier:"); ffi.GetBoolOfSel(manager, sel("respondsToSelector:"), query) {
			result <- reply{ready: ffi.GetBoolOfID(manager, query, apple.NSString(name))}
			return
		}
		done := objcblock.New(func(_ objc.Block, status uintptr, err objc.ID) {
			if err != 0 {
				result <- reply{err: errors.New(apple.GoString(ffi.GetID(err, sel("localizedDescription"))))}
				return
			}
			const downloaded = 1 << 6 // BAAssetPackStatusDownloaded
			result <- reply{ready: status&downloaded != 0}
		})
		ffi.SendIDBlock(manager, sel("getStatusOfAssetPackWithIdentifier:completionHandler:"), apple.NSString(name), done)
		ffi.BlockRelease(done)
	})
	select {
	case r := <-result:
		return r.ready, r.err
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

func openIOSAssetPackFile(name, path string) (io.ReadCloser, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), sel("new"))
	defer ffi.Send(pool, sel("drain"))
	manager := iosAssetPackManager()
	if manager == 0 {
		return nil, errors.ErrUnsupported
	}
	var failure objc.ID
	fd := int32(ffi.GetIntOfIDIDPtr(manager, sel("fileDescriptorForPath:searchingInAssetPackWithIdentifier:error:"), apple.NSString(path), apple.NSString(name), unsafe.Pointer(&failure)))
	if fd < 0 {
		if failure != 0 {
			return nil, errors.New(apple.GoString(ffi.GetID(failure, sel("localizedDescription"))))
		}
		return nil, fs.ErrNotExist
	}
	return os.NewFile(uintptr(fd), path), nil
}
