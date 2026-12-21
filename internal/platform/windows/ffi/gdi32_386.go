//go:build windows

package ffi

import (
	"unsafe"
)

func BitBlt(hdc uintptr, x uintptr, y uintptr, cx uintptr, cy uintptr, hdcSrc uintptr, x1 uintptr, y1 uintptr, rop uintptr) uintptr {
	r, _, _ := procBitBlt.Call(hdc, x, y, cx, cy, hdcSrc, x1, y1, rop)
	return r
}

func ChoosePixelFormat(hdc uintptr, ppfd unsafe.Pointer) uintptr {
	r, _, _ := procChoosePixelFormat.Call(hdc, uintptr(ppfd))
	return r
}

func CombineRgn(hrgnDst uintptr, hrgnSrc1 uintptr, hrgnSrc2 uintptr, iMode uintptr) {
	procCombineRgn.Call(hrgnDst, hrgnSrc1, hrgnSrc2, iMode)
}

func CreateBitmap(nWidth uintptr, nHeight uintptr, nPlanes uintptr, nBitCount uintptr, lpBits uintptr) uintptr {
	r, _, _ := procCreateBitmap.Call(nWidth, nHeight, nPlanes, nBitCount, lpBits)
	return r
}

func CreateCompatibleBitmap(hdc uintptr, cx uintptr, cy uintptr) uintptr {
	r, _, _ := procCreateCompatibleBitmap.Call(hdc, cx, cy)
	return r
}

func CreateCompatibleDC(hdc uintptr) uintptr {
	r, _, _ := procCreateCompatibleDC.Call(hdc)
	return r
}

func CreateDIBSection(hdc uintptr, pbmi unsafe.Pointer, usage uintptr, ppvBits *unsafe.Pointer, hSection uintptr, offset uintptr) uintptr {
	r, _, _ := procCreateDIBSection.Call(hdc, uintptr(pbmi), usage, uintptr(unsafe.Pointer(ppvBits)), hSection, offset)
	return r
}

func CreateFontW(cHeight uintptr, cWidth uintptr, cEscapement uintptr, cOrientation uintptr, cWeight uintptr, bItalic uintptr, bUnderline uintptr, bStrikeOut uintptr, iCharSet uintptr, iOutPrecision uintptr, iClipPrecision uintptr, iQuality uintptr, iPitchAndFamily uintptr, pszFaceName *uint16) uintptr {
	r, _, _ := procCreateFontW.Call(cHeight, cWidth, cEscapement, cOrientation, cWeight, bItalic, bUnderline, bStrikeOut, iCharSet, iOutPrecision, iClipPrecision, iQuality, iPitchAndFamily, uintptr(unsafe.Pointer(pszFaceName)))
	return r
}

func CreateRectRgn(x1 uintptr, y1 uintptr, x2 uintptr, y2 uintptr) uintptr {
	r, _, _ := procCreateRectRgn.Call(x1, y1, x2, y2)
	return r
}

func CreateRoundRectRgn(x1 uintptr, y1 uintptr, x2 uintptr, y2 uintptr, w uintptr, h uintptr) uintptr {
	r, _, _ := procCreateRoundRectRgn.Call(x1, y1, x2, y2, w, h)
	return r
}

func DeleteDC(hdc uintptr) {
	procDeleteDC.Call(hdc)
}

func DeleteObject(ho uintptr) {
	procDeleteObject.Call(ho)
}

func GetDIBits(hdc uintptr, hbm uintptr, start uintptr, cLines uintptr, lpvBits unsafe.Pointer, lpbmi unsafe.Pointer, usage uintptr) uintptr {
	r, _, _ := procGetDIBits.Call(hdc, hbm, start, cLines, uintptr(lpvBits), uintptr(lpbmi), usage)
	return r
}

func GetObjectW(h uintptr, c uintptr, pv unsafe.Pointer) uintptr {
	r, _, _ := procGetObjectW.Call(h, c, uintptr(pv))
	return r
}

func GetPixel(hdc uintptr, x uintptr, y uintptr) uintptr {
	r, _, _ := procGetPixel.Call(hdc, x, y)
	return r
}

func SelectObject(hdc uintptr, h uintptr) uintptr {
	r, _, _ := procSelectObject.Call(hdc, h)
	return r
}

func SetBkMode(hdc uintptr, mode uintptr) {
	procSetBkMode.Call(hdc, mode)
}

func SetPixelFormat(hdc uintptr, format uintptr, ppfd unsafe.Pointer) uintptr {
	r, _, _ := procSetPixelFormat.Call(hdc, format, uintptr(ppfd))
	return r
}

func SetTextColor(hdc uintptr, color uintptr) {
	procSetTextColor.Call(hdc, color)
}
