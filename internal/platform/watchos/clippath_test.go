package watchos

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLookCarriesClipPathAndBlur(t *testing.T) {
	t0 := time.Unix(100, 0)
	var tr watchTree
	tr.epoch = t0
	n := tr.createNode(driver.KindView, 1)
	tr.setRootNode(1)
	tr.setNodeFrame(n, rectBounds(0, 0, 100, 40), nil, t0)
	st := driver.DefaultViewStyle
	st.Effects = &driver.Effects{
		Filters:  []driver.Filter{{Kind: driver.FilterBlur, Amount: 3}, {Kind: driver.FilterGrayscale, Amount: 1}},
		ClipPath: &driver.ClipPath{Insets: driver.Edges{Top: 4}, Fractions: driver.Edges{Left: .1}, Radii: driver.Corners{TopLeft: 6, BottomRight: 2}},
	}
	tr.setNodeStyle(n, &st, t0, false)
	tr.flushNodeLooks(t0)
	l, ok := lastLookOp(takeOps(t, &tr), n.hostID)
	if !ok || !l.clipPath || l.pathRect != rectBounds(10, 4, 90, 36) || l.pathRadii != [4]float64{6, 0, 2, 0} || l.blur != 3 {
		t.Fatalf("look = %+v, want the clip path at 10, 4, 90 × 36 with its corners and a blur of 3", l)
	}
}

func TestStyleTransitionMovesBlurAndClipPath(t *testing.T) {
	t0 := time.Unix(100, 0)
	var tr watchTree
	tr.epoch = t0
	n := tr.createNode(driver.KindView, 1)
	tr.setRootNode(1)
	tr.setNodeFrame(n, rectBounds(0, 0, 100, 40), nil, t0)
	from := driver.DefaultViewStyle
	from.Effects = &driver.Effects{ClipPath: &driver.ClipPath{}}
	tr.setNodeStyle(n, &from, t0, false)
	tr.batch++
	to := driver.DefaultViewStyle
	to.Transition = driver.Transition{Duration: time.Second, Easing: driver.Linear}
	to.Effects = &driver.Effects{Filters: []driver.Filter{{Kind: driver.FilterBlur, Amount: 8}}, ClipPath: &driver.ClipPath{Insets: driver.All(10)}}
	tr.setNodeStyle(n, &to, t0, false)
	tr.stepNodes(t0.Add(500*time.Millisecond), nil)
	tr.flushNodeLooks(t0.Add(500 * time.Millisecond))
	l, ok := lastLookOp(takeOps(t, &tr), n.hostID)
	if !ok || l.blur != 4 || l.pathRect != rectBounds(5, 5, 90, 30) {
		t.Fatalf("halfway look = %+v, want a blur of 4 and the clip path inset by 5", l)
	}

	// Another filter changes at once.
	tr.batch++
	gray := to
	gray.Effects = &driver.Effects{Filters: []driver.Filter{{Kind: driver.FilterGrayscale, Amount: 1}}, ClipPath: to.Effects.ClipPath}
	tr.setNodeStyle(n, &gray, t0.Add(2*time.Second), false)
	tr.stepNodes(t0.Add(2500*time.Millisecond), nil)
	tr.flushNodeLooks(t0.Add(2500 * time.Millisecond))
	if l, ok := lastLookOp(takeOps(t, &tr), n.hostID); !ok || l.blur != 0 {
		t.Fatalf("look after a change to grayscale = %+v, want no blur at once", l)
	}
}
