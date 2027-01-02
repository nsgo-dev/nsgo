package linux

import (
	"math"
	"testing"
)

func TestXRandRModeRefreshHz(t *testing.T) {
	for _, tc := range []struct {
		name     string
		dotClock uint64
		hTotal   uint32
		vTotal   uint32
		flags    uint64
		want     float64
	}{
		// Standard 1080p60 CEA timing: 148.5 MHz / (2200 * 1125) = 60.0 Hz.
		{"1080p60", 148500000, 2200, 1125, 0, 60},
		// 144 Hz timing: 325.08 MHz / (2080 * 1085) ≈ 144.04 Hz.
		{"1080p144", 325080000, 2080, 1085, 0, 325080000.0 / (2080 * 1085)},
		// Interlaced halves effective vTotal (doubles field rate).
		{"interlaced", 74250000, 2200, 1125, xrrFlagInterlace, 60},
		// DoubleScan doubles effective vTotal (halves rate).
		{"doublescan", 297000000, 2200, 1125, xrrFlagDoubleScan, 60},
		// Invalid zero timings report 0.
		{"zero_clock", 0, 2200, 1125, 0, 0},
		{"zero_htotal", 148500000, 0, 1125, 0, 0},
		{"zero_vtotal", 148500000, 2200, 0, 0, 0},
	} {
		got := xrandrModeRefreshHz(tc.dotClock, tc.hTotal, tc.vTotal, tc.flags)
		if math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestMaxRefreshRateForModes(t *testing.T) {
	modes := []displayMode{
		{width: 2560, height: 1440, refreshHz: 60},
		{width: 2560, height: 1440, refreshHz: 120},
		{width: 2560, height: 1440, refreshHz: 144},
		{width: 1920, height: 1080, refreshHz: 240},
	}

	// A 144 Hz panel running at 60 Hz reports 144 Hz, ignoring 240 Hz at a smaller resolution.
	if got := maxRefreshRateForModes(displayMode{2560, 1440, 60}, modes); got != 144 {
		t.Fatalf("2560x1440@60 max = %v, want 144", got)
	}
	// A 1080p mode picks 240 Hz from matching modes.
	if got := maxRefreshRateForModes(displayMode{1920, 1080, 60}, modes); got != 240 {
		t.Fatalf("1920x1080@60 max = %v, want 240", got)
	}
	// Unknown active resolution returns 0.
	if got := maxRefreshRateForModes(displayMode{0, 0, 60}, modes); got != 0 {
		t.Fatalf("unknown active resolution = %v, want 0", got)
	}
	// Unmatched resolution returns 0 rather than guessing from other resolutions.
	if got := maxRefreshRateForModes(displayMode{3840, 2160, 60}, modes); got != 0 {
		t.Fatalf("unmatched resolution = %v, want 0", got)
	}
}

func TestDisplayMaxRefreshRateNoSyntheticFallback(t *testing.T) {
	// Without exposed modes, MaxRefreshRate stays 0 rather than copying RefreshRate.
	if got := displayMaxRefreshRate(60, 0); got != 0 {
		t.Fatalf("unavailable modes = %v, want 0", got)
	}
	// When modes are exposed, MaxRefreshRate is at least the active rate.
	if got := displayMaxRefreshRate(60, 144); got != 144 {
		t.Fatalf("60 of 144 = %v, want 144", got)
	}
	if got := displayMaxRefreshRate(60.02, 60); got != 60.02 {
		t.Fatalf("active slightly above mode = %v, want 60.02", got)
	}
}
