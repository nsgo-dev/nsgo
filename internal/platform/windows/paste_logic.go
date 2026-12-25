package windows

import (
	"os"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// selectPasteFiles resolves clipboard file paths and an optional fallback
// inline image for EventPaste. When paths is empty, readImage is called
// directly. When both file paths and a clipboard image format exist, readable
// regular files and non-file paths (such as directories) stay as paths without
// reading the duplicate inline bitmap; an unreadable file path reads the
// clipboard image at most once and is dropped only when that image is
// available.
func selectPasteFiles(paths []string, readImage func() []driver.PastedFile) ([]string, []driver.PastedFile) {
	if len(paths) == 0 {
		return nil, readImage()
	}
	var (
		image     []driver.PastedFile
		imageRead bool
	)
	loadImage := func() []driver.PastedFile {
		if !imageRead {
			imageRead = true
			image = readImage()
		}
		return image
	}
	kept := make([]string, 0, len(paths))
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && !info.Mode().IsRegular() {
			kept = append(kept, path)
			continue
		}
		if f, err := os.Open(path); err == nil {
			_ = f.Close()
			kept = append(kept, path)
			continue
		}
		if len(loadImage()) == 0 {
			kept = append(kept, path)
		}
	}
	return kept, image
}
