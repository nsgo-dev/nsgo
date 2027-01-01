package driver

import (
	"testing"
	"time"
)

func TestClipPathRectResolvesPointsAndFractions(t *testing.T) {
	p := &ClipPath{Insets: Edges{Top: 10, Left: 4}, Fractions: Edges{Right: 0.25, Bottom: 0.5}, Radii: Corners{TopLeft: 100}}
	r, c := p.Rect(Size{Width: 200, Height: 100})
	if want := (Bounds{Origin: Point{X: 4, Y: 10}, Size: Size{Width: 146, Height: 40}}); r != want {
		t.Fatalf("rect = %+v, want %+v", r, want)
	}
	// A radius wider than the rectangle shrinks to fit, as a border's does.
	if c.TopLeft != 40 {
		t.Errorf("fitted radius = %v, want 40", c.TopLeft)
	}
	// Edges that cross leave nothing.
	if r, _ := (&ClipPath{Fractions: Edges{Left: 0.6, Right: 0.6}}).Rect(Size{Width: 100, Height: 50}); r.Size.Width != 0 {
		t.Errorf("crossed width = %v, want 0", r.Size.Width)
	}
}

func TestClipPathContainsFollowsItsCorners(t *testing.T) {
	p := &ClipPath{Insets: All(10), Radii: Corners{TopLeft: 20, TopRight: 20, BottomRight: 20, BottomLeft: 20}}
	size := Size{Width: 100, Height: 100}
	for _, c := range []struct {
		p    Point
		want bool
	}{
		{Point{X: 50, Y: 50}, true},
		{Point{X: 5, Y: 50}, false},  // in the inset band
		{Point{X: 12, Y: 12}, false}, // outside the rounded corner
		{Point{X: 18, Y: 18}, true},  // inside it
		{Point{X: 50, Y: 11}, true},  // along the top edge
		{Point{X: 50, Y: 95}, false},
	} {
		if got := p.Contains(size, c.p); got != c.want {
			t.Errorf("Contains(%v) = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestReachViewMissesOutsideTheClipPath(t *testing.T) {
	clip := &ClipPath{Fractions: Edges{Left: 0.5}}
	size := Size{Width: 100, Height: 40}
	if self, kids, inside := ReachView(size, nil, Bounds{Size: size}, true, clip, Point{X: 20, Y: 20}); self || kids || inside {
		t.Errorf("a point the clip path cuts away reached self=%v children=%v inside=%v", self, kids, inside)
	}
	if self, kids, inside := ReachView(size, nil, Bounds{Size: size}, false, clip, Point{X: 70, Y: 20}); !self || !kids || !inside {
		t.Errorf("a point inside the clip path reached self=%v children=%v inside=%v", self, kids, inside)
	}
}

func TestMixStylesMovesTheClipPath(t *testing.T) {
	from := ViewStyle{Effects: &Effects{ClipPath: &ClipPath{Insets: All(0)}}}
	to := ViewStyle{Effects: &Effects{ClipPath: &ClipPath{Insets: Edges{Top: 20}, Fractions: Edges{Left: 0.5}, Radii: Corners{TopLeft: 8}}}}
	mid := MixStyles(from, to, 0.5, TransitionClipPath)
	want := ClipPath{Insets: Edges{Top: 10}, Fractions: Edges{Left: 0.25}, Radii: Corners{TopLeft: 4}}
	if got := mid.ClipPath(); got == nil || *got != want {
		t.Fatalf("halfway clip path = %+v, want %+v", got, want)
	}
	// Without its group it takes the new one at once.
	if s := MixStyles(from, to, 0.5, TransitionOpacity); s.ClipPath() != to.Effects.ClipPath {
		t.Errorf("clip path outside its group = %+v", s.ClipPath())
	}
	// To or from none, it changes at once.
	if s := MixStyles(ViewStyle{}, to, 0.5, TransitionClipPath); s.ClipPath() != to.Effects.ClipPath {
		t.Errorf("clip path from none = %+v", s.ClipPath())
	}
	if s := MixStyles(to, ViewStyle{}, 0.5, TransitionClipPath); s.ClipPath() != nil {
		t.Errorf("clip path to none = %+v", s.ClipPath())
	}
	tr := Transition{Duration: 100 * time.Millisecond}
	from.Transition, to.Transition = tr, tr
	if StartStyleTransition(nil, from, to, 0, TransitionClipPath, AnimatedValues{}) == nil {
		t.Error("a new clip path started no transition")
	}
	none := ViewStyle{Transition: tr}
	if StartStyleTransition(nil, none, to, 0, TransitionClipPath, AnimatedValues{}) != nil {
		t.Error("a clip path from none started a transition")
	}
}

func TestMixStylesMovesALoneBlur(t *testing.T) {
	blur := func(r float32) *Effects { return &Effects{Filters: []Filter{{Kind: FilterBlur, Amount: r}}} }
	mid := MixStyles(ViewStyle{Effects: blur(18)}, ViewStyle{}, 0.5, TransitionFilter)
	if r, ok := LoneBlur(mid.Effects.Filters); !ok || r != 9 {
		t.Fatalf("halfway to none: blur %v (%v), want 9", r, ok)
	}
	if got := MixStyles(ViewStyle{Effects: blur(18)}, ViewStyle{}, 1, TransitionFilter); got.Effects != nil {
		t.Errorf("at the end of a blur to none, effects = %+v", got.Effects)
	}
	mid = MixStyles(ViewStyle{}, ViewStyle{Effects: blur(8)}, 0.25, TransitionFilter)
	if r, _ := LoneBlur(mid.Effects.Filters); r != 2 {
		t.Errorf("a quarter from none: blur %v, want 2", r)
	}
	// Other filters change at once.
	gray := &Effects{Filters: []Filter{{Kind: FilterGrayscale, Amount: 1}}}
	if got := MixStyles(ViewStyle{Effects: blur(8)}, ViewStyle{Effects: gray}, 0.5, TransitionFilter); !got.Effects.Equal(gray) {
		t.Errorf("blur to grayscale halfway = %+v", got.Effects.Filters)
	}
	// Other effects keep their mix: a shadow and a blur move together.
	shadowBlur := func(s Points, r float32) *Effects {
		return &Effects{Shadows: []BoxShadow{{Blur: s, Color: RGB(0)}}, Filters: []Filter{{Kind: FilterBlur, Amount: r}}}
	}
	mid = MixStyles(ViewStyle{Effects: shadowBlur(0, 0)}, ViewStyle{Effects: shadowBlur(10, 10)}, 0.5, TransitionShadow|TransitionFilter)
	if mid.Effects.Shadows[0].Blur != 5 || mid.Effects.Filters[0].Amount != 5 {
		t.Errorf("shadow and blur halfway = %v, %v", mid.Effects.Shadows[0].Blur, mid.Effects.Filters[0].Amount)
	}

	tr := Transition{Duration: 280 * time.Millisecond}
	sharp, soft := ViewStyle{Transition: tr}, ViewStyle{Effects: blur(18), Transition: tr}
	st := StartStyleTransition(nil, soft, sharp, 0, TransitionFilter, AnimatedValues{})
	if st == nil {
		t.Fatal("a blur to none started no transition")
	}
	// Reversing halfway starts from the radius shown.
	at, _ := st.At(140 * time.Millisecond)
	back := StartStyleTransition(st, sharp, soft, 140*time.Millisecond, TransitionFilter, AnimatedValues{})
	if back == nil || back == st {
		t.Fatal("reversing the blur did not start again")
	}
	first, _ := back.At(140 * time.Millisecond)
	if r0, _ := LoneBlur(at.Effects.Filters); r0 != 9 {
		t.Fatalf("halfway blur = %v, want 9", r0)
	}
	if r1, _ := LoneBlur(first.Effects.Filters); r1 != 9 {
		t.Errorf("reversed blur starts at %v, want 9", r1)
	}
	if StartStyleTransition(nil, ViewStyle{Effects: gray, Transition: tr}, soft, 0, TransitionFilter, AnimatedValues{}) != nil {
		t.Error("grayscale to blur started a transition")
	}
}
