//go:build ios && !tvos && nsgotest

package ios

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// TestNativeSensitiveClipboard writes a sensitive, expiring text through setItems:options: and clears it on expiry only while the pasteboard still holds it.
func TestNativeSensitiveClipboard(t *testing.T) {
	onMainSync(func() {
		pb := ffi.GetID(objc.ID(apple.Class("UIPasteboard")), sel("pasteboardWithUniqueName"))
		if pb == 0 {
			t.Error("cannot create a named pasteboard")
			return
		}
		defer ffi.SendID(objc.ID(apple.Class("UIPasteboard")), sel("removePasteboardWithName:"), ffi.GetID(pb, sel("name")))
		text := func() string { return apple.GoString(ffi.GetID(pb, sel("string"))) }

		var w pasteboardWrite
		w.setClipboard(pb, "s3cret", true, time.Hour)
		if got := text(); got != "s3cret" {
			t.Errorf("text = %q", got)
		}
		w.clearClipboard(pb, "s3cret")
		if got := text(); got != "" {
			t.Errorf("the expired secret stayed as %q", got)
		}

		w.setClipboard(pb, "s3cret", true, 0)
		ffi.SendID(pb, sel("setString:"), apple.NSString("the user's copy"))
		w.clearClipboard(pb, "s3cret")
		if got := text(); got != "the user's copy" {
			t.Errorf("the expiry cleared a later copy: %q", got)
		}
	})
}
