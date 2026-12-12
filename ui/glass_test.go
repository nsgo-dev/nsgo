package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestGlassAcrossPlatforms checks that one Glass draws the platform's
// glass where it has one, tuned as its props say, and a rimmed blur under
// the page's color where it has none.
func TestGlassAcrossPlatforms(t *testing.T) {
	headless(t)
	tuning := GlassTuning{Blur: 6, Bezel: 12, Refraction: 2, Rim: 0.5}
	for _, tc := range []struct {
		name  string
		env   core.Environment
		glass bool
	}{
		{"macos 26", core.Environment{OS: core.OSMacOS, OSVersion: core.OSVersion{Major: 26}, Idiom: core.IdiomDesktop, Locale: "en-US"}, true},
		{"macos 15", core.Environment{OS: core.OSMacOS, OSVersion: core.OSVersion{Major: 15}, Idiom: core.IdiomDesktop, Locale: "en-US"}, false},
		{"ios 26", core.Environment{OS: core.OSIOS, OSVersion: core.OSVersion{Major: 26}, Idiom: core.IdiomPhone, Locale: "en-US"}, true},
		{"windows", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"}, true},
		{"web", core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, Locale: "en-US"}, true},
		{"web as android", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Locale: "en-US", Simulated: true}, true},
		{"linux", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Locale: "en-US"}, false},
		{"android", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Locale: "en-US"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, palette := start(t, tc.env, func(*core.Scope) core.Node {
				return Glass{TestID: "glass", Variant: GlassClear, Interactive: true, Tuning: tuning,
					Style: core.Style{Width: core.Pt(200), Height: core.Pt(80), CornerRadius: 40}}
			})
			s := app.Find("id:glass").Style
			if want := (core.Glass{Kind: core.GlassClear, Interactive: true, Blur: 6, Bezel: 12, Refraction: 2, Rim: 0.5}); s.Glass != want {
				t.Fatalf("glass = %+v, want %+v", s.Glass, want)
			}
			if s.CornerRadius != 40 || s.Effects == nil || len(s.Effects.BackdropFilters) != 1 {
				t.Fatalf("corners %v, effects %+v: want the style's corners and a blur to fall back to", s.CornerRadius, s.Effects)
			}
			if tc.glass && s.Background != 0 {
				t.Fatalf("background = %#x, want none under the platform's glass", s.Background)
			}
			if !tc.glass && (s.Background != Alpha(palette.Background, 0.25) || s.BorderColor != palette.Border) {
				t.Fatalf("background %#x, border %#x: want the page's color over the blur, rimmed", s.Background, s.BorderColor)
			}
		})
	}
}
