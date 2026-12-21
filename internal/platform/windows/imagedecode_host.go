//go:build windows

package windows

import (
	"bytes"
	"context"
	"image"
	"math"
	"os"
	"runtime"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
	"github.com/nsgo-dev/nsgo/internal/platform/picked"
	"github.com/nsgo-dev/nsgo/internal/platform/raster"
	"github.com/nsgo-dev/nsgo/internal/platform/raster/gofallback"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

type imageDecodeHost struct{}

func init() {
	driver.ImageDecodeHost = raster.Host{Native: imageDecodeHost{}, Fallback: gofallback.Reader{}}
}

func isAnimatedWebPHeader(h []byte) bool {
	return len(h) >= 30 && string(h[12:16]) == "VP8X" && h[20]&0x02 != 0
}

func (imageDecodeHost) ReadRaster(ctx context.Context, r raster.Request) (driver.DecodedImage, error) {
	var d driver.DecodedImage
	if wicDisabled() {
		return d, driver.ErrImageDecodeUnsupported
	}
	format := imagedecode.Sniff(r.Header)
	// GIF and animated WebP frame 0 may occupy a sub-rectangle of the logical
	// canvas; let gofallback report the logical dimensions and composite frame 0.
	if format == imagedecode.GIF || (format == imagedecode.WebP && (!wicMayDecodeWebP() || isAnimatedWebPHeader(r.Header))) {
		return d, driver.ErrImageDecodeUnsupported
	}
	factory, closeFactory, err := openWICFactory()
	if err != nil {
		return d, err
	}
	defer closeFactory()

	var decoder *comObject
	var closeDecoder func()
	if r.Path != "" {
		const (
			genericRead                    = 0x80000000
			wicDecodeMetadataCacheOnDemand = 0
		)
		pathUTF16 := wide(r.Path)
		hr := ffi.WICFactoryCreateDecoderFromFilename(factory.ptr(), pathUTF16, 0, genericRead, wicDecodeMetadataCacheOnDemand, unsafe.Pointer(&decoder))
		runtime.KeepAlive(pathUTF16)
		if failed(hr) || decoder == nil {
			return d, hresultError("wic: CreateDecoderFromFilename", hr)
		}
		closeDecoder = decoder.release
	} else {
		decoder, closeDecoder, err = openWICDecoder(factory, r.Data)
		if err != nil {
			return d, err
		}
	}
	defer closeDecoder()

	frame, err := wicFirstFrame(decoder)
	if err != nil {
		return d, err
	}
	defer frame.release()

	w, h, err := wicFrameSize(frame)
	if err != nil {
		return d, err
	}
	turn := 1
	if format == imagedecode.JPEG {
		if r.Path != "" {
			if f, oerr := os.Open(r.Path); oerr == nil {
				turn = picked.JPEGOrientation(f)
				_ = f.Close()
			}
		} else {
			turn = picked.JPEGOrientation(bytes.NewReader(r.Data))
		}
	}
	uprightW, uprightH := int(w), int(h)
	if turn >= 5 {
		uprightW, uprightH = uprightH, uprightW
	}
	if err := r.CheckSize(uprightW, uprightH); err != nil {
		return d, err
	}
	d.Width, d.Height = uprightW, uprightH
	if r.Probe || ctx.Err() != nil {
		return d, ctx.Err()
	}

	var source *comObject
	if hr := ffi.WICConvertBitmapSource(unsafe.Pointer(&guidWICPixelFormat32bppPBGRA), frame.ptr(), unsafe.Pointer(&source)); failed(hr) || source == nil {
		return driver.DecodedImage{}, hresultError("windows: convert image pixels", hr)
	}
	defer source.release()

	outW, outH := (imageDecodeRequest{limit: r.MaxEdge, still: true}).size(int(w), int(h))
	if outW != int(w) || outH != int(h) {
		var scaler *comObject
		if hr := ffi.WICCreateScaler(factory.ptr(), unsafe.Pointer(&scaler)); failed(hr) || scaler == nil {
			return driver.DecodedImage{}, hresultError("windows: create image scaler", hr)
		}
		defer scaler.release()
		const interpolationFant = 3
		if hr := ffi.WICScalerInitialize(scaler.ptr(), source.ptr(), uintptr(outW), uintptr(outH), interpolationFant); failed(hr) {
			return driver.DecodedImage{}, hresultError("windows: scale image", hr)
		}
		source = scaler
	}
	if err := ctx.Err(); err != nil {
		return driver.DecodedImage{}, err
	}
	if int64(outW) > math.MaxUint32/4 || int64(outW)*int64(outH) > math.MaxUint32/4 {
		return driver.DecodedImage{}, driver.ErrImageTooLarge
	}
	pix := make([]byte, outW*outH*4)
	if hr := ffi.WICSourceCopyPixels(source.ptr(), 0, uintptr(outW)*4, uintptr(len(pix)), unsafe.Pointer(&pix[0])); failed(hr) {
		return driver.DecodedImage{}, hresultError("windows: decode image pixels", hr)
	}
	runtime.KeepAlive(pix)
	for i := 0; i+3 < len(pix); i += 4 {
		pix[i], pix[i+2] = pix[i+2], pix[i]
	}
	img := &image.RGBA{Pix: pix, Stride: outW * 4, Rect: image.Rect(0, 0, outW, outH)}
	if turn > 1 {
		img = picked.Orient(img, turn)
	}
	d.Image = img
	return d, nil
}
