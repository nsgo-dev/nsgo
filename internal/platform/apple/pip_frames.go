//go:build darwin

package apple

import (
	"fmt"
	"math"
	"structs"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Sample frames are drawn directly into a locked CVPixelBuffer, with one
// pending dirty flag rather than a queue of retained images. AVKit keeps
// the last enqueued frame while the engine or app is suspended.
var sampleOnce sync.Once
var pixelSurfaceKey, pixelSpaceKey uintptr

var (
	immediateKey uintptr
)

type sampleTiming struct {
	_                              structs.HostLayout
	Duration, Presentation, Decode cmTime
}

func loadSamples() {
	pixelBuffersLoaded.Do(loadPixelBuffers)
	cv := load("/System/Library/Frameworks/CoreVideo.framework/CoreVideo")
	cm := load("/System/Library/Frameworks/CoreMedia.framework/CoreMedia")
	ffi.LoadCoreMedia()
	ffi.LoadCoreVideo()
	pixelSurfaceKey = constant(cv, "kCVPixelBufferIOSurfacePropertiesKey")
	pixelSpaceKey = constant(cv, "kCVImageBufferCGColorSpaceKey")
	immediateKey = constant(cm, "kCMSampleAttachmentKey_DisplayImmediately")
	bitmapsLoaded.Do(loadBitmaps)
}

// Dirty coalesces tree changes until the next display frame.
func (p *PictureInPicture) Dirty() { p.framePending = true }

// DrawFrame draws a custom tree's layer only when AVKit can accept it.
// It returns true while a pending frame needs a display tick to retry.
func (p *PictureInPicture) DrawFrame(tree objc.ID, scale float64) bool {
	if p.closing || !p.custom || p.controller == 0 || !p.framePending {
		return false
	}
	p.update()
	if ffi.GetInt(p.layer, sel("status")) == 2 { // AVQueuedSampleBufferRenderingStatusFailed
		ffi.Send(p.layer, sel("flush"))
	}
	if !ffi.GetBool(p.layer, sel("isReadyForMoreMediaData")) {
		return true
	}
	c := p.snapshot.Load()
	w := min(max(int(math.Ceil(float64(c.Size.Width)*scale)), 1), 2048)
	h := min(max(int(math.Ceil(float64(c.Size.Height)*scale)), 1), 2048)
	sample, err := sampleOfLayer(tree, w, h, float64(c.Size.Width), float64(c.Size.Height), clampPiPPosition(c.Position, c.Duration))
	p.framePending = false
	if err != nil {
		p.fail(err.Error())
		return false
	}
	ffi.SendUintptr(p.layer, sel("enqueueSampleBuffer:"), sample)
	Release(sample)
	if now := time.Now(); !p.lastFrame.IsZero() {
		p.state.FrameInterval = now.Sub(p.lastFrame)
		p.lastFrame = now
	} else {
		p.lastFrame = now
	}
	if p.state.Active && time.Since(p.lastStats) >= time.Second && p.state.FrameInterval > 0 {
		p.lastStats = time.Now()
		p.report()
	}
	p.update()
	return false
}

// sampleOfLayer pictures only this detached content tree. CoreVideo
// owns the pixels, and no pointer to Go memory survives the call.
func sampleOfLayer(layer objc.ID, w, h int, pointsW, pointsH float64, position time.Duration) (uintptr, error) {
	sampleOnce.Do(loadSamples)
	var pixels, format, sample uintptr
	empty := dictionary(nil, nil)
	defer Release(empty)
	attrs := dictionary([]uintptr{pixelSurfaceKey}, []uintptr{empty})
	defer Release(attrs)
	if status := ffi.CVPixelBufferCreate(0, w, h, pixelBGRA, attrs, &pixels); status != 0 {
		return 0, fmt.Errorf("PiP pixel buffer: %d", status)
	}
	defer Release(pixels)
	ffi.CVBufferSetAttachment(pixels, pixelSpaceKey, srgb, 1)
	if status := ffi.CVPixelBufferLockBaseAddress(pixels, 0); status != 0 {
		return 0, fmt.Errorf("PiP pixel lock: %d", status)
	}
	defer ffi.CVPixelBufferUnlockBaseAddress(pixels, 0)
	const premultipliedFirst, byteOrder32Little = 2, 2 << 12
	ctx := cgBitmapContextCreate(ffi.CVPixelBufferGetBaseAddress(pixels), uintptr(w), uintptr(h), 8, ffi.CVPixelBufferGetBytesPerRow(pixels), srgb, premultipliedFirst|byteOrder32Little)
	if ctx == 0 {
		return 0, fmt.Errorf("PiP bitmap context could not be created")
	}
	ffi.CGContextClearRect(ctx, Rect(0, 0, float64(w), float64(h)))
	ffi.CGContextTranslateCTM(ctx, 0, float64(h))
	ffi.CGContextScaleCTM(ctx, float64(w)/pointsW, -float64(h)/pointsH)
	ffi.SendUintptr(layer, sel("renderInContext:"), ctx)
	Release(ctx)
	if status := ffi.CMVideoFormatDescriptionCreateForImageBuffer(0, pixels, &format); status != 0 {
		return 0, fmt.Errorf("PiP video format: %d", status)
	}
	defer Release(format)
	timing := sampleTiming{Presentation: cmTimeOf(position)}
	if status := ffi.CMSampleBufferCreateForImageBuffer(0, pixels, true, 0, 0, format, unsafe.Pointer(&timing), &sample); status != 0 {
		return 0, fmt.Errorf("PiP video frame: %d", status)
	}
	if attachments := ffi.CMSampleBufferGetSampleAttachmentsArray(sample, true); attachments != 0 {
		ffi.CFDictionarySetValue(ffi.CFArrayGetValueAtIndex(attachments, 0), immediateKey, cfTrue)
	}
	return sample, nil
}

// clampPiPPosition keeps the display layer's timebase within [0, duration] for
// finite playback, as AVPictureInPictureSampleBufferPlaybackDelegate requires.
func clampPiPPosition(position, duration time.Duration) time.Duration {
	if position < 0 {
		position = 0
	}
	if duration > 0 && position > duration {
		return duration
	}
	return position
}

func (p *PictureInPicture) configureTimebase(c driver.PictureInPictureConfig) {
	sampleOnce.Do(loadSamples)
	if p.timebase == 0 {
		if ffi.CMTimebaseCreateWithSourceClock(0, ffi.CMClockGetHostTimeClock(), &p.timebase) != 0 {
			p.fail("PiP sample clock could not be created")
			return
		}
		ffi.SendUintptr(p.layer, sel("setControlTimebase:"), p.timebase)
	}
	ffi.CMTimebaseSetTime(p.timebase, cmTimeOf(clampPiPPosition(c.Position, c.Duration)))
	rate := float64(1)
	if c.Paused {
		rate = 0
	}
	ffi.CMTimebaseSetRate(p.timebase, rate)
}
