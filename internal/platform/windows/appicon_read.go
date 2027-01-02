//go:build windows

package windows

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

const siigbfResizeToFit = 0x00000000

// readAppIcon answers ItemReadAppIcon Count off the UI thread via
// IShellItemImageFactory::GetImage, handling both executable paths and
// packaged app AUMIDs (shell:AppsFolder\<AUMID>).
func (w *window) readAppIcon(appID string, count uint32) {
	eng := w.engine
	go func() {
		data, errCode := readAppIconPNG(appID)
		ev := driver.Event{Kind: driver.EventAppIcon, Count: count}
		if errCode != "" {
			ev.Text = errCode
		} else {
			ev.Data = data
		}
		if !w.isClosed() && eng != nil {
			eng.Dispatch(ev)
		}
	}()
}

// appIconParsingName converts FrontmostAppInfo.ID into a Shell parsing name
// suitable for SHCreateItemFromParsingName. File paths are verified to exist on
// disk so missing executables report AppIconNotFound instead of a generic shell
// placeholder.
func appIconParsingName(appID string) (string, bool) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return "", false
	}
	lower := strings.ToLower(appID)
	if strings.HasPrefix(lower, "shell:") {
		return appID, true
	}
	if looksLikeWindowsPath(appID) {
		cleaned := filepath.Clean(appID)
		if _, err := os.Stat(cleaned); err != nil {
			return "", false
		}
		return cleaned, true
	}
	return `shell:AppsFolder\` + appID, true
}

func looksLikeWindowsPath(s string) bool {
	if len(s) >= 2 && s[1] == ':' && ((s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z')) {
		return true
	}
	return strings.ContainsAny(s, `\/`)
}

// readAppIconPNG resolves appID through IShellItemImageFactory and returns
// encoded PNG bytes, or an EventAppIcon error string.
func readAppIconPNG(appID string) ([]byte, string) {
	parsingName, ok := appIconParsingName(appID)
	if !ok {
		return nil, driver.AppIconNotFound
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const coinitApartmentThreaded = 2
	hr, _, _ := coInitializeEx.Call(0, coinitApartmentThreaded)
	switch {
	case hr == sOK || hr == sFalse:
		defer coUninitialize.Call()
	case uint32(hr) == rpcEChangedMode:
	default:
		return nil, hresultError("windows: CoInitializeEx", hr).Error()
	}

	var factory *comObject
	hr, _, _ = shCreateItemFromParsingName.Call(
		uintptr(unsafe.Pointer(wide(parsingName))),
		0,
		uintptr(unsafe.Pointer(&iidShellItemImageFactory)),
		uintptr(unsafe.Pointer(&factory)),
	)
	if failed(hr) || factory == nil {
		return nil, driver.AppIconNotFound
	}
	defer factory.release()

	var hbmp uintptr
	hr = factory.callSize(
		shellItemImageFactoryGetImage,
		driver.DefaultAppIconSize,
		driver.DefaultAppIconSize,
		siigbfIconOnly,
		uintptr(unsafe.Pointer(&hbmp)),
	)
	if failed(hr) || hbmp == 0 {
		// Some packaged UWP apps expose only a tile/logo image without a classic icon.
		hr = factory.callSize(
			shellItemImageFactoryGetImage,
			driver.DefaultAppIconSize,
			driver.DefaultAppIconSize,
			siigbfResizeToFit,
			uintptr(unsafe.Pointer(&hbmp)),
		)
	}
	if failed(hr) || hbmp == 0 {
		return nil, driver.AppIconNotFound
	}
	defer deleteObject.Call(hbmp)

	data, err := hbitmapToPNG(hbmp)
	if err != nil {
		return nil, err.Error()
	}
	return data, ""
}

// hbitmapToPNG reads an HBITMAP's pixels with GetDIBits and encodes them as PNG.
func hbitmapToPNG(hbmp uintptr) ([]byte, error) {
	var bm gdiBitmap
	if r, _, _ := getObjectW.Call(hbmp, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil, hresultError("windows: GetObjectW", 0x80004005)
	}
	w, h := int(bm.Width), int(bm.Height)
	if h < 0 {
		h = -h
	}
	if w <= 0 || h <= 0 || int64(w)*int64(h) > imagedecode.MaxBitmapPixels {
		return nil, hresultError("windows: invalid app icon bitmap dimensions", 0x80070057)
	}
	pix := make([]byte, w*h*4)
	bi := bitmapInfo{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi)) - 4
	dc, _, _ := createCompatibleDC.Call(0)
	if dc == 0 {
		return nil, hresultError("windows: CreateCompatibleDC", 0x80004005)
	}
	defer deleteDC.Call(dc)
	if n, _, _ := getDIBits.Call(dc, hbmp, 0, uintptr(h), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bi)), 0); n == 0 {
		return nil, hresultError("windows: GetDIBits", 0x80004005)
	}
	img := hbitmapPixelsToImage(pix, w, h)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// hbitmapPixelsToImage converts top-down 32-bit BGRA pixels returned by
// GetDIBits into an image.Image suitable for PNG encoding. It handles:
//   - legacy opaque icons whose alpha channel is all zero (promotes alpha to 255),
//   - straight (unpremultiplied) 32-bit ARGB icons (any R/G/B > A -> image.NRGBA),
//   - premultiplied 32-bit ARGB icons from IShellItemImageFactory (image.RGBA,
//     which image/png unpremultiplies during encoding).
func hbitmapPixelsToImage(bgra []byte, w, h int) image.Image {
	var hasAlpha, hasColor, isStraight bool
	for i := 0; i+3 < len(bgra); i += 4 {
		b, g, r, a := bgra[i], bgra[i+1], bgra[i+2], bgra[i+3]
		if a != 0 {
			hasAlpha = true
			if r > a || g > a || b > a {
				isStraight = true
			}
		}
		if r != 0 || g != 0 || b != 0 {
			hasColor = true
		}
	}
	rect := image.Rect(0, 0, w, h)
	if !hasAlpha && hasColor {
		img := image.NewNRGBA(rect)
		for i := 0; i+3 < len(bgra); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bgra[i+2], bgra[i+1], bgra[i], 0xff
		}
		return img
	}
	if isStraight {
		img := image.NewNRGBA(rect)
		for i := 0; i+3 < len(bgra); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bgra[i+2], bgra[i+1], bgra[i], bgra[i+3]
		}
		return img
	}
	img := image.NewRGBA(rect)
	for i := 0; i+3 < len(bgra); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bgra[i+2], bgra[i+1], bgra[i], bgra[i+3]
	}
	return img
}
