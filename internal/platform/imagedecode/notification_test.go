//go:build !nsgo_noimagedecode

package imagedecode

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestNotificationRGBAUnpremultipliesAndScales(t *testing.T) {
	// Premultiplied 50% alpha red pixel: R=128, G=0, B=0, A=128 -> straight R≈255, A=128.
	pix := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := range 2 {
		for x := range 4 {
			pix.SetRGBA(x, y, color.RGBA{R: 128, G: 0, B: 0, A: 128})
		}
	}
	w, h, got := NotificationRGBA(driver.ImageSource{Pixels: pix}, nil, 64)
	if w != 4 || h != 2 || len(got) != 4*2*4 {
		t.Fatalf("got %dx%d (%d bytes), want 4x2 (32 bytes)", w, h, len(got))
	}
	if got[0] != 255 || got[1] != 0 || got[2] != 0 || got[3] != 128 {
		t.Errorf("pixel 0 = %v, want [255 0 0 128]", got[:4])
	}

	// Downscaling preserves aspect ratio within maxSide.
	big := image.NewRGBA(image.Rect(0, 0, 200, 100))
	sw, sh, scaled := NotificationRGBA(driver.ImageSource{Pixels: big}, nil, 50)
	if sw != 50 || sh != 25 || len(scaled) != 50*25*4 {
		t.Errorf("scaled = %dx%d (%d bytes), want 50x25", sw, sh, len(scaled))
	}

	// Encoded PNG loads as straight RGBA.
	var buf bytes.Buffer
	if err := png.Encode(&buf, pix); err != nil {
		t.Fatal(err)
	}
	pw, ph, pngPix := NotificationRGBA(driver.ImageSource{Data: buf.Bytes()}, func(s driver.ImageSource) ([]byte, error) {
		return s.Data, nil
	}, 64)
	if pw != 4 || ph != 2 || len(pngPix) != 32 {
		t.Errorf("from PNG = %dx%d (%d bytes), want 4x2", pw, ph, len(pngPix))
	}
}

func TestNotificationEncodedFormats(t *testing.T) {
	pix := image.NewRGBA(image.Rect(0, 0, 3, 3))
	pix.SetRGBA(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})

	// Pixels -> PNG.
	data, ext := NotificationEncoded(driver.ImageSource{Pixels: pix}, nil, false)
	if ext != ".png" || Sniff(data) != PNG {
		t.Errorf("Pixels: ext=%q format=%v, want .png/PNG", ext, Sniff(data))
	}

	// JPEG stays JPEG.
	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, pix, nil); err != nil {
		t.Fatal(err)
	}
	load := func(s driver.ImageSource) ([]byte, error) { return s.Data, nil }
	jdata, jext := NotificationEncoded(driver.ImageSource{Data: jpgBuf.Bytes()}, load, false)
	if jext != ".jpg" || !bytes.Equal(jdata, jpgBuf.Bytes()) {
		t.Errorf("JPEG: ext=%q len=%d, want .jpg/%d", jext, len(jdata), jpgBuf.Len())
	}

	// SVG rasterizes to PNG.
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="#112233"/></svg>`)
	sdata, sext := NotificationEncoded(driver.ImageSource{Data: svg}, load, false)
	if sext != ".png" || Sniff(sdata) != PNG {
		t.Errorf("SVG: ext=%q format=%v, want .png/PNG", sext, Sniff(sdata))
	}

	// Invalid data returns empty.
	if b, e := NotificationEncoded(driver.ImageSource{Data: []byte("nope")}, load, true); len(b) != 0 || e != "" {
		t.Errorf("invalid: (%d bytes, %q), want empty", len(b), e)
	}
}
