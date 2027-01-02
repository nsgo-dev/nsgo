//go:build ios && !tvos && nsgotest

package ios

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestNativeSensitiveClipboard writes a sensitive, expiring text through setItems:options: and clears it on expiry only while the pasteboard still holds it.
func TestNativeSensitiveClipboard(t *testing.T) {
	if OnTVForTest() {
		t.Skip("tvOS has no UIPasteboard")
	}
	onMainSync(func() {
		pb := objc.ID(apple.Class("UIPasteboard")).Send(sel("pasteboardWithUniqueName"))
		if pb == 0 {
			t.Error("cannot create a named pasteboard")
			return
		}
		defer objc.ID(apple.Class("UIPasteboard")).Send(sel("removePasteboardWithName:"), pb.Send(sel("name")))
		text := func() string { return apple.GoString(pb.Send(sel("string"))) }

		var w pasteboardWrite
		w.setClipboard(pb, "s3cret", "", true, time.Hour)
		if got := text(); got != "s3cret" {
			t.Errorf("text = %q", got)
		}
		w.clearClipboard(pb, "s3cret")
		if got := text(); got != "" {
			t.Errorf("the expired secret stayed as %q", got)
		}

		w.setClipboard(pb, "s3cret", "", true, 0)
		pb.Send(sel("setString:"), apple.NSString("the user's copy"))
		w.clearClipboard(pb, "s3cret")
		if got := text(); got != "the user's copy" {
			t.Errorf("the expiry cleared a later copy: %q", got)
		}

		w.setClipboard(pb, "bold", "<b>bold</b>", false, 0)
		html := string(apple.Bytes(pb.Send(sel("dataForPasteboardType:"), apple.NSString("public.html"))))
		if got := text(); got != "bold" || html != "<b>bold</b>" {
			t.Errorf("text %q beside html %q", got, html)
		}
	})
}

// TestNativePastePreservesGIF checks that pasteFrom preserves original animated
// GIF bytes on UIPasteboard even when a static PNG representation is also present,
// while still pasting PNG and JPEG images unchanged.
func TestNativePastePreservesGIF(t *testing.T) {
	if OnTVForTest() {
		t.Skip("tvOS has no UIPasteboard")
	}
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
	onMainSync(func() {
		pb := objc.ID(apple.Class("UIPasteboard")).Send(sel("pasteboardWithUniqueName"))
		if pb == 0 {
			t.Error("cannot create a named pasteboard")
			return
		}
		defer objc.ID(apple.Class("UIPasteboard")).Send(sel("removePasteboardWithName:"), pb.Send(sel("name")))

		checkPaste := func(mime string, want []byte) {
			t.Helper()
			files := pasteFrom(pb).Files
			if len(files) != 1 || files[0].MIME != mime || !bytes.Equal(files[0].Data, want) {
				t.Errorf("pasteFrom files = %d (mime=%q, len=%d), want 1 %s (%d bytes)",
					len(files), func() string {
						if len(files) > 0 {
							return files[0].MIME
						}
						return ""
					}(), func() int {
						if len(files) > 0 {
							return len(files[0].Data)
						}
						return 0
					}(), mime, len(want))
			}
		}

		// PNG alone continues to paste as image/png.
		pb.Send(sel("setData:forPasteboardType:"), apple.NSData(stillPNG.Bytes()), apple.NSString("public.png"))
		checkPaste("image/png", stillPNG.Bytes())

		// JPEG alone continues to paste as image/jpeg.
		pb.Send(sel("setData:forPasteboardType:"), apple.NSData(stillJPEG.Bytes()), apple.NSString("public.jpeg"))
		checkPaste("image/jpeg", stillJPEG.Bytes())

		// GIF alone reports hasImages and preserves exact animated GIF bytes.
		pb.Send(sel("setData:forPasteboardType:"), apple.NSData(animated.Bytes()), apple.NSString("com.compuserve.gif"))
		if !objc.Send[bool](pb, sel("hasImages")) {
			t.Errorf("UIPasteboard.hasImages = false for com.compuserve.gif")
		}
		checkPaste("image/gif", animated.Bytes())

		// GIF alongside a static PNG still prefers the original animated GIF bytes.
		item := objc.ID(apple.Class("NSMutableDictionary")).Send(sel("dictionary"))
		item.Send(sel("setObject:forKey:"), apple.NSData(stillPNG.Bytes()), apple.NSString("public.png"))
		item.Send(sel("setObject:forKey:"), apple.NSData(animated.Bytes()), apple.NSString("com.compuserve.gif"))
		items := objc.ID(apple.Class("NSArray")).Send(sel("arrayWithObject:"), item)
		pb.Send(sel("setItems:"), items)
		checkPaste("image/gif", animated.Bytes())
		decoded, err := gif.DecodeAll(bytes.NewReader(pasteFrom(pb).Files[0].Data))
		if err != nil || len(decoded.Image) != 2 {
			t.Errorf("decoded pasted GIF frames = %d, err = %v, want 2", len(decoded.Image), err)
		}
	})
}
