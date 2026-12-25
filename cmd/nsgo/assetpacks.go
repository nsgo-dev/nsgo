package main

import (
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
	return p.copyAssetPacks(func(pack string) string { return filepath.Join(stageDir, pack) })
}

// copyAssetPacks copies each pack's checked files below the directory dir names for the pack.
func (p *project) copyAssetPacks(dir func(pack string) string) ([]apk.AssetPack, error) {
	var packs []apk.AssetPack
	for _, cfg := range p.Mobile.AssetPacks {
		pack := apk.AssetPack{Name: cfg.Name, Delivery: cfg.Delivery}
		root := dir(pack.Name)
		err := p.walkResourceDir(cfg.Dir, false, nil, func(rel, name string, file *os.File, info fs.FileInfo, allowed bool) error {
			out := filepath.Join(root, filepath.FromSlash(rel))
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
	// Stream large assets rather than loading them into memory, scanning
	// each chunk with the bytes matcher, whose literal prefix search is
	// far faster than MatchReader's rune-by-rune scan. The tail of the
	// previous chunk is kept so a header split across chunks still matches.
	buf := make([]byte, packScanOverlap+packScanChunk)
	kept := 0
	for {
		n, readErr := io.ReadFull(file, buf[kept:])
		if n > 0 {
			if _, err := dst.Write(buf[kept : kept+n]); err != nil {
				return err
			}
			if privateKeyHeader.Match(buf[:kept+n]) {
				return credentialResourceError(name, "contains a PEM private-key header")
			}
			total := kept + n
			kept = min(total, packScanOverlap)
			copy(buf, buf[total-kept:total])
		}
		if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

// packScanOverlap is longer than any PEM private-key header, such as
// "-----BEGIN ENCRYPTED PRIVATE KEY-----", so one never straddles two scans.
const (
	packScanChunk   = 1 << 20
	packScanOverlap = 1 << 10
)

func (p *project) inAssetPack(path string) bool {
	for _, pack := range p.Mobile.AssetPacks {
		if path == pack.Dir || strings.HasPrefix(path, pack.Dir+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// gradleAssetPacks is the directory beside an embedded app's AAR that holds a Gradle asset-pack module for each of its packs.
const gradleAssetPacks = "asset-packs"

// writeGradleAssetPacks writes dir/asset-packs/<pack>, a Gradle asset-pack module of each pack, for a host app's build to list in its assetPacks, as the AAR cannot carry them. The files sit where the App Bundle puts them (apk.AssetPack), so the runtime reads them alike.
func (p *project) writeGradleAssetPacks(dir string) error {
	root := filepath.Join(dir, gradleAssetPacks)
	if err := os.RemoveAll(root); err != nil {
		return err
	}
	if len(p.Mobile.AssetPacks) == 0 {
		return nil
	}
	assets := func(pack string) string {
		return filepath.Join(root, pack, "src", "main", "assets", "nsgo_asset_packs", pack)
	}
	packs, err := p.copyAssetPacks(assets)
	if err != nil {
		return err
	}
	for _, pack := range packs {
		if err := os.WriteFile(filepath.Join(assets(pack.Name), "_nsgo_pack"), []byte(pack.Delivery), 0o644); err != nil {
			return err
		}
		gradle := fmt.Sprintf("plugins {\n    id 'com.android.asset-pack'\n}\n\nassetPack {\n    packName = %q\n    dynamicDelivery {\n        deliveryType = %q\n    }\n}\n", pack.Name, pack.Delivery)
		if err := os.WriteFile(filepath.Join(root, pack.Name, "build.gradle"), []byte(gradle), 0o644); err != nil {
			return err
		}
	}
	return nil
}
