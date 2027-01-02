package ios

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestShouldPasteSelf(t *testing.T) {
	for _, c := range []struct {
		name string
		cfg  driver.InputConfig
		want bool
	}{
		{
			name: "multiline default without maxLength delegates to UIKit",
			cfg:  driver.InputConfig{Multiline: true},
			want: false,
		},
		{
			name: "multiline with maxLength pastes itself",
			cfg:  driver.InputConfig{Multiline: true, MaxLength: 10},
			want: true,
		},
		{
			name: "multiline submit without maxLength pastes itself",
			cfg:  driver.InputConfig{Multiline: true, SubmitBehavior: driver.SubmitBehaviorSubmit},
			want: true,
		},
		{
			name: "single-line without maxLength pastes itself",
			cfg:  driver.InputConfig{Multiline: false},
			want: true,
		},
		{
			name: "single-line with maxLength pastes itself",
			cfg:  driver.InputConfig{Multiline: false, MaxLength: 10},
			want: true,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := shouldPasteSelf(c.cfg); got != c.want {
				t.Errorf("shouldPasteSelf(%+v) = %v, want %v", c.cfg, got, c.want)
			}
		})
	}
}

func TestPreparePasteText(t *testing.T) {
	for _, c := range []struct {
		name      string
		text      string
		multiline bool
		current   string
		sel       driver.TextRange
		maxLength int
		clip      func(string, int) string
		wantOut   string
		wantRepl  int
		wantOK    bool
	}{
		{
			name:      "clips past maxLength at end",
			text:      "ABCDEFGHIJ",
			current:   "12345",
			sel:       driver.TextRange{Start: 5, End: 5},
			maxLength: 10,
			wantOut:   "ABCDE",
			wantRepl:  0,
			wantOK:    true,
		},
		{
			name:      "refuses paste when full",
			text:      "KLM",
			current:   "12345ABCDE",
			sel:       driver.TextRange{Start: 10, End: 10},
			maxLength: 10,
			wantOut:   "",
			wantRepl:  0,
			wantOK:    false,
		},
		{
			name:      "replaces selection adding room",
			text:      "ABCDEFGHIJ",
			current:   "12345678",
			sel:       driver.TextRange{Start: 2, End: 6},
			maxLength: 10,
			wantOut:   "ABCDEF",
			wantRepl:  4,
			wantOK:    true,
		},
		{
			name:      "keeps emoji surrogate pair whole",
			text:      "ABCDEFGHI😀KLM",
			current:   "",
			sel:       driver.TextRange{},
			maxLength: 10,
			wantOut:   "ABCDEFGHI",
			wantRepl:  0,
			wantOK:    true,
		},
		{
			name:      "emoji alone does not fit in one UTF-16 unit",
			text:      "😀KLM",
			current:   "123456789",
			sel:       driver.TextRange{Start: 9, End: 9},
			maxLength: 10,
			wantOut:   "",
			wantRepl:  0,
			wantOK:    false,
		},
		{
			name:      "single-line normalizes CRLF before clipping",
			text:      "AB\r\nCD\nEFG",
			multiline: false,
			current:   "12345",
			sel:       driver.TextRange{Start: 5, End: 5},
			maxLength: 10,
			wantOut:   "AB CD",
			wantRepl:  0,
			wantOK:    true,
		},
		{
			name:      "multiline preserves newlines when clipping",
			text:      "AB\nCD\nEFG",
			multiline: true,
			current:   "12345",
			sel:       driver.TextRange{Start: 5, End: 5},
			maxLength: 10,
			wantOut:   "AB\nCD",
			wantRepl:  0,
			wantOK:    true,
		},
		{
			name:      "existing text past maxLength leaves zero room",
			text:      "XYZ",
			current:   "123456789012345",
			sel:       driver.TextRange{Start: 0, End: 2},
			maxLength: 10,
			wantOut:   "",
			wantRepl:  2,
			wantOK:    false,
		},
		{
			name:      "custom composed sequence clipper returning empty refuses",
			text:      "e\u0301x",
			current:   "123456789",
			sel:       driver.TextRange{Start: 9, End: 9},
			maxLength: 10,
			clip:      func(string, int) string { return "" },
			wantOut:   "",
			wantRepl:  0,
			wantOK:    false,
		},
		{
			name:      "empty paste returns false",
			text:      "",
			current:   "123",
			sel:       driver.TextRange{Start: 3, End: 3},
			maxLength: 10,
			wantOut:   "",
			wantRepl:  0,
			wantOK:    false,
		},
		{
			name:      "no maxLength keeps normalized single-line text",
			text:      "hello\nworld",
			multiline: false,
			current:   "a",
			sel:       driver.TextRange{Start: 1, End: 1},
			maxLength: 0,
			wantOut:   "hello world",
			wantRepl:  0,
			wantOK:    true,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			gotOut, gotRepl, gotOK := preparePasteText(c.text, c.multiline, c.current, c.sel, c.maxLength, c.clip)
			if gotOut != c.wantOut || gotRepl != c.wantRepl || gotOK != c.wantOK {
				t.Errorf("preparePasteText() = (%q, %d, %v), want (%q, %d, %v)",
					gotOut, gotRepl, gotOK, c.wantOut, c.wantRepl, c.wantOK)
			}
		})
	}
}

func TestReadPasteImagePreservesGIF(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	second := image.NewPaletted(first.Bounds(), palette)
	second.SetColorIndex(0, 0, 1)
	var animated, stillPNG, stillJPEG bytes.Buffer
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&stillPNG, first); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&stillJPEG, first, nil); err != nil {
		t.Fatal(err)
	}

	t.Run("prefers GIF over PNG and JPEG", func(t *testing.T) {
		types := map[string][]byte{
			"com.compuserve.gif": animated.Bytes(),
			"public.png":         stillPNG.Bytes(),
			"public.jpeg":        stillJPEG.Bytes(),
		}
		got, ok := readPasteImage(
			func(uti string) []byte { return types[uti] },
			func([]byte) ([]byte, error) { t.Fatal("toPNG must not run when GIF is present"); return nil, nil },
			func() []byte { t.Fatal("fallbackPNG must not run when GIF is present"); return nil },
		)
		if !ok || got.MIME != "image/gif" || !bytes.Equal(got.Data, animated.Bytes()) {
			t.Fatalf("got (%+v, %v), want image/gif with exact animated bytes", got, ok)
		}
		decoded, err := gif.DecodeAll(bytes.NewReader(got.Data))
		if err != nil || len(decoded.Image) != 2 {
			t.Fatalf("decoded GIF frames = %d, err = %v, want 2 frames", len(decoded.Image), err)
		}
	})

	t.Run("reads GIF alone", func(t *testing.T) {
		got, ok := readPasteImage(
			func(uti string) []byte {
				if uti == "com.compuserve.gif" {
					return animated.Bytes()
				}
				return nil
			},
			nil,
			nil,
		)
		if !ok || got.MIME != "image/gif" || !bytes.Equal(got.Data, animated.Bytes()) {
			t.Fatalf("got (%+v, %v), want image/gif", got, ok)
		}
	})

	t.Run("keeps PNG and JPEG unchanged without GIF", func(t *testing.T) {
		gotPNG, ok := readPasteImage(
			func(uti string) []byte {
				if uti == "public.png" {
					return stillPNG.Bytes()
				}
				return nil
			},
			nil,
			nil,
		)
		if !ok || gotPNG.MIME != "image/png" || !bytes.Equal(gotPNG.Data, stillPNG.Bytes()) {
			t.Fatalf("PNG got (%+v, %v), want image/png", gotPNG, ok)
		}
		gotJPEG, ok := readPasteImage(
			func(uti string) []byte {
				if uti == "public.jpeg" {
					return stillJPEG.Bytes()
				}
				return nil
			},
			nil,
			nil,
		)
		if !ok || gotJPEG.MIME != "image/jpeg" || !bytes.Equal(gotJPEG.Data, stillJPEG.Bytes()) {
			t.Fatalf("JPEG got (%+v, %v), want image/jpeg", gotJPEG, ok)
		}
	})

	t.Run("converts HEIC/TIFF and falls back to UIImage PNG", func(t *testing.T) {
		gotHEIC, ok := readPasteImage(
			func(uti string) []byte {
				if uti == "public.heic" {
					return []byte("heic-raw")
				}
				return nil
			},
			func(b []byte) ([]byte, error) {
				if string(b) != "heic-raw" {
					t.Fatalf("unexpected toPNG input %q", b)
				}
				return stillPNG.Bytes(), nil
			},
			func() []byte { t.Fatal("fallbackPNG must not run when HEIC converts"); return nil },
		)
		if !ok || gotHEIC.MIME != "image/png" || !bytes.Equal(gotHEIC.Data, stillPNG.Bytes()) {
			t.Fatalf("HEIC got (%+v, %v), want converted image/png", gotHEIC, ok)
		}

		gotFallback, ok := readPasteImage(
			func(string) []byte { return nil },
			nil,
			func() []byte { return stillPNG.Bytes() },
		)
		if !ok || gotFallback.MIME != "image/png" || !bytes.Equal(gotFallback.Data, stillPNG.Bytes()) {
			t.Fatalf("fallback got (%+v, %v), want image/png", gotFallback, ok)
		}

		if _, ok := readPasteImage(func(string) []byte { return nil }, nil, func() []byte { return nil }); ok {
			t.Fatal("empty pasteboard unexpectedly produced an image")
		}
	})
}
