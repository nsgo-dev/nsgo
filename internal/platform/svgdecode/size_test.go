package svgdecode

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestImageSizeHeaders(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 17, 29))

	var pngBuf, jpgBuf, gifBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&jpgBuf, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&gifBuf, img, nil); err != nil {
		t.Fatal(err)
	}

	makeVP8X := func(width, height uint32) []byte {
		b := make([]byte, 30)
		copy(b[0:4], "RIFF")
		binary.LittleEndian.PutUint32(b[4:8], 22)
		copy(b[8:12], "WEBP")
		copy(b[12:16], "VP8X")
		binary.LittleEndian.PutUint32(b[16:20], 10)
		w, h := width-1, height-1
		b[24], b[25], b[26] = byte(w), byte(w>>8), byte(w>>16)
		b[27], b[28], b[29] = byte(h), byte(h>>8), byte(h>>16)
		return b
	}

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32"></svg>`)

	cases := []struct {
		name string
		data []byte
		want driver.Size
	}{
		{"png", pngBuf.Bytes(), driver.Size{Width: 17, Height: 29}},
		{"jpeg", jpgBuf.Bytes(), driver.Size{Width: 17, Height: 29}},
		{"gif", gifBuf.Bytes(), driver.Size{Width: 17, Height: 29}},
		{"webp_vp8x", makeVP8X(320, 240), driver.Size{Width: 320, Height: 240}},
		{"webp_vp8x_512", makeVP8X(512, 512), driver.Size{Width: 512, Height: 512}},
		{"webp_vp8x_1024x512", makeVP8X(1024, 512), driver.Size{Width: 1024, Height: 512}},
		{"webp_vp8x_2048x1024", makeVP8X(2048, 1024), driver.Size{Width: 2048, Height: 1024}},
		{"webp_vp8x_65536", makeVP8X(65536, 65536), driver.Size{Width: 65536, Height: 65536}},
		{"svg", svg, driver.Size{Width: 48, Height: 32}},
	}
	for _, tc := range cases {
		got, err := ImageSize(tc.data)
		if err != nil {
			t.Errorf("%s: ImageSize error: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: ImageSize = %v, want %v", tc.name, got, tc.want)
		}
	}
	if _, err := ImageSize([]byte("not an image")); err == nil {
		t.Error("expected error for invalid data")
	}
}
