package screencapture

import (
	"errors"
	"fmt"
	"image"
	"strings"
)

// rgbaToBGRA swaps the red and blue channels of tightly packed 32-bit RGBA
// pixels in place to produce BGRA bytes.
func rgbaToBGRA(pixels []byte) {
	for i := 0; i+3 < len(pixels); i += 4 {
		pixels[i], pixels[i+2] = pixels[i+2], pixels[i]
	}
}

// copyAndScaleBGRA extracts crop (or the full srcW x srcH image when crop is
// empty) from a BGRA buffer with row pitch srcStride and writes a tightly
// packed BGRA buffer of size dstW x dstH. When dstW <= 0 or dstH <= 0, the
// cropped source dimensions are used without scaling.
func copyAndScaleBGRA(src []byte, srcStride, srcW, srcH int, crop image.Rectangle, dstW, dstH int) ([]byte, int, int, int) {
	if srcW <= 0 || srcH <= 0 || srcStride < srcW*4 || len(src) < srcStride*(srcH-1)+srcW*4 {
		return nil, 0, 0, 0
	}
	bounds := image.Rect(0, 0, srcW, srcH)
	if crop == (image.Rectangle{}) {
		crop = bounds
	} else {
		crop = crop.Intersect(bounds)
		if crop.Empty() {
			return nil, 0, 0, 0
		}
	}
	cw, ch := crop.Dx(), crop.Dy()
	if dstW <= 0 || dstH <= 0 {
		dstW, dstH = cw, ch
	}
	dstStride := dstW * 4
	dst := make([]byte, dstStride*dstH)

	if dstW == cw && dstH == ch {
		srcX := crop.Min.X * 4
		if crop.Min.X == 0 && crop.Min.Y == 0 && srcStride == dstStride {
			copy(dst, src[:len(dst)])
			return dst, dstStride, dstW, dstH
		}
		for y := range ch {
			sOff := (crop.Min.Y+y)*srcStride + srcX
			dOff := y * dstStride
			copy(dst[dOff:dOff+dstStride], src[sOff:sOff+dstStride])
		}
		return dst, dstStride, dstW, dstH
	}

	// Nearest-neighbor scaling for fast real-time screen frame resizing.
	for dy := range dstH {
		sy := crop.Min.Y + (dy*ch)/dstH
		sRow := src[sy*srcStride:]
		dRow := dst[dy*dstStride:]
		for dx := range dstW {
			sx := (crop.Min.X + (dx*cw)/dstW) * 4
			do := dx * 4
			dRow[do] = sRow[sx]
			dRow[do+1] = sRow[sx+1]
			dRow[do+2] = sRow[sx+2]
			dRow[do+3] = sRow[sx+3]
		}
	}
	return dst, dstStride, dstW, dstH
}

// portalRequestPath computes the predicted XDG desktop portal Request object
// path for D-Bus unique sender name and handle_token.
func portalRequestPath(sender, token string) string {
	sender = strings.TrimPrefix(sender, ":")
	sender = strings.ReplaceAll(sender, ".", "_")
	if sender == "" || token == "" {
		return ""
	}
	return "/org/freedesktop/portal/desktop/request/" + sender + "/" + token
}

// portalSessionPath computes the predicted XDG desktop portal Session object
// path for D-Bus unique sender name and session_handle_token.
func portalSessionPath(sender, token string) string {
	sender = strings.TrimPrefix(sender, ":")
	sender = strings.ReplaceAll(sender, ".", "_")
	if sender == "" || token == "" {
		return ""
	}
	return "/org/freedesktop/portal/desktop/session/" + sender + "/" + token
}

// mapWebCaptureError maps a browser getDisplayMedia DOMException name and
// message to a screencapture error.
func mapWebCaptureError(name, message string) error {
	switch name {
	case "AbortError":
		if message != "" {
			return fmt.Errorf("%w: %s", ErrCancelled, message)
		}
		return ErrCancelled
	case "NotAllowedError":
		lower := strings.ToLower(message)
		if strings.Contains(lower, "cancel") || strings.Contains(lower, "dismiss") {
			return fmt.Errorf("%w: %s", ErrCancelled, message)
		}
		if message != "" {
			return fmt.Errorf("%w: %s", ErrDenied, message)
		}
		return ErrDenied
	case "NotFoundError":
		if message != "" {
			return fmt.Errorf("%w: %s", ErrNotFound, message)
		}
		return ErrNotFound
	case "OverconstrainedError", "TypeError", "InvalidStateError":
		if message != "" {
			return fmt.Errorf("%w: %s", ErrInvalidOptions, message)
		}
		return ErrInvalidOptions
	default:
		if name != "" && message != "" {
			return fmt.Errorf("screencapture: %s: %s", name, message)
		}
		if name != "" {
			return errors.New("screencapture: " + name)
		}
		if message != "" {
			return errors.New("screencapture: " + message)
		}
		return errors.New("screencapture: display capture failed")
	}
}
