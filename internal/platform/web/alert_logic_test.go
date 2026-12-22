package web

import (
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/colorspace"
)

func TestAlertPxFollowsFontScale(t *testing.T) {
	for _, c := range []struct {
		n, scale float32
		want     string
	}{
		{14, 0, "14px"},
		{14, 1, "14px"},
		{17, 1.5, "25.5px"},
		{14, 2, "28px"},
	} {
		if got := alertPx(c.n, c.scale); got != c.want {
			t.Errorf("alertPx(%v, %v) = %q, want %q", c.n, c.scale, got, c.want)
		}
	}
}

func hexContrastRatio(t *testing.T, fg, bg string) float64 {
	t.Helper()
	parse := func(hex string) colorspace.RGB {
		v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
		if err != nil {
			t.Fatalf("invalid hex color %q: %v", hex, err)
		}
		return colorspace.RGB{
			float64((v>>16)&0xff) / 255,
			float64((v>>8)&0xff) / 255,
			float64(v&0xff) / 255,
		}
	}
	l1 := parse(fg).Luminance()
	l2 := parse(bg).Luminance()
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func TestAlertAndActionSheetColorsMeetWCAGAA(t *testing.T) {
	const minAA = 4.5
	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"light", false},
		{"dark", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := alertPalette(tc.dark)
			for role, fg := range map[string]string{
				"default/cancel button (ink)": p.ink,
				"message (muted)":             p.muted,
				"destructive button (danger)": p.danger,
			} {
				ratio := hexContrastRatio(t, fg, p.panel)
				if ratio < minAA {
					t.Errorf("%s %s (%s on %s) contrast = %.2f:1, want >= %.1f:1", tc.name, role, fg, p.panel, ratio, minAA)
				}
			}
		})
	}
}
