//go:build darwin

package apple

import (
	"math"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

type pipVideo struct {
	owner         *PictureInPicture
	wake          func()
	output, layer objc.ID
	size          CGSize
	transform     affine
	until         time.Time
}

var (
	pipVideoOnce   sync.Once
	pixelFormatKey uintptr
	imageFromPixel func(uintptr, uintptr, *uintptr) int32
)

func loadPiPVideo() {
	cv := load("/System/Library/Frameworks/CoreVideo.framework/CoreVideo")
	vt := load("/System/Library/Frameworks/VideoToolbox.framework/VideoToolbox")
	pixelFormatKey = constant(cv, "kCVPixelBufferPixelFormatTypeKey")
	purego.RegisterLibFunc(&imageFromPixel, vt, "VTCreateCGImageFromCVPixelBuffer")
}

// SetPictureInPictureOwner selects the custom PiP tree that renders this video, or nil when the video returns to the ordinary view hierarchy.
func (v *Video) SetPictureInPictureOwner(owner *PictureInPicture, wake func()) {
	if v.frame.owner == owner {
		return
	}
	v.closePiPVideo()
	v.frame.owner, v.frame.wake = owner, wake
	if owner == nil {
		v.frame.wake = nil
	}
	v.show()
	v.openPiPVideo()
	v.applyGravity()
	v.configurePiP()
}

func (v *Video) openPiPVideo() {
	if v.frame.owner == nil || v.player == 0 {
		return
	}
	item := ffi.GetID(v.player, sel("currentItem"))
	if item == 0 {
		return
	}
	pipVideoOnce.Do(loadPiPVideo)
	const bgra = 0x42475241
	format := int32Number(bgra)
	attrs := dictionary([]uintptr{pixelFormatKey}, []uintptr{format})
	output := ffi.GetIDOfUintptr(ffi.GetID(objc.ID(Class("AVPlayerItemVideoOutput")), sel("alloc")), sel("initWithPixelBufferAttributes:"), attrs)
	Release(attrs)
	Release(format)
	if output == 0 {
		return
	}
	ffi.SendBool(output, sel("setSuppressesPlayerRendering:"), true)
	ffi.SendID(item, sel("addOutput:"), output)
	v.frame.output = output
	v.setPiPBackgroundPolicy(true)
	v.requestPiPVideoFrame()
}

func (v *Video) setPiPBackgroundPolicy(continues bool) {
	policy := sel("setAudiovisualBackgroundPlaybackPolicy:")
	if v.player != 0 && ffi.GetBoolOfSel(v.player, sel("respondsToSelector:"), policy) {
		const automatic, continuesIfPossible = 1, 3
		value := automatic
		if continues {
			value = continuesIfPossible
		}
		ffi.SendInt(v.player, policy, value)
	}
}

func (v *Video) closePiPVideo() {
	f := &v.frame
	if f.output != 0 {
		ffi.SendID(ffi.GetID(v.player, sel("currentItem")), sel("removeOutput:"), f.output)
		ffi.Send(f.output, sel("release"))
		v.setPiPBackgroundPolicy(false)
	}
	if f.layer != 0 {
		ffi.Send(f.layer, sel("removeFromSuperlayer"))
		ffi.Send(f.layer, sel("release"))
		if f.owner != nil {
			f.owner.Dirty()
		}
		if f.wake != nil {
			f.wake()
		}
	}
	*f = pipVideo{owner: f.owner, wake: f.wake}
}

func (v *Video) requestPiPVideoFrame() {
	if v.frame.output != 0 {
		// A paused item can need another tick as it decodes its first frame after loading or seeking. Resume and seek completion can wake it again.
		v.frame.until = time.Now().Add(2 * time.Second)
		if v.frame.wake != nil {
			v.frame.wake()
		}
	}
}

// UpdatePictureInPictureFrame brings the detached video layer up to the player's current time. It returns whether another video tick is needed.
func (v *Video) UpdatePictureInPictureFrame(background bool) bool {
	f := &v.frame
	if f.output == 0 || f.owner.closing || (background && !f.owner.ContinuesInBackground()) || v.status.failed {
		return false
	}
	at := getCmTime(v.player, sel("currentTime"))
	if getBoolOfCmTime(f.output, sel("hasNewPixelBufferForItemTime:"), at) {
		if pixel := getIDOfCmTimeUintptr(f.output, sel("copyPixelBufferForItemTime:itemTimeForDisplay:"), at, uintptr(0)); pixel != 0 {
			v.showPiPVideoFrame(uintptr(pixel))
			Release(uintptr(pixel))
		}
	}
	return v.status.play.Playing || time.Now().Before(f.until)
}

func (v *Video) showPiPVideoFrame(pixel uintptr) {
	var image uintptr
	if imageFromPixel(pixel, 0, &image) != 0 || image == 0 {
		return
	}
	defer Release(image)
	f := &v.frame
	if f.layer == 0 {
		f.layer = ffi.GetID(objc.ID(Class("CALayer")), sel("new"))
		f.transform = pipVideoTransform(ffi.GetID(v.player, sel("currentItem")))
		ffi.SendID(ffi.GetID(v.holder, sel("layer")), sel("addSublayer:"), f.layer)
	}
	size := CGSize{Width: float64(cgImageGetWidth(image)), Height: float64(cgImageGetHeight(image))}
	if f.size != size {
		f.size = size
		v.layoutPiPVideo()
	}
	ffi.SendUintptr(f.layer, sel("setContents:"), image)
	f.until = time.Time{}
	f.owner.Dirty()
	v.markFirstFrameReady(v.status)
}

func pipVideoTransform(item objc.ID) affine {
	tracks := ffi.GetID(item, sel("tracks"))
	for i, count := uintptr(0), ffi.GetUintptr(tracks, sel("count")); i < count; i++ {
		track := ffi.GetIDOfUintptr(tracks, sel("objectAtIndex:"), i)
		if ffi.GetBool(track, sel("isEnabled")) {
			asset := ffi.GetID(track, sel("assetTrack"))
			if GoString(ffi.GetID(asset, sel("mediaType"))) == "vide" {
				return getAffine(asset, sel("preferredTransform"))
			}
		}
	}
	return affine{A: 1, D: 1}
}

func (v *Video) layoutPiPVideo() {
	f := &v.frame
	if f.layer == 0 {
		return
	}
	m := f.transform
	w, h := f.size.Width, f.size.Height
	rotatedW, rotatedH := math.Abs(m.A)*w+math.Abs(m.C)*h, math.Abs(m.B)*w+math.Abs(m.D)*h
	if rotatedW == 0 || rotatedH == 0 {
		return
	}
	bounds := ffi.GetRect(v.holder, sel("bounds"))
	sx, sy := bounds.Size.Width/rotatedW, bounds.Size.Height/rotatedH
	if v.config.ResizeMode == driver.Cover {
		sx, sy = max(sx, sy), max(sx, sy)
	} else if v.config.ResizeMode != driver.Stretch {
		sx, sy = min(sx, sy), min(sx, sy)
	}
	// The layer is anchored at its center, so only the linear part of the track transform is needed to orient it in the holder.
	WithoutAnimation(func() {
		ffi.SendRect(f.layer, sel("setBounds:"), Rect(0, 0, w, h))
		ffi.SendPoint(f.layer, sel("setPosition:"), CGPoint{X: bounds.Size.Width / 2, Y: bounds.Size.Height / 2})
		sendAffine(f.layer, sel("setAffineTransform:"), affine{A: sx * m.A, B: sy * m.B, C: sx * m.C, D: sy * m.D})
	})
}
