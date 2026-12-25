package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollResizeFollowTracksShrinkingViewportToEnd(t *testing.T) {
	var f ScrollResizeFollow
	const contentH = 2000.0
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	// Viewport is still at 776 while animating down to 456; ScrollToEnd asks for 1544.
	applyTo, applied, active := f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, contentH - 776},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{0, 1224} {
		t.Fatalf("initial ScrollTo = (%v, %d, %v), want ([0 1224], 0, true)", applyTo, applied, active)
	}

	// Intermediate animation frame at h=600: offset advances to 1400, applied stays deferred.
	applyTo, applied, active = f.Step(
		start, [2]float64{0, contentH - 600},
		true, [2]float64{800, 600}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{0, 1400} {
		t.Fatalf("mid Step = (%v, %d, %v), want ([0 1400], 0, true)", applyTo, applied, active)
	}

	// Final animation frame: motion settled at h=456, offset lands at 1544 and flushes applied.
	applyTo, applied, active = f.Step(
		start, [2]float64{0, contentH - 456},
		false, targetSize, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{0, 1544} {
		t.Fatalf("final Step = (%v, %d, %v), want ([0 1544], 1, false)", applyTo, applied, active)
	}
}

func TestScrollResizeFollowTracksHorizontalShrink(t *testing.T) {
	var f ScrollResizeFollow
	const contentW = 1500.0
	start := [2]float64{0, 0}
	targetSize := [2]float64{300, 400}

	applyTo, applied, active := f.ScrollTo(
		driver.Point{X: 1200}, false,
		start, [2]float64{contentW - 600, 0},
		true, [2]float64{600, 400}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{900, 0} {
		t.Fatalf("initial horizontal ScrollTo = (%v, %d, %v), want ([900 0], 0, true)", applyTo, applied, active)
	}

	applyTo, applied, active = f.Step(
		start, [2]float64{contentW - 300, 0},
		false, targetSize, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{1200, 0} {
		t.Fatalf("final horizontal Step = (%v, %d, %v), want ([1200 0], 1, false)", applyTo, applied, active)
	}
}

func TestScrollResizeFollowPreservesOrderAcrossScrollByAndRetarget(t *testing.T) {
	var f ScrollResizeFollow
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	_, applied, active := f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active || applied != 0 {
		t.Fatalf("initial ScrollTo = (%d, %v), want (0, true)", applied, active)
	}

	// Row measurement above viewport shifts content and target by +40 mid-animation.
	if !f.ScrollBy(driver.Point{Y: 40}) {
		t.Fatal("ScrollBy should be absorbed by active follow")
	}

	// Another ScrollToEnd arrives while still shrinking.
	applyTo, applied, active := f.ScrollTo(
		driver.Point{Y: 1620}, false,
		start, [2]float64{0, 1340},
		true, [2]float64{800, 700}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{0, 1340} {
		t.Fatalf("second ScrollTo = (%v, %d, %v), want ([0 1340], 0, true)", applyTo, applied, active)
	}

	// Layout motion retargets to grow back to 776.
	applyTo, applied, active = f.Step(
		start, [2]float64{0, 1440},
		true, [2]float64{800, 600}, [2]float64{800, 776},
	)
	if active || applied != 3 || applyTo != [2]float64{0, 1440} {
		t.Fatalf("retarget to grow = (%v, %d, %v), want ([0 1440], 3, false)", applyTo, applied, active)
	}
}

func TestScrollResizeFollowStopsOnAnimatedInRangeOrCancel(t *testing.T) {
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	// Animated ScrollTo never defers.
	var f ScrollResizeFollow
	applyTo, applied, active := f.ScrollTo(
		driver.Point{Y: 1544}, true,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{0, 1224} {
		t.Fatalf("animated ScrollTo = (%v, %d, %v), want ([0 1224], 1, false)", applyTo, applied, active)
	}

	// In-range ScrollTo supersedes and flushes an active follow immediately.
	_, _, active = f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active {
		t.Fatal("expected follow to activate")
	}
	applyTo, applied, active = f.ScrollTo(
		driver.Point{Y: 0}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if active || applied != 2 || applyTo != [2]float64{0, 0} {
		t.Fatalf("reset to top = (%v, %d, %v), want ([0 0], 2, false)", applyTo, applied, active)
	}

	// User drag cancel flushes deferred commands.
	_, _, active = f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active {
		t.Fatal("expected follow to activate before cancel")
	}
	f.ScrollBy(driver.Point{Y: 20})
	if flushed := f.Cancel(); flushed != 2 {
		t.Fatalf("Cancel() = %d, want 2", flushed)
	}
	if flushed := f.Cancel(); flushed != 0 {
		t.Fatalf("second Cancel() = %d, want 0", flushed)
	}
}

func TestScrollResizeFollowCompletesEarlyWhenMidwayTargetFits(t *testing.T) {
	var f ScrollResizeFollow
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	_, _, active := f.ScrollTo(
		driver.Point{Y: 1350}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active {
		t.Fatal("expected follow to activate for 1350 > 1224")
	}

	// Still shrinking (h=600 -> 456), but end.Y=1400 already accommodates 1350.
	applyTo, applied, active := f.Step(
		start, [2]float64{0, 1400},
		true, [2]float64{800, 600}, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{0, 1350} {
		t.Fatalf("early fit = (%v, %d, %v), want ([0 1350], 1, false)", applyTo, applied, active)
	}
}
