//go:build android || nsgoandroidhost

package android

import (
	"context"
	"errors"
	"image"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/raster"
)

// imageDecodeHost decodes and probes core.DecodeImage's and core.ProbeImage's images with the runtime's ImageDecoder (ImageDecode.java), which reads every format the Go codecs do, HEIF and AVIF where the device does, and turns them upright. It has no Go fallback, as importing the Go codecs would link them into every app.
type imageDecodeHost struct{}

func init() { driver.ImageDecodeHost = raster.Host{Native: imageDecodeHost{}} }

var imageDecodes processRequests[imageDecodeReply]

// imageDecodeReply is a msgImageDecodeReply: an error ("" for none), the upright size, then the decoded pixels, premultiplied RGBA rows of stride bytes, none for a probe.
type imageDecodeReply struct {
	err           string
	width, height int
	w, h, stride  int
	pixels        []byte
}

// imageTooLarge is the error ImageDecode.java answers a picture over the request's pixel limit with.
const imageTooLarge = "too large"

// ReadRaster sends extImageDecode with the file's path, or the bytes when they fit in a message, and waits for its reply or ctx.
func (imageDecodeHost) ReadRaster(ctx context.Context, r raster.Request) (driver.DecodedImage, error) {
	var d driver.DecodedImage
	reply, err := imageDecodes.ask(ctx, featImageDecode, extImageDecode, func(w *writer) {
		w.flags(r.Probe, r.Path != "")
		w.u32(uint32(r.MaxEdge))
		w.u64(uint64(r.MaxPixels))
		if r.Path != "" {
			w.str(r.Path)
			return
		}
		w.buf = append(w.buf, r.Data...)
	})
	if err != nil {
		if ctx.Err() != nil {
			return d, ctx.Err()
		}
		return d, driver.ErrImageDecodeUnsupported
	}
	switch reply.err {
	case "":
	case imageTooLarge:
		return d, driver.ErrImageTooLarge
	default:
		return d, errors.New("android: ImageDecoder: " + reply.err)
	}
	if err := r.CheckSize(reply.width, reply.height); err != nil {
		return d, err
	}
	d.Width, d.Height = reply.width, reply.height
	if r.Probe {
		return d, nil
	}
	if reply.w <= 0 || reply.h <= 0 || reply.stride < reply.w*4 || len(reply.pixels) < reply.stride*(reply.h-1)+reply.w*4 {
		return driver.DecodedImage{}, errors.New("android: ImageDecoder's pixels do not fill their size")
	}
	d.Image = &image.RGBA{Pix: reply.pixels, Stride: reply.stride, Rect: image.Rect(0, 0, reply.w, reply.h)}
	return d, nil
}

// deliverImageDecode hands a msgImageDecodeReply to the request waiting for it.
func deliverImageDecode(payload []byte) {
	rd := reader{buf: payload}
	id := rd.u32()
	r := imageDecodeReply{err: rd.str()}
	r.width, r.height = int(rd.u32()), int(rd.u32())
	r.w, r.h, r.stride = int(rd.u32()), int(rd.u32()), int(rd.u32())
	r.pixels = rd.buf
	imageDecodes.deliver(id, r)
}
