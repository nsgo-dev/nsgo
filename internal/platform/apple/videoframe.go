//go:build darwin

package apple

import (
	"context"
	"errors"
	"image"
	"math"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// videoFrameHost decodes core.ExtractVideoFrame's frames with AVFoundation's image generator.
type videoFrameHost struct{}

func init() { driver.VideoFrameHost = videoFrameHost{} }

// videoFrameAV loads AVFoundation for frames off the main thread; loadAVFoundation also registers a view class, which only the main thread does.
var videoFrameAV struct {
	once sync.Once
	ok   bool
}

// ExtractVideoFrame decodes on a goroutine of its own, in an autorelease pool, and waits for it or ctx.
func (videoFrameHost) ExtractVideoFrame(ctx context.Context, path string, at time.Duration, maxEdge int) (driver.DecodedVideoFrame, error) {
	videoFrameAV.once.Do(func() {
		_, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		videoFrameAV.ok = err == nil
	})
	if !videoFrameAV.ok {
		return driver.DecodedVideoFrame{}, driver.ErrVideoFrameUnsupported
	}
	type result struct {
		frame driver.DecodedVideoFrame
		err   error
	}
	done := make(chan result, 1)
	go WithPool(func() {
		frame, err := generateVideoFrame(path, at, maxEdge)
		done <- result{frame, err}
	})
	select {
	case r := <-done:
		return r.frame, r.err
	case <-ctx.Done():
		return driver.DecodedVideoFrame{}, ctx.Err()
	}
}

// generateVideoFrame asks an AVAssetImageGenerator, which applies the track's transform and scales within maxEdge, for the frame at at, exactly when at is not 0. copyCGImageAtTime is deprecated from macOS 15 and iOS 18 but still works; its asynchronous replacement's completion block takes a CMTime by value, which no block in this backend passes yet.
func generateVideoFrame(path string, at time.Duration, maxEdge int) (driver.DecodedVideoFrame, error) {
	var frame driver.DecodedVideoFrame
	location := ffi.GetIDOfID(objc.ID(Class("NSURL")), sel("fileURLWithPath:"), NSString(path))
	options := ffi.GetIDOfIDID(objc.ID(Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), ffi.GetIDOfBool(objc.ID(Class("NSNumber")), sel("numberWithBool:"), true), NSString("AVURLAssetPreferPreciseDurationAndTimingKey"))
	asset := ffi.GetIDOfIDID(objc.ID(Class("AVURLAsset")), sel("URLAssetWithURL:options:"), location, options)
	if asset == 0 {
		return frame, driver.ErrNoVideoFrame
	}
	tracks := ffi.GetIDOfID(asset, sel("tracksWithMediaType:"), avName("AVMediaTypeVideo"))
	if tracks == 0 || ffi.GetUint(tracks, sel("count")) == 0 {
		return frame, driver.ErrNoVideoFrame
	}
	track := ffi.GetIDOfUint(tracks, sel("objectAtIndex:"), uint(0))
	natural := ffi.GetSize(track, sel("naturalSize"))
	transform := getAffine(track, sel("preferredTransform"))
	frame.Duration = cmDuration(getCmTime(asset, sel("duration")))

	generator := ffi.GetIDOfID(objc.ID(Class("AVAssetImageGenerator")), sel("assetImageGeneratorWithAsset:"), asset)
	if generator == 0 {
		return frame, driver.ErrVideoFrameUnsupported
	}
	ffi.SendBool(generator, sel("setAppliesPreferredTrackTransform:"), true)
	if maxEdge > 0 {
		ffi.SendSize(generator, sel("setMaximumSize:"), CGSize{Width: float64(maxEdge), Height: float64(maxEdge)})
	}
	if at > 0 {
		zero := cmTimeOf(0)
		sendCmTime(generator, sel("setRequestedTimeToleranceBefore:"), zero)
		sendCmTime(generator, sel("setRequestedTimeToleranceAfter:"), zero)
		if frame.Duration > 0 {
			at = min(at, max(frame.Duration-time.Millisecond, 0))
		}
	}
	var failure objc.ID
	picture := getUintptrOfCmTimeUintptrPtr(generator, sel("copyCGImageAtTime:actualTime:error:"), cmTimeOf(at), uintptr(0), unsafe.Pointer(&failure))
	if picture == 0 && at > 0 {
		// If the exact timestamp falls past the last video sample (e.g. audio extends past video), allow matching an earlier frame.
		before := cmTimeOf(max(frame.Duration, at))
		sendCmTime(generator, sel("setRequestedTimeToleranceBefore:"), before)
		failure = 0
		picture = getUintptrOfCmTimeUintptrPtr(generator, sel("copyCGImageAtTime:actualTime:error:"), cmTimeOf(at), uintptr(0), unsafe.Pointer(&failure))
	}
	if picture == 0 {
		if failure != 0 {
			return frame, errors.New("video frame: " + GoString(ffi.GetID(failure, sel("localizedDescription"))))
		}
		return frame, driver.ErrNoVideoFrame
	}
	defer Release(picture)
	w, h := ImageSize(picture)
	if w <= 0 || h <= 0 {
		return frame, driver.ErrNoVideoFrame
	}
	bitmapsLoaded.Do(loadBitmaps)
	const premultipliedLast = 1
	ctx := cgBitmapContextCreate(0, uintptr(w), uintptr(h), 8, uintptr(w*4), srgb, premultipliedLast)
	if ctx == 0 {
		return frame, errors.New("video frame: cannot make an sRGB bitmap")
	}
	defer Release(ctx)
	ffi.CGContextDrawImage(ctx, Rect(0, 0, float64(w), float64(h)), picture)
	data := ffi.CGBitmapContextGetData(ctx)
	if data == 0 {
		return frame, errors.New("video frame: cannot read the sRGB bitmap")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	copy(img.Pix, unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&data))), w*h*4))
	frame.Image = img
	// Apply the track's preferredTransform to naturalSize so the display size stays upright regardless of MaxEdge.
	dw := math.Abs(natural.Width*transform.A + natural.Height*transform.C)
	dh := math.Abs(natural.Width*transform.B + natural.Height*transform.D)
	if dw > 0 && dh > 0 {
		frame.Width, frame.Height = int(math.Round(dw)), int(math.Round(dh))
	} else {
		frame.Width, frame.Height = int(math.Round(natural.Width)), int(math.Round(natural.Height))
	}
	return frame, nil
}
