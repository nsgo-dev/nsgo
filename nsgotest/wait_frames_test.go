package nsgotest_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestWaitForWorkBesideEndlessFrames waits for another goroutine's result while the app asks for a frame in every frame, as a scene does. Those frames use up the wait's app time long before the result comes, and what the result starts then has to end all the same.
func TestWaitForWorkBesideEndlessFrames(t *testing.T) {
	work := make(chan struct{})
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown := core.NewSignal(cx, true)
		var draw func(time.Time)
		draw = func(time.Time) { cx.RequestAnimationFrame(draw) }
		cx.RequestAnimationFrame(draw)
		go func() {
			<-work
			time.Sleep(500 * time.Millisecond)
			cx.Post(func() { cx.AfterFunc(300*time.Millisecond, func() { shown.Set(false) }) })
		}()
		return core.Show{When: shown.Get, Then: func(*core.Scope) core.Node {
			return core.View{TestID: "dialog", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}}
		}}
	})
	app.WaitFor("id:dialog", time.Second)
	close(work)
	app.WaitForGone("id:dialog", 2*time.Second)
}
