package linux

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestGnomeNamedAccent(t *testing.T) {
	cases := []struct {
		name string
		want driver.Color
	}{
		{"blue", driver.RGB(0x3584e4)},
		{"teal", driver.RGB(0x2190a4)},
		{"green", driver.RGB(0x3a944a)},
		{"yellow", driver.RGB(0xc88800)},
		{"orange", driver.RGB(0xed5b00)},
		{"red", driver.RGB(0xe62d42)},
		{"pink", driver.RGB(0xd56199)},
		{"purple", driver.RGB(0x9141ac)},
		{"slate", driver.RGB(0x6f8396)},
		{"brown", driver.RGB(0xb39169)},
		{" ORANGE ", driver.RGB(0xed5b00)},
		{"", 0},
		{"magenta", 0},
	}
	for _, tc := range cases {
		if got := gnomeNamedAccent(tc.name); got != tc.want {
			t.Errorf("gnomeNamedAccent(%q) = %08x, want %08x", tc.name, got, tc.want)
		}
	}
}

func TestPortalAccentFromRGB(t *testing.T) {
	if got, ok := portalAccentFromRGB(0.9294117647, 0.3568627451, 0); !ok || got != driver.RGB(0xed5b00) {
		t.Fatalf("portalAccentFromRGB(orange) = (%08x, %v), want (%08x, true)", got, ok, driver.RGB(0xed5b00))
	}
	if got, ok := portalAccentFromRGB(0, 0, 0); !ok || got != driver.RGB(0x000000) {
		t.Fatalf("portalAccentFromRGB(black) = (%08x, %v), want (%08x, true)", got, ok, driver.RGB(0x000000))
	}
	if got, ok := portalAccentFromRGB(1, 1, 1); !ok || got != driver.RGB(0xffffff) {
		t.Fatalf("portalAccentFromRGB(white) = (%08x, %v), want (%08x, true)", got, ok, driver.RGB(0xffffff))
	}
	invalid := [][3]float64{
		{-0.1, 0.5, 0.5},
		{0.5, 1.01, 0.5},
		{0.5, 0.5, -1},
		{math.NaN(), 0.5, 0.5},
		{0.5, math.Inf(1), 0.5},
		{0.5, 0.5, math.Inf(-1)},
	}
	for _, rgb := range invalid {
		if got, ok := portalAccentFromRGB(rgb[0], rgb[1], rgb[2]); ok || got != 0 {
			t.Errorf("portalAccentFromRGB(%v) = (%08x, %v), want (0, false)", rgb, got, ok)
		}
	}
}

func TestResolveLinuxAccent(t *testing.T) {
	portal := driver.RGB(0xe95420)
	gnome := driver.RGB(0xed5b00)
	if got := resolveLinuxAccent(portal, gnome); got != portal {
		t.Fatalf("portal should win over gnome: got %08x, want %08x", got, portal)
	}
	if got := resolveLinuxAccent(0, gnome); got != gnome {
		t.Fatalf("gnome fallback: got %08x, want %08x", got, gnome)
	}
	if got := resolveLinuxAccent(0, 0); got != 0 {
		t.Fatalf("neither set: got %08x, want 0", got)
	}
}

func TestTextSelectionColor(t *testing.T) {
	orange := driver.RGB(0xed5b00)
	if got, want := textSelectionColor(driver.RGB(0x2563eb), orange, false), driver.RGB(0x2563eb).Faded(0.3); got != want {
		t.Fatalf("opaque selection = %08x, want %08x", got, want)
	}
	if got, want := textSelectionColor(driver.RGBA(0x2563eb, 0.2), orange, false), driver.RGBA(0x2563eb, 0.2); got != want {
		t.Fatalf("translucent selection = %08x, want %08x", got, want)
	}
	if got, want := textSelectionColor(0, orange, false), orange.Faded(0.3); got != want {
		t.Fatalf("accent selection = %08x, want %08x", got, want)
	}
	if got, want := textSelectionColor(0, 0, false), driver.RGBA(0x007aff, 0.22); got != want {
		t.Fatalf("light fallback selection = %08x, want %08x", got, want)
	}
	if got, want := textSelectionColor(0, 0, true), driver.RGBA(0x0a84ff, 0.24); got != want {
		t.Fatalf("dark fallback selection = %08x, want %08x", got, want)
	}
	if got := schemeSelectionHex(orange); got != "#ed5b00" {
		t.Fatalf("schemeSelectionHex(orange) = %q, want #ed5b00", got)
	}
	if got := schemeSelectionHex(0); got != "#007aff" {
		t.Fatalf("schemeSelectionHex(0) = %q, want #007aff", got)
	}
}
