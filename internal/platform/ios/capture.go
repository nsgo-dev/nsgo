//go:build ios

package ios

import (
	"errors"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

func (s *surface) capture(id driver.NodeID, count uint32) {
	answer := func(data []byte, err error) {
		s.engine.Dispatch(driver.CaptureResult(count, data, err))
	}
	apple.OnMain(func() {
		host := s.native
		window := ffi.GetID(host, sel("window"))
		if window == 0 {
			answer(nil, errors.New("ios: capture has no visible surface"))
			return
		}
		bounds := ffi.GetRect(host, selBounds)
		region := bounds
		if id != 0 {
			v := s.viewOf(id)
			if v == nil || ffi.GetID(v.native, sel("window")) != window {
				answer(nil, errors.New("ios: capture view is outside the surface"))
				return
			}
			region = ffi.GetRectOfRectID(v.native, sel("convertRect:toView:"), ffi.GetRect(v.native, selBounds), host)
			region = apple.IntersectRects(region, bounds)
		}
		if region.Size.Width <= 0 || region.Size.Height <= 0 {
			answer(nil, errors.New("ios: capture has no visible pixels"))
			return
		}
		region = ffi.GetRectOfRectID(host, sel("convertRect:toView:"), region, window)
		bounds = ffi.GetRect(window, selBounds)
		format := ffi.GetID(objc.ID(apple.Class("UIGraphicsImageRendererFormat")), sel("preferredFormat"))
		ffi.SendInt(format, sel("setPreferredRange:"), 2) // UIGraphicsImageRendererFormatRangeStandard
		renderer := ffi.GetIDOfSizeID(ffi.GetID(objc.ID(apple.Class("UIGraphicsImageRenderer")), selAlloc), sel("initWithSize:format:"), region.Size, format)
		drew := false
		draw := objcblock.New(func(_ objc.Block, _ objc.ID) {
			dst := apple.Rect(bounds.Origin.X-region.Origin.X, bounds.Origin.Y-region.Origin.Y, bounds.Size.Width, bounds.Size.Height)
			drew = ffi.GetBoolOfRectBool(window, sel("drawViewHierarchyInRect:afterScreenUpdates:"), dst, true)
		})
		picture := ffi.GetIDOfBlock(renderer, sel("imageWithActions:"), draw)
		ffi.BlockRelease(draw)
		ffi.Send(renderer, selRelease)
		img := apple.Retain(uintptr(ffi.GetID(picture, sel("CGImage"))))
		if !drew || img == 0 {
			apple.Release(img)
			answer(nil, errors.New("ios: the surface drew no pixels"))
			return
		}
		go func() {
			var (
				data []byte
				err  error
			)
			apple.WithPool(func() {
				defer apple.Release(img)
				data, err = apple.PNGImage(img)
			})
			answer(data, err)
		}()
	})
}
