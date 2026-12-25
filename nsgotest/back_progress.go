package nsgotest

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// BackPreview records the views the engine last answered EventBackStarted with
// (ItemBackPreview): Moving is the screen or layer that slides away, Uncovered
// is the view behind it (for BackOptions.Preview), and Scrim is the optional
// scrim over Uncovered. All fields are zero when no built-in preview animates,
// including when a custom BackOptions.OnProgress handler owns the gesture.
type BackPreview struct {
	Moving    core.NodeID
	Uncovered core.NodeID
	Scrim     core.NodeID
}

// BackGesture drives an Android 14+ predictive back gesture one step at a time
// in headless tests: App.StartBack begins it, Progress moves it forward or back
// in [0, 1], and Cancel or Finish ends it.
type BackGesture struct {
	a         *App
	edge      core.BackEdge
	previewID core.NodeID
	ended     bool
}

// BackPreview returns the views the engine last reported in ItemBackPreview.
func (a *App) BackPreview() BackPreview {
	return a.backPreview
}

// StartBack begins a headless predictive back gesture from edge at initial
// progress (clamped to [0, 1]), settling the app so tests can inspect the view
// tree after each step. Call Progress, then Cancel or Finish on the returned
// handle.
func (a *App) StartBack(edge core.BackEdge, progress float32) *BackGesture {
	a.t.Helper()
	a.step("startBack(%s, %.3f)", edge, progress)
	p := clampBackProgress(progress)
	a.backPreview = BackPreview{}
	a.dispatch(driver.Event{
		Kind:  driver.EventBackStarted,
		Index: backEdgeIndex(edge),
		Phase: driver.GestureBegan,
		Value: p,
	})
	a.done()
	return &BackGesture{
		a:         a,
		edge:      edge,
		previewID: a.backPreview.Moving,
	}
}

// Progress moves the predictive back gesture to progress (clamped to [0, 1])
// while preserving the starting edge, and settles the app.
func (g *BackGesture) Progress(progress float32) {
	g.a.t.Helper()
	if g.ended {
		g.a.t.Fatal("nsgotest: back gesture already ended")
	}
	p := clampBackProgress(progress)
	g.a.step("backProgress(%.3f)", p)
	if g.previewID == 0 {
		g.a.dispatch(driver.Event{
			Kind:  driver.EventBackProgress,
			Index: backEdgeIndex(g.edge),
			Phase: driver.GestureChanged,
			Value: p,
		})
		g.a.done()
	}
}

// Cancel ends the predictive back gesture without dispatching back, and settles
// the app.
func (g *BackGesture) Cancel() {
	g.a.t.Helper()
	if g.ended {
		g.a.t.Fatal("nsgotest: back gesture already ended")
	}
	g.ended = true
	g.a.step("backCancel")
	g.a.dispatch(driver.Event{
		Kind:  driver.EventBackCancelled,
		Index: backEdgeIndex(g.edge),
		Phase: driver.GestureCancelled,
		Value: 0,
	})
	g.a.backPreview = BackPreview{}
	g.a.done()
}

// Finish completes the predictive back gesture, delivering BackGestureFinish
// followed by one back action (or running BackOptions.Previewed / popping the
// previewed stack screen when a built-in preview owns the gesture), and settles
// the app.
func (g *BackGesture) Finish() {
	g.a.t.Helper()
	if g.ended {
		g.a.t.Fatal("nsgotest: back gesture already ended")
	}
	g.ended = true
	g.a.step("backFinish")
	if g.previewID != 0 {
		g.a.dispatch(driver.Event{Kind: driver.EventBack, ID: g.previewID})
	} else {
		g.a.dispatch(driver.Event{
			Kind:  driver.EventBack,
			Index: backEdgeIndex(g.edge),
			Phase: driver.GestureEnded,
			Value: 1,
		})
	}
	g.a.backPreview = BackPreview{}
	g.a.done()
}

func backEdgeIndex(edge core.BackEdge) int {
	if edge == core.BackEdgeRight {
		return driver.BackEdgeRight
	}
	return driver.BackEdgeLeft
}

func clampBackProgress(v float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
