//go:build windows

package windows

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestModalEntrance checks that a modal slides or fades in as its Animation says, in the window's present size, and reports that it is shown once it is in.
func TestModalEntrance(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !systemFlag(spiGetClientAreaAnimation, true) {
		t.Skip("Windows' animation effects are off")
	}
	for _, c := range []struct {
		name   string
		anim   core.ModalAnimation
		resize bool
		least  time.Duration
	}{{"none", core.ModalNone, false, 0}, {"fade", core.ModalFade, false, 150 * time.Millisecond},
		{"slide", core.ModalSlide, false, 250 * time.Millisecond}, {"slide resized", core.ModalSlide, true, 250 * time.Millisecond}} {
		t.Run(c.name, func(t *testing.T) {
			var shown atomic.Int32
			var shownAt atomic.Int64
			var show *core.Signal[bool]
			var scope *core.Scope
			hwnd := startApp(t, "nsgo-modal-entrance-"+c.name, func(cx *core.Scope) core.Node {
				show, scope = core.NewSignal(cx, false), cx
				return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
					core.Show{When: show.Get, Then: func(*core.Scope) core.Node {
						return core.Modal{Animation: c.anim, OnShown: func() { shownAt.Store(time.Now().UnixNano()); shown.Add(1) },
							Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200), Background: core.RGB(0xff0000)}}}}
					}}}}
			}, 300, 200)
			opened := time.Now()
			scope.Post(func() { show.Set(true) })
			below, faint, resized := false, false, false
			for deadline := time.Now().Add(3 * time.Second); shown.Load() == 0 && time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
				onMain(t, hwnd, func(w *window) {
					for _, v := range w.views {
						if v == nil || v.deleted || v.kind != driver.KindModal {
							continue
						}
						below = below || frameOf(v).Origin.Y > v.frame.Origin.Y
						faint = faint || v.fading != nil && v.fading.shown < 1
						if c.resize && !resized && v.moving != nil {
							resized = true
							f := v.frame
							f.Size.Height += 20
							w.apply(&driver.MountBatch{Root: w.root, Items: []driver.MountItem{{Kind: driver.ItemFrame, ID: v.id, Frame: f}}})
							if v.moving == nil || v.moving.motion.Target() != f {
								t.Errorf("the slide does not go on to the new frame %v", f)
							}
						}
					}
				})
			}
			time.Sleep(50 * time.Millisecond)
			if n := shown.Load(); n != 1 {
				t.Fatalf("OnShown ran %d times, want 1", n)
			}
			if below != (c.anim == core.ModalSlide) || faint != (c.anim == core.ModalFade) {
				t.Errorf("the modal showed below its place: %v, translucent: %v", below, faint)
			}
			if took := time.Unix(0, shownAt.Load()).Sub(opened); took < c.least {
				t.Errorf("OnShown ran after %v, want the entrance's end", took)
			}
			onMain(t, hwnd, func(w *window) {
				for _, v := range w.views {
					if v != nil && v.kind == driver.KindModal && (v.moving != nil || v.fading != nil || frameOf(v) != v.frame) {
						t.Error("the modal is not in its place once shown")
					}
				}
			})
		})
	}
}
