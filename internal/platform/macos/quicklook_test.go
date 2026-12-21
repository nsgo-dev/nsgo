//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// QuickLookUI loads with AppKit, so a window of the app's own reports Quick Look and a view a host embeds, whose app delegate is not NSGo's, does not. The data source answers the request's files as file URLs, a path with spaces intact, and nothing past the end.
func TestQuickLookSource(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		if !quickLookAvailable() {
			t.Fatal("QuickLookUI did not load")
		}
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 160, Height: 100}, false)
		s.window, s.id = window, 1
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer apple.OnMain(func() {
			delete(surfaces, s)
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		})
		if !s.environment().CanQuickLook {
			t.Error("a window of the app's own reports no Quick Look")
		}
		s.embedded = true
		if s.environment().CanQuickLook {
			t.Error("a view a host embeds reports Quick Look, whose panel would ask the host's app delegate for files")
		}
		s.embedded = false

		saved, savedIndex := quickLookURLs, quickLookIndex
		if saved != 0 {
			ffi.Send(saved, sel("retain"))
		}
		defer func() {
			if quickLookURLs != 0 {
				ffi.Send(quickLookURLs, selRelease)
			}
			quickLookURLs, quickLookIndex = saved, savedIndex
		}()
		paths := []string{"/tmp/a file with spaces.txt", "/tmp/second.txt"}
		setQuickLookFiles(&driver.QuickLookRequest{Paths: paths, Index: 7})
		if quickLookIndex != 1 {
			t.Errorf("index = %d; want the last file's", quickLookIndex)
		}
		if n := ffi.GetIntOfID(quickLookSource, sel("numberOfPreviewItemsInPreviewPanel:"), objc.ID(0)); n != len(paths) {
			t.Fatalf("the source answers %d items; want %d", n, len(paths))
		}
		for i, want := range paths {
			url := ffi.GetIDOfIDInt(quickLookSource, sel("previewPanel:previewItemAtIndex:"), objc.ID(0), i)
			if !ffi.GetBool(url, sel("isFileURL")) || apple.GoString(ffi.GetID(url, sel("path"))) != want {
				t.Errorf("item %d = %q; want the file URL of %q", i, apple.GoString(ffi.GetID(url, sel("absoluteString"))), want)
			}
		}
		if ffi.GetIDOfIDInt(quickLookSource, sel("previewPanel:previewItemAtIndex:"), objc.ID(0), len(paths)) != 0 {
			t.Error("the source answers an item past the end")
		}
	})
}
