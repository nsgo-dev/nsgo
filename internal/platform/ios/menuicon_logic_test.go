package ios

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMenuEntryIconAlpha(t *testing.T) {
	cases := []struct {
		name     string
		entry    driver.MenuEntry
		template bool
		want     float64
	}{
		{"enabled colored", driver.MenuEntry{ID: 1}, false, 1},
		{"disabled colored", driver.MenuEntry{ID: 1, Disabled: true}, false, menuIconDisabledAlpha},
		{"no handler colored", driver.MenuEntry{}, false, menuIconDisabledAlpha},
		{"disabled template", driver.MenuEntry{ID: 1, Disabled: true}, true, 1},
		{"no handler template", driver.MenuEntry{}, true, 1},
		{"submenu colored", driver.MenuEntry{Disabled: true, Items: []driver.MenuEntry{{ID: 2}}}, false, 1},
	}
	for _, tc := range cases {
		if got := menuEntryIconAlpha(&tc.entry, tc.template); got != tc.want {
			t.Errorf("%s: menuEntryIconAlpha = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestFadePremultiplied(t *testing.T) {
	orig := []byte{
		255, 100, 0, 255, // opaque orange
		64, 128, 32, 128, // 50% green
		0, 0, 0, 0, // transparent
	}
	keep := slices.Clone(orig)
	fadePremultiplied(keep, 1)
	if !slices.Equal(keep, orig) {
		t.Fatalf("alpha=1 mutated pixels: %v, want %v", keep, orig)
	}

	faded := slices.Clone(orig)
	fadePremultiplied(faded, menuIconDisabledAlpha)
	want := []byte{
		89, 35, 0, 89,
		22, 45, 11, 45,
		0, 0, 0, 0,
	}
	if !slices.Equal(faded, want) {
		t.Fatalf("alpha=%v: got %v, want %v", menuIconDisabledAlpha, faded, want)
	}
	for i := 0; i+3 < len(faded); i += 4 {
		a := faded[i+3]
		if faded[i] > a || faded[i+1] > a || faded[i+2] > a {
			t.Fatalf("pixel %d broke premultiplied invariant: %v", i/4, faded[i:i+4])
		}
	}

	zero := slices.Clone(orig)
	fadePremultiplied(zero, 0)
	for i, b := range zero {
		if b != 0 {
			t.Fatalf("alpha=0 left non-zero byte at %d: %d", i, b)
		}
	}
}
