package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMacScrollFollowSingleAxisIgnoresCrossAxisShrink(t *testing.T) {
	var f macScrollFollow
	start, end := scrollFollowLimits(false, false, 0, 0, 0, 1224)

	// Vertical scroll view shrinking only in width: a stray X target must not activate follow.
	applyTo, applied, active, hadMoved := f.scrollTo(
		driver.Point{X: 500, Y: 1000}, false, false, false, false,
		start, end,
		true, [2]float64{800, 776}, [2]float64{400, 776},
	)
	if active || applied != 1 || hadMoved || applyTo != (driver.Point{Y: 1000}) {
		t.Fatalf("cross-axis shrink = (%v, %d, %v, %v), want ({0 1000}, 1, false, false)", applyTo, applied, active, hadMoved)
	}

	// Horizontal scroll view shrinking in width tracks X and ignores Y.
	hStart, hEnd := scrollFollowLimits(true, false, 0, 900, 0, 0)
	applyTo, applied, active, hadMoved = f.scrollTo(
		driver.Point{X: 1200, Y: 999}, false, false, true, false,
		hStart, hEnd,
		true, [2]float64{600, 400}, [2]float64{300, 400},
	)
	if !active || applied != 0 || hadMoved || applyTo != (driver.Point{X: 900}) {
		t.Fatalf("horizontal shrink = (%v, %d, %v, %v), want ({900 0}, 0, true, false)", applyTo, applied, active, hadMoved)
	}
	f.recordMove(true)

	// Cross-axis ScrollBy delta does not corrupt X target; main-axis delta shifts it.
	if !f.scrollBy(driver.Point{X: 60, Y: 500}, true, false) {
		t.Fatal("scrollBy should be absorbed by active horizontal follow")
	}

	hStart, hEnd = scrollFollowLimits(true, false, 0, 1260, 0, 0)
	applyTo, applied, active, cancelled, hadMoved := f.step(
		hStart, hEnd,
		false, [2]float64{300, 400}, [2]float64{300, 400},
		false,
	)
	if active || cancelled || !hadMoved || applied != 2 || applyTo != (driver.Point{X: 1260}) {
		t.Fatalf("horizontal settle = (%v, %d, %v, %v, %v), want ({1260 0}, 2, false, false, true)", applyTo, applied, active, cancelled, hadMoved)
	}
}

func TestMacScrollFollowZoomingTracksBothAxes(t *testing.T) {
	var f macScrollFollow
	start, end := scrollFollowLimits(false, true, 0, 600, 0, 800)

	applyTo, applied, active, _ := f.scrollTo(
		driver.Point{X: 900, Y: 1100}, false, false, false, true,
		start, end,
		true, [2]float64{600, 600}, [2]float64{300, 300},
	)
	if !active || applied != 0 || applyTo != (driver.Point{X: 600, Y: 800}) {
		t.Fatalf("zoom initial = (%v, %d, %v), want ({600 800}, 0, true)", applyTo, applied, active)
	}
	f.recordMove(true)

	// Mid step: X already fits (endX=900), Y still shrinking (endY=950 < 1100).
	start, end = scrollFollowLimits(false, true, 0, 900, 0, 950)
	applyTo, applied, active, cancelled, _ := f.step(
		start, end,
		true, [2]float64{300, 450}, [2]float64{300, 300},
		false,
	)
	if !active || cancelled || applied != 0 || applyTo != (driver.Point{X: 900, Y: 950}) {
		t.Fatalf("zoom mid = (%v, %d, %v, %v), want ({900 950}, 0, true, false)", applyTo, applied, active, cancelled)
	}

	// Final step: both axes reach target.
	start, end = scrollFollowLimits(false, true, 0, 900, 0, 1100)
	applyTo, applied, active, cancelled, hadMoved := f.step(
		start, end,
		false, [2]float64{300, 300}, [2]float64{300, 300},
		false,
	)
	if active || cancelled || !hadMoved || applied != 1 || applyTo != (driver.Point{X: 900, Y: 1100}) {
		t.Fatalf("zoom final = (%v, %d, %v, %v, %v), want ({900 1100}, 1, false, false, true)", applyTo, applied, active, cancelled, hadMoved)
	}
}

func TestMacScrollFollowVirtualThumbDragAndUserBusyCancel(t *testing.T) {
	var f macScrollFollow
	start, end := scrollFollowLimits(false, false, 0, 0, 0, 1224)

	// Virtual thumb drag window-jump ScrollTo never activates follow.
	applyTo, applied, active, hadMoved := f.scrollTo(
		driver.Point{Y: 1544}, false, true, false, false,
		start, end,
		true, [2]float64{800, 776}, [2]float64{800, 456},
	)
	if active || applied != 1 || hadMoved || applyTo != (driver.Point{Y: 1224}) {
		t.Fatalf("draggingVirtual scrollTo = (%v, %d, %v, %v), want ({0 1224}, 1, false, false)", applyTo, applied, active, hadMoved)
	}

	// Activate follow, then userBusy during step cancels and flushes deferred count without claiming hadMoved.
	_, _, active, _ = f.scrollTo(
		driver.Point{Y: 1544}, false, false, false, false,
		start, end,
		true, [2]float64{800, 776}, [2]float64{800, 456},
	)
	if !active {
		t.Fatal("expected follow to activate")
	}
	f.recordMove(true)
	f.scrollBy(driver.Point{Y: 20}, false, false)

	_, applied, active, cancelled, hadMoved := f.step(
		start, [2]float64{0, 1400},
		true, [2]float64{800, 600}, [2]float64{800, 456},
		true,
	)
	if active || !cancelled || hadMoved || applied != 2 {
		t.Fatalf("userBusy step = (applied=%d, active=%v, cancelled=%v, hadMoved=%v), want (2, false, true, false)", applied, active, cancelled, hadMoved)
	}
	if f.active() {
		t.Fatal("follow remained active after userBusy cancel")
	}
}

func TestMacScrollFollowPreservesHadMovedAcrossSupersedingScrollTo(t *testing.T) {
	var f macScrollFollow
	start, end := scrollFollowLimits(false, false, 0, 0, 0, 1224)

	_, _, active, _ := f.scrollTo(
		driver.Point{Y: 1544}, false, false, false, false,
		start, end,
		true, [2]float64{800, 776}, [2]float64{800, 456},
	)
	if !active {
		t.Fatal("expected follow to activate")
	}
	f.recordMove(true)

	// Superseding in-range ScrollTo flushes pending count and returns hadMoved=true so EventScrollEnd is not lost.
	applyTo, applied, active, hadMoved := f.scrollTo(
		driver.Point{Y: 1224}, false, false, false, false,
		start, end,
		true, [2]float64{800, 776}, [2]float64{800, 456},
	)
	if active || applied != 2 || !hadMoved || applyTo != (driver.Point{Y: 1224}) {
		t.Fatalf("superseding scrollTo = (%v, %d, %v, %v), want ({0 1224}, 2, false, true)", applyTo, applied, active, hadMoved)
	}
}
