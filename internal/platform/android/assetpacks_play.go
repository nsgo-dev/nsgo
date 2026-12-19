package android

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// Play delivers a fast-follow pack after install into the app's storage, where only its Asset Delivery SDK knows the directory: an embedding Gradle host supplies the SDK, and the runtime's hook (AssetPacks.java) reports the directories in msgAssetPacks. The pack keeps the AAB's layout below it (cmd/nsgo/apk/assetpacks.go).
type playAssetPacks struct {
	mu sync.Mutex
	// dirs are the assets directories of the downloaded packs, by name, as the runtime last listed them.
	dirs map[string]string
	// fetch asks the runtime to fetch a pack, or is nil while none negotiated featAssetPacks; asked are the packs it was asked for, once each until a report lists the pack or names it as one whose download Play failed or canceled, so only a fetch that ended without the pack is asked for again.
	fetch func(name string)
	asked map[string]bool
}

var playPacks playAssetPacks

// report replaces the downloaded packs with a msgAssetPacks payload, a count, then each pack's name and assets directory, then the name of the pack whose download ended without it, or an empty string; that pack, and the packs listed, may be asked for again once they are missing.
func (p *playAssetPacks) report(payload []byte) {
	r := reader{buf: payload}
	n := int(r.u32())
	dirs := make(map[string]string, min(n, 64))
	for range n {
		name, dir := r.str(), r.str()
		if name != "" && filepath.IsAbs(dir) {
			dirs[name] = dir
		}
	}
	ended := r.str()
	p.mu.Lock()
	p.dirs = dirs
	delete(p.asked, ended)
	for name := range dirs {
		delete(p.asked, name)
	}
	p.mu.Unlock()
}

// connect sets how a pack that is not ready is fetched, or with nil forgets it.
func (p *playAssetPacks) connect(fetch func(name string)) {
	p.mu.Lock()
	p.fetch = fetch
	p.mu.Unlock()
}

// open opens a file of a downloaded pack, or answers fs.ErrNotExist; a name that is neither a directory listed nor downloaded yet asks Play to fetch the pack, once until that fetch ends.
func (p *playAssetPacks) open(name, path string) (io.ReadCloser, error) {
	p.mu.Lock()
	dir, ok := p.dirs[name]
	var fetch func(string)
	if !ok && p.fetch != nil && !p.asked[name] {
		if p.asked == nil {
			p.asked = map[string]bool{}
		}
		p.asked[name] = true
		fetch = p.fetch
	}
	p.mu.Unlock()
	if fetch != nil {
		fetch(name)
	}
	if !ok {
		return nil, fs.ErrNotExist
	}
	f, err := os.Open(filepath.Join(dir, "nsgo_asset_packs", name, filepath.FromSlash(path)))
	if err != nil {
		return nil, err
	}
	if info, err := f.Stat(); err != nil || info.IsDir() {
		f.Close()
		if err == nil {
			err = fs.ErrNotExist
		}
		return nil, err
	}
	return f, nil
}

// Operations of extAssetPacks.
const (
	assetPacksWatch = 0 // report the downloaded packs now and whenever one completes
	assetPacksFetch = 1 // a pack's name follows
)
