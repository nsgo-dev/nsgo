//go:build windows

package windows

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

// Windows Imaging Component (WIC) decodes local raster image files directly
// from their filesystem path into native CoTaskMemAlloc buffers of
// premultiplied BGRA (GUID_WICPixelFormat32bppPBGRA), keeping both encoded
// file bytes and decoded pixels off Go's heap. Multi-frame animations, SVG,
// KTX2 and any format WIC rejects fall back cleanly to imagedecode.
// NSGO_WIC=0 disables WIC for testing or diagnostics.

var (
	clsidWICImagingFactory       = parseGUID("CACAF262-9370-4615-A13B-9F5539DA4C0A")
	iidWICImagingFactory         = parseGUID("EC5EC8A9-C395-4314-9C77-54D7A935FF70")
	guidWICPixelFormat32bppPBGRA = parseGUID("6FDDC324-4E03-4BFE-B185-3D77768DC910")
	errWICFallback               = errors.New("wic: fall back to imagedecode")
)

const (
	// IWICImagingFactory vtable slots.
	wicFactoryCreateDecoderFromFilename = 3
	wicFactoryCreateFormatConverter     = 10

	// IWICBitmapDecoder vtable slots.
	wicDecoderGetFrameCount = 12
	wicDecoderGetFrame      = 13

	// IWICBitmapSource / IWICBitmapFrameDecode / IWICFormatConverter vtable slots.
	wicSourceGetSize    = 3
	wicSourceCopyPixels = 7

	// IWICFormatConverter vtable slots.
	wicConverterInitialize = 8
)

// nativePixels owns a CoTaskMemAlloc pixel buffer outside Go's heap. free
// releases it once, when the owning slot drops its picture or when the
// collector finds the picture unreachable first.
type nativePixels struct {
	ptr   uintptr
	freed atomic.Bool
}

func (n *nativePixels) free() {
	if n == nil || n.freed.Swap(true) {
		return
	}
	if n.ptr != 0 {
		coTaskMemFree.Call(n.ptr)
	}
}

func (p *picture) own(n *nativePixels) {
	p.native = n
	runtime.AddCleanup(p, func(n *nativePixels) { n.free() }, n)
}

func (p *picture) free() {
	if p != nil {
		p.native.free()
	}
}

func wicDisabled() bool {
	return os.Getenv("NSGO_WIC") == "0"
}

func withWICFactory(fn func(factory *comObject) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const (
		coinitMultithreaded = 0
		rpcEChangedMode     = 0x80010106
	)
	hr, _, _ := coInitializeEx.Call(0, coinitMultithreaded)
	if hr == 0 || hr == 1 {
		defer coUninitialize.Call()
	} else if uint32(hr) != rpcEChangedMode {
		return hresultError("wic: CoInitializeEx", hr)
	}
	var factory *comObject
	if hr, _, _ := coCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidWICImagingFactory)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidWICImagingFactory)),
		uintptr(unsafe.Pointer(&factory)),
	); failed(hr) || factory == nil {
		return hresultError("wic: CoCreateInstance(WICImagingFactory)", hr)
	}
	defer factory.release()
	return fn(factory)
}

// wicDecodeFile decodes a still raster image file directly from path via WIC
// into a premultiplied BGRA buffer outside Go's heap. When still is false and
// the file has more than one frame, it returns errWICFallback so imagedecode
// handles animation delays, disposal and loop counts.
func wicDecodeFile(path string, still bool) (*picture, error) {
	if path == "" || wicDisabled() {
		return nil, errWICFallback
	}
	var pic *picture
	err := withWICFactory(func(factory *comObject) error {
		const (
			genericRead                    = 0x80000000
			wicDecodeMetadataCacheOnDemand = 0
		)
		var decoder *comObject
		if hr := factory.call(
			wicFactoryCreateDecoderFromFilename,
			uintptr(unsafe.Pointer(wide(path))),
			0,
			genericRead,
			wicDecodeMetadataCacheOnDemand,
			uintptr(unsafe.Pointer(&decoder)),
		); failed(hr) || decoder == nil {
			return hresultError("wic: CreateDecoderFromFilename", hr)
		}
		defer decoder.release()

		var count uint32
		if hr := decoder.call(wicDecoderGetFrameCount, uintptr(unsafe.Pointer(&count))); failed(hr) {
			return hresultError("wic: GetFrameCount", hr)
		}
		if count == 0 {
			return errors.New("wic: image has no frames")
		}
		if !still && count > 1 {
			return errWICFallback
		}

		var frame *comObject
		if hr := decoder.call(wicDecoderGetFrame, 0, uintptr(unsafe.Pointer(&frame))); failed(hr) || frame == nil {
			return hresultError("wic: GetFrame", hr)
		}
		defer frame.release()

		var w, h uint32
		if hr := frame.call(wicSourceGetSize, uintptr(unsafe.Pointer(&w)), uintptr(unsafe.Pointer(&h))); failed(hr) {
			return hresultError("wic: GetSize", hr)
		}
		if w == 0 || h == 0 {
			return errors.New("wic: image has no pixels")
		}
		if int64(w)*int64(h) > imagedecode.MaxBitmapPixels {
			return fmt.Errorf("%w: %d×%d pixels", imagedecode.ErrTooLarge, w, h)
		}

		var conv *comObject
		if hr := factory.call(wicFactoryCreateFormatConverter, uintptr(unsafe.Pointer(&conv))); failed(hr) || conv == nil {
			return hresultError("wic: CreateFormatConverter", hr)
		}
		defer conv.release()

		// IWICFormatConverter::Initialize(src, &GUID_WICPixelFormat32bppPBGRA,
		// WICBitmapDitherTypeNone, nil, 0.0, WICBitmapPaletteTypeCustom).
		var argBuf [8]uintptr
		args := append(argBuf[:0], frame.ptr(), uintptr(unsafe.Pointer(&guidWICPixelFormat32bppPBGRA)), 0, 0)
		args = append(args, u64Args(0)...)
		args = append(args, 0)
		if hr := conv.callF(wicConverterInitialize, 1<<4, args...); failed(hr) {
			return hresultError("wic: FormatConverter.Initialize", hr)
		}

		stride := uint64(w) * 4
		size := stride * uint64(h)
		buf, _, _ := coTaskMemAlloc.Call(uintptr(size))
		if buf == 0 {
			return errors.New("wic: out of memory")
		}
		if hr := conv.call(wicSourceCopyPixels, 0, uintptr(stride), uintptr(size), buf); failed(hr) {
			coTaskMemFree.Call(buf)
			return hresultError("wic: CopyPixels", hr)
		}
		pix := unsafe.Slice(*(**byte)(unsafe.Pointer(&buf)), int(size))
		pic = &picture{
			width:  int(w),
			height: int(h),
			frames: []imagedecode.Frame{{Pix: pix}},
			size:   driver.Size{Width: driver.Points(w), Height: driver.Points(h)},
		}
		pic.own(&nativePixels{ptr: buf})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return pic, nil
}

// wicSizeFile reads a local raster image's pixel dimensions directly from path
// via WIC without decoding pixels or copying the file onto Go's heap.
func wicSizeFile(path string) (driver.Size, error) {
	if path == "" || wicDisabled() {
		return driver.Size{}, imagedecode.ErrFormat
	}
	var sz driver.Size
	err := withWICFactory(func(factory *comObject) error {
		const (
			genericRead                    = 0x80000000
			wicDecodeMetadataCacheOnDemand = 0
		)
		var decoder *comObject
		if hr := factory.call(
			wicFactoryCreateDecoderFromFilename,
			uintptr(unsafe.Pointer(wide(path))),
			0,
			genericRead,
			wicDecodeMetadataCacheOnDemand,
			uintptr(unsafe.Pointer(&decoder)),
		); failed(hr) || decoder == nil {
			return hresultError("wic: CreateDecoderFromFilename", hr)
		}
		defer decoder.release()

		var frame *comObject
		if hr := decoder.call(wicDecoderGetFrame, 0, uintptr(unsafe.Pointer(&frame))); failed(hr) || frame == nil {
			return hresultError("wic: GetFrame", hr)
		}
		defer frame.release()

		var w, h uint32
		if hr := frame.call(wicSourceGetSize, uintptr(unsafe.Pointer(&w)), uintptr(unsafe.Pointer(&h))); failed(hr) {
			return hresultError("wic: GetSize", hr)
		}
		if w == 0 || h == 0 {
			return errors.New("wic: image has no pixels")
		}
		sz = driver.Size{Width: driver.Points(w), Height: driver.Points(h)}
		return nil
	})
	if err != nil {
		return driver.Size{}, err
	}
	return sz, nil
}
