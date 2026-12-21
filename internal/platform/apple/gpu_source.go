//go:build darwin

package apple

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/svgdecode"
)

func decodeStraightCGImage(data []byte) (uintptr, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("apple: empty image data")
	}
	ensureImageIO()
	cfData := cfDataCreate(0, &data[0], len(data))
	defer Release(cfData)
	src := cgImageSourceCreateWithData(cfData, 0)
	if src == 0 {
		return 0, fmt.Errorf("apple: unsupported image data")
	}
	defer Release(src)
	img := cgImageSourceCreateImage(src, 0, 0)
	if img == 0 {
		return 0, fmt.Errorf("apple: cannot decode the image")
	}
	return img, nil
}

type vImageBuffer struct {
	data     uintptr
	height   uint
	width    uint
	rowBytes uint
}

type vImageCGImageFormat struct {
	bitsPerComponent uint32
	bitsPerPixel     uint32
	colorSpace       uintptr
	bitmapInfo       uint32
	version          uint32
	decode           uintptr
	renderingIntent  int32
	_pad             uint32
}

var (
	vImageOnce            sync.Once
	vImageInitWithCGImage func(buf *vImageBuffer, format *vImageCGImageFormat, bgColor uintptr, img uintptr, flags uint32) int
	vImageAvailable       bool
)

func ensureVImage() bool {
	vImageOnce.Do(func() {
		lib := load("/System/Library/Frameworks/Accelerate.framework/Accelerate")
		if lib == 0 {
			return
		}
		if _, err := purego.Dlsym(lib, "vImageBuffer_InitWithCGImage"); err != nil {
			return
		}
		purego.RegisterLibFunc(&vImageInitWithCGImage, lib, "vImageBuffer_InitWithCGImage")
		vImageAvailable = true
	})
	return vImageAvailable
}

func (r *gpuRender) startTextureSource(texID driver.GPUID, ts driver.GPUTextureSourceDesc) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	srcCtx := r.sourceCtx
	dev := r.device
	if dev != 0 {
		ffi.Send(dev, selRetain)
	}
	gen := r.generation.Load()
	r.sourceWG.Add(1)
	r.mu.Unlock()
	go r.loadTextureSource(srcCtx, dev, gen, texID, ts)
}

func (r *gpuRender) loadTextureSource(srcCtx context.Context, dev objc.ID, gen uint32, texID driver.GPUID, ts driver.GPUTextureSourceDesc) {
	defer r.sourceWG.Done()
	if dev != 0 {
		defer ffi.Send(dev, selRelease)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := poolPush()
	defer poolPop(pool)

	emitErr := func(code driver.GPUErrorCode, imgErr, msg string) {
		if srcCtx.Err() != nil || ts.RequestID == 0 {
			return
		}
		r.emit(&driver.GPUEvent{
			Kind:       driver.GPUEventTextureSource,
			Generation: gen,
			RequestID:  ts.RequestID,
			TextureID:  texID,
			ErrorCode:  code,
			ImageError: imgErr,
			Message:    msg,
		})
	}

	data, err := imageload.Load(srcCtx, ts.Source, nil)
	if err != nil {
		if srcCtx.Err() != nil {
			return
		}
		errKind := driver.ImageNetwork
		if strings.HasPrefix(ts.Source.URI, "data:") {
			errKind = driver.ImageDecode
		}
		emitErr(driver.GPUErrorFailed, errKind, err.Error())
		return
	}

	var cgImg uintptr
	if ts.AlphaMode == driver.GPUAlphaStraight && !svgdecode.Sniff(data) {
		cgImg, err = decodeStraightCGImage(data)
		if err != nil {
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, err.Error())
			return
		}
	} else {
		d, err := decode(srcCtx, data, request{scale: 1, ratio: 1, still: true})
		if err != nil {
			if srcCtx.Err() != nil {
				return
			}
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, err.Error())
			return
		}
		cgImg = d.image
	}
	if cgImg == 0 {
		emitErr(driver.GPUErrorFailed, driver.ImageDecode, "apple: cannot decode the image")
		return
	}
	defer Release(cgImg)

	w, h := cgImageGetWidth(cgImg), cgImageGetHeight(cgImg)
	if w <= 0 || h <= 0 {
		emitErr(driver.GPUErrorFailed, driver.ImageDecode, "apple: image has no pixels")
		return
	}
	const maxDim = 8192
	if w > maxDim || h > maxDim {
		emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("apple: decoded texture %dx%d exceeds limit %d", w, h, maxDim))
		return
	}
	fullMips := driver.GPUMipLevels(uint32(w), uint32(h))
	mips := ts.MipLevels
	if ts.GenerateMipmaps {
		if mips == 0 {
			mips = fullMips
		} else if mips > fullMips {
			emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("apple: texture mip levels %d exceed maximum %d for %dx%d", mips, fullMips, w, h))
			return
		}
	} else {
		if mips == 0 {
			mips = 1
		} else if mips > fullMips {
			emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("apple: texture mip levels %d exceed maximum %d for %dx%d", mips, fullMips, w, h))
			return
		}
	}

	rowBytes := uint(w * 4)
	totalBytes := rowBytes * uint(h)
	if dev == 0 {
		emitErr(driver.GPUErrorFailed, "", "apple: Metal device unavailable")
		return
	}
	staging := ffi.GetIDOfUintUint(dev, sel("newBufferWithLength:options:"), totalBytes, uint(0))
	if staging == 0 {
		emitErr(driver.GPUErrorOutOfMemory, "", fmt.Sprintf("apple: Metal could not allocate %d-byte staging buffer", totalBytes))
		return
	}
	ptr := uintptr(ffi.GetID(staging, sel("contents")))
	if ptr == 0 {
		ffi.Send(staging, selRelease)
		emitErr(driver.GPUErrorOutOfMemory, "", "apple: Metal staging buffer has nil contents")
		return
	}

	isBGRA := ts.Format == driver.GPUFormatBGRA8Unorm || ts.Format == driver.GPUFormatBGRA8UnormSRGB
	if err := rasterizeCGImageInto(cgImg, ptr, w, h, isBGRA, ts.AlphaMode == driver.GPUAlphaStraight); err != nil {
		ffi.Send(staging, selRelease)
		emitErr(driver.GPUErrorFailed, driver.ImageDecode, err.Error())
		return
	}

	texDesc := driver.GPUTextureDesc{
		Label:       ts.Label,
		Dimension:   driver.GPUDim2D,
		Width:       uint32(w),
		Height:      uint32(h),
		Layers:      1,
		MipLevels:   mips,
		SampleCount: 1,
		Format:      ts.Format,
		Usage:       ts.Usage,
	}

	enqueued := r.enqueue(gpuWork{fn: func(run bool) {
		defer ffi.Send(staging, selRelease)
		if !run || srcCtx.Err() != nil || r.device != dev || r.queue == 0 || r.generation.Load() != gen {
			return
		}
		o := gpuNewTexture(r.device, texDesc)
		if o == 0 {
			emitErr(driver.GPUErrorOutOfMemory, "", fmt.Sprintf("Metal could not allocate a %dx%d texture", w, h))
			return
		}
		cmd := ffi.GetID(r.queue, sel("commandBuffer"))
		if cmd == 0 {
			ffi.Send(o, selRelease)
			emitErr(driver.GPUErrorFailed, "", "Metal could not allocate a command buffer for texture upload")
			return
		}
		enc := ffi.GetID(cmd, sel("blitCommandEncoder"))
		sendIDUintUintUintGpuOriginIDUintUintGpuOrigin(enc, sel("copyFromBuffer:sourceOffset:sourceBytesPerRow:sourceBytesPerImage:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:"), staging, uint(0), rowBytes, totalBytes, gpuOrigin{X: uint(w), Y: uint(h), Z: 1}, o, uint(0), uint(0), gpuOrigin{})
		if ts.GenerateMipmaps && mips > 1 {
			ffi.SendID(enc, sel("generateMipmapsForTexture:"), o)
		}
		ffi.Send(enc, sel("endEncoding"))
		ffi.Send(cmd, sel("commit"))
		if r.last != 0 {
			ffi.Send(r.last, selRelease)
		}
		r.last = ffi.GetID(cmd, selRetain)

		if old := r.textures[texID]; old != nil {
			ffi.Send(old.object, selRelease)
		}
		r.textures[texID] = &gpuTexture{object: o, desc: texDesc}

		if ts.RequestID != 0 {
			r.emit(&driver.GPUEvent{
				Kind:       driver.GPUEventTextureSource,
				Generation: gen,
				RequestID:  ts.RequestID,
				TextureID:  texID,
				Width:      w,
				Height:     h,
				MipLevels:  mips,
			})
		}
	}})
	if !enqueued {
		ffi.Send(staging, selRelease)
	}
}

func rasterizeCGImageInto(cgImg uintptr, dst uintptr, w, h int, bgra, straight bool) error {
	const (
		kCGImageAlphaPremultipliedLast  = 1
		kCGImageAlphaPremultipliedFirst = 2
		kCGImageAlphaLast               = 3
		kCGImageAlphaFirst              = 4
		kCGBitmapByteOrder32Little      = 2 << 12
		kvImageNoAllocate               = 512
	)
	if straight && ensureVImage() {
		var bitmapInfo uint32 = kCGImageAlphaLast
		if bgra {
			bitmapInfo = kCGImageAlphaFirst | kCGBitmapByteOrder32Little
		}
		vbuf := vImageBuffer{
			data:     dst,
			height:   uint(h),
			width:    uint(w),
			rowBytes: uint(w * 4),
		}
		vfmt := vImageCGImageFormat{
			bitsPerComponent: 8,
			bitsPerPixel:     32,
			colorSpace:       srgb,
			bitmapInfo:       bitmapInfo,
		}
		if errCode := vImageInitWithCGImage(&vbuf, &vfmt, 0, cgImg, kvImageNoAllocate); errCode == 0 {
			return nil
		}
	}

	bitmapsLoaded.Do(loadBitmaps)
	var bitmapInfo uint32 = kCGImageAlphaPremultipliedLast
	if bgra {
		bitmapInfo = kCGImageAlphaPremultipliedFirst | kCGBitmapByteOrder32Little
	}
	ctx := cgBitmapContextCreate(dst, uintptr(w), uintptr(h), 8, uintptr(w*4), srgb, bitmapInfo)
	if ctx == 0 {
		return fmt.Errorf("apple: cannot create bitmap context for %dx%d image", w, h)
	}
	defer Release(ctx)
	cgContextDrawImage(ctx, Rect(0, 0, float64(w), float64(h)), cgImg)
	if straight {
		pix := unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&dst))), w*h*4)
		for i := 0; i+3 < len(pix); i += 4 {
			a := pix[i+3]
			if a > 0 && a < 255 {
				pix[i+0] = uint8(min((uint32(pix[i+0])*255+uint32(a)/2)/uint32(a), 255))
				pix[i+1] = uint8(min((uint32(pix[i+1])*255+uint32(a)/2)/uint32(a), 255))
				pix[i+2] = uint8(min((uint32(pix[i+2])*255+uint32(a)/2)/uint32(a), 255))
			}
		}
	}
	return nil
}
