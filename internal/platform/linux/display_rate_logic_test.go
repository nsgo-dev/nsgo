package linux

import (
	"math"
	"testing"
)

func TestXRandRModeRefreshRate(t *testing.T) {
	for _, tc := range []struct {
		name           string
		dotClock       uintptr
		hTotal, vTotal uint32
		flags          uintptr
		want           float64
	}{
		{"1080p60", 148500000, 2200, 1125, 0, 60},
		{"1080p144", 325080000, 2080, 1085, 0, 144.045},
		{"59_94hz", 148351648, 2200, 1125, 0, 59.94},
		{"double_scan", 148500000, 2200, 1125, rrModeDoubleScan, 30},
		{"interlaced", 74250000, 2200, 1125, rrModeInterlace, 60},
		{"zero_clock", 0, 2200, 1125, 0, 0},
		{"zero_htotal", 148500000, 0, 1125, 0, 0},
		{"zero_vtotal", 148500000, 2200, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := xrrModeRefreshRate(tc.dotClock, tc.hTotal, tc.vTotal, tc.flags)
			if math.Abs(got-tc.want) > 1e-6 {
				t.Fatalf("xrrModeRefreshRate = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestXRandROutputMaxRefreshRate(t *testing.T) {
	modes := []xrrModeTiming{
		{id: 1, width: 2560, height: 1440, dotClock: 241500000, hTotal: 2720, vTotal: 1481}, // 59.951 Hz
		{id: 2, width: 2560, height: 1440, dotClock: 497750000, hTotal: 2720, vTotal: 1525}, // 120.000 Hz (approx)
		{id: 3, width: 2560, height: 1440, dotClock: 592000000, hTotal: 2720, vTotal: 1511}, // 144.042 Hz
		{id: 4, width: 1920, height: 1080, dotClock: 594000000, hTotal: 2200, vTotal: 1125}, // 240 Hz at lower res
		{id: 5, width: 2560, height: 1440, dotClock: 800000000, hTotal: 2720, vTotal: 1511}, // other output only
	}
	want144 := xrrModeRefreshRate(modes[2].dotClock, modes[2].hTotal, modes[2].vTotal, 0)

	// Active 60 Hz mode at 2560x1440 reports the output's 144 Hz mode at 2560x1440,
	// ignoring the 240 Hz 1080p mode and mode 5 (not listed in outputModes).
	got := xrrOutputMaxRefreshRate(1, []uintptr{1, 2, 3, 4}, modes, 59.951)
	if got != want144 {
		t.Fatalf("multi-rate 1440p = %v, want %v", got, want144)
	}

	// Single-mode output falls back cleanly to active rate when GDK reports slightly higher.
	got = xrrOutputMaxRefreshRate(1, []uintptr{1}, modes, 60)
	if got != 60 {
		t.Fatalf("single-mode fallback = %v, want 60", got)
	}

	// Missing active mode falls back to GDK RefreshRate (or 0 when unknown).
	if got := xrrOutputMaxRefreshRate(0, []uintptr{1, 2, 3}, modes, 75); got != 75 {
		t.Fatalf("missing active mode = %v, want 75", got)
	}
	if got := xrrOutputMaxRefreshRate(99, []uintptr{1, 2, 3}, modes, 0); got != 0 {
		t.Fatalf("unknown active mode with 0 fallback = %v, want 0", got)
	}
}

func TestWaylandOutputMaxRefreshRate(t *testing.T) {
	out := &wlOutputInfo{name: "DP-1"}
	out.recordMode(0, 2560, 1440, 144000)
	out.recordMode(wlOutputModeCurrent|wlOutputModePreferred, 2560, 1440, 60000)
	out.recordMode(0, 1920, 1080, 240000) // different resolution, must be ignored

	if got := out.maxRefreshRate(60); got != 144 {
		t.Fatalf("1440p max rate = %v, want 144", got)
	}

	// Mode switch to 1920x1080@60 selects the 240 Hz ceiling for 1080p.
	out.recordMode(wlOutputModeCurrent, 1920, 1080, 60000)
	if got := out.maxRefreshRate(60); got != 240 {
		t.Fatalf("1080p max rate after switch = %v, want 240", got)
	}

	// Re-emitting an existing mode updates current without duplicating entries.
	before := len(out.modes)
	out.recordMode(wlOutputModeCurrent, 2560, 1440, 60000)
	if len(out.modes) != before {
		t.Fatalf("duplicate mode grew list from %d to %d", before, len(out.modes))
	}
	if got := out.maxRefreshRate(60); got != 144 {
		t.Fatalf("back to 1440p = %v, want 144", got)
	}

	// Compositor exposing only the active mode falls back cleanly to RefreshRate or 0.
	single := &wlOutputInfo{name: "eDP-1"}
	single.recordMode(wlOutputModeCurrent, 1920, 1200, 60000)
	if got := single.maxRefreshRate(60); got != 60 {
		t.Fatalf("single mode = %v, want 60", got)
	}
	var empty *wlOutputInfo
	if got := empty.maxRefreshRate(60); got != 60 {
		t.Fatalf("nil output fallback = %v, want 60", got)
	}
	if got := empty.maxRefreshRate(0); got != 0 {
		t.Fatalf("nil output unknown = %v, want 0", got)
	}
}

func TestMatchWaylandOutput(t *testing.T) {
	dp1 := &wlOutputInfo{name: "DP-1", make: "Dell", model: "U2723QE", physW: 600, physH: 340}
	hdmi := &wlOutputInfo{name: "HDMI-A-1", make: "LG", model: "27GP950", physW: 600, physH: 340}

	if got := matchWaylandOutput([]*wlOutputInfo{dp1, hdmi}, 2, "HDMI-A-1", "", "", 0, 0); got != hdmi {
		t.Fatalf("v4 connector match = %v, want HDMI-A-1", got)
	}

	// Pre-v4 outputs (no wl_output.name) match uniquely by physical identity.
	legacyA := &wlOutputInfo{make: "Dell", model: "U2723QE", physW: 600, physH: 340}
	legacyB := &wlOutputInfo{make: "LG", model: "27GP950", physW: 600, physH: 340}
	if got := matchWaylandOutput([]*wlOutputInfo{legacyA, legacyB}, 2, "DP-1", "LG", "27GP950", 600, 340); got != legacyB {
		t.Fatalf("v3 physical match = %v, want legacyB", got)
	}

	// Two identical unnamed outputs must not cross-match.
	dup1 := &wlOutputInfo{make: "Dell", model: "U2723QE", physW: 600, physH: 340}
	dup2 := &wlOutputInfo{make: "Dell", model: "U2723QE", physW: 600, physH: 340}
	if got := matchWaylandOutput([]*wlOutputInfo{dup1, dup2}, 2, "DP-1", "Dell", "U2723QE", 600, 340); got != nil {
		t.Fatalf("ambiguous v3 outputs matched %v, want nil", got)
	}

	// Single unnamed output on a single-monitor setup matches cleanly.
	only := &wlOutputInfo{}
	if got := matchWaylandOutput([]*wlOutputInfo{only}, 1, "WL-1", "", "", 0, 0); got != only {
		t.Fatalf("single unnamed output match = %v, want only", got)
	}
	if got := matchWaylandOutput([]*wlOutputInfo{only}, 2, "WL-1", "", "", 0, 0); got != nil {
		t.Fatalf("single unnamed output with 2 monitors = %v, want nil", got)
	}
}
