package main

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
)

// storeAssetPacks stages the checked bytes in a private directory before
// the Android signer or Apple's packager can open them by path.
func (p *project) storeAssetPacks(stageDir string) ([]apk.AssetPack, error) {
	var packs []apk.AssetPack
	for _, cfg := range p.Mobile.AssetPacks {
		pack := apk.AssetPack{Name: cfg.Name, Delivery: cfg.Delivery}
		err := p.walkResourceDir(cfg.Dir, false, nil, func(rel, name string, file *os.File, info fs.FileInfo, allowed bool) error {
			out := filepath.Join(stageDir, pack.Name, filepath.FromSlash(rel))
			if err := copyPackResource(out, name, file, resourceMode(info), allowed); err != nil {
				return err
			}
			pack.Files = append(pack.Files, apk.AssetPackFile{Name: rel, Source: out})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("asset pack %s: %w", cfg.Name, err)
		}
		if len(pack.Files) == 0 {
			return nil, fmt.Errorf("asset pack %s has no files", cfg.Name)
		}
		packs = append(packs, pack)
	}
	return packs, nil
}

func copyPackResource(out, name string, file *os.File, mode fs.FileMode, allowed bool) (err error) {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	dst, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := dst.Close(); err == nil {
			err = closeErr
		}
	}()
	if allowed {
		_, err = io.Copy(dst, file)
		return err
	}
	// Stream large assets rather than loading them into memory. The regexp
	// API reports only matches, so keep I/O errors from the staging copy.
	r := &packResourceReader{Reader: io.TeeReader(file, dst)}
	if privateKeyHeader.MatchReader(bufio.NewReaderSize(r, 32<<10)) {
		return credentialResourceError(name, "contains a PEM private-key header")
	}
	return r.err
}

type packResourceReader struct {
	io.Reader
	err error
}

func (r *packResourceReader) Read(b []byte) (int, error) {
	n, err := r.Reader.Read(b)
	if err != nil && err != io.EOF {
		r.err = err
	}
	return n, err
}

func (p *project) inAssetPack(path string) bool {
	for _, pack := range p.Mobile.AssetPacks {
		if path == pack.Dir || strings.HasPrefix(path, pack.Dir+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
