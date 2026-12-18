package imageload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
)

// A local image file on a network volume (an SMB, NFS or AFP share, a UNC
// path) is read in one pass into the backend's native memory and decoded
// from there, still off Go's heap. A native decoder opening such a file from
// its path (ImageIO's URL source, glycin's GFile, WIC's
// CreateDecoderFromFilename) reads it piece by piece, a round trip to the
// server each, and the file may not stay in the system's cache for the app's
// next reader of it. Plain large reads cost few round trips and leave it
// cached. Files on local volumes keep the decoders' own reads, which need
// not read all of a file.

// networkReadChunk is the size of each read of a network file, so a load
// cancelled partway stops within one chunk.
const networkReadChunk = 4 << 20

// OnNetworkVolume reports whether path's file lives on a network volume, as
// the kernel's mount table says, without a round trip to the server. It is
// false where it cannot tell.
func OnNetworkVolume(path string) bool {
	return onNetworkVolume(path)
}

// ReadNative reads lf in one pass into memory alloc returns, of lf.Size
// bytes, in large reads that stop within one when ctx is cancelled, and
// returns how many bytes it read: fewer than lf.Size when the file shrank
// since it was resolved. alloc returns nil when it cannot allocate. The
// caller frees what alloc returned, on error too.
func ReadNative(ctx context.Context, lf LocalFile, alloc func(n int) []byte, progress Progress) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if lf.Size <= 0 {
		return 0, errors.New("imageload: empty image data")
	}
	if limit := DownloadLimit(); lf.Size > limit {
		return 0, fmt.Errorf("%w (limit %d bytes)", ErrResponseTooLarge, limit)
	}
	f, err := os.Open(lf.Path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	size := int(lf.Size)
	buf := alloc(size)
	if len(buf) < size {
		return 0, errors.New("imageload: out of memory reading image file")
	}
	n := 0
	for n < size {
		if err := ctx.Err(); err != nil {
			return n, err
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
			return n, err
		}
	}
	if err := ctx.Err(); err != nil {
		return n, err
	}
	if n == 0 {
		return 0, errors.New("imageload: empty image data")
	}
	return n, nil
}
