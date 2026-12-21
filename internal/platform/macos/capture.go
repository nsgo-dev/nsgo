//go:build darwin && !ios

package macos

import (
	"errors"
	"math"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var loadCaptureOnce sync.Once

func loadCapture() {
	loadCaptureOnce.Do(func() {
		// The current-process ScreenCaptureKit API needs no access to other apps.
		purego.Dlopen("/System/Library/Frameworks/ScreenCaptureKit.framework/ScreenCaptureKit", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_LOCAL); err == nil {
			if address, err := purego.Dlsym(cg, "CGWindowListCreateImage"); err == nil {
				purego.RegisterFunc(&captureLegacyWindow, address)
			}
		}
	})
}

// errExcludedFromCapture answers a capture of a window kept out of captures (desktop.SetWindowExcludedFromCapture).
var errExcludedFromCapture = errors.New("macos: the window is excluded from capture")

var captureLegacyWindow func(apple.CGRect, uint32, uint32, uint32) uintptr

func (s *surface) capture(id driver.NodeID, count uint32) {
	answer := func(data []byte, err error) {
		s.engine.Dispatch(driver.CaptureResult(count, data, err))
	}
	apple.OnMain(func() {
		if s.closed || s.native == 0 {
			answer(nil, errors.New("macos: capture has no surface"))
			return
		}
		w := ffi.GetID(s.native, sel("window"))
		if w == 0 {
			answer(nil, errors.New("macos: capture has no window"))
			return
		}
		if s.excludedFromCapture {
			// What the system's capture makes of a window without sharing differs by API and macOS version, so none is attempted.
			answer(nil, errExcludedFromCapture)
			return
		}
		nativeBounds := ffi.GetRect(s.native, selBounds)
		localRegion := nativeBounds
		var targetView objc.ID
		if id != 0 {
			v := s.views[id]
			if v == nil || ffi.GetID(v.native, sel("window")) != w {
				answer(nil, errors.New("macos: capture view is outside the surface"))
				return
			}
			targetView = v.native
			r := ffi.GetRectOfRectID(targetView, sel("convertRect:toView:"), ffi.GetRect(targetView, selBounds), s.native)
			localRegion = apple.IntersectRects(nativeBounds, r)
		}
		if localRegion.Size.Width <= 0 || localRegion.Size.Height <= 0 {
			answer(nil, errors.New("macos: capture has no visible pixels"))
			return
		}
		scale := ffi.GetFloat(w, sel("backingScaleFactor"))
		if scale <= 0 {
			scale = 1
		}
		frame := ffi.GetRect(w, sel("frame"))
		number := ffi.GetInt(w, sel("windowNumber"))
		onScreen := number > 0 && ffi.GetBool(w, sel("isVisible")) && ffi.GetBool(w, sel("isOnActiveSpace")) && windowIntersectsScreens(frame)
		if !onScreen {
			// Hidden windows and panels placed off screen (such as a NoActivate panel used to render a view to PNG in the background) have no WindowServer display stream, so render the layer tree directly (#3664).
			s.captureLayer(localRegion, scale, answer)
			return
		}
		screenRect := func(v objc.ID) apple.CGRect {
			r := ffi.GetRectOfRectID(v, sel("convertRect:toView:"), ffi.GetRect(v, selBounds), objc.ID(0))
			return ffi.GetRectOfRect(w, sel("convertRectToScreen:"), r)
		}
		region := screenRect(s.native)
		if targetView != 0 {
			region = apple.IntersectRects(region, screenRect(targetView))
		}
		if region.Size.Width <= 0 || region.Size.Height <= 0 {
			answer(nil, errors.New("macos: capture has no visible pixels"))
			return
		}
		fallback := func(scErr error) {
			apple.OnMain(func() {
				if s.closed || s.native == 0 {
					answer(nil, scErr)
					return
				}
				if s.excludedFromCapture {
					answer(nil, errExcludedFromCapture)
					return
				}
				s.captureLayer(localRegion, scale, answer)
			})
		}
		screens := ffi.GetID(objc.ID(apple.Class("NSScreen")), sel("screens"))
		main := ffi.GetID(screens, sel("firstObject"))
		height := ffi.GetRect(main, sel("frame")).Size.Height
		regionTop := height - region.Origin.Y - region.Size.Height
		loadCapture()
		onSC := func(data []byte, err error) {
			if err != nil {
				fallback(err)
				return
			}
			answer(data, nil)
		}
		if captureOwnWindow(uint32(number), frame, region, scale, onSC) {
			return
		}
		go func() {
			if captureLegacyWindow == nil {
				fallback(errors.New("macos: window capture is unavailable"))
				return
			}
			var (
				img  uintptr
				data []byte
				err  error
			)
			apple.WithPool(func() {
				// A window number and IncludingWindow keep every other app out.
				const includingWindow, ignoreFrame, bestResolution = 1 << 3, 1 << 0, 1 << 3
				rect := apple.Rect(region.Origin.X, regionTop, region.Size.Width, region.Size.Height)
				img = captureLegacyWindow(rect, includingWindow, uint32(number), ignoreFrame|bestResolution)
				if img == 0 {
					return
				}
				defer apple.Release(img)
				w, h := apple.ImageSize(img)
				data, err = apple.CroppedPNG(img, apple.Rect(0, 0, float64(w), float64(h)))
			})
			if img == 0 {
				fallback(errors.New("macos: the window produced no screenshot"))
				return
			}
			answer(data, err)
		}()
	})
}

func windowIntersectsScreens(frame apple.CGRect) bool {
	screens := ffi.GetID(objc.ID(apple.Class("NSScreen")), sel("screens"))
	for i := range ffi.GetUint(screens, sel("count")) {
		sc := ffi.GetIDOfUint(screens, sel("objectAtIndex:"), i)
		hit := apple.IntersectRects(frame, ffi.GetRect(sc, sel("frame")))
		if hit.Size.Width > 0 && hit.Size.Height > 0 {
			return true
		}
	}
	return false
}

// captureLayer renders s.native's Core Animation layer tree off screen and crops to localRegion (in s.native's flipped point coordinates). Must be called on the main thread.
func (s *surface) captureLayer(localRegion apple.CGRect, scale float64, answer func([]byte, error)) {
	if s.closed || s.native == 0 {
		answer(nil, errors.New("macos: capture has no surface"))
		return
	}
	ffi.Send(s.native, sel("retain"))
	defer ffi.Send(s.native, selRelease)
	if w := s.window; w != 0 {
		ffi.Send(w, sel("retain"))
		defer ffi.Send(w, selRelease)
	}
	s.commitPending()
	if s.closed {
		answer(nil, errors.New("macos: capture has no surface"))
		return
	}
	if w := s.window; w != 0 {
		ffi.Send(w, sel("displayIfNeeded"))
	}
	ffi.Send(objc.ID(apple.Class("CATransaction")), sel("flush"))
	if s.closed {
		answer(nil, errors.New("macos: capture has no surface"))
		return
	}
	bounds := ffi.GetRect(s.native, selBounds)
	img := apple.LayerImage(ffi.GetID(s.native, selLayer), bounds.Size.Width, bounds.Size.Height, scale)
	if img == 0 {
		answer(nil, errors.New("macos: the surface drew no pixels"))
		return
	}
	crop := apple.Rect(
		math.Floor((localRegion.Origin.X-bounds.Origin.X)*scale),
		math.Floor((localRegion.Origin.Y-bounds.Origin.Y)*scale),
		math.Ceil(localRegion.Size.Width*scale),
		math.Ceil(localRegion.Size.Height*scale),
	)
	go func() {
		var (
			data []byte
			err  error
		)
		apple.WithPool(func() {
			defer apple.Release(img)
			data, err = apple.CroppedPNG(img, crop)
		})
		answer(data, err)
	}()
}

// captureOwnWindow uses the async screenshot API on macOS 14.4 and later.
func captureOwnWindow(number uint32, frame, region apple.CGRect, scale float64, answer func([]byte, error)) bool {
	content := objc.ID(apple.Class("SCShareableContent"))
	manager := objc.ID(apple.Class("SCScreenshotManager"))
	current := sel("getCurrentProcessShareableContentWithCompletionHandler:")
	if content == 0 || manager == 0 || !ffi.GetBoolOfSel(content, sel("respondsToSelector:"), current) {
		return false
	}
	ready := objcblock.New(func(_ objc.Block, list, failure objc.ID) {
		if list == 0 || failure != 0 {
			answer(nil, errors.New("macos: cannot enumerate this app's windows"))
			return
		}
		windows := ffi.GetID(list, sel("windows"))
		for i := range ffi.GetUint(windows, sel("count")) {
			w := ffi.GetIDOfUint(windows, sel("objectAtIndex:"), i)
			if uint32(ffi.GetUint(w, sel("windowID"))) == number {
				captureSCWindow(manager, w, frame, region, scale, answer)
				return
			}
		}
		answer(nil, errors.New("macos: this app's window is unavailable for capture"))
	})
	ffi.SendBlock(content, current, ready)
	ffi.BlockRelease(ready)
	return true
}

func captureSCWindow(manager, window objc.ID, frame, region apple.CGRect, scale float64, answer func([]byte, error)) {
	filter := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("SCContentFilter")), sel("alloc")), sel("initWithDesktopIndependentWindow:"), window)
	config := ffi.GetID(objc.ID(apple.Class("SCStreamConfiguration")), sel("new"))
	ffi.SendInt(config, sel("setWidth:"), int(math.Round(frame.Size.Width*scale)))
	ffi.SendInt(config, sel("setHeight:"), int(math.Round(frame.Size.Height*scale)))
	ffi.SendBool(config, sel("setShowsCursor:"), false)
	ffi.SendBool(config, sel("setIgnoreShadowsSingleWindow:"), true)
	x := math.Floor((region.Origin.X - frame.Origin.X) * scale)
	y := math.Floor((frame.Origin.Y + frame.Size.Height - region.Origin.Y - region.Size.Height) * scale)
	crop := apple.Rect(x, y, math.Ceil(region.Size.Width*scale), math.Ceil(region.Size.Height*scale))
	finished := objcblock.New(func(_ objc.Block, img uintptr, failure objc.ID) {
		if failure != 0 {
			answer(nil, errors.New("macos: "+apple.GoString(ffi.GetID(failure, sel("localizedDescription")))))
			return
		}
		if img == 0 {
			answer(nil, errors.New("macos: the window produced no screenshot"))
			return
		}
		apple.Retain(img)
		go func() {
			var (
				data []byte
				err  error
			)
			apple.WithPool(func() {
				defer apple.Release(img)
				data, err = apple.CroppedPNG(img, crop)
			})
			answer(data, err)
		}()
	})
	ffi.SendIDIDBlock(manager, sel("captureImageWithFilter:configuration:completionHandler:"), filter, config, finished)
	ffi.BlockRelease(finished)
	ffi.Send(config, selRelease)
	ffi.Send(filter, selRelease)
}
