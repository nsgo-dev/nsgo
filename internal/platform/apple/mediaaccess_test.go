//go:build darwin

package apple

import (
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

func TestMediaAccessibilitySymbolsAndNotifications(t *testing.T) {
	// Reading both preferences must succeed without panicking on macOS.
	_ = CaptionsEnabled()
	_ = DimFlashingLightsEnabled()

	ffi.LoadMediaAccessibility()
	if !ffi.HasMACaptionAppearanceGetDisplayType() {
		t.Fatal("MACaptionAppearanceGetDisplayType did not load")
	}
	if OSVersion().AtLeast(13, 3) && !ffi.HasMADimFlashingLightsEnabled() {
		t.Fatal("MADimFlashingLightsEnabled did not load on macOS 13.3+")
	}

	captionsNote := Global(mediaAccessibilityPath, "kMACaptionAppearanceSettingsChangedNotification")
	if captionsNote == 0 {
		t.Fatal("kMACaptionAppearanceSettingsChangedNotification is nil")
	}
	flashingNote := Global(mediaAccessibilityPath, "kMADimFlashingLightsChangedNotification")
	if OSVersion().AtLeast(13, 3) && flashingNote == 0 {
		t.Fatal("kMADimFlashingLightsChangedNotification is nil on macOS 13.3+")
	}

	// Verify ObserveMediaAccessibility registers and stops cleanly (idempotently).
	stop := ObserveMediaAccessibility(func() {})
	stop()
	stop()

	// Verify CFNotificationCenterGetLocalCenter posts deliver to NSNotificationCenter.defaultCenter
	// synchronously (queue=nil) without needing a main run loop.
	ffi.LoadCoreFoundation()

	var calls atomic.Int32
	block := objcblock.New(func(_ objc.Block, _ objc.ID) { calls.Add(1) })
	defer ffi.BlockRelease(block)
	center := ffi.GetID(objc.ID(Class("NSNotificationCenter")), sel("defaultCenter"))
	tok1 := ffi.GetID(ffi.GetIDOfIDIDIDBlock(center, selAddObserver, captionsNote, objc.ID(0), objc.ID(0), block), sel("retain"))
	defer func() {
		ffi.SendID(center, sel("removeObserver:"), tok1)
		ffi.Send(tok1, sel("release"))
	}()
	var tok2 objc.ID
	if flashingNote != 0 {
		tok2 = ffi.GetID(ffi.GetIDOfIDIDIDBlock(center, selAddObserver, flashingNote, objc.ID(0), objc.ID(0), block), sel("retain"))
		defer func() {
			ffi.SendID(center, sel("removeObserver:"), tok2)
			ffi.Send(tok2, sel("release"))
		}()
	}

	localCenter := ffi.CFNotificationCenterGetLocalCenter()
	ffi.CFNotificationCenterPostNotification(localCenter, captionsNote, 0, 0, true)
	if flashingNote != 0 {
		ffi.CFNotificationCenterPostNotification(localCenter, flashingNote, 0, 0, true)
	}

	want := int32(1)
	if flashingNote != 0 {
		want = 2
	}
	if got := calls.Load(); got != want {
		t.Fatalf("CFNotificationCenterGetLocalCenter delivered %d callbacks to NSNotificationCenter.defaultCenter, want %d", got, want)
	}
}
