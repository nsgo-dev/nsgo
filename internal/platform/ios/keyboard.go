//go:build ios

package ios

import (
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// The focused input is kept clear of the software keyboard by the
// innermost vertical scroll view around it, as NSH's: what the keyboard
// covers of the scroll view adds to its bottom inset, and the view
// scrolls the input above the keyboard, on the keyboard's own duration.

// keyboardMargin is how far above the keyboard an input is kept.
const keyboardMargin = 8

const gameControllerPath = "/System/Library/Frameworks/GameController.framework/GameController"

// hardwareKeyboardAttached reports whether a physical keyboard is connected
// (GCKeyboard.coalescedKeyboard != nil).
func hardwareKeyboardAttached() bool {
	if apple.Global(gameControllerPath, "GCKeyboardDidConnectNotification") == 0 {
		return false
	}
	cls := apple.Class("GCKeyboard")
	if cls == 0 || !objc.Send[bool](objc.ID(cls), sel("respondsToSelector:"), sel("coalescedKeyboard")) {
		return false
	}
	return objc.ID(cls).Send(sel("coalescedKeyboard")) != 0
}

// keyboardWindow receives the window on the active responder chain, on the main thread.
var keyboardWindow objc.ID

// onWindowEvent is installed by testsurface.go (nsgotest/nsgoautomation) to observe completed window events on the main thread.
var onWindowEvent func(window, event objc.ID)

func activeKeyboardWindow() objc.ID {
	const foregroundActive = 0
	var active objc.ID
	for _, s := range scenes {
		w := s.window
		if w == 0 || objc.Send[int](w.Send(sel("windowScene")), sel("activationState")) != foregroundActive {
			continue
		}
		if active != 0 {
			return responderWindow()
		}
		active = w
	}
	return active
}

func responderWindow() objc.ID {
	// A window can be key in every scene, including a background scene.
	// When several scenes are active, ask UIKit which responder chain has input.
	keyboardWindow = 0
	app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
	app.Send(sel("sendAction:to:from:forEvent:"), sel("nsgoKeyboardWindow:"), objc.ID(0), objc.ID(0), objc.ID(0))
	return keyboardWindow
}

func toKeyboardRect(r apple.CGRect) keyboardRect {
	return keyboardRect{X: r.Origin.X, Y: r.Origin.Y, Width: r.Size.Width, Height: r.Size.Height}
}

// touchKeyboardLayoutGuide touches UIView.keyboardLayoutGuide so UIKit starts
// tracking the docked keyboard before the first frame notification arrives.
func (s *surface) touchKeyboardLayoutGuide() {
	if s.native != 0 && objc.Send[bool](s.native, sel("respondsToSelector:"), sel("keyboardLayoutGuide")) {
		s.native.Send(sel("keyboardLayoutGuide"))
	}
}

func (s *surface) keyboardLayoutGuideFrame() keyboardRect {
	if s.native == 0 || !objc.Send[bool](s.native, sel("respondsToSelector:"), sel("keyboardLayoutGuide")) {
		return keyboardRect{}
	}
	guide := s.native.Send(sel("keyboardLayoutGuide"))
	if guide == 0 {
		return keyboardRect{}
	}
	return toKeyboardRect(objc.Send[apple.CGRect](guide, sel("layoutFrame")))
}

func (s *surface) dockedGuideInset() driver.Points {
	if s.native == 0 {
		return 0
	}
	bounds := toKeyboardRect(objc.Send[apple.CGRect](s.native, selBounds))
	safeBottom := objc.Send[edgeInsets](s.native, sel("safeAreaInsets")).Bottom
	return dockedGuideInset(bounds, s.keyboardLayoutGuideFrame(), safeBottom)
}

// keyboardChanged follows the software keyboard's frame, animation, and
// UIKeyboardLayoutGuide reconciliation in the window receiving input.
func (s *surface) keyboardChanged(note objc.ID, completed, hiding bool) {
	if completed && s.keyboardState.phase == keyboardHidden {
		return
	}
	w := s.uiWindow()
	if w == 0 {
		return
	}
	info := note.Send(sel("userInfo"))
	get := func(key string) objc.ID {
		if info == 0 {
			return 0
		}
		return info.Send(sel("objectForKey:"), apple.Global(uikitPath, key))
	}
	frameObj := get("UIKeyboardFrameEndUserInfoKey")
	hasFrame := frameObj != 0
	seconds := 0.25
	if durObj := get("UIKeyboardAnimationDurationUserInfoKey"); durObj != 0 {
		seconds = objc.Send[float64](durObj, sel("doubleValue"))
	}
	duration := time.Duration(seconds * float64(time.Second))

	var (
		target driver.Points
		ok     bool
	)
	if !hiding && hasFrame && (s.embedded || len(scenes) < 2 || w == activeKeyboardWindow()) {
		screenFrame := objc.Send[apple.CGRect](frameObj, sel("CGRectValue"))
		space := w.Send(sel("screen")).Send(sel("coordinateSpace"))
		localFrame := toKeyboardRect(objc.Send[apple.CGRect](s.native, sel("convertRect:fromCoordinateSpace:"), screenFrame, space))
		winBounds := objc.Send[apple.CGRect](w, selBounds)
		localWindow := toKeyboardRect(objc.Send[apple.CGRect](s.native, sel("convertRect:fromView:"), winBounds, w))
		bounds := toKeyboardRect(objc.Send[apple.CGRect](s.native, selBounds))
		safeBottom := objc.Send[edgeInsets](s.native, sel("safeAreaInsets")).Bottom
		target, ok = keyboardInset(localWindow, bounds, localFrame, duration, s.keyboardLayoutGuideFrame(), safeBottom)
	}

	if completed {
		if !hasFrame || ok {
			s.native.Send(sel("layoutIfNeeded"))
			s.reconcileKeyboard(true)
		} else {
			s.publishKeyboard(keyboardState{}, 0)
		}
		return
	}

	var next keyboardState
	switch {
	case !ok:
		next = keyboardState{phase: keyboardHidden}
	case duration == 0:
		next = keyboardState{phase: keyboardShown, inset: target}
	default:
		next = keyboardState{phase: keyboardTransitioning, inset: target, until: s.clock() + duration}
	}
	s.publishKeyboard(next, duration)
}

// reconcileKeyboard updates an open docked keyboard against keyboardLayoutGuide
// once its transition completes (or immediately on completion notifications).
func (s *surface) reconcileKeyboard(completed bool) bool {
	if !s.reconcileKeyboardState(completed) {
		return false
	}
	s.refresh()
	s.keepFocusedClear()
	return true
}

// reconcileKeyboardState updates s.keyboardState against keyboardLayoutGuide
// and reports whether the published inset changed.
func (s *surface) reconcileKeyboardState(completed bool) bool {
	now := s.clock()
	if !s.keyboardState.shouldReconcile(completed, now) {
		return false
	}
	settled := s.keyboardState.settle(s.dockedGuideInset)
	if settled.height() == s.keyboardState.height() {
		s.keyboardState = settled
		return false
	}
	s.keyboardState = settled
	s.keyboardDuration = 0
	s.keyboardStart = now
	return true
}

func (s *surface) publishKeyboard(state keyboardState, duration time.Duration) {
	if state.phase == keyboardHidden && s.keyboardState.phase == keyboardHidden {
		return
	}
	s.keyboardState = state
	s.keyboardDuration = duration
	s.keyboardStart = s.clock()
	s.refresh()
	s.keepFocusedClear()
}

// keepFocusedClear follows the keyboard and the focus.
func (s *surface) keepFocusedClear() {
	var field *view
	kbHeight := s.keyboardState.height()
	if kbHeight > 0 {
		for _, v := range s.views {
			if v != nil && v.input != nil && v.input.focused {
				field = v
				break
			}
		}
	}
	var scroll *view
	if field != nil {
		for n := field.native.Send(selSuperview); n != 0 && n != s.native; n = n.Send(selSuperview) {
			if v := views[n]; v != nil && v.native == n && v.sc != nil && !v.sc.config.Horizontal {
				scroll = v
				break
			}
		}
	}
	if old := s.keyboardScroll; old != nil && old != scroll && s.views[old.id] == old {
		old.sc.keyboard = 0
		old.setInset(old.sc.config.Behavior.ContentInset)
	}
	s.keyboardScroll = scroll
	if scroll == nil {
		return
	}
	bounds := objc.Send[apple.CGRect](scroll.native, selBounds)
	inSurface := objc.Send[apple.CGRect](s.native, sel("convertRect:fromView:"), bounds, scroll.native)
	top := objc.Send[apple.CGRect](s.native, selBounds).Size.Height - float64(kbHeight)
	scroll.sc.keyboard = driver.Points(max(inSurface.Origin.Y+inSurface.Size.Height-top, 0))
	scroll.setInset(scroll.sc.config.Behavior.ContentInset)
	r := objc.Send[apple.CGRect](scroll.native, sel("convertRect:fromView:"), objc.Send[apple.CGRect](field.native, selBounds), field.native)
	r.Size.Height += keyboardMargin
	animations := objcblock.New(func(objc.Block) {
		scroll.native.Send(sel("scrollRectToVisible:animated:"), r, false)
	})
	objc.ID(apple.Class("UIView")).Send(sel("animateWithDuration:animations:"), s.keyboardDuration.Seconds(), animations)
	animations.Release()
}
