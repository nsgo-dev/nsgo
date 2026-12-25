package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWindowsAccentFromABGR(t *testing.T) {
	// 0xffb85f00 in ABGR is R=0x00, G=0x5f, B=0xb8 -> #005fb8.
	if got := windowsAccentFromABGR(0xffb85f00); got != driver.RGB(0x005fb8) {
		t.Fatalf("windowsAccentFromABGR(0xffb85f00) = %08x, want %08x", got, driver.RGB(0x005fb8))
	}
	// Orange #ed5b00 in ABGR is 0xff005bed.
	if got := windowsAccentFromABGR(0xff005bed); got != driver.RGB(0xed5b00) {
		t.Fatalf("windowsAccentFromABGR(0xff005bed) = %08x, want %08x", got, driver.RGB(0xed5b00))
	}
}

func TestWindowsSelectionColor(t *testing.T) {
	orange := driver.RGB(0xed5b00)
	if got, want := windowsSelectionColor(driver.RGB(0x2563eb), orange), driver.RGB(0x2563eb).Faded(0.3); got != want {
		t.Fatalf("an opaque SelectionColor highlights at %08x, want %08x", got, want)
	}
	if got, want := windowsSelectionColor(driver.RGBA(0x2563eb, 0.2), orange), driver.RGBA(0x2563eb, 0.2); got != want {
		t.Fatalf("a translucent SelectionColor highlights at %08x, want %08x", got, want)
	}
	if got, want := windowsSelectionColor(0, orange), orange.Faded(0.3); got != want {
		t.Fatalf("windowsSelectionColor(orange) = %08x, want %08x", got, want)
	}
	if got := windowsSelectionColor(0, 0); got != defaultSelection {
		t.Fatalf("windowsSelectionColor(0) = %08x, want %08x", got, defaultSelection)
	}
}
