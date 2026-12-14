//go:build linux && !android

package linux

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var (
	fontGeneration atomic.Uint64
	fontconfig     struct {
		once    sync.Once
		err     error
		addFile func(config uintptr, file *byte) int32
	}
	// Pango's: the default font map the main thread draws with, and what
	// tells it fontconfig's fonts changed.
	pangoCairoFontMapGetDefault func() uintptr
	pangoFcFontMapConfigChanged func(fontMap uintptr)
)

// loadFontconfig loads fontconfig's application fonts.
func loadFontconfig() error {
	fontconfig.once.Do(func() {
		lib, err := purego.Dlopen("libfontconfig.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			fontconfig.err = err
			return
		}
		purego.RegisterLibFunc(&fontconfig.addFile, lib, "FcConfigAppFontAddFile")
	})
	return fontconfig.err
}

// registerFonts adds the app's font files, paths under its resources, to
// fontconfig's application fonts, which Pango finds by their families.
// It runs before GTK and the text engine make their font maps.
func registerFonts(paths []string) {
	if len(paths) == 0 {
		return
	}
	if err := loadFontconfig(); err != nil {
		logging.Errorf("nsgo: fonts: %v", err)
		return
	}
	addFile := fontconfig.addFile
	addAll := func() {
		for _, p := range paths {
			file := filepath.Join(imageload.ResourceRoot, filepath.FromSlash(p))
			if raw, err := os.ReadFile(file); err == nil && driver.IsWOFF1(raw) {
				cached, err := writeFontCacheFile(raw)
				if err != nil {
					logging.Errorf("nsgo: font %s: %v", p, err)
					continue
				}
				file = cached
			}
			if addFile(0, cstr(file)) == 0 {
				logging.Errorf("nsgo: font %s: fontconfig cannot read %s", p, file)
			}
		}
	}
	if onGtkThread() {
		addAll()
		return
	}
	headlessPangoMu.Lock()
	addAll()
	headlessPangoMu.Unlock()
}

// writeFontCacheFile validates and normalizes font bytes (decoding WOFF 1.0 to
// SFNT) and writes them to a content-addressed file in the user's cache
// directory so fontconfig can load them by path without touching C libraries.
func writeFontCacheFile(data []byte) (string, error) {
	sfnt, err := driver.NormalizeFontData(data)
	if err != nil {
		return "", err
	}
	if err := loadFontconfig(); err != nil {
		return "", err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	return writeFontCacheFileIn(filepath.Join(cache, "nsgo", "fonts"), sfnt)
}

// registerFontFileLocked adds file to fontconfig's application fonts and
// advances fontGeneration. Callers must be on the GTK main thread (windowed)
// or hold headlessPangoMu (windowless).
func registerFontFileLocked(file string) error {
	if fontconfig.addFile(0, cstr(file)) == 0 {
		return errors.New("fontconfig cannot read it")
	}
	fontGeneration.Add(1)
	return nil
}

// RegisterFont registers font data with fontconfig for the process (windowless).
func RegisterFont(data []byte) error {
	file, err := writeFontCacheFile(data)
	if err != nil {
		return err
	}
	headlessPangoMu.Lock()
	defer headlessPangoMu.Unlock()
	return registerFontFileLocked(file)
}

// RegisterFont implements driver.FontRegistrar: fontconfig takes a file, so the
// font is written to the user's cache on the caller's goroutine first; then
// fontconfig registration, Pango context invalidation and font map notification
// run atomically on the GTK main thread (or under headlessPangoMu when windowless).
func (w *window) RegisterFont(data []byte) error {
	file, err := writeFontCacheFile(data)
	if err != nil {
		return err
	}
	var regErr error
	if !w.runPangoOp(textOpRegisterFont, func() {
		regErr = registerFontFileLocked(file)
		if regErr != nil {
			return
		}
		w.releaseTextContextsLocked()
		if w.windowed {
			windowHandles.Range(func(_, v any) bool {
				if other := v.(*window); other != w && !other.closing.Load() {
					other.releaseTextContextsLocked()
				}
				return true
			})
		}
		if pangoFcFontMapConfigChanged != nil {
			pangoFcFontMapConfigChanged(pangoCairoFontMapGetDefault())
			clearMainFonts()
		}
	}) {
		return errors.New("linux: window closed")
	}
	return regErr
}
