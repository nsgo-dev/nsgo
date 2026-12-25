//go:build darwin && !ios

package macos

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestPressesFollowAMovingClipPath checks that a clip path transition moves the area a press reaches with the clip path drawn, not ahead to the one it ends at.
func TestPressesFollowAMovingClipPath(t *testing.T) {
	s := &surface{}
	from := driver.ViewStyle{Effects: &driver.Effects{ClipPath: &driver.ClipPath{}}}
	to := driver.ViewStyle{Effects: &driver.Effects{ClipPath: &driver.ClipPath{Fractions: driver.Edges{Left: 0.5}}},
		Transition: driver.Transition{Duration: time.Hour, Properties: driver.TransitionClipPath}}
	v := &view{style: &to, surface: s}
	v.effectTr = driver.StartStyleTransition(nil, from, to, s.clock(), driver.TransitionFilter|driver.TransitionClipPath, driver.AnimatedValues{})
	if v.effectTr == nil {
		t.Fatal("no clip path transition started")
	}
	if got := v.shownClipPath(); got == nil || got.Fractions.Left > 0.01 {
		t.Errorf("shown clip path %+v, want the one the transition starts from", got)
	}
	v.effectTr = nil
	if got := v.shownClipPath(); got == nil || got.Fractions.Left != 0.5 {
		t.Errorf("clip path without a transition %+v, want the style's", got)
	}
}
