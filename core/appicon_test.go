package core

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SetAppIcon sends a PNG that decodes, and an empty image for the packaged icon, to the app's surface; an image that does not decode, or a platform that cannot change the icon, returns an error and sends nothing.
func TestSetAppIcon(t *testing.T) {
	var app *Scope
	w := newWindows(t, func(cx *Scope) { app = cx })
	icon := testPNG(t, 4, 4)
	if err := app.SetAppIcon(icon); !errors.Is(err, ErrAppIconUnsupported) {
		t.Fatalf("without the capability: %v", err)
	}
	w.app.SetEnvironment(Environment{CanSetAppIcon: true})
	w.commit()
	if !app.Env().CanSetAppIcon() {
		t.Fatal("the environment's capability did not reach Env")
	}
	if err := app.SetAppIcon(icon); err != nil {
		t.Fatal(err)
	}
	icon[len(icon)-1] ^= 0xff // the caller's slice is the caller's
	for _, bad := range [][]byte{[]byte("not a png"), testPNG(t, 4, 4)[:40]} {
		if err := app.SetAppIcon(bad); err == nil {
			t.Errorf("SetAppIcon(%q) took an image that does not decode", bad)
		}
	}
	if err := app.SetAppIcon(nil); err != nil {
		t.Fatal(err)
	}
	w.commit()
	items := w.take(0, driver.ItemAppIcon)
	if len(items) != 2 {
		t.Fatalf("sent %d app icons, want the image and the reset", len(items))
	}
	if sent, _ := items[0].Data().([]byte); !bytes.Equal(sent, testPNG(t, 4, 4)) {
		t.Error("the image sent is not the one set")
	}
	if sent, ok := items[1].Data().([]byte); !ok || len(sent) != 0 {
		t.Errorf("reset sent %v, want an empty image", items[1].Data())
	}
	if err := driver.ValidateItem(items[0]); err != nil {
		t.Error(err)
	}
}

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
