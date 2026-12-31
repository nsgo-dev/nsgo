//go:build linux && !android

package linux

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"unsafe"

	xdraw "golang.org/x/image/draw"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webSnapshotRequest is a WebSnapshot command's Data with the request it answers.
type webSnapshotRequest struct {
	count uint32
	opts  *driver.WebSnapshot
}

// snapshotWeb answers a WebSnapshot command with webkit_web_view_get_snapshot's rendering of v's page: its visible region, or the full document. WebKit renders the page in its web process at the widget's scale, so a covered view or one outside the window renders too.
func (w *window) snapshotWeb(v *view, req *webSnapshotRequest) {
	dispatch := w.engine.Dispatch
	fail := func(err error) { dispatch(driver.CaptureResult(req.count, nil, err)) }
	if v == nil || v.web == nil || v.web.widget == 0 || req.opts == nil {
		fail(errors.New("linux: the view shows no web page"))
		return
	}
	if req.opts.PDF {
		w.pdfWeb(v, req.count)
		return
	}
	const regionVisible, regionFullDocument = 0, 1 // WebKitSnapshotRegion
	region := int32(regionVisible)
	if req.opts.FullPage {
		region = regionFullDocument
	}
	reqWidth := req.opts.Width
	webkitWebViewGetSnapshot(v.web.widget, region, 0, 0, cbAsync, async(func(page, result uintptr) {
		var gerr uintptr
		texture := webkitWebViewGetSnapshotFinish(page, result, uintptr(unsafe.Pointer(&gerr)))
		if texture == 0 {
			message := "linux: the web view rendered no pixels"
			if gerr != 0 {
				message = "linux: " + gErrorMessage(gerr)
				gErrorFree(gerr)
			}
			fail(errors.New(message))
			return
		}
		defer gObjectUnref(texture)
		bindEffects()
		width, height := int(gdkTextureGetWidth(texture)), int(gdkTextureGetHeight(texture))
		if width <= 0 || height <= 0 {
			fail(errors.New("linux: the web view rendered no pixels"))
			return
		}
		scale := float64(gtkWidgetGetScaleFactor(page))
		if scale <= 0 && w.surface != 0 {
			scale = float64(gtkWidgetGetScaleFactor(w.surface))
		}
		if scale <= 0 {
			scale = float64(w.env.PixelRatio)
		}
		if scale <= 0 {
			scale = 1
		}
		img := image.NewRGBA(image.Rect(0, 0, width, height))
		gdkTextureDownload(texture, unsafe.Pointer(&img.Pix[0]), uintptr(img.Stride))
		go func() {
			// GDK's download uses Cairo's native-endian premultiplied ARGB.
			for i := 0; i < len(img.Pix); i += 4 {
				img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i]
			}
			img = scaleWebSnapshot(img, scale, reqWidth)
			var data bytes.Buffer
			err := png.Encode(&data, img)
			dispatch(driver.CaptureResult(req.count, data.Bytes(), err))
		}()
	}))
}

// scaleWebSnapshot shrinks img on the worker when width points at scale is narrower than img; otherwise it returns img unchanged.
func scaleWebSnapshot(img *image.RGBA, scale float64, width driver.Points) *image.RGBA {
	dstW, dstH, ok := driver.WebSnapshotSize(img.Bounds().Dx(), img.Bounds().Dy(), scale, width)
	if !ok {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	xdraw.BiLinear.Scale(dst, dst.Rect, img, img.Bounds(), xdraw.Src, nil)
	return dst
}
