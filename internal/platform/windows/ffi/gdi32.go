//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: GDI draws into device contexts and bitmaps without calling the app.
//
//c0:c noreenter
type gdi32Gdi interface {
	//c0:fn procBitBlt.Addr()
	BitBlt(mem uintptr, a1 uintptr, a2 uintptr, width uintptr, height uintptr, screenDC uintptr, x uintptr, y uintptr, srcCopy uintptr) uintptr
	//c0:fn procChoosePixelFormat.Addr()
	ChoosePixelFormat(hdc uintptr, pfd unsafe.Pointer) uintptr
	//c0:fn procCombineRgn.Addr()
	CombineRgn(region uintptr, region2 uintptr, cut uintptr, rgnAnd uintptr)
	//c0:fn procCreateBitmap.Addr()
	CreateBitmap(size uintptr, h uintptr, a2 uintptr, a3 uintptr, a4 uintptr) uintptr
	//c0:fn procCreateCompatibleBitmap.Addr()
	CreateCompatibleBitmap(dc uintptr, width uintptr, height uintptr) uintptr
	//c0:fn procCreateCompatibleDC.Addr()
	CreateCompatibleDC(dc uintptr) uintptr
	//c0:fn procCreateDIBSection.Addr()
	CreateDIBSection(dc uintptr, bi unsafe.Pointer, a2 uintptr, bits *unsafe.Pointer, a4 uintptr, a5 uintptr) uintptr
	//c0:fn procCreateFontW.Addr()
	CreateFontW(height uintptr, a1 uintptr, a2 uintptr, a3 uintptr, fwBold uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 uintptr, a9 uintptr, a10 uintptr, antialiased uintptr, a12 uintptr, a13 *uint16) uintptr
	//c0:fn procCreateRectRgn.Addr()
	CreateRectRgn(a0 uintptr, a1 uintptr, width uintptr, height uintptr) uintptr
	//c0:fn procCreateRoundRectRgn.Addr()
	CreateRoundRectRgn(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr) uintptr
	//c0:fn procDeleteDC.Addr()
	DeleteDC(dc uintptr)
	//c0:fn procDeleteObject.Addr()
	DeleteObject(dib uintptr)
	//c0:fn procGetDIBits.Addr()
	GetDIBits(mem uintptr, bmp uintptr, a2 uintptr, height uintptr, pix unsafe.Pointer, info unsafe.Pointer, a6 uintptr) uintptr
	//c0:fn procGetObjectW.Addr()
	GetObjectW(color uintptr, a1 uintptr, bm unsafe.Pointer) uintptr
	//c0:fn procGetPixel.Addr()
	GetPixel(dc uintptr, x uintptr, y uintptr) uintptr
	//c0:fn procSelectObject.Addr()
	SelectObject(mem uintptr, old uintptr) uintptr
	//c0:fn procSetBkMode.Addr()
	SetBkMode(dc uintptr, transparent uintptr)
	//c0:fn procSetPixelFormat.Addr()
	SetPixelFormat(hdc uintptr, pf uintptr, pfd unsafe.Pointer) uintptr
	//c0:fn procSetTextColor.Addr()
	SetTextColor(dc uintptr, a1 uintptr)
}
