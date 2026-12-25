package windows

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSelectPasteFiles(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(file, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "unavailable.png")
	sampleImage := []driver.PastedFile{{MIME: "image/png", Data: []byte("img")}}

	t.Run("prefers_readable_files_without_reading_image", func(t *testing.T) {
		paths, img := selectPasteFiles([]string{file, dir}, func() []driver.PastedFile {
			t.Fatal("readable files and directories must not read the clipboard image")
			return nil
		})
		if !slices.Equal(paths, []string{file, dir}) || len(img) != 0 {
			t.Fatalf("got (%v, %v), want ([%s %s], nil)", paths, img, file, dir)
		}
	})

	t.Run("drops_unreadable_paths_when_image_is_available_and_reads_once", func(t *testing.T) {
		missing2 := filepath.Join(dir, "unavailable2.png")
		calls := 0
		paths, img := selectPasteFiles([]string{missing, file, missing2, dir}, func() []driver.PastedFile {
			calls++
			return sampleImage
		})
		if calls != 1 {
			t.Fatalf("readImage called %d times, want 1", calls)
		}
		if !slices.Equal(paths, []string{file, dir}) || len(img) != 1 || string(img[0].Data) != "img" {
			t.Fatalf("got (%v, %v), want ([%s %s], sampleImage)", paths, img, file, dir)
		}
	})

	t.Run("keeps_unreadable_paths_when_no_image_is_available", func(t *testing.T) {
		orig := []string{missing, file, dir}
		calls := 0
		paths, img := selectPasteFiles(orig, func() []driver.PastedFile {
			calls++
			return nil
		})
		if calls != 1 {
			t.Fatalf("readImage called %d times, want 1", calls)
		}
		if !slices.Equal(paths, orig) || len(img) != 0 {
			t.Fatalf("got (%v, %v), want (%v, nil)", paths, img, orig)
		}
	})

	t.Run("keeps_image_without_file_paths", func(t *testing.T) {
		paths, img := selectPasteFiles(nil, func() []driver.PastedFile { return sampleImage })
		if len(paths) != 0 || len(img) != 1 || string(img[0].Data) != "img" {
			t.Fatalf("got (%v, %v), want (nil, sampleImage)", paths, img)
		}
	})
}
