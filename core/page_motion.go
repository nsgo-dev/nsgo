package core

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ScreenTransitionEvent describes a screen entering or leaving its stack.
type ScreenTransitionEvent struct {
	// Closing is true for a pop, including a back gesture that later cancels.
	Closing bool
}

func (t *Tree) beginPageGesture(top *node) {
	if t.backPage == top {
		return
	}
	t.cancelPageGesture()
	if stack := top.screen.stack; stack != nil {
		if m := t.pageMotions[stack]; m != nil {
			t.endPageMotion(stack, m, true)
		}
	}
	t.backPage = top
	if fn := top.screen.screen.OnTransitionStart; fn != nil {
		t.within(top.owner, func() { fn(ScreenTransitionEvent{Closing: true}) })
	}
}

func (t *Tree) cancelPageGesture() {
	top := t.backPage
	t.backPage = nil
	if top != nil && !top.deleted {
		if fn := top.screen.screen.OnGestureCancel; fn != nil {
			t.within(top.owner, func() { fn(ScreenTransitionEvent{Closing: true}) })
		}
	}
}

// pageMotion lives on the stack, which outlives a page removed on pop.
type pageMotion struct {
	top *node
	// under is the page a push covers, which stays shown under the
	// pushed one until the motion ends, so a fade is a cross-fade and a
	// slide uncovers nothing; nil on a pop and under UIKit.
	under                                                 *node
	scope                                                 *Scope
	done                                                  func()
	shader, native, shared, fade, slide, closing, started bool
	request                                               uint32
	from                                                  map[string]Bounds
	bound                                                 []*node
}

// Where the core moves pages, a pushed ScreenDefault or ScreenSlide page slides in from the trailing edge as NSH's desktops, web and Android's StackBox do, over the page underneath, which moves slideUnder of the stack's width the other way.
const (
	slideDuration    = 240 * time.Millisecond
	slidePopDuration = 220 * time.Millisecond
	slideUnder       = 0.25
)

var slideCurve = driver.Curve{X1: 0, Y1: 0, X2: 0.2, Y2: 1}

// pageMatches visits only this page's layout tree. A nested stack and an overlay have their own transitions.
func pageMatches(n *node, visit func(*node)) {
	for _, c := range n.children {
		if c.hoist != nil || c.isStack || c.screen != nil || c.style.Display == DisplayNone {
			continue
		}
		if c.match != "" {
			visit(c)
		}
		pageMatches(c, visit)
	}
}

func (t *Tree) beginPageMotion(stack, last, top, page *node, closing, shader, instant bool) {
	if page.screen.gesturePopped {
		return
	}
	s := page.screen.screen
	ev := ScreenTransitionEvent{Closing: closing}
	if start := s.OnTransitionStart; start != nil {
		t.after(stack, func() { start(ev) })
	}
	var done func()
	if end := s.OnTransitionEnd; end != nil {
		done = func() { end(ev) }
	}
	if instant {
		if done != nil {
			t.after(stack, done)
		}
		return
	}
	env := t.root.Env()
	native := env.hostUntracked() == OSIOS && top.screen.native
	shared := s.Animation == ScreenShared && !shader
	// A ScreenFade page fades in through the core where UIKit does not run the fade. On a push the page underneath stays until it ends, so the two cross-fade; a pop has removed the page leaving, so the one it uncovers fades in.
	fade := s.Animation == ScreenFade && !shader && !native
	// UIKit's backend slides its pages itself, with a native header or without.
	slide := (s.Animation == ScreenDefault || s.Animation == ScreenSlide) && !shader && env.hostUntracked() != OSIOS && stack.frame.Size.Width > 0
	if env.reduce.GetUntracked() || !shader && (s.Animation == ScreenNone || !native && !shared && !fade && !slide) {
		if done != nil {
			t.after(stack, done)
		}
		return
	}
	if done == nil && !shared && !fade && !slide {
		return
	}
	m := &pageMotion{top: top, done: done, native: native, shared: shared, fade: fade, slide: slide, closing: closing, shader: shader}
	if t.pageMotions == nil {
		t.pageMotions = make(map[*node]*pageMotion)
	}
	t.pageMotions[stack] = m
	if !closing && !native && (shared || fade || slide) && !last.deleted && last.screen != nil {
		m.under = last
		t.setUnder(last, true)
	}
	if shared {
		// Save the source before the next layout hides it. The destination is read after layout, including on a pop to an already mounted page.
		m.from = make(map[string]Bounds)
		pageMatches(last, func(n *node) {
			if t.heroShowing(n) {
				m.from[n.match] = t.surfaceBounds(n)
			}
		})
	}
}

// heroShowing reports whether n shows: laid out and not scrolled out of the scroll views around it. A shared element pairs only with a source that shows, so one scrolled away flies nothing.
func (t *Tree) heroShowing(n *node) bool {
	if !n.created || n.frame.Size.Width <= 0 || n.frame.Size.Height <= 0 {
		return false
	}
	own := t.surfaceBounds(n)
	for p := n.parent; p != nil; p = p.parent {
		if p.scroll == nil {
			continue
		}
		box := t.surfaceBounds(p)
		if own.Origin.X+own.Size.Width <= box.Origin.X || own.Origin.X >= box.Origin.X+box.Size.Width ||
			own.Origin.Y+own.Size.Height <= box.Origin.Y || own.Origin.Y >= box.Origin.Y+box.Size.Height {
			return false
		}
	}
	return true
}

// emitPageMotions binds the incoming views after layout and before emit computes their transformed overflow.
func (t *Tree) emitPageMotions() {
	for stack, m := range t.pageMotions {
		if m.started || m.shader {
			continue
		}
		m.started = true
		if m.native {
			// UIKit owns completion, including interruptions and changes without a slide.
			m.request = t.anim.wait(stack.owner, func(driver.Event) {
				t.endPageMotion(stack, m, true)
			})
			m.top.screen.transitionRequest = m.request
			t.mark(m.top)
		}
		if !m.shared && !m.fade && !m.slide {
			continue
		}
		t.within(stack.owner, func() { m.scope = stack.owner.Child() })
		t.within(m.scope, func() {
			progress := NewAnimatedValue(m.scope, 0)
			if m.slide {
				// The trailing edge is the right in left-to-right text and the left in right-to-left.
				w := stack.frame.Size.Width
				if stack.rtl {
					w = -w
				}
				left := Sub(Constant(1), progress)
				if m.closing {
					// Symmetric pop: the uncovered page glides back into place from -slideUnder*w -> 0
					// with a crisp fade-in so back navigation matches push directionally.
					baseOp := m.top.style.Opacity.Value()
					op := Mul(Add(Constant(0.7), Mul(progress, Constant(0.3))), Constant(baseOp))
					t.bindPageView(m, m.top, &AnimatedStyle{
						TranslateX: Mul(left, Constant(-w*slideUnder)),
						Opacity:    op,
					})
					m.scope.StartAnimation(Timing(progress, 1, TimingConfig{Duration: slidePopDuration, Easing: BezierEasing(slideCurve)}), func(bool) {
						t.endPageMotion(stack, m, true)
					})
					return
				}
				t.bindPageView(m, m.top, &AnimatedStyle{TranslateX: Mul(left, Constant(w))})
				if m.under != nil {
					t.bindPageView(m, m.under, &AnimatedStyle{TranslateX: Mul(progress, Constant(-w*slideUnder))})
				}
				m.scope.StartAnimation(Timing(progress, 1, TimingConfig{Duration: slideDuration, Easing: BezierEasing(slideCurve)}), func(bool) {
					t.endPageMotion(stack, m, true)
				})
				return
			}
			if !m.native {
				opacity := Mul(progress, Constant(m.top.style.Opacity.Value()))
				t.bindPageView(m, m.top, &AnimatedStyle{Opacity: opacity})
			}
			if m.shared {
				left := Sub(Constant(1), progress)
				pageMatches(m.top, func(n *node) {
					from, ok := m.from[n.match]
					if !ok || n.frame.Size.Width <= 0 || n.frame.Size.Height <= 0 {
						return
					}
					delete(m.from, n.match)
					if m.under != nil {
						// The source stays under the page fading in; it hides while its view flies from it.
						pageMatches(m.under, func(src *node) {
							if src.match == n.match {
								t.bindPageView(m, src, &AnimatedStyle{Opacity: Constant(0)})
							}
						})
					}
					to := t.surfaceBounds(n)
					x := from.Origin.X - to.Origin.X + (from.Size.Width-to.Size.Width)/2
					y := from.Origin.Y - to.Origin.Y + (from.Size.Height-to.Size.Height)/2
					t.bindPageView(m, n, &AnimatedStyle{
						TranslateX: Mul(left, Constant(x)),
						TranslateY: Mul(left, Constant(y)),
						ScaleX:     Add(progress, Mul(left, Constant(from.Size.Width/to.Size.Width))),
						ScaleY:     Add(progress, Mul(left, Constant(from.Size.Height/to.Size.Height))),
					})
				})
			}
			m.from = nil
			m.scope.StartAnimation(Timing(progress, 1, TimingConfig{Duration: 350 * time.Millisecond, Easing: BezierEasing(driver.KeyboardCurve)}), func(bool) {
				if !m.native {
					t.endPageMotion(stack, m, true)
				}
			})
		})
	}
}

func (t *Tree) bindPageView(m *pageMotion, n *node, style *AnimatedStyle) {
	if n.anim == nil {
		n.ownExtra().anim = &viewAnimation{}
	}
	n.anim.page = style
	t.mark(n)
	m.bound = append(m.bound, n)
}

func (t *Tree) endPageMotion(stack *node, m *pageMotion, notify bool) {
	if t.pageMotions[stack] != m {
		return
	}
	delete(t.pageMotions, stack)
	if m.request != 0 {
		delete(t.anim.waits, m.request)
	}
	for _, n := range m.bound {
		if !n.deleted && n.anim != nil {
			n.anim.page = nil
			t.mark(n)
		}
	}
	if u := m.under; u != nil && u.screen != nil {
		t.setUnder(u, false)
		if !stack.deleted {
			t.showTop(stack)
		}
	}
	if m.scope != nil {
		m.scope.Dispose()
	}
	if notify && !stack.deleted && m.done != nil {
		if t.rt.committing {
			t.after(stack, m.done)
		} else {
			t.within(stack.owner, m.done)
		}
	}
}

// setUnder keeps page n shown under a push, without input, or lets it go.
func (t *Tree) setUnder(n *node, under bool) {
	n.screen.under = under
	t.keysChanged, t.backPlaces = true, nil
	if !n.deleted {
		t.restyle(n)
	}
}
