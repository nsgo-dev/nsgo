package camera

import "strings"

// normalizeRotation canonicalizes a rotation angle in degrees to 0, 90, 180 or 270.
func normalizeRotation(deg int) int {
	r := ((deg % 360) + 360) % 360
	switch {
	case r >= 45 && r < 135:
		return 90
	case r >= 135 && r < 225:
		return 180
	case r >= 225 && r < 315:
		return 270
	default:
		return 0
	}
}

// inferFacingFromName inspects a device name or label for standard front/back/external keywords.
func inferFacingFromName(name string) Facing {
	low := strings.ToLower(name)
	switch {
	case strings.Contains(low, "front") || strings.Contains(low, "facetime") || strings.Contains(low, "user") || strings.Contains(low, "integrated") || strings.Contains(low, "built-in"):
		return FacingFront
	case strings.Contains(low, "back") || strings.Contains(low, "rear") || strings.Contains(low, "environment") || strings.Contains(low, "world"):
		return FacingBack
	case strings.Contains(low, "usb") || strings.Contains(low, "external") || strings.Contains(low, "webcam") || strings.Contains(low, "logitech") || strings.Contains(low, "elgato"):
		return FacingExternal
	default:
		return FacingUnknown
	}
}

// packedPlanes returns the single-plane layout for packed 4-byte-per-pixel formats.
func packedPlanes(stride, height int) []Plane {
	return []Plane{{Offset: 0, Stride: stride, Rows: height}}
}

// nv12Planes returns the two-plane layout for tightly packed NV12 of width x height.
func nv12Planes(width, height int) ([]Plane, int) {
	yStride := width
	uvRows := (height + 1) / 2
	uvStride := ((width + 1) / 2) * 2
	ySize := yStride * height
	total := ySize + uvStride*uvRows
	return []Plane{
		{Offset: 0, Stride: yStride, Rows: height},
		{Offset: ySize, Stride: uvStride, Rows: uvRows},
	}, total
}

// i420Planes returns the three-plane layout for tightly packed I420 of width x height.
func i420Planes(width, height int) ([]Plane, int) {
	yStride := width
	cWidth := (width + 1) / 2
	cHeight := (height + 1) / 2
	ySize := yStride * height
	cSize := cWidth * cHeight
	total := ySize + 2*cSize
	return []Plane{
		{Offset: 0, Stride: yStride, Rows: height},
		{Offset: ySize, Stride: cWidth, Rows: cHeight},
		{Offset: ySize + cSize, Stride: cWidth, Rows: cHeight},
	}, total
}

// defaultPlanes fills Stride, Planes and Data for a synthetic or unpacked frame.
func defaultPlanes(f Frame) Frame {
	if f.Width <= 0 || f.Height <= 0 {
		return f
	}
	if f.Format == FormatAny {
		f.Format = FormatBGRA
	}
	switch f.Format {
	case FormatBGRA, FormatRGBA:
		if f.Stride <= 0 {
			f.Stride = f.Width * 4
		}
		if len(f.Planes) == 0 {
			f.Planes = packedPlanes(f.Stride, f.Height)
		}
		if len(f.Data) == 0 {
			f.Data = make([]byte, f.Stride*f.Height)
		}
	case FormatNV12:
		planes, total := nv12Planes(f.Width, f.Height)
		if f.Stride <= 0 {
			f.Stride = planes[0].Stride
		}
		if len(f.Planes) == 0 {
			f.Planes = planes
		}
		if len(f.Data) == 0 {
			f.Data = make([]byte, total)
		}
	case FormatI420:
		planes, total := i420Planes(f.Width, f.Height)
		if f.Stride <= 0 {
			f.Stride = planes[0].Stride
		}
		if len(f.Planes) == 0 {
			f.Planes = planes
		}
		if len(f.Data) == 0 {
			f.Data = make([]byte, total)
		}
	}
	return f
}

// convertFrame converts f to target when target is concrete and differs from
// f.Format. If target is FormatAny or equals f.Format, f is returned unchanged.
func convertFrame(f Frame, target PixelFormat) Frame {
	if target == FormatAny || target == f.Format || f.Width <= 0 || f.Height <= 0 {
		return f
	}
	switch {
	case f.Format == FormatBGRA && target == FormatRGBA:
		return swapRB(f, FormatRGBA)
	case f.Format == FormatRGBA && target == FormatBGRA:
		return swapRB(f, FormatBGRA)
	case f.Format == FormatNV12 && target == FormatI420:
		return nv12ToI420(f)
	case f.Format == FormatI420 && target == FormatNV12:
		return i420ToNV12(f)
	case f.Format == FormatNV12 && (target == FormatBGRA || target == FormatRGBA):
		return nv12ToRGB32(f, target == FormatBGRA)
	case f.Format == FormatI420 && (target == FormatBGRA || target == FormatRGBA):
		return i420ToRGB32(f, target == FormatBGRA)
	case (f.Format == FormatBGRA || f.Format == FormatRGBA) && target == FormatNV12:
		return rgb32ToNV12(f, f.Format == FormatBGRA)
	case (f.Format == FormatBGRA || f.Format == FormatRGBA) && target == FormatI420:
		return rgb32ToI420(f, f.Format == FormatBGRA)
	default:
		return f
	}
}

func swapRB(f Frame, dstFmt PixelFormat) Frame {
	w, h := f.Width, f.Height
	srcStride := f.Stride
	if srcStride <= 0 {
		srcStride = w * 4
	}
	dstStride := w * 4
	dst := make([]byte, dstStride*h)
	for y := range h {
		srcRow := y * srcStride
		dstRow := y * dstStride
		if srcRow+w*4 > len(f.Data) {
			break
		}
		for x := range w {
			s := srcRow + x*4
			d := dstRow + x*4
			dst[d+0] = f.Data[s+2]
			dst[d+1] = f.Data[s+1]
			dst[d+2] = f.Data[s+0]
			dst[d+3] = f.Data[s+3]
		}
	}
	out := f
	out.Data = dst
	out.Format = dstFmt
	out.Stride = dstStride
	out.Planes = packedPlanes(dstStride, h)
	return out
}

func nv12ToI420(f Frame) Frame {
	if len(f.Planes) < 2 {
		return f
	}
	yPlane := f.PlaneBytes(0)
	uvPlane := f.PlaneBytes(1)
	if yPlane == nil || uvPlane == nil {
		return f
	}
	w, h := f.Width, f.Height
	cW := (w + 1) / 2
	cH := (h + 1) / 2
	ySrcStride := f.Planes[0].Stride
	uvSrcStride := f.Planes[1].Stride
	if ySrcStride < w || f.Planes[0].Rows < h || uvSrcStride < cW*2 || f.Planes[1].Rows < cH {
		return f
	}
	planes, total := i420Planes(w, h)
	dst := make([]byte, total)

	for row := range h {
		copy(dst[row*w:(row+1)*w], yPlane[row*ySrcStride:row*ySrcStride+w])
	}
	uOff := planes[1].Offset
	vOff := planes[2].Offset
	for row := range cH {
		src := uvPlane[row*uvSrcStride:]
		uRow := dst[uOff+row*cW:]
		vRow := dst[vOff+row*cW:]
		for x := range cW {
			if x*2+1 >= len(src) {
				break
			}
			uRow[x] = src[x*2]
			vRow[x] = src[x*2+1]
		}
	}
	out := f
	out.Data = dst
	out.Format = FormatI420
	out.Stride = planes[0].Stride
	out.Planes = planes
	return out
}

func i420ToNV12(f Frame) Frame {
	if len(f.Planes) < 3 {
		return f
	}
	yPlane := f.PlaneBytes(0)
	uPlane := f.PlaneBytes(1)
	vPlane := f.PlaneBytes(2)
	if yPlane == nil || uPlane == nil || vPlane == nil {
		return f
	}
	w, h := f.Width, f.Height
	cW := (w + 1) / 2
	cH := (h + 1) / 2
	ySrcStride := f.Planes[0].Stride
	uSrcStride := f.Planes[1].Stride
	vSrcStride := f.Planes[2].Stride
	if ySrcStride < w || f.Planes[0].Rows < h || uSrcStride < cW || f.Planes[1].Rows < cH || vSrcStride < cW || f.Planes[2].Rows < cH {
		return f
	}
	planes, total := nv12Planes(w, h)
	dst := make([]byte, total)

	for row := range h {
		copy(dst[row*w:(row+1)*w], yPlane[row*ySrcStride:row*ySrcStride+w])
	}
	uvOff := planes[1].Offset
	uvStride := planes[1].Stride
	for row := range cH {
		uSrc := uPlane[row*uSrcStride:]
		vSrc := vPlane[row*vSrcStride:]
		uvDst := dst[uvOff+row*uvStride:]
		for x := range cW {
			if x >= len(uSrc) || x >= len(vSrc) {
				break
			}
			uvDst[x*2] = uSrc[x]
			uvDst[x*2+1] = vSrc[x]
		}
	}
	out := f
	out.Data = dst
	out.Format = FormatNV12
	out.Stride = planes[0].Stride
	out.Planes = planes
	return out
}

func clampByte(v int) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

func yuvToRGB(yVal, uVal, vVal byte) (r, g, b byte) {
	c := max(int(yVal)-16, 0)
	d := int(uVal) - 128
	e := int(vVal) - 128
	r = clampByte((298*c + 409*e + 128) >> 8)
	g = clampByte((298*c - 100*d - 208*e + 128) >> 8)
	b = clampByte((298*c + 516*d + 128) >> 8)
	return r, g, b
}

func nv12ToRGB32(f Frame, bgra bool) Frame {
	if len(f.Planes) < 2 {
		return f
	}
	yPlane := f.PlaneBytes(0)
	uvPlane := f.PlaneBytes(1)
	if yPlane == nil || uvPlane == nil {
		return f
	}
	w, h := f.Width, f.Height
	cH := (h + 1) / 2
	yStride := f.Planes[0].Stride
	uvStride := f.Planes[1].Stride
	if yStride < w || f.Planes[0].Rows < h || f.Planes[1].Rows < cH {
		return f
	}
	dstStride := w * 4
	dst := make([]byte, dstStride*h)
	for row := range h {
		yRow := yPlane[row*yStride:]
		uvRow := uvPlane[(row/2)*uvStride:]
		dRow := dst[row*dstStride:]
		for x := range w {
			uvIdx := (x / 2) * 2
			if x >= len(yRow) || uvIdx+1 >= len(uvRow) {
				break
			}
			r, g, b := yuvToRGB(yRow[x], uvRow[uvIdx], uvRow[uvIdx+1])
			d := x * 4
			if bgra {
				dRow[d+0], dRow[d+1], dRow[d+2], dRow[d+3] = b, g, r, 0xff
			} else {
				dRow[d+0], dRow[d+1], dRow[d+2], dRow[d+3] = r, g, b, 0xff
			}
		}
	}
	out := f
	out.Data = dst
	if bgra {
		out.Format = FormatBGRA
	} else {
		out.Format = FormatRGBA
	}
	out.Stride = dstStride
	out.Planes = packedPlanes(dstStride, h)
	return out
}

func i420ToRGB32(f Frame, bgra bool) Frame {
	if len(f.Planes) < 3 {
		return f
	}
	yPlane := f.PlaneBytes(0)
	uPlane := f.PlaneBytes(1)
	vPlane := f.PlaneBytes(2)
	if yPlane == nil || uPlane == nil || vPlane == nil {
		return f
	}
	w, h := f.Width, f.Height
	cH := (h + 1) / 2
	yStride := f.Planes[0].Stride
	uStride := f.Planes[1].Stride
	vStride := f.Planes[2].Stride
	if yStride < w || f.Planes[0].Rows < h || f.Planes[1].Rows < cH || f.Planes[2].Rows < cH {
		return f
	}
	dstStride := w * 4
	dst := make([]byte, dstStride*h)
	for row := range h {
		yRow := yPlane[row*yStride:]
		uRow := uPlane[(row/2)*uStride:]
		vRow := vPlane[(row/2)*vStride:]
		dRow := dst[row*dstStride:]
		for x := range w {
			cx := x / 2
			if x >= len(yRow) || cx >= len(uRow) || cx >= len(vRow) {
				break
			}
			r, g, b := yuvToRGB(yRow[x], uRow[cx], vRow[cx])
			d := x * 4
			if bgra {
				dRow[d+0], dRow[d+1], dRow[d+2], dRow[d+3] = b, g, r, 0xff
			} else {
				dRow[d+0], dRow[d+1], dRow[d+2], dRow[d+3] = r, g, b, 0xff
			}
		}
	}
	out := f
	out.Data = dst
	if bgra {
		out.Format = FormatBGRA
	} else {
		out.Format = FormatRGBA
	}
	out.Stride = dstStride
	out.Planes = packedPlanes(dstStride, h)
	return out
}

func rgbToYUV(r, g, b byte) (y, u, v byte) {
	ri, gi, bi := int(r), int(g), int(b)
	y = clampByte(((66*ri + 129*gi + 25*bi + 128) >> 8) + 16)
	u = clampByte(((-38*ri - 74*gi + 112*bi + 128) >> 8) + 128)
	v = clampByte(((112*ri - 94*gi - 18*bi + 128) >> 8) + 128)
	return y, u, v
}

func rgb32ToNV12(f Frame, bgra bool) Frame {
	w, h := f.Width, f.Height
	srcStride := f.Stride
	if srcStride <= 0 {
		srcStride = w * 4
	}
	planes, total := nv12Planes(w, h)
	dst := make([]byte, total)
	uvOff := planes[1].Offset
	uvStride := planes[1].Stride

	for row := range h {
		srcRow := row * srcStride
		if srcRow+w*4 > len(f.Data) {
			break
		}
		for x := range w {
			s := srcRow + x*4
			var r, g, b byte
			if bgra {
				b, g, r = f.Data[s+0], f.Data[s+1], f.Data[s+2]
			} else {
				r, g, b = f.Data[s+0], f.Data[s+1], f.Data[s+2]
			}
			y, u, v := rgbToYUV(r, g, b)
			dst[row*w+x] = y
			if row%2 == 0 && x%2 == 0 {
				uv := uvOff + (row/2)*uvStride + x
				dst[uv] = u
				dst[uv+1] = v
			}
		}
	}
	out := f
	out.Data = dst
	out.Format = FormatNV12
	out.Stride = planes[0].Stride
	out.Planes = planes
	return out
}

func rgb32ToI420(f Frame, bgra bool) Frame {
	w, h := f.Width, f.Height
	srcStride := f.Stride
	if srcStride <= 0 {
		srcStride = w * 4
	}
	planes, total := i420Planes(w, h)
	dst := make([]byte, total)
	cW := (w + 1) / 2
	uOff := planes[1].Offset
	vOff := planes[2].Offset

	for row := range h {
		srcRow := row * srcStride
		if srcRow+w*4 > len(f.Data) {
			break
		}
		for x := range w {
			s := srcRow + x*4
			var r, g, b byte
			if bgra {
				b, g, r = f.Data[s+0], f.Data[s+1], f.Data[s+2]
			} else {
				r, g, b = f.Data[s+0], f.Data[s+1], f.Data[s+2]
			}
			y, u, v := rgbToYUV(r, g, b)
			dst[row*w+x] = y
			if row%2 == 0 && x%2 == 0 {
				idx := (row/2)*cW + (x / 2)
				dst[uOff+idx] = u
				dst[vOff+idx] = v
			}
		}
	}
	out := f
	out.Data = dst
	out.Format = FormatI420
	out.Stride = planes[0].Stride
	out.Planes = planes
	return out
}
