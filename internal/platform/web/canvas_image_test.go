//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestCanvasImageNamesInlineDataByItsBytes loads inline data once for all buffers that hold the same bytes, and again for other bytes. A buffer is never written to once a source has it (driver.ImageSource.Data); package driver tests a new buffer at a collected one's address (#738).
func TestCanvasImageNamesInlineDataByItsBytes(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	s := &surface{doc: doc}
	v := &view{id: 1}
	data := canvastest.RedPNG()
	im := s.loadImage(driver.ImageSource{Data: data}, v)
	if s.loadImage(driver.ImageSource{Data: append([]byte(nil), data...)}, v) != im {
		t.Fatal("the same bytes in another buffer loaded the image again")
	}
	other := append([]byte(nil), data...)
	other[len(other)-1]++
	if s.loadImage(driver.ImageSource{Data: other}, v) == im {
		t.Fatal("other bytes were handed the earlier image")
	}
}
