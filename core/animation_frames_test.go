package core

import (
	"testing"
	"time"
)

func TestRefTransitionTimeCountsFiniteKeyframes(t *testing.T) {
	var finite, endless, both, animLonger, unmounted Ref
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		return View{Children: []Node{
			View{
				Ref: &finite,
				Style: Style{
					Width:  Pt(10),
					Height: Pt(10),
					Animation: KeyframeAnimation{
						Keyframes:  KeyframesSpin,
						Duration:   200 * time.Millisecond,
						Delay:      50 * time.Millisecond,
						Iterations: 1,
					},
				},
			},
			View{
				Ref: &endless,
				Style: Style{
					Width:  Pt(10),
					Height: Pt(10),
					Animation: KeyframeAnimation{
						Keyframes: KeyframesSpin,
						Duration:  200 * time.Millisecond,
					},
				},
			},
			View{
				Ref: &both,
				Style: Style{
					Width:      Pt(10),
					Height:     Pt(10),
					Transition: Transition{Duration: 300 * time.Millisecond},
					Animation: KeyframeAnimation{
						Keyframes:  KeyframesSpin,
						Duration:   200 * time.Millisecond,
						Delay:      50 * time.Millisecond,
						Iterations: 1,
					},
				},
			},
			View{
				Ref: &animLonger,
				Style: Style{
					Width:      Pt(10),
					Height:     Pt(10),
					Transition: Transition{Duration: 100 * time.Millisecond},
					Animation: KeyframeAnimation{
						Keyframes:  KeyframesSpin,
						Duration:   200 * time.Millisecond,
						Iterations: 2,
					},
				},
			},
		}}
	})
	h.commit()

	if got := finite.TransitionTime(); got != 250*time.Millisecond {
		t.Fatalf("finite keyframe TransitionTime = %v, want 250ms", got)
	}
	if got := endless.TransitionTime(); got != 0 {
		t.Fatalf("endless keyframe TransitionTime = %v, want 0", got)
	}
	if got := both.TransitionTime(); got != 300*time.Millisecond {
		t.Fatalf("transition > keyframe TransitionTime = %v, want 300ms", got)
	}
	if got := animLonger.TransitionTime(); got != 400*time.Millisecond {
		t.Fatalf("keyframe > transition TransitionTime = %v, want 400ms", got)
	}
	if got := unmounted.TransitionTime(); got != 0 {
		t.Fatalf("unmounted Ref.TransitionTime = %v, want 0", got)
	}
}

func TestOnTransitionEndWaitsForFiniteKeyframeAnimation(t *testing.T) {
	var active *Signal[bool]
	var endedAt []time.Duration
	var start time.Time

	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		active = NewSignal(cx, false)
		return View{
			TestID: "box",
			OnTransitionEnd: func() {
				endedAt = append(endedAt, cx.Now().Sub(start))
			},
			StyleFunc: func() Style {
				s := Style{Width: Pt(20), Height: Pt(20)}
				if active.Get() {
					s.Transition = Transition{Duration: 100 * time.Millisecond}
					s.Animation = KeyframeAnimation{
						Keyframes:  KeyframesSpin,
						Delay:      50 * time.Millisecond,
						Duration:   200 * time.Millisecond,
						Iterations: 2,
					}
				}
				return s
			},
		}
	})
	h.commit()
	start = h.clock.Now()
	active.Set(true)
	h.commit()
	if !h.tree.PendingTransitionEnds() {
		t.Fatal("expected PendingTransitionEnds while waiting on finite keyframe")
	}
	h.clock.Advance(449 * time.Millisecond)
	h.drain()
	if len(endedAt) != 0 {
		t.Fatalf("OnTransitionEnd fired early at %v, want 450ms", endedAt)
	}
	h.clock.Advance(1 * time.Millisecond)
	h.drain()
	if len(endedAt) != 1 || endedAt[0] != 450*time.Millisecond {
		t.Fatalf("OnTransitionEnd = %v, want [450ms]", endedAt)
	}
	if h.tree.PendingTransitionEnds() {
		t.Fatal("expected PendingTransitionEnds=false after callback ran")
	}
}

func TestAnimateLayoutOnEndAccountsForPhaseDelaysAndDurations(t *testing.T) {
	var wide *Signal[bool]
	var rootScope *Scope
	var ended []time.Duration
	var start time.Time

	h := newHost(t, Size{Width: 200, Height: 200}, func(s *Scope) Node {
		rootScope = s
		wide = NewSignal(s, false)
		return View{
			StyleFunc: func() Style {
				w := Pt(40)
				if wide.Get() {
					w = Pt(120)
				}
				return Style{Width: w, Height: Pt(40)}
			},
		}
	})
	h.commit()
	start = h.clock.Now()

	rootScope.AnimateLayout(LayoutAnimation{
		Create: &LayoutTransition{Curve: LayoutLinear, Delay: 100 * time.Millisecond, Duration: 150 * time.Millisecond},
		Update: &LayoutTransition{Curve: LayoutLinear, Delay: 400 * time.Millisecond, Duration: 500 * time.Millisecond},
		Delete: &LayoutTransition{Curve: LayoutLinear, Duration: 200 * time.Millisecond},
		OnEnd: func() {
			ended = append(ended, h.clock.Now().Sub(start))
		},
	})
	wide.Set(true)
	b := h.commit()
	if b == nil || b.LayoutAnimation == nil {
		t.Fatal("expected batch with LayoutAnimation")
	}
	if b.LayoutAnimation.OnEnd != nil {
		t.Fatal("MountBatch.LayoutAnimation must not expose app OnEnd closure to backends")
	}
	if !h.tree.PendingTransitionEnds() {
		t.Fatal("expected PendingTransitionEnds=true while waiting on LayoutAnimation.OnEnd")
	}
	h.clock.Advance(899 * time.Millisecond)
	h.drain()
	if len(ended) != 0 {
		t.Fatalf("LayoutAnimation.OnEnd fired early at %v, want 900ms", ended)
	}
	h.clock.Advance(1 * time.Millisecond)
	h.drain()
	if len(ended) != 1 || ended[0] != 900*time.Millisecond {
		t.Fatalf("LayoutAnimation.OnEnd = %v, want [900ms]", ended)
	}
	if h.tree.PendingTransitionEnds() {
		t.Fatal("expected PendingTransitionEnds=false after OnEnd ran")
	}

	// Under reduced motion, LayoutAnimation.OnEnd runs immediately (delay 0).
	h.tree.SetEnvironment(Environment{ReduceMotion: true})
	ended = nil
	start = h.clock.Now()
	rootScope.AnimateLayout(LayoutAnimation{
		Update: &LayoutTransition{Curve: LayoutLinear, Delay: 400 * time.Millisecond, Duration: 500 * time.Millisecond},
		OnEnd: func() {
			ended = append(ended, h.clock.Now().Sub(start))
		},
	})
	wide.Set(false)
	h.commit()
	h.clock.Advance(0)
	h.drain()
	if len(ended) != 1 || ended[0] != 0 {
		t.Fatalf("reduced-motion OnEnd = %v, want [0]", ended)
	}
}
