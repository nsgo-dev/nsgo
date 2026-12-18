//go:build darwin

package apple

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// A local image file on a network volume is read in one pass into a CFData
// and decoded from there (imageload.ReadNative): ImageIO opening such a file
// from its path reads it piece by piece, and macOS drops it from its cache
// once ImageIO is done, sending the app's next reader back to the server.

var (
	networkOnce             sync.Once
	cfDataCreateMutableNet  func(alloc uintptr, capacity int) uintptr
	cfDataSetLength         func(data uintptr, n int)
	cfDataGetMutableBytePtr func(data uintptr) unsafe.Pointer
)

// onNetworkVolume reports whether path's volume is not local storage.
func onNetworkVolume(path string) bool {
	return imageload.OnNetworkVolume(path)
}

// readNative reads lf's bytes into a new CFData the caller releases.
func readNative(ctx context.Context, lf imageload.LocalFile, progress imageload.Progress) (uintptr, error) {
	networkOnce.Do(func() {
		purego.RegisterLibFunc(&cfDataCreateMutableNet, cfLib, "CFDataCreateMutable")
		purego.RegisterLibFunc(&cfDataSetLength, cfLib, "CFDataSetLength")
		purego.RegisterLibFunc(&cfDataGetMutableBytePtr, cfLib, "CFDataGetMutableBytePtr")
	})
	var data uintptr
	n, err := imageload.ReadNative(ctx, lf, func(size int) []byte {
		data = cfDataCreateMutableNet(0, size)
		if data == 0 {
			return nil
		}
		cfDataSetLength(data, size)
		ptr := cfDataGetMutableBytePtr(data)
		if ptr == nil {
			return nil
		}
		return unsafe.Slice((*byte)(ptr), size)
	}, progress)
	if err != nil {
		if data != 0 {
			Release(data)
		}
		return 0, err
	}
	if int64(n) < lf.Size {
		cfDataSetLength(data, n) // the file shrank since it was resolved
	}
	return data, nil
}

// decodeNetworkFile decodes lf, a file on a network volume, from one plain
// read of it.
func decodeNetworkFile(ctx context.Context, lf imageload.LocalFile, r request, progress imageload.Progress) (decoded, error) {
	data, err := readNative(ctx, lf, progress)
	if err != nil {
		return decoded{}, err
	}
	defer Release(data)
	src := cgImageSourceCreateWithData(data, 0)
	if src == 0 {
		return decoded{}, errors.New("apple: unsupported image data")
	}
	defer Release(src)
	return decodeImageSource(src, r)
}
