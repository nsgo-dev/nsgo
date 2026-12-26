package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWindowBackgroundFollowsAppearance(t *testing.T) {
	if got, want := windowBackground(false), driver.RGB(0xffffff); got != want {
		t.Fatalf("light window background = %08x, want %08x", got, want)
	}
	dark := windowBackground(true)
	if dark != driver.RGB(0x202020) {
		t.Fatalf("dark window background = %08x, want %08x", dark, driver.RGB(0x202020))
	}
	if dark == windowBackground(false) {
		t.Fatal("dark window background stayed light")
	}
}
