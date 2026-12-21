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
	BitBlt(hdc uintptr, x uintptr, y uintptr, cx uintptr, cy uintptr, hdcSrc uintptr, x1 uintptr, y1 uintptr, rop uintptr) uintptr
	//c0:fn procChoosePixelFormat.Addr()
	ChoosePixelFormat(hdc uintptr, ppfd unsafe.Pointer) uintptr
	//c0:fn procCombineRgn.Addr()
	CombineRgn(hrgnDst uintptr, hrgnSrc1 uintptr, hrgnSrc2 uintptr, iMode uintptr)
	//c0:fn procCreateBitmap.Addr()
	CreateBitmap(nWidth uintptr, nHeight uintptr, nPlanes uintptr, nBitCount uintptr, lpBits uintptr) uintptr
	//c0:fn procCreateCompatibleBitmap.Addr()
	CreateCompatibleBitmap(hdc uintptr, cx uintptr, cy uintptr) uintptr
	//c0:fn procCreateCompatibleDC.Addr()
	CreateCompatibleDC(hdc uintptr) uintptr
	//c0:fn procCreateDIBSection.Addr()
	CreateDIBSection(hdc uintptr, pbmi unsafe.Pointer, usage uintptr, ppvBits *unsafe.Pointer, hSection uintptr, offset uintptr) uintptr
	//c0:fn procCreateFontW.Addr()
	CreateFontW(cHeight uintptr, cWidth uintptr, cEscapement uintptr, cOrientation uintptr, cWeight uintptr, bItalic uintptr, bUnderline uintptr, bStrikeOut uintptr, iCharSet uintptr, iOutPrecision uintptr, iClipPrecision uintptr, iQuality uintptr, iPitchAndFamily uintptr, pszFaceName *uint16) uintptr
	//c0:fn procCreateRectRgn.Addr()
	CreateRectRgn(x1 uintptr, y1 uintptr, x2 uintptr, y2 uintptr) uintptr
	//c0:fn procCreateRoundRectRgn.Addr()
	CreateRoundRectRgn(x1 uintptr, y1 uintptr, x2 uintptr, y2 uintptr, w uintptr, h uintptr) uintptr
	//c0:fn procDeleteDC.Addr()
	DeleteDC(hdc uintptr)
	//c0:fn procDeleteObject.Addr()
	DeleteObject(ho uintptr)
	//c0:fn procGetDIBits.Addr()
	GetDIBits(hdc uintptr, hbm uintptr, start uintptr, cLines uintptr, lpvBits unsafe.Pointer, lpbmi unsafe.Pointer, usage uintptr) uintptr
	//c0:fn procGetObjectW.Addr()
	GetObjectW(h uintptr, c uintptr, pv unsafe.Pointer) uintptr
	//c0:fn procGetPixel.Addr()
	GetPixel(hdc uintptr, x uintptr, y uintptr) uintptr
	//c0:fn procSelectObject.Addr()
	SelectObject(hdc uintptr, h uintptr) uintptr
	//c0:fn procSetBkMode.Addr()
	SetBkMode(hdc uintptr, mode uintptr)
	//c0:fn procSetPixelFormat.Addr()
	SetPixelFormat(hdc uintptr, format uintptr, ppfd unsafe.Pointer) uintptr
	//c0:fn procSetTextColor.Addr()
	SetTextColor(hdc uintptr, color uintptr)
}
