package linux

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestApplyOvershootDelta(t *testing.T) {
	// Normal movement inside bounds produces zero overshoot.
	off, over := applyOvershootDelta(200, 0, 25, 0, 1000, true)
	if off != 225 || over != 0 {
		t.Fatalf("mid-scroll = (%v, %v), want (225, 0)", off, over)
	}

	// Crossing the end clamps offset to hi and absorbs excess into overshoot.
	off, over = applyOvershootDelta(990, 0, 25, 0, 1000, true)
	if off != 1000 || over != 15 {
		t.Fatalf("cross end = (%v, %v), want (1000, 15)", off, over)
	}

	// Further pushing clamps overshoot at MAX_OVERSHOOT_DISTANCE (100).
	off, over = applyOvershootDelta(1000, 85, 50, 0, 1000, true)
	if off != 1000 || over != touchpadMaxOvershoot {
		t.Fatalf("saturate end = (%v, %v), want (1000, 100)", off, over)
	}

	// Reversing shrinks overshoot before moving content back from the edge.
	off, over = applyOvershootDelta(1000, 40, -15, 0, 1000, true)
	if off != 1000 || over != 25 {
		t.Fatalf("pull back within overshoot = (%v, %v), want (1000, 25)", off, over)
	}
	off, over = applyOvershootDelta(1000, 25, -45, 0, 1000, true)
	if off != 980 || over != 0 {
		t.Fatalf("pull back into content = (%v, %v), want (980, 0)", off, over)
	}

	// Leading edge with negative ContentInset clamps offset to lo and overshoots negatively.
	off, over = applyOvershootDelta(-40, 0, -25, -50, 1000, true)
	if off != -50 || over != -15 {
		t.Fatalf("cross start = (%v, %v), want (-50, -15)", off, over)
	}
	off, over = applyOvershootDelta(-50, -90, -40, -50, 1000, true)
	if off != -50 || over != -touchpadMaxOvershoot {
		t.Fatalf("saturate start = (%v, %v), want (-50, -100)", off, over)
	}

	// NoBounces / ReduceMotion suppresses overshoot completely.
	off, over = applyOvershootDelta(990, 0, 25, 0, 1000, false)
	if off != 1000 || over != 0 {
		t.Fatalf("no-bounces = (%v, %v), want (1000, 0)", off, over)
	}

	// Non-scrollable content (hi <= lo) never overshoots.
	off, over = applyOvershootDelta(0, 0, 25, 0, 0, true)
	if off != 0 || over != 0 {
		t.Fatalf("non-scrollable = (%v, %v), want (0, 0)", off, over)
	}
}

func TestOvershootSpringMatchesGTK4Physics(t *testing.T) {
	t0 := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)

	t.Run("drag_release_zero_velocity", func(t *testing.T) {
		var s scrollOvershoot
		s.setDrag(false, 80, true, t0)
		if !s.release(0, 0, t0) {
			t.Fatal("release did not start spring")
		}
		// Exact GTK4 critically damped curve: pos(t) = x0 * (1 + 10*t) * exp(-10*t).
		for _, ms := range []int{50, 100, 250, 500} {
			sec := float64(ms) / 1000
			want := 80 * (1 + touchpadOvershootGamma*sec) * math.Exp(-touchpadOvershootGamma*sec)
			changed, keep := s.step(t0.Add(time.Duration(ms)*time.Millisecond), false)
			if !changed || !keep {
				t.Fatalf("at %dms: changed=%v keep=%v, want true/true", ms, changed, keep)
			}
			if math.Abs(s.y.pos-want) > 1e-6 {
				t.Errorf("at %dms: pos = %v, want %v", ms, s.y.pos, want)
			}
		}
		// Settles cleanly to 0 well within 1.5s.
		changed, keep := s.step(t0.Add(1500*time.Millisecond), false)
		if !changed || keep || s.y.pos != 0 || s.active() {
			t.Fatalf("after settle: changed=%v keep=%v pos=%v active=%v", changed, keep, s.y.pos, s.active())
		}
	})

	t.Run("edge_impact_bloom_and_cap", func(t *testing.T) {
		// Moderate impact velocity stays below MAX_OVERSHOOT_DISTANCE and peaks at t = 1/gamma = 100ms.
		var s scrollOvershoot
		_, keep := s.hitEdge(false, 1000, t0, t0.Add(100*time.Millisecond))
		if !keep {
			t.Fatal("impact spring ended too early")
		}
		wantPeak := 1000 / (touchpadOvershootGamma * math.E)
		if math.Abs(s.y.pos-wantPeak) > 1e-5 {
			t.Fatalf("peak at 100ms = %v, want %v", s.y.pos, wantPeak)
		}

		// Huge impact velocity caps strictly at MAX_OVERSHOOT_DISTANCE (100).
		var fast scrollOvershoot
		fast.hitEdge(false, 20000, t0, t0)
		maxPos := 0.0
		for ms := 0; ms <= 1500; ms += 5 {
			fast.step(t0.Add(time.Duration(ms)*time.Millisecond), false)
			if fast.y.pos > maxPos {
				maxPos = fast.y.pos
			}
			if fast.y.pos > touchpadMaxOvershoot+1e-6 || fast.y.pos < 0 {
				t.Fatalf("at %dms: pos = %v out of [0, %v]", ms, fast.y.pos, touchpadMaxOvershoot)
			}
		}
		if math.Abs(maxPos-touchpadMaxOvershoot) > 0.25 {
			t.Fatalf("max fast impact overshoot = %v, want ~%v", maxPos, touchpadMaxOvershoot)
		}
		if fast.active() || fast.y.pos != 0 {
			t.Fatalf("fast impact did not settle: active=%v pos=%v", fast.active(), fast.y.pos)
		}

		// Existing overshoot + huge velocity in same direction also stays <= 100.
		var combined scrollOvershoot
		combined.setDrag(true, -60, true, t0)
		combined.release(-10000, 0, t0)
		minPos := 0.0
		for ms := 0; ms <= 1500; ms += 5 {
			combined.step(t0.Add(time.Duration(ms)*time.Millisecond), false)
			if combined.x.pos < minPos {
				minPos = combined.x.pos
			}
			if combined.x.pos < -touchpadMaxOvershoot-1e-6 || combined.x.pos > 0 {
				t.Fatalf("at %dms: x.pos = %v out of [-%v, 0]", ms, combined.x.pos, touchpadMaxOvershoot)
			}
		}
		if math.Abs(minPos-(-touchpadMaxOvershoot)) > 0.25 {
			t.Fatalf("min combined overshoot = %v, want ~-%v", minPos, touchpadMaxOvershoot)
		}
	})

	t.Run("reverse_velocity_never_crosses_opposite_edge", func(t *testing.T) {
		var s scrollOvershoot
		s.setDrag(false, 50, true, t0)
		s.release(0, -2500, t0)
		for ms := 1; ms <= 300; ms++ {
			_, keep := s.step(t0.Add(time.Duration(ms)*time.Millisecond), false)
			if s.y.pos < 0 {
				t.Fatalf("at %dms: overshoot crossed to negative (%v)", ms, s.y.pos)
			}
			if !keep {
				break
			}
		}
		if s.active() || s.y.pos != 0 {
			t.Fatalf("reverse spring did not settle cleanly: active=%v pos=%v", s.active(), s.y.pos)
		}
	})

	t.Run("holding_and_non_gesture_idle_settle", func(t *testing.T) {
		var held scrollOvershoot
		held.setDrag(false, 40, true, t0)
		if changed, keep := held.step(t0.Add(time.Second), true); changed || keep || held.y.pos != 40 {
			t.Fatalf("held gesture mutated or ticked: changed=%v keep=%v pos=%v", changed, keep, held.y.pos)
		}

		// Outside scroll-begin..scroll-end, overshoot waits touchpadOvershootIdle then springs back.
		var idle scrollOvershoot
		idle.setDrag(false, 40, false, t0)
		if changed, keep := idle.step(t0.Add(25*time.Millisecond), false); changed || !keep || idle.y.pos != 40 {
			t.Fatalf("before idle timeout: changed=%v keep=%v pos=%v", changed, keep, idle.y.pos)
		}
		if changed, keep := idle.step(t0.Add(150*time.Millisecond), false); !changed || !keep || idle.y.pos >= 40 || idle.y.pos <= 0 {
			t.Fatalf("mid idle spring: changed=%v keep=%v pos=%v", changed, keep, idle.y.pos)
		}
		if _, keep := idle.step(t0.Add(2*time.Second), false); keep || idle.active() {
			t.Fatalf("after idle spring: keep=%v active=%v", keep, idle.active())
		}
	})
}

func TestOvershootLayers(t *testing.T) {
	vp := driver.Size{Width: 300, Height: 400}
	if got := overshootLayers(vp, driver.Point{}, false); len(got) != 0 {
		t.Fatalf("zero overshoot produced %d layers", len(got))
	}
	if got := overshootLayers(driver.Size{}, driver.Point{Y: 50}, false); len(got) != 0 {
		t.Fatalf("empty viewport produced %d layers", len(got))
	}

	// Bottom edge at full overshoot (100pt): broad 50pt + crisp 3pt radial layers at Y = Height.
	bottom := overshootLayers(vp, driver.Point{Y: 100}, false)
	if len(bottom) != 2 {
		t.Fatalf("bottom layers = %d, want 2", len(bottom))
	}
	if bottom[0].box != (driver.Bounds{Origin: driver.Point{X: 0, Y: 350}, Size: driver.Size{Width: 300, Height: 50}}) ||
		bottom[0].center != (driver.Point{X: 150, Y: 400}) || bottom[0].hradius != 150 || bottom[0].vradius != 50 {
		t.Fatalf("bottom broad layer = %+v", bottom[0])
	}
	if bottom[1].box != (driver.Bounds{Origin: driver.Point{X: 0, Y: 397}, Size: driver.Size{Width: 300, Height: 3}}) ||
		bottom[1].center != (driver.Point{X: 150, Y: 400}) || bottom[1].vradius != 3 || bottom[1].stopCount != 3 {
		t.Fatalf("bottom edge layer = %+v", bottom[1])
	}
	if bottom[0].stops[0].color != driver.RGBA(0x000000, 0.07) {
		t.Fatalf("light mode color = %#x, want %#x", bottom[0].stops[0].color, driver.RGBA(0x000000, 0.07))
	}

	// Dark mode top + left (2D corner): 4 layers with light translucent tint.
	corner := overshootLayers(vp, driver.Point{X: -60, Y: -80}, true)
	if len(corner) != 4 {
		t.Fatalf("corner layers = %d, want 4", len(corner))
	}
	if corner[0].box.Origin != (driver.Point{X: 0, Y: 0}) || corner[0].box.Size.Height != 40 || corner[0].center != (driver.Point{X: 150, Y: 0}) {
		t.Fatalf("top layer = %+v", corner[0])
	}
	if corner[2].box.Origin != (driver.Point{X: 0, Y: 0}) || corner[2].box.Size.Width != 30 || corner[2].center != (driver.Point{X: 0, Y: 200}) {
		t.Fatalf("left layer = %+v", corner[2])
	}
	if corner[0].stops[0].color != driver.RGBA(0xffffff, 0.08) {
		t.Fatalf("dark mode color = %#x, want %#x", corner[0].stops[0].color, driver.RGBA(0xffffff, 0.08))
	}
}
