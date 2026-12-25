package core

import (
	"errors"
	"fmt"
	"io/fs"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ErrAssetNotFound means the app does not ship a file at the requested asset URL.
var ErrAssetNotFound = errors.New("core: bundled asset not found")

// ErrAssetsUnavailable means the app's host cannot read bundled asset files.
var ErrAssetsUnavailable = errors.New("core: bundled assets unavailable")

// ReadAssetOptions configures Scope.ReadAssetWith.
type ReadAssetOptions struct {
	// OnProgress receives bytes loaded and the total, 0 when unknown.
	// It runs on the engine's goroutine, unless the owner that asked was
	// disposed or ran again.
	OnProgress func(loaded, total int64)
}

// ReadAsset reads the bytes of a file in the app's resources, named by an
// asset: URL such as asset:maps/level.bin. It calls done later on the
// engine's goroutine, unless the owner that asked was disposed or ran
// again. A missing file returns ErrAssetNotFound, which errors.Is matches.
func (cx *Scope) ReadAsset(uri string, done func(data []byte, err error)) {
	cx.ReadAssetWith(uri, ReadAssetOptions{}, done)
}

// ReadAssetWith reads the bytes of a file in the app's resources, named by an
// asset: URL such as asset:maps/level.bin, reporting byte progress through
// opts.OnProgress as data arrives. Both opts.OnProgress and done run on the
// engine's goroutine, unless the owner that asked was disposed or ran again.
// On success, opts.OnProgress runs at least once at completion before done.
// A missing file returns ErrAssetNotFound, which errors.Is matches.
func (cx *Scope) ReadAssetWith(uri string, opts ReadAssetOptions, done func(data []byte, err error)) {
	if done == nil && opts.OnProgress == nil {
		return
	}
	owner := cx.current()
	ctx := owner.context()
	finish := func(data []byte, err error) {
		if done == nil {
			return
		}
		owner.Post(func() {
			if ctx.Err() == nil {
				done(data, err)
			}
		})
	}
	path, err := assetPath(uri)
	readProgress := owner.rt.readAssetProgress
	read := owner.rt.readAsset
	if err == nil && readProgress == nil && read == nil {
		err = ErrAssetsUnavailable
	}
	if err != nil {
		finish(nil, err)
		return
	}
	var (
		mu         sync.Mutex
		lastLoaded int64 = -1
		lastTotal  int64 = -1
		finished   bool
	)
	var report func(loaded, total int64)
	if opts.OnProgress != nil {
		onProgress := opts.OnProgress
		report = func(loaded, total int64) {
			if ctx.Err() != nil {
				return
			}
			if loaded < 0 {
				loaded = 0
			}
			if total < 0 {
				total = 0
			}
			mu.Lock()
			if finished {
				mu.Unlock()
				return
			}
			lastLoaded, lastTotal = loaded, total
			mu.Unlock()
			owner.Post(func() {
				if ctx.Err() == nil {
					onProgress(loaded, total)
				}
			})
		}
	}
	go func() {
		var (
			data []byte
			err  error
		)
		if readProgress != nil {
			data, err = readProgress(ctx, path, report)
		} else {
			data, err = read(ctx, path)
		}
		if errors.Is(err, fs.ErrNotExist) {
			err = fmt.Errorf("%w: %s", ErrAssetNotFound, uri)
		}
		mu.Lock()
		needFinal := err == nil && report != nil && (lastLoaded != int64(len(data)) || lastTotal != int64(len(data)))
		finished = true
		mu.Unlock()
		if ctx.Err() != nil {
			return
		}
		if needFinal {
			n := int64(len(data))
			onProgress := opts.OnProgress
			owner.Post(func() {
				if ctx.Err() == nil {
					onProgress(n, n)
				}
			})
		}
		finish(data, err)
	}()
}

// assetPath returns a slash-separated path within the app's resources.
// An asset URL's query and fragment are independent of the file name.
func assetPath(uri string) (string, error) {
	name, err := driver.ParseAssetURI(uri)
	if err != nil {
		return "", fmt.Errorf("core: invalid asset URL %q", uri)
	}
	return name, nil
}
