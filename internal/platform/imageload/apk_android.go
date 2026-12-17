//go:build android

package imageload

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// apk is the APK the app runs from, opened on first use.
var apk struct {
	sync.Once
	r   *ZipIndex
	err error
}

// readAPKAsset reads path from the assets of the APK the app runs from,
// where packaging puts its resources.
func readAPKAsset(path string) ([]byte, error) {
	f, err := openAPKAsset(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// PeekAPKAsset reads up to len(buf) leading bytes of path in the APK's
// assets into buf, for sniffing an asset whose whole the Java runtime
// reads itself.
func PeekAPKAsset(path string, buf []byte) ([]byte, error) {
	f, err := openAPKAsset(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	return buf[:n], nil
}

// openAPKAsset opens path in the assets of the APK the app runs from.
func openAPKAsset(path string) (io.ReadCloser, error) {
	if !driver.ValidAssetPath(path) {
		return nil, fmt.Errorf("imageload: invalid asset path %q", path)
	}
	apk.Do(func() {
		// The runtime starts the app from the extracted native libraries,
		// lib/<abi> beside the installed base.apk.
		exe, err := os.Executable()
		if err != nil {
			apk.err = err
			return
		}
		apk.r, apk.err = OpenZipIndex(filepath.Join(filepath.Dir(exe), "..", "..", "base.apk"))
	})
	r, err := apk.r, apk.err
	if err != nil {
		return nil, err
	}
	return r.Open("assets/" + path)
}
