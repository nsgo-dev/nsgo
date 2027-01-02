package windows

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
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

func TestSelectClipboardPasteImagePreservesGIF(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	second := image.NewPaletted(first.Bounds(), palette)
	second.SetColorIndex(0, 0, 1)
	var animated, stillPNG bytes.Buffer
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&stillPNG, first); err != nil {
		t.Fatal(err)
	}
	stillBMP := []byte{'B', 'M', 1, 2, 3, 4}

	t.Run("prefers_GIF_format_over_PNG_and_DIB", func(t *testing.T) {
		formats := map[string][]byte{
			"GIF": animated.Bytes(),
			"PNG": stillPNG.Bytes(),
		}
		files := selectClipboardPasteImage(
			func(name string) []byte { return formats[name] },
			func() []byte { t.Fatal("readBMP must not run when GIF is present"); return nil },
		)
		if len(files) != 1 || files[0].MIME != "image/gif" || !bytes.Equal(files[0].Data, animated.Bytes()) {
			t.Fatalf("got %+v, want exact animated GIF", files)
		}
		decoded, err := gif.DecodeAll(bytes.NewReader(files[0].Data))
		if err != nil || len(decoded.Image) != 2 {
			t.Fatalf("decoded GIF frames = %d, err = %v, want 2", len(decoded.Image), err)
		}
	})

	t.Run("prefers_image_gif_MIME_format_over_PNG_and_DIB", func(t *testing.T) {
		formats := map[string][]byte{
			"image/gif": animated.Bytes(),
			"PNG":       stillPNG.Bytes(),
		}
		files := selectClipboardPasteImage(
			func(name string) []byte { return formats[name] },
			func() []byte { t.Fatal("readBMP must not run when image/gif is present"); return nil },
		)
		if len(files) != 1 || files[0].MIME != "image/gif" || !bytes.Equal(files[0].Data, animated.Bytes()) {
			t.Fatalf("got %+v, want exact animated GIF", files)
		}
	})

	t.Run("keeps_PNG_and_BMP_unchanged_without_GIF", func(t *testing.T) {
		files := selectClipboardPasteImage(
			func(name string) []byte {
				if name == "PNG" {
					return stillPNG.Bytes()
				}
				return nil
			},
			func() []byte { t.Fatal("readBMP must not run when PNG is present"); return nil },
		)
		if len(files) != 1 || files[0].MIME != "image/png" || !bytes.Equal(files[0].Data, stillPNG.Bytes()) {
			t.Fatalf("PNG got %+v, want image/png", files)
		}

		bmpFiles := selectClipboardPasteImage(
			func(string) []byte { return nil },
			func() []byte { return stillBMP },
		)
		if len(bmpFiles) != 1 || bmpFiles[0].MIME != "image/bmp" || !bytes.Equal(bmpFiles[0].Data, stillBMP) {
			t.Fatalf("BMP got %+v, want image/bmp", bmpFiles)
		}

		if empty := selectClipboardPasteImage(func(string) []byte { return nil }, func() []byte { return nil }); len(empty) != 0 {
			t.Fatalf("empty got %+v, want nil", empty)
		}
	})
}
