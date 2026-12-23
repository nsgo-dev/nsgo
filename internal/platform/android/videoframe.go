//go:build android || nsgoandroidhost

package android

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// videoFrameHost asks the runtime's MediaMetadataRetriever for core.ExtractVideoFrame's frames.
type videoFrameHost struct{}

func init() { driver.VideoFrameHost = videoFrameHost{} }

var videoFrames processRequests[videoFrameReply]

type videoFrameReply struct {
	err           string
	width, height int
	duration      time.Duration
	png           []byte
}

// ExtractVideoFrame sends extVideoFrame to a runtime that reads it and waits for its reply or ctx.
func (videoFrameHost) ExtractVideoFrame(ctx context.Context, path string, at time.Duration, maxEdge int) (driver.DecodedVideoFrame, error) {
	var frame driver.DecodedVideoFrame
	r, err := videoFrames.ask(ctx, featVideoFrames, extVideoFrame, func(w *writer) {
		w.u64(uint64(at.Milliseconds()))
		w.u32(uint32(maxEdge))
		w.str(path)
	})
	if err != nil {
		if ctx.Err() != nil {
			return frame, ctx.Err()
		}
		return frame, driver.ErrVideoFrameUnsupported
	}
	switch r.err {
	case "":
	case "no video":
		return frame, driver.ErrNoVideoFrame
	default:
		return frame, errors.New("video frame: " + r.err)
	}
	decoded, err := png.Decode(bytes.NewReader(r.png))
	if err != nil {
		return frame, errors.New("video frame: the runtime's frame is not a PNG: " + err.Error())
	}
	img, ok := decoded.(*image.RGBA)
	if !ok {
		img = image.NewRGBA(image.Rect(0, 0, decoded.Bounds().Dx(), decoded.Bounds().Dy()))
		draw.Draw(img, img.Rect, decoded, decoded.Bounds().Min, draw.Src)
	}
	frame.Image, frame.Width, frame.Height, frame.Duration = img, r.width, r.height, r.duration
	return frame, nil
}

// deliverVideoFrame hands a msgVideoFrameReply to the request waiting for it.
func deliverVideoFrame(payload []byte) {
	rd := reader{buf: payload}
	id := rd.u32()
	r := videoFrameReply{err: rd.str()}
	r.width, r.height = int(rd.u32()), int(rd.u32())
	r.duration = time.Duration(rd.u64()) * time.Millisecond
	r.png = rd.buf
	videoFrames.deliver(id, r)
}
