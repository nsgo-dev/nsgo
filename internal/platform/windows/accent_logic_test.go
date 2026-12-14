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
	if got, want := windowsSelectionColor(orange), orange.Faded(0.35); got != want {
		t.Fatalf("windowsSelectionColor(orange) = %08x, want %08x", got, want)
	}
	if got := windowsSelectionColor(0); got != defaultSelection {
		t.Fatalf("windowsSelectionColor(0) = %08x, want %08x", got, defaultSelection)
	}
}
