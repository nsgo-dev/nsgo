//go:build darwin && !ios

package macos

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// styledSurface returns a surface with a 120 by 80 view of style vs, and a way to give it another style and size.
func styledSurface(t *testing.T, vs driver.ViewStyle) (*surface, func(driver.ViewStyle, driver.Points)) {
	s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil), epoch: time.Now()}
	frame := func(w driver.Points) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: w, Height: 80}}}
	}
	s.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemCreate, ID: 1, View: driver.KindView}, frame(120), {Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &vs}}})
	return s, func(vs driver.ViewStyle, w driver.Points) {
		s.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{frame(w), {Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &vs}}})
	}
}

func closeStyledSurface(s *surface) {
	s.delete(s.views[1], false)
	s.stopTicking()
	invalidate(&s.link)
	s.native.Send(selRelease)
}

func layerAnimation(s *surface, key string) objc.ID {
	return s.views[1].native.Send(selLayer).Send(sel("animationForKey:"), apple.NSString("nsgo."+key))
}

// TestReducedMotionStyles checks that a style's transition shows at once under reduced motion.
func TestReducedMotionStyles(t *testing.T) {
	onMain(func() {
		loadAppKit()
		for _, reduced := range []bool{false, true} {
			vs := driver.DefaultViewStyle
			vs.Transition = driver.Transition{Duration: time.Second}
			s, set := styledSurface(t, vs)
			s.env.ReduceMotion = reduced
			vs.Opacity, vs.Transform.TranslateX = 0.25, 40
			set(vs, 120)
			for _, k := range []string{"opacity", "transform"} {
				if runs := layerAnimation(s, k) != 0; runs == reduced {
					t.Errorf("reduced motion %v: %s animates: %v", reduced, k, runs)
				}
			}
			closeStyledSurface(s)
		}
	})
}

// TestKeyframesSurviveStyleChanges checks that a new opacity or size leaves an endless animation where it is and does not play a finished one again.
func TestKeyframesSurviveStyleChanges(t *testing.T) {
	onMain(func() {
		loadAppKit()
		for _, change := range []struct {
			name    string
			opacity float32
			width   driver.Points
		}{{"opacity", 0.5, 120}, {"size", 1, 200}} {
			vs := driver.DefaultViewStyle
			vs.Animation = driver.KeyframeAnimation{Iterations: 1, Duration: 50 * time.Millisecond, Keyframes: driver.KeyframesPing}
			s, set := styledSurface(t, vs)
			if layerAnimation(s, "kf.transform") == 0 {
				t.Fatal("the animation did not start")
			}
			time.Sleep(80 * time.Millisecond)
			// A layer in no window keeps its animation, so end it as Core Animation does.
			s.views[1].native.Send(selLayer).Send(sel("removeAllAnimations"))
			vs.Opacity = change.opacity
			set(vs, change.width)
			if layerAnimation(s, "kf.transform") != 0 {
				t.Errorf("a new %s plays the finished animation again", change.name)
			}
			closeStyledSurface(s)

			vs = driver.DefaultViewStyle
			vs.Animation = driver.KeyframeAnimation{Iterations: 1, Duration: 50 * time.Millisecond, Keyframes: driver.KeyframesPing, Fill: driver.FillForwards}
			s, set = styledSurface(t, vs)
			start := objc.Send[float64](layerAnimation(s, "kf.transform"), sel("beginTime"))
			time.Sleep(80 * time.Millisecond)
			vs.Opacity = change.opacity
			set(vs, change.width)
			if a := layerAnimation(s, "kf.transform"); a == 0 {
				t.Errorf("a new %s drops the last step a forwards fill holds", change.name)
			} else if at := objc.Send[float64](a, sel("beginTime")); at == 0 || start != 0 && at != start {
				t.Errorf("a new %s begins the held animation at %v, first %v", change.name, at, start)
			}
			closeStyledSurface(s)

			vs = driver.DefaultViewStyle
			vs.Animation = driver.KeyframeAnimation{Keyframes: driver.KeyframesSpin, Delay: time.Second}
			s, set = styledSurface(t, vs)
			began := objc.Send[float64](layerAnimation(s, "kf.transform"), sel("beginTime"))
			time.Sleep(50 * time.Millisecond)
			vs.Opacity = change.opacity
			set(vs, change.width)
			if at := objc.Send[float64](layerAnimation(s, "kf.transform"), sel("beginTime")); at != began {
				t.Errorf("a new %s moves the endless animation's start from %v to %v", change.name, began, at)
			}
			closeStyledSurface(s)
		}
	})
}

// TestReducedMotionKeyframes checks that running keyframes stop when reduced motion turns on, and that only endless ones resume.
func TestReducedMotionKeyframes(t *testing.T) {
	onMain(func() {
		loadAppKit()
		for _, iterations := range []int{0, 1} {
			vs := driver.DefaultViewStyle
			vs.Animation = driver.KeyframeAnimation{Keyframes: driver.KeyframesSpin, Iterations: iterations}
			s, _ := styledSurface(t, vs)
			reduce := func(on bool) bool {
				s.env.ReduceMotion = on
				s.reviseKeyframes()
				return layerAnimation(s, "kf.transform") != 0
			}
			if reduce(true) {
				t.Errorf("iterations %d: keyframes run after reduced motion turned on", iterations)
			}
			if runs := reduce(false); runs != (iterations == 0) {
				t.Errorf("iterations %d: keyframes run after reduced motion turned off: %v", iterations, runs)
			}
			closeStyledSurface(s)
		}
		vs := driver.DefaultViewStyle
		vs.Animation = driver.KeyframeAnimation{Keyframes: driver.KeyframesPing, Iterations: 1, Fill: driver.FillForwards}
		s, _ := styledSurface(t, vs)
		defer closeStyledSurface(s)
		for _, on := range []bool{true, false} {
			s.env.ReduceMotion = on
			s.reviseKeyframes()
		}
		a := layerAnimation(s, "kf.transform")
		if a == 0 {
			t.Fatal("the last step a forwards fill holds is gone after reduced motion turned off")
		}
		// It takes a second from beginTime, which must lie that far back.
		if ends := objc.Send[float64](a, sel("beginTime")) + 1; ends > apple.MediaTime().Seconds() {
			t.Error("the animation that fills forwards plays again")
		}
	})
}
