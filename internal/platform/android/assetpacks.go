//go:build android || nsgoandroidhost

package android

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

type androidAssetPacks struct{}

func (androidAssetPacks) AssetPackReady(ctx context.Context, name string) (bool, error) {
	return androidAssetPackReady(ctx, name)
}

func (androidAssetPacks) OpenAssetPackFile(name, path string) (io.ReadCloser, error) {
	return openAndroidAssetPackFile(name, path)
}

func init() {
	driver.AssetPackHost = androidAssetPacks{}
}

func androidAssetPackReady(ctx context.Context, name string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	f, err := openAndroidAssetPackFile(name, "_nsgo_pack")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, f.Close()
}

// openAndroidAssetPackFile opens a file of an install-time pack, from the split APKs installed beside base.apk, or of a fast-follow pack Play downloaded (playPacks).
func openAndroidAssetPackFile(name, path string) (io.ReadCloser, error) {
	f, err := openSplitAssetPackFile(name, path)
	if !errors.Is(err, fs.ErrNotExist) {
		return f, err
	}
	return playPacks.open(name, path)
}

// watchAssetPacks asks a runtime that negotiated featAssetPacks to report the packs Play downloaded, and lets packs not yet ready ask it to fetch them.
func (s *surface) watchAssetPacks() {
	if s.protocolFeatures.Load()&featAssetPacks == 0 {
		return
	}
	if s.sendExtended(extAssetPacks, func(w *writer) { w.byte(assetPacksWatch) }) != nil {
		return
	}
	playPacks.connect(func(name string) {
		_ = s.sendExtended(extAssetPacks, func(w *writer) {
			w.byte(assetPacksFetch)
			w.str(name)
		})
	})
}

// Installed split APKs sit beside base.apk in the package directory.
func openSplitAssetPackFile(name, path string) (io.ReadCloser, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(filepath.Dir(exe), "..", "..")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".apk") {
			continue
		}
		file, err := imageload.OpenZipEntry(filepath.Join(dir, entry.Name()), "assets/nsgo_asset_packs/"+name+"/"+path)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return nil, fs.ErrNotExist
}
