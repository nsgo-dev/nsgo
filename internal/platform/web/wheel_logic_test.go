package web

import "testing"

func TestWheelNotchesDirectForHost(t *testing.T) {
	for _, tc := range []struct {
		name              string
		uadPlatform       string
		navigatorPlatform string
		userAgent         string
		want              bool
	}{
		{
			name:        "userAgentData macOS",
			uadPlatform: "macOS",
			want:        true,
		},
		{
			name:        "userAgentData iOS",
			uadPlatform: "iOS",
			want:        true,
		},
		{
			name:              "userAgentData Windows overrides Mac UA",
			uadPlatform:       "Windows",
			navigatorPlatform: "MacIntel",
			userAgent:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
			want:              false,
		},
		{
			name:              "userAgentData Linux",
			uadPlatform:       "Linux",
			navigatorPlatform: "Linux x86_64",
			want:              false,
		},
		{
			name:              "userAgentData Android",
			uadPlatform:       "Android",
			navigatorPlatform: "Linux armv8l",
			want:              false,
		},
		{
			name:              "navigator platform MacIntel fallback",
			uadPlatform:       "   ",
			navigatorPlatform: "MacIntel",
			want:              true,
		},
		{
			name:              "navigator platform iPad fallback",
			navigatorPlatform: "iPad",
			want:              true,
		},
		{
			name:              "navigator platform iPhone fallback",
			navigatorPlatform: "iPhone",
			want:              true,
		},
		{
			name:              "navigator platform Win32 fallback",
			navigatorPlatform: "Win32",
			userAgent:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
			want:              false,
		},
		{
			name:      "userAgent Macintosh fallback",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15",
			want:      true,
		},
		{
			name:      "userAgent Linux fallback",
			userAgent: "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/130.0.0.0",
			want:      false,
		},
		{
			name: "all empty defaults false",
			want: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := wheelNotchesDirectForHost(tc.uadPlatform, tc.navigatorPlatform, tc.userAgent); got != tc.want {
				t.Errorf("wheelNotchesDirectForHost(%q, %q, %q) = %v, want %v",
					tc.uadPlatform, tc.navigatorPlatform, tc.userAgent, got, tc.want)
			}
		})
	}
}

func TestWheelShouldGlide(t *testing.T) {
	for _, tc := range []struct {
		name          string
		notch         bool
		hostDirect    bool
		reducedMotion bool
		want          bool
	}{
		{"non-apple notch glides", true, false, false, true},
		{"apple notch steps directly", true, true, false, false},
		{"reduced motion steps directly", true, false, true, false},
		{"apple + reduced motion steps directly", true, true, true, false},
		{"touchpad never glides", false, false, false, false},
		{"apple touchpad never glides", false, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := wheelShouldGlide(tc.notch, tc.hostDirect, tc.reducedMotion); got != tc.want {
				t.Errorf("wheelShouldGlide(%v, %v, %v) = %v, want %v",
					tc.notch, tc.hostDirect, tc.reducedMotion, got, tc.want)
			}
		})
	}
}

func TestCombineTouchAction(t *testing.T) {
	for _, tc := range []struct {
		name        string
		base        string
		targetHoriz bool
		targetVert  bool
		want        string
	}{
		{"default no target", "", false, false, ""},
		{"default vertical target keeps pan-x", "", false, true, "pan-x"},
		{"default horizontal target keeps pan-y", "", true, false, "pan-y"},
		{"default both axes becomes none", "", true, true, "none"},
		{"pan-y with vertical target becomes none", "pan-y", false, true, "none"},
		{"pan-y with horizontal target keeps pan-y", "pan-y", true, false, "pan-y"},
		{"pan-x with horizontal target becomes none", "pan-x", true, false, "none"},
		{"pan-x with vertical target keeps pan-x", "pan-x", false, true, "pan-x"},
		{"none stays none", "none", false, false, "none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := combineTouchAction(tc.base, tc.targetHoriz, tc.targetVert); got != tc.want {
				t.Errorf("combineTouchAction(%q, %v, %v) = %q, want %q",
					tc.base, tc.targetHoriz, tc.targetVert, got, tc.want)
			}
		})
	}
}

func TestScrollTargetClaimAxis(t *testing.T) {
	const slop = 10.0
	for _, tc := range []struct {
		name   string
		dx, dy float64
		canH   bool
		canV   bool
		wantH  bool
		wantV  bool
		wantOK bool
	}{
		{"below slop", 4, 9, true, true, false, false, false},
		{"vertical drag claims vertical target", 3, -14, false, true, false, true, true},
		{"horizontal drag fails vertical-only target", 14, -3, false, true, false, false, false},
		{"horizontal drag claims horizontal target", -15, 2, true, false, true, false, true},
		{"vertical drag fails horizontal-only target", 2, -15, true, false, false, false, false},
		{"diagonal prefers vertical when vertical available", 12, 12, false, true, false, true, true},
		{"diagonal falls back to horizontal", 12, 12, true, false, true, false, true},
		{"both axes claim both", 12, 2, true, true, true, true, true},
		{"neither axis scrollable fails", 20, 20, false, false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotH, gotV, gotOK := scrollTargetClaimAxis(tc.dx, tc.dy, slop, tc.canH, tc.canV)
			if gotH != tc.wantH || gotV != tc.wantV || gotOK != tc.wantOK {
				t.Errorf("scrollTargetClaimAxis(%v, %v, %v, %v, %v) = (%v, %v, %v), want (%v, %v, %v)",
					tc.dx, tc.dy, slop, tc.canH, tc.canV, gotH, gotV, gotOK, tc.wantH, tc.wantV, tc.wantOK)
			}
		})
	}
}
