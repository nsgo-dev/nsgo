package ios

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// backPreviewEdgeWidth is the leading-edge activation band in points for
	// starting an interactive back-gesture preview (left edge in LTR, right
	// edge in RTL).
	backPreviewEdgeWidth = 28.0
	// backPreviewParallax is how far an unshifted uncovered layer starts tucked
	// toward the leading edge (30% of the moving layer's width), matching
	// UIKit's interactive pop parallax.
	backPreviewParallax = 0.30
	// backPreviewShadowOpacity, backPreviewShadowRadius, and
	// backPreviewShadowOffset give the sliding layer a subtle leading-edge drop
	// shadow over the uncovered layer when the view does not paint its own.
	backPreviewShadowOpacity = 0.16
	backPreviewShadowRadius  = 10.0
	backPreviewShadowOffset  = 3.0
	// backPreviewCommitProgress and velocity thresholds match UIKit's
	// interactive pop gesture: releasing past halfway or flicking inward past
	// 500 pt/s commits, while flicking back toward the edge cancels.
	backPreviewCommitProgress = 0.50
	backPreviewCommitVelocity = 500.0
	backPreviewCancelVelocity = -500.0
	// backPreviewSettle durations keep short cancels brisk and full-width
	// finishes smooth without dragging.
	backPreviewMinSettle  = 120 * time.Millisecond
	backPreviewMaxSettle  = 300 * time.Millisecond
	backPreviewFullSettle = 320 * time.Millisecond
	// UIRectEdge constants from UIKit.
	backPreviewRectEdgeLeft  = uint(1 << 1)
	backPreviewRectEdgeRight = uint(1 << 3)
)

// backPreviewEdge returns the UIRectEdge for the leading back-gesture edge:
// left in LTR and right in RTL.
func backPreviewEdge(rtl bool) uint {
	if rtl {
		return backPreviewRectEdgeRight
	}
	return backPreviewRectEdgeLeft
}

// backPreviewTouchAtEdge reports whether a touch at x within a surface of
// width points lies in the leading back-gesture edge band.
func backPreviewTouchAtEdge(x, width float64, rtl bool) bool {
	if width <= 0 || math.IsNaN(x) || math.IsNaN(width) {
		return false
	}
	band := min(backPreviewEdgeWidth, width)
	if rtl {
		return x >= width-band && x <= width
	}
	return x >= 0 && x <= band
}

// backPreviewDirection returns +1 for LTR (left-to-right swipe) and -1 for RTL
// (right-to-left swipe).
func backPreviewDirection(rtl bool) float64 {
	if rtl {
		return -1
	}
	return 1
}

// backPreviewShouldBeginDrag reports whether an edge pan's initial translation
// (falling back to velocity when zero) moves inward along the leading back edge
// and is predominantly horizontal.
func backPreviewShouldBeginDrag(dx, dy, vx, vy float64, rtl bool) bool {
	x, y := dx, dy
	if x == 0 && y == 0 {
		x, y = vx, vy
	}
	if x == 0 && y == 0 {
		return true
	}
	dir := backPreviewDirection(rtl)
	return dir*x > 0 && math.Abs(x) >= math.Abs(y)
}

func clampUnit(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// backPreviewProgress converts a horizontal translation tx across width into
// clamped progress in [0, 1] along the leading back-gesture direction.
func backPreviewProgress(tx, width float64, rtl bool) float64 {
	if width <= 0 || math.IsNaN(tx) || math.IsNaN(width) {
		return 0
	}
	return clampUnit(backPreviewDirection(rtl) * tx / width)
}

// backPreviewShouldCommit decides whether lifting or cancelling a back preview
// gesture completes the back action or settles back to rest.
func backPreviewShouldCommit(cancelled bool, progress, vx float64, rtl bool) bool {
	if cancelled {
		return false
	}
	p := clampUnit(progress)
	v := backPreviewDirection(rtl) * vx
	if !math.IsNaN(v) {
		if v >= backPreviewCommitVelocity && p > 0 {
			return true
		}
		if v <= backPreviewCancelVelocity {
			return false
		}
	}
	return p >= backPreviewCommitProgress
}

// backPreviewVisual holds the computed per-frame layer properties for an
// interactive back-gesture preview.
type backPreviewVisual struct {
	MovingX       float64
	UncoveredX    float64
	ScrimOpacity  float32
	ShadowOpacity float32
	ShadowOffsetX float64
	ShadowRadius  float64
}

// backPreviewVisualAt computes the moving layer translation, uncovered layer
// parallax/restoration translation, optional scrim opacity, and subtle edge
// shadow for progress in [0, 1].
func backPreviewVisualAt(progress, width float64, rtl bool, movingBaseX, uncoveredBaseX float64, scrimBaseOpacity float32, movingHasShadow bool) backPreviewVisual {
	p := clampUnit(progress)
	dir := backPreviewDirection(rtl)
	movingX := movingBaseX + dir*p*width
	uncoveredStart := uncoveredBaseX
	if uncoveredStart == 0 {
		uncoveredStart = -dir * backPreviewParallax * width
	}
	uncoveredX := uncoveredStart * (1 - p)
	scrimOpacity := float32(clampUnit(float64(scrimBaseOpacity) * (1 - p)))
	var shadowOpacity float32
	var shadowOffsetX, shadowRadius float64
	if !movingHasShadow {
		shadowOpacity = float32(backPreviewShadowOpacity * (1 - p))
		shadowOffsetX = -backPreviewShadowOffset * dir
		shadowRadius = backPreviewShadowRadius
	}
	return backPreviewVisual{
		MovingX:       movingX,
		UncoveredX:    uncoveredX,
		ScrimOpacity:  scrimOpacity,
		ShadowOpacity: shadowOpacity,
		ShadowOffsetX: shadowOffsetX,
		ShadowRadius:  shadowRadius,
	}
}

// backPreviewSettle drives the ease-out completion or cancellation settle
// animation on the surface's display link.
type backPreviewSettle struct {
	Active   bool
	Commit   bool
	From, To float64
	Start    time.Duration
	Duration time.Duration
}

// newBackPreviewSettle starts a settle animation from progress toward 1 (on
// commit) or 0 (on cancel). Reduced motion or already-settled progress finishes
// immediately with Duration == 0.
func newBackPreviewSettle(from float64, commit, reducedMotion bool, now time.Duration) backPreviewSettle {
	p := clampUnit(from)
	to := 0.0
	if commit {
		to = 1.0
	}
	rem := math.Abs(to - p)
	var dur time.Duration
	if !reducedMotion && rem > 1e-3 {
		dur = time.Duration(float64(backPreviewFullSettle) * rem)
		if dur < backPreviewMinSettle {
			dur = backPreviewMinSettle
		} else if dur > backPreviewMaxSettle {
			dur = backPreviewMaxSettle
		}
	}
	return backPreviewSettle{
		Active:   true,
		Commit:   commit,
		From:     p,
		To:       to,
		Start:    now,
		Duration: dur,
	}
}

// at samples the settle animation at now using a cubic ease-out curve.
func (st backPreviewSettle) at(now time.Duration) (progress float64, done bool) {
	if !st.Active || st.Duration <= 0 {
		return st.To, true
	}
	elapsed := now - st.Start
	if elapsed <= 0 {
		return st.From, false
	}
	if elapsed >= st.Duration {
		return st.To, true
	}
	u := float64(elapsed) / float64(st.Duration)
	inv := 1 - u
	eased := 1 - inv*inv*inv
	return st.From + (st.To-st.From)*eased, false
}

// isBackPreviewItem reports whether it names an app's own BackOptions.Preview
// moving and uncovered views (distinct from a core.Stack screen or modal).
func isBackPreviewItem(it driver.MountItem) bool {
	return it.Kind == driver.ItemBackPreview && it.ID != 0 && it.Uncovered != 0 && it.ID != it.Uncovered
}
