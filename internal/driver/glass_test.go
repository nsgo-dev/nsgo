package driver

import "testing"

func TestGlassShadingDefaults(t *testing.T) {
	s := GlassShading(Glass{Kind: GlassRegular}, 200, 60, false)
	if s.Bezel != 30 || s.Refraction != 48 || s.Rim != 0.35 || s.RimWidth != 1 {
		t.Fatalf("regular = %+v, want a 30pt bezel bending 48pt and a 0.35 rim", s)
	}
	if want := Points(60 * 0.035); s.Blur != want {
		t.Fatalf("regular blur = %v, want %v", s.Blur, want)
	}
	if big := GlassShading(Glass{Kind: GlassRegular}, 800, 600, false); big.Blur != 10 || big.Bezel != 36 {
		t.Fatalf("large pane = %+v, want the blur and bezel capped at 10 and 36", big)
	}
	if clear := GlassShading(Glass{Kind: GlassClear}, 200, 60, true); clear.Blur != 1 || clear.Tone != [4]float32{0.125, 1.082, 1, 1} {
		t.Fatalf("clear = %+v, want a 1pt blur and the clear tone", clear)
	}
	if dark := GlassShading(Glass{Kind: GlassRegular}, 200, 60, true); dark.Tone != [4]float32{0.15, 0.51, 2, 2.2} {
		t.Fatalf("dark tone = %v", dark.Tone)
	}
}

func TestGlassShadingTuned(t *testing.T) {
	s := GlassShading(Glass{Kind: GlassClear, Blur: 8, Bezel: 12, Refraction: 3, Rim: 2}, 200, 60, false)
	if s.Blur != 8 || s.Bezel != 12 || s.Refraction != 36 || s.Rim != 1 {
		t.Fatalf("tuned = %+v, want blur 8, bezel 12, refraction 36 and the rim capped at 1", s)
	}
	if s := GlassShading(Glass{Kind: GlassRegular, Bezel: 80}, 200, 60, false); s.Bezel != 30 {
		t.Fatalf("bezel = %v, want it within half the shorter side", s.Bezel)
	}
}

func TestMergeGlass(t *testing.T) {
	g := MergeGlass(Glass{Kind: GlassRegular, Blur: 4}, Glass{Interactive: true, Bezel: 10})
	if g != (Glass{Kind: GlassRegular, Interactive: true, Blur: 4, Bezel: 10}) {
		t.Fatalf("merged = %+v", g)
	}
}
