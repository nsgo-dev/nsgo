//go:build windows

package ffi

import (
	"unsafe"
)

func BitBlt(mem uintptr, a1 uintptr, a2 uintptr, width uintptr, height uintptr, screenDC uintptr, x uintptr, y uintptr, srcCopy uintptr) uintptr {
	r, _, _ := procBitBlt.Call(mem, a1, a2, width, height, screenDC, x, y, srcCopy)
	return r
}

func ChoosePixelFormat(hdc uintptr, pfd unsafe.Pointer) uintptr {
	r, _, _ := procChoosePixelFormat.Call(hdc, uintptr(pfd))
	return r
}

func CombineRgn(region uintptr, region2 uintptr, cut uintptr, rgnAnd uintptr) {
	procCombineRgn.Call(region, region2, cut, rgnAnd)
}

func CreateBitmap(size uintptr, h uintptr, a2 uintptr, a3 uintptr, a4 uintptr) uintptr {
	r, _, _ := procCreateBitmap.Call(size, h, a2, a3, a4)
	return r
}

func CreateCompatibleBitmap(dc uintptr, width uintptr, height uintptr) uintptr {
	r, _, _ := procCreateCompatibleBitmap.Call(dc, width, height)
	return r
}

func CreateCompatibleDC(dc uintptr) uintptr {
	r, _, _ := procCreateCompatibleDC.Call(dc)
	return r
}

func CreateDIBSection(dc uintptr, bi unsafe.Pointer, a2 uintptr, bits *unsafe.Pointer, a4 uintptr, a5 uintptr) uintptr {
	r, _, _ := procCreateDIBSection.Call(dc, uintptr(bi), a2, uintptr(unsafe.Pointer(bits)), a4, a5)
	return r
}

func CreateFontW(height uintptr, a1 uintptr, a2 uintptr, a3 uintptr, fwBold uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 uintptr, a9 uintptr, a10 uintptr, antialiased uintptr, a12 uintptr, a13 *uint16) uintptr {
	r, _, _ := procCreateFontW.Call(height, a1, a2, a3, fwBold, a5, a6, a7, a8, a9, a10, antialiased, a12, uintptr(unsafe.Pointer(a13)))
	return r
}

func CreateRectRgn(a0 uintptr, a1 uintptr, width uintptr, height uintptr) uintptr {
	r, _, _ := procCreateRectRgn.Call(a0, a1, width, height)
	return r
}

func CreateRoundRectRgn(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr) uintptr {
	r, _, _ := procCreateRoundRectRgn.Call(a0, a1, a2, a3, a4, a5)
	return r
}

func DeleteDC(dc uintptr) {
	procDeleteDC.Call(dc)
}

func DeleteObject(dib uintptr) {
	procDeleteObject.Call(dib)
}

func GetDIBits(mem uintptr, bmp uintptr, a2 uintptr, height uintptr, pix unsafe.Pointer, info unsafe.Pointer, a6 uintptr) uintptr {
	r, _, _ := procGetDIBits.Call(mem, bmp, a2, height, uintptr(pix), uintptr(info), a6)
	return r
}

func GetObjectW(color uintptr, a1 uintptr, bm unsafe.Pointer) uintptr {
	r, _, _ := procGetObjectW.Call(color, a1, uintptr(bm))
	return r
}

func GetPixel(dc uintptr, x uintptr, y uintptr) uintptr {
	r, _, _ := procGetPixel.Call(dc, x, y)
	return r
}

func SelectObject(mem uintptr, old uintptr) uintptr {
	r, _, _ := procSelectObject.Call(mem, old)
	return r
}

func SetBkMode(dc uintptr, transparent uintptr) {
	procSetBkMode.Call(dc, transparent)
}

func SetPixelFormat(hdc uintptr, pf uintptr, pfd unsafe.Pointer) uintptr {
	r, _, _ := procSetPixelFormat.Call(hdc, pf, uintptr(pfd))
	return r
}

func SetTextColor(dc uintptr, a1 uintptr) {
	procSetTextColor.Call(dc, a1)
}
