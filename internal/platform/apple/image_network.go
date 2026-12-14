//go:build darwin

package apple

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// A local image file on a network volume (SMB, AFP, NFS) is read in one pass
// into CoreFoundation memory and decoded from there, still off Go's heap.
// ImageIO opening such a file from its path reads it piece by piece, a round
// trip to the server each, and macOS drops the file from its cache once ImageIO
// is done with it, so the app's next reader of the same file (a second view of
// it, an inspector reading its metadata) goes back to the server. Plain reads
// are large requests and leave the file in the cache for those readers. Files
// on local volumes keep ImageIO's own reads, which need not read all of a file.

// mntLocal is MNT_LOCAL in <sys/mount.h>: the volume is on local storage.
const mntLocal = 0x1000

// networkReadChunk is the size of each read of a network file, so a load
// cancelled partway stops within one chunk.
const networkReadChunk = 4 << 20

var (
	networkOnce             sync.Once
	cfDataCreateMutableNet  func(alloc uintptr, capacity int) uintptr
	cfDataSetLength         func(data uintptr, n int)
	cfDataGetMutableBytePtr func(data uintptr) unsafe.Pointer
)

// onNetworkVolume reports whether path's volume is not local storage. statfs
// answers from the kernel's mount table, without a round trip to the server.
func onNetworkVolume(path string) bool {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return false
	}
	return st.Flags&mntLocal == 0
}

// readNative reads lf's bytes into a new CFData the caller releases.
func readNative(ctx context.Context, lf imageload.LocalFile, progress imageload.Progress) (uintptr, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if lf.Size <= 0 {
		return 0, errors.New("apple: empty image data")
	}
	if limit := imageload.DownloadLimit(); lf.Size > limit {
		return 0, fmt.Errorf("%w (limit %d bytes)", imageload.ErrResponseTooLarge, limit)
	}
	networkOnce.Do(func() {
		purego.RegisterLibFunc(&cfDataCreateMutableNet, cfLib, "CFDataCreateMutable")
		purego.RegisterLibFunc(&cfDataSetLength, cfLib, "CFDataSetLength")
		purego.RegisterLibFunc(&cfDataGetMutableBytePtr, cfLib, "CFDataGetMutableBytePtr")
	})
	f, err := os.Open(lf.Path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	size := int(lf.Size)
	data := cfDataCreateMutableNet(0, size)
	if data == 0 {
		return 0, errors.New("apple: out of memory reading image file")
	}
	cfDataSetLength(data, size)
	ptr := cfDataGetMutableBytePtr(data)
	if ptr == nil {
		Release(data)
		return 0, errors.New("apple: out of memory reading image file")
	}
	buf := unsafe.Slice((*byte)(ptr), size)
	n := 0
	for n < size {
		if err := ctx.Err(); err != nil {
			Release(data)
			return 0, err
		}
		m, err := f.Read(buf[n:min(n+networkReadChunk, size)])
		n += m
		if m > 0 && progress != nil {
			progress(int64(n), lf.Size)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			Release(data)
			return 0, err
		}
	}
	if err := ctx.Err(); err != nil {
		Release(data)
		return 0, err
	}
	if n < size {
		cfDataSetLength(data, n) // the file shrank since it was resolved
	}
	if n == 0 {
		Release(data)
		return 0, errors.New("apple: empty image data")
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
