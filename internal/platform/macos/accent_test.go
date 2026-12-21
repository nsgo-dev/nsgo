//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestPackSRGBOpaque(t *testing.T) {
	if got := packSRGBOpaque(0, 122.0/255.0, 1); got != driver.RGB(0x007aff) {
		t.Fatalf("packSRGBOpaque(blue) = %08x, want %08x", got, driver.RGB(0x007aff))
	}
	if got := packSRGBOpaque(-0.5, 1.5, 0.5); got != driver.RGB(0x00ff80) {
		t.Fatalf("packSRGBOpaque(clamped) = %08x, want %08x", got, driver.RGB(0x00ff80))
	}
}

func TestResolveControlAccentColor(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		for _, name := range []string{"NSAppearanceNameAqua", "NSAppearanceNameDarkAqua"} {
			app := ffi.GetIDOfID(objc.ID(apple.Class("NSAppearance")), sel("appearanceNamed:"), apple.NSString(name))
			c := resolveControlAccentColor(app)
			if c == 0 || c&0xff != 0xff {
				t.Errorf("resolveControlAccentColor(%s) = %08x, want opaque non-zero color", name, c)
			}
		}
	})
}
