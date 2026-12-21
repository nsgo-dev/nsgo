//go:build ios

package ios

import (
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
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
	if cls == 0 || !ffi.GetBoolOfSel(objc.ID(cls), sel("respondsToSelector:"), sel("coalescedKeyboard")) {
		return false
	}
	return ffi.GetID(objc.ID(cls), sel("coalescedKeyboard")) != 0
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
		if w == 0 || ffi.GetInt(ffi.GetID(w, sel("windowScene")), sel("activationState")) != foregroundActive {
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
	app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
	ffi.SendSelIDIDID(app, sel("sendAction:to:from:forEvent:"), sel("nsgoKeyboardWindow:"), objc.ID(0), objc.ID(0), objc.ID(0))
	return keyboardWindow
}

// keyboardMoved follows the software keyboard's frame and animation in the window receiving input.
func (s *surface) keyboardMoved(note objc.ID, hiding bool) {
	w := s.uiWindow()
	if w == 0 {
		return
	}
	info := ffi.GetID(note, sel("userInfo"))
	get := func(key string) objc.ID {
		return ffi.GetIDOfID(info, sel("objectForKey:"), apple.Global(uikitPath, key))
	}
	s.keyboardFrame = apple.CGRect{}
	if frame := get("UIKeyboardFrameEndUserInfoKey"); !hiding && frame != 0 && (s.embedded || len(scenes) < 2 || w == activeKeyboardWindow()) {
		s.keyboardFrame = ffi.GetRect(frame, sel("CGRectValue"))
	}
	seconds := ffi.GetFloat(get("UIKeyboardAnimationDurationUserInfoKey"), sel("doubleValue"))
	s.setKeyboard(s.keyboardOverlap(), time.Duration(seconds*float64(time.Second)))
}

// keyboardOverlap measures the notified keyboard in the current surface, not the surface's size and position when the notification arrived.
func (s *surface) keyboardOverlap() driver.Points {
	w := s.uiWindow()
	if w == 0 || s.keyboardFrame.Size.Width <= 0 || s.keyboardFrame.Size.Height <= 0 {
		return 0
	}
	space := ffi.GetID(ffi.GetID(w, sel("screen")), sel("coordinateSpace"))
	local := ffi.GetRectOfRectID(s.native, sel("convertRect:fromCoordinateSpace:"), s.keyboardFrame, space)
	b := ffi.GetRect(s.native, selBounds)
	if local.Origin.X >= b.Origin.X+b.Size.Width || local.Origin.X+local.Size.Width <= b.Origin.X {
		return 0
	}
	return driver.Points(max(min(b.Origin.Y+b.Size.Height, local.Origin.Y+local.Size.Height)-max(b.Origin.Y, local.Origin.Y), 0))
}

func (s *surface) setKeyboard(height driver.Points, duration time.Duration) {
	if height == 0 && s.keyboard == 0 {
		return
	}
	s.keyboard = height
	s.keyboardDuration = duration
	s.keyboardStart = s.clock()
	s.refresh()
	s.keepFocusedClear()
}

// keepFocusedClear follows the keyboard and the focus.
func (s *surface) keepFocusedClear() {
	var field *view
	if s.keyboard > 0 {
		for _, v := range s.views {
			if v != nil && v.input != nil && v.input.focused {
				field = v
				break
			}
		}
	}
	var scroll *view
	if field != nil {
		for n := ffi.GetID(field.native, selSuperview); n != 0 && n != s.native; n = ffi.GetID(n, selSuperview) {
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
	bounds := ffi.GetRect(scroll.native, selBounds)
	inSurface := ffi.GetRectOfRectID(s.native, sel("convertRect:fromView:"), bounds, scroll.native)
	top := ffi.GetRect(s.native, selBounds).Size.Height - float64(s.keyboard)
	scroll.sc.keyboard = driver.Points(max(inSurface.Origin.Y+inSurface.Size.Height-top, 0))
	scroll.setInset(scroll.sc.config.Behavior.ContentInset)
	r := ffi.GetRectOfRectID(scroll.native, sel("convertRect:fromView:"), ffi.GetRect(field.native, selBounds), field.native)
	r.Size.Height += keyboardMargin
	animations := objcblock.New(func(objc.Block) {
		ffi.SendRectBool(scroll.native, sel("scrollRectToVisible:animated:"), r, false)
	})
	ffi.SendFloatBlock(objc.ID(apple.Class("UIView")), sel("animateWithDuration:animations:"), s.keyboardDuration.Seconds(), animations)
	ffi.BlockRelease(animations)
}
