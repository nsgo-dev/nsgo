//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWriteWebFindCommand writes a WebFindText command's text, request count and Backward flag
// as NsgoView.java reads them. writeWebCommand is built only with the web view feature, so this test is too.
func TestWriteWebFindCommand(t *testing.T) {
	item := driver.NewWebFindItem(5, 42, &driver.WebFind{Text: "invoice", Backward: true})
	var w writer
	writeWebCommand(&w, &item)
	r := reader{w.buf}
	if cmd, text, count, flags := r.byte(), r.str(), r.u32(), r.byte(); cmd != byte(driver.WebFindText) || text != "invoice" || count != 42 || flags != 1 || len(r.buf) != 0 {
		t.Fatalf("writeWebCommand(WebFindText) = cmd=%d text=%q count=%d flags=%d left=%d", cmd, text, count, flags, len(r.buf))
	}

	w = writer{}
	clear := driver.NewWebFindItem(5, 43, &driver.WebFind{})
	writeWebCommand(&w, &clear)
	r = reader{w.buf}
	if cmd, text, count, flags := r.byte(), r.str(), r.u32(), r.byte(); cmd != byte(driver.WebFindText) || text != "" || count != 43 || flags != 0 || len(r.buf) != 0 {
		t.Fatalf("writeWebCommand(WebFindText clear) = cmd=%d text=%q count=%d flags=%d left=%d", cmd, text, count, flags, len(r.buf))
	}
}
