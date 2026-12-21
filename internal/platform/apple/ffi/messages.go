//go:build darwin

package ffi

import (
	"structs"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// Messages. Each function sends sel to id through objc_msgSend and is
// named after its signature: Send for a message whose result is unused,
// Get followed by the result's kind for one whose result is read, then Of
// and the arguments' kinds in order. Kinds are ID, Sel, Class, Block,
// Uintptr, Ptr (unsafe.Pointer), Bool, Int, Uint, Float (float64),
// Float32, Rect, Point, Size, Range (NSRange) and Transform3D, and the
// shapes below for structs a backend declares itself, which passes them
// through a wrapper of its own. Integers of any size go as Int or Uint
// and booleans as Bool, a register each; an argument past the registers
// whose size matters, as arm64 packs a BOOL or unsigned short on the
// stack, takes its own kind (Bool8, Uint16). Super sends to the superclass named
// beside the receiver, through objc_msgSendSuper2; apple's Super
// functions name the receiver's NSGo class.
//
// Every message reenters: a receiver may be an object of an NSGo class,
// whose methods run in Go (docs/architecture/pure-go-ffi.md, Reentry).
// Messages that return a struct of over 16 bytes go through
// objc_msgSend_stret on x86-64 (msgSendBig).

// Doubles2 is the layout of a struct of float64, float64.
type Doubles2 struct {
	_  structs.HostLayout
	F0 float64
	F1 float64
}

// Doubles3 is the layout of a struct of float64, float64, float64.
type Doubles3 struct {
	_  structs.HostLayout
	F0 float64
	F1 float64
	F2 float64
}

// ShapeDDDI is the layout of a struct of float64, float64, float64, int32.
type ShapeDDDI struct {
	_  structs.HostLayout
	F0 float64
	F1 float64
	F2 float64
	F3 int32
}

// Doubles4 is the layout of a struct of float64, float64, float64, float64.
type Doubles4 struct {
	_  structs.HostLayout
	F0 float64
	F1 float64
	F2 float64
	F3 float64
}

// Doubles6 is the layout of a struct of float64, float64, float64, float64, float64, float64.
type Doubles6 struct {
	_  structs.HostLayout
	F0 float64
	F1 float64
	F2 float64
	F3 float64
	F4 float64
	F5 float64
}

// Floats3 is the layout of a struct of float32, float32, float32.
type Floats3 struct {
	_  structs.HostLayout
	F0 float32
	F1 float32
	F2 float32
}

// ShapeII is the layout of a struct of uint32, uint32.
type ShapeII struct {
	_  structs.HostLayout
	F0 uint32
	F1 uint32
}

// ShapeQIIQ is the layout of a struct of uint64, uint32, uint32, uint64.
type ShapeQIIQ struct {
	_  structs.HostLayout
	F0 uint64
	F1 uint32
	F2 uint32
	F3 uint64
}

// ShapeQIIQQIIQ is the layout of a struct of uint64, uint32, uint32, uint64, uint64, uint32, uint32, uint64.
type ShapeQIIQQIIQ struct {
	_  structs.HostLayout
	F0 uint64
	F1 uint32
	F2 uint32
	F3 uint64
	F4 uint64
	F5 uint32
	F6 uint32
	F7 uint64
}

// Words2 is the layout of a struct of uint64, uint64.
type Words2 struct {
	_  structs.HostLayout
	F0 uint64
	F1 uint64
}

// Words3 is the layout of a struct of uint64, uint64, uint64.
type Words3 struct {
	_  structs.HostLayout
	F0 uint64
	F1 uint64
	F2 uint64
}

// Words4 is the layout of a struct of uint64, uint64, uint64, uint64.
type Words4 struct {
	_  structs.HostLayout
	F0 uint64
	F1 uint64
	F2 uint64
	F3 uint64
}

// Words6 is the layout of a struct of uint64, uint64, uint64, uint64, uint64, uint64.
type Words6 struct {
	_  structs.HostLayout
	F0 uint64
	F1 uint64
	F2 uint64
	F3 uint64
	F4 uint64
	F5 uint64
}

//c0:c
type messages interface {
	//c0:fn msgSend
	msgD_(id, sel uintptr) float64
	//c0:fn msgSend
	msgD_W(id, sel uintptr, a0 uintptr) float64
	//c0:fn msgSend
	msgDoubles2_(id, sel uintptr) Doubles2
	//c0:fn msgSendBig
	msgDoubles4_(id, sel uintptr) Doubles4
	//c0:fn msgSendBig
	msgDoubles6_(id, sel uintptr) Doubles6
	//c0:fn msgSend
	msgF_(id, sel uintptr) float32
	//c0:fn msgSend
	msgFloats3_(id, sel uintptr) Floats3
	//c0:fn msgSend
	msgP_(id, sel uintptr) unsafe.Pointer
	//c0:fn msgSend
	msgPoint_(id, sel uintptr) CGPoint
	//c0:fn msgSend
	msgPoint_Point(id, sel uintptr, a0 CGPoint) CGPoint
	//c0:fn msgSend
	msgPoint_PointW(id, sel uintptr, a0 CGPoint, a1 uintptr) CGPoint
	//c0:fn msgSend
	msgPoint_W(id, sel uintptr, a0 uintptr) CGPoint
	//c0:fn msgSend
	msgRange_(id, sel uintptr) NSRange
	//c0:fn msgSend
	msgRange_RangeW(id, sel uintptr, a0 NSRange, a1 uintptr) NSRange
	//c0:fn msgSend
	msgRange_W(id, sel uintptr, a0 uintptr) NSRange
	//c0:fn msgSendBig
	msgRect_(id, sel uintptr) CGRect
	//c0:fn msgSendBig
	msgRect_RangeP(id, sel uintptr, a0 NSRange, a1 unsafe.Pointer) CGRect
	//c0:fn msgSendBig
	msgRect_RangeW(id, sel uintptr, a0 NSRange, a1 uintptr) CGRect
	//c0:fn msgSendBig
	msgRect_Rect(id, sel uintptr, a0 CGRect) CGRect
	//c0:fn msgSendBig
	msgRect_RectW(id, sel uintptr, a0 CGRect, a1 uintptr) CGRect
	//c0:fn msgSendBig
	msgRect_W(id, sel uintptr, a0 uintptr) CGRect
	//c0:fn msgSendBig
	msgShapeQIIQQIIQ_(id, sel uintptr) ShapeQIIQQIIQ
	//c0:fn msgSendBig
	msgShapeQIIQQIIQ_W(id, sel uintptr, a0 uintptr) ShapeQIIQQIIQ
	//c0:fn msgSendBig
	msgShapeQIIQ_(id, sel uintptr) ShapeQIIQ
	//c0:fn msgSendBig
	msgShapeQIIQ_D(id, sel uintptr, a0 float64) ShapeQIIQ
	//c0:fn msgSend
	msgSize_(id, sel uintptr) CGSize
	//c0:fn msgSend
	msgSize_Size(id, sel uintptr, a0 CGSize) CGSize
	//c0:fn msgSendBig
	msgTransform3D_(id, sel uintptr) Transform3D
	//c0:fn msgSend
	msgV_(id, sel uintptr)
	//c0:fn msgSend
	msgV_D(id, sel uintptr, a0 float64)
	//c0:fn msgSend
	msgV_DW(id, sel uintptr, a0 float64, a1 uintptr)
	//c0:fn msgSend
	msgV_DWW(id, sel uintptr, a0 float64, a1 uintptr, a2 uintptr)
	//c0:fn msgSend
	msgV_Doubles4(id, sel uintptr, a0 Doubles4)
	//c0:fn msgSend
	msgV_Doubles6(id, sel uintptr, a0 Doubles6)
	//c0:fn msgSend
	msgV_F(id, sel uintptr, a0 float32)
	//c0:fn msgSend
	msgV_FFF(id, sel uintptr, a0 float32, a1 float32, a2 float32)
	//c0:fn msgSend
	msgV_FFFF(id, sel uintptr, a0 float32, a1 float32, a2 float32, a3 float32)
	//c0:fn msgSend
	msgV_FW(id, sel uintptr, a0 float32, a1 uintptr)
	//c0:fn msgSend
	msgV_Floats3(id, sel uintptr, a0 Floats3)
	//c0:fn msgSend
	msgV_P(id, sel uintptr, a0 unsafe.Pointer)
	//c0:fn msgSend
	msgV_PP(id, sel uintptr, a0 unsafe.Pointer, a1 unsafe.Pointer)
	//c0:fn msgSend
	msgV_PPPP(id, sel uintptr, a0 unsafe.Pointer, a1 unsafe.Pointer, a2 unsafe.Pointer, a3 unsafe.Pointer)
	//c0:fn msgSend
	msgV_PW(id, sel uintptr, a0 unsafe.Pointer, a1 uintptr)
	//c0:fn msgSend
	msgV_PWW(id, sel uintptr, a0 unsafe.Pointer, a1 uintptr, a2 uintptr)
	//c0:fn msgSend
	msgV_PWWords6W(id, sel uintptr, a0 unsafe.Pointer, a1 uintptr, a2 Words6, a3 uintptr)
	//c0:fn msgSend
	msgV_Point(id, sel uintptr, a0 CGPoint)
	//c0:fn msgSend
	msgV_PointW(id, sel uintptr, a0 CGPoint, a1 uintptr)
	//c0:fn msgSend
	msgV_Range(id, sel uintptr, a0 NSRange)
	//c0:fn msgSend
	msgV_RangeW(id, sel uintptr, a0 NSRange, a1 uintptr)
	//c0:fn msgSend
	msgV_Rect(id, sel uintptr, a0 CGRect)
	//c0:fn msgSend
	msgV_RectW(id, sel uintptr, a0 CGRect, a1 uintptr)
	//c0:fn msgSend
	msgV_RectWW(id, sel uintptr, a0 CGRect, a1 uintptr, a2 uintptr)
	//c0:fn msgSend
	msgV_ShapeQIIQ(id, sel uintptr, a0 ShapeQIIQ)
	//c0:fn msgSend
	msgV_ShapeQIIQShapeQIIQShapeQIIQ(id, sel uintptr, a0 ShapeQIIQ, a1 ShapeQIIQ, a2 ShapeQIIQ)
	//c0:fn msgSend
	msgV_ShapeQIIQShapeQIIQShapeQIIQW(id, sel uintptr, a0 ShapeQIIQ, a1 ShapeQIIQ, a2 ShapeQIIQ, a3 uintptr)
	//c0:fn msgSend
	msgV_Size(id, sel uintptr, a0 CGSize)
	//c0:fn msgSend
	msgV_Transform3D(id, sel uintptr, a0 Transform3D)
	//c0:fn msgSend
	msgV_W(id, sel uintptr, a0 uintptr)
	//c0:fn msgSend
	msgV_WD(id, sel uintptr, a0 uintptr, a1 float64)
	//c0:fn msgSend
	msgV_WPoint(id, sel uintptr, a0 uintptr, a1 CGPoint)
	//c0:fn msgSend
	msgV_WPointW(id, sel uintptr, a0 uintptr, a1 CGPoint, a2 uintptr)
	//c0:fn msgSend
	msgV_WRange(id, sel uintptr, a0 uintptr, a1 NSRange)
	//c0:fn msgSend
	msgV_WRangeRange(id, sel uintptr, a0 uintptr, a1 NSRange, a2 NSRange)
	//c0:fn msgSend
	msgV_WRect(id, sel uintptr, a0 uintptr, a1 CGRect)
	//c0:fn msgSend
	msgV_WShapeII(id, sel uintptr, a0 uintptr, a1 ShapeII)
	//c0:fn msgSend
	msgV_WShapeQIIQW(id, sel uintptr, a0 uintptr, a1 ShapeQIIQ, a2 uintptr)
	//c0:fn msgSend
	msgV_WW(id, sel uintptr, a0 uintptr, a1 uintptr)
	//c0:fn msgSend
	msgV_WWPW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 unsafe.Pointer, a3 uintptr)
	//c0:fn msgSend
	msgV_WWRange(id, sel uintptr, a0 uintptr, a1 uintptr, a2 NSRange)
	//c0:fn msgSend
	msgV_WWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr)
	//c0:fn msgSend
	msgV_WWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr)
	//c0:fn msgSend
	msgV_WWWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr)
	//c0:fn msgSend
	msgV_WWWWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr)
	//c0:fn msgSend
	msgV_WWWWWWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr, a7 uintptr)
	//c0:fn msgSend
	msgV_WWWWWords3WWWWords3(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 Words3, a5 uintptr, a6 uintptr, a7 uintptr, a8 Words3)
	//c0:fn msgSend
	msgV_WWWWords3Words3WWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 Words3, a4 Words3, a5 uintptr, a6 uintptr, a7 uintptr, a8 uintptr)
	//c0:fn msgSend
	msgV_WWWWords3Words3WWWWords3(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 Words3, a4 Words3, a5 uintptr, a6 uintptr, a7 uintptr, a8 Words3)
	//c0:fn msgSend
	msgV_WWWords3(id, sel uintptr, a0 uintptr, a1 uintptr, a2 Words3)
	//c0:fn msgSend
	msgV_Words3Words3(id, sel uintptr, a0 Words3, a1 Words3)
	//c0:fn msgSend
	msgV_Words4(id, sel uintptr, a0 Words4)
	//c0:fn msgSend
	msgV_Words6WPW(id, sel uintptr, a0 Words6, a1 uintptr, a2 unsafe.Pointer, a3 uintptr)
	//c0:fn msgSend
	msgV_Words6WWW(id, sel uintptr, a0 Words6, a1 uintptr, a2 uintptr, a3 uintptr)
	//c0:fn msgSend
	msgW_(id, sel uintptr) uintptr
	//c0:fn msgSend
	msgW_D(id, sel uintptr, a0 float64) uintptr
	//c0:fn msgSend
	msgW_DD(id, sel uintptr, a0 float64, a1 float64) uintptr
	//c0:fn msgSend
	msgW_DDDD(id, sel uintptr, a0 float64, a1 float64, a2 float64, a3 float64) uintptr
	//c0:fn msgSend
	msgW_DW(id, sel uintptr, a0 float64, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_DWW(id, sel uintptr, a0 float64, a1 uintptr, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_DWWWW(id, sel uintptr, a0 float64, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr) uintptr
	//c0:fn msgSend
	msgW_Doubles2DDDW(id, sel uintptr, a0 Doubles2, a1 float64, a2 float64, a3 float64, a4 uintptr) uintptr
	//c0:fn msgSend
	msgW_Doubles2DW(id, sel uintptr, a0 Doubles2, a1 float64, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_FFFF(id, sel uintptr, a0 float32, a1 float32, a2 float32, a3 float32) uintptr
	//c0:fn msgSend
	msgW_P(id, sel uintptr, a0 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_PP(id, sel uintptr, a0 unsafe.Pointer, a1 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_PPPP(id, sel uintptr, a0 unsafe.Pointer, a1 unsafe.Pointer, a2 unsafe.Pointer, a3 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_PPW(id, sel uintptr, a0 unsafe.Pointer, a1 unsafe.Pointer, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_PW(id, sel uintptr, a0 unsafe.Pointer, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_PWW(id, sel uintptr, a0 unsafe.Pointer, a1 uintptr, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_Point(id, sel uintptr, a0 CGPoint) uintptr
	//c0:fn msgSend
	msgW_PointW(id, sel uintptr, a0 CGPoint, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_Range(id, sel uintptr, a0 NSRange) uintptr
	//c0:fn msgSend
	msgW_RangeW(id, sel uintptr, a0 NSRange, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_Rect(id, sel uintptr, a0 CGRect) uintptr
	//c0:fn msgSend
	msgW_RectDD(id, sel uintptr, a0 CGRect, a1 float64, a2 float64) uintptr
	//c0:fn msgSend
	msgW_RectW(id, sel uintptr, a0 CGRect, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_RectWW(id, sel uintptr, a0 CGRect, a1 uintptr, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_RectWWW(id, sel uintptr, a0 CGRect, a1 uintptr, a2 uintptr, a3 uintptr) uintptr
	//c0:fn msgSend
	msgW_ShapeQIIQ(id, sel uintptr, a0 ShapeQIIQ) uintptr
	//c0:fn msgSend
	msgW_ShapeQIIQQIIQWShapeQIIQP(id, sel uintptr, a0 ShapeQIIQQIIQ, a1 uintptr, a2 ShapeQIIQ, a3 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_ShapeQIIQW(id, sel uintptr, a0 ShapeQIIQ, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_ShapeQIIQWP(id, sel uintptr, a0 ShapeQIIQ, a1 uintptr, a2 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_ShapeQIIQWW(id, sel uintptr, a0 ShapeQIIQ, a1 uintptr, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_Size(id, sel uintptr, a0 CGSize) uintptr
	//c0:fn msgSend
	msgW_SizeW(id, sel uintptr, a0 CGSize, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_Transform3D(id, sel uintptr, a0 Transform3D) uintptr
	//c0:fn msgSend
	msgW_W(id, sel uintptr, a0 uintptr) uintptr
	//c0:fn msgSend
	msgW_WDP(id, sel uintptr, a0 uintptr, a1 float64, a2 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WDW(id, sel uintptr, a0 uintptr, a1 float64, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_WF(id, sel uintptr, a0 uintptr, a1 float32) uintptr
	//c0:fn msgSend
	msgW_WP(id, sel uintptr, a0 uintptr, a1 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WPP(id, sel uintptr, a0 uintptr, a1 unsafe.Pointer, a2 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WPoint(id, sel uintptr, a0 uintptr, a1 CGPoint) uintptr
	//c0:fn msgSend
	msgW_WPointWDWWWWF(id, sel uintptr, a0 uintptr, a1 CGPoint, a2 uintptr, a3 float64, a4 uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 float32) uintptr
	//c0:fn msgSend
	msgW_WPointWDWWWWW(id, sel uintptr, a0 uintptr, a1 CGPoint, a2 uintptr, a3 float64, a4 uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 uintptr) uintptr
	//c0:fn msgSend
	msgW_WPointWDWWWWWW(id, sel uintptr, a0 uintptr, a1 CGPoint, a2 uintptr, a3 float64, a4 uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 uintptr, a9 uintptr) uintptr
	//c0:fn msgSend
	msgW_WRect(id, sel uintptr, a0 uintptr, a1 CGRect) uintptr
	//c0:fn msgSend
	msgW_WSize(id, sel uintptr, a0 uintptr, a1 CGSize) uintptr
	//c0:fn msgSend
	msgW_WW(id, sel uintptr, a0 uintptr, a1 uintptr) uintptr
	//c0:fn msgSend
	msgW_WWD(id, sel uintptr, a0 uintptr, a1 uintptr, a2 float64) uintptr
	//c0:fn msgSend
	msgW_WWDD(id, sel uintptr, a0 uintptr, a1 uintptr, a2 float64, a3 float64) uintptr
	//c0:fn msgSend
	msgW_WWP(id, sel uintptr, a0 uintptr, a1 uintptr, a2 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WWPP(id, sel uintptr, a0 uintptr, a1 uintptr, a2 unsafe.Pointer, a3 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WWShapeQIIQQIIQW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 ShapeQIIQQIIQ, a3 uintptr) uintptr
	//c0:fn msgSend
	msgW_WWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_WWWP(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WWWPP(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 unsafe.Pointer, a4 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr) uintptr
	//c0:fn msgSend
	msgW_WWWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr) uintptr
	//c0:fn msgSend
	msgW_WWWWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr) uintptr
	//c0:fn msgSend
	msgW_WWWWWWWWWW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 uintptr, a9 uintptr) uintptr
	//c0:fn msgSend
	msgW_Words2(id, sel uintptr, a0 Words2) uintptr
	//c0:fn msgSendBig
	msgWords3_W(id, sel uintptr, a0 uintptr) Words3
	//c0:fn msgSendSuper2
	superRange_(s *ObjCSuper, sel uintptr) NSRange
	//c0:fn msgSendSuper2Big
	superRect_(s *ObjCSuper, sel uintptr) CGRect
	//c0:fn msgSendSuper2Big
	superRect_RangeP(s *ObjCSuper, sel uintptr, a0 NSRange, a1 unsafe.Pointer) CGRect
	//c0:fn msgSendSuper2Big
	superRect_W(s *ObjCSuper, sel uintptr, a0 uintptr) CGRect
	//c0:fn msgSendSuper2
	superV_(s *ObjCSuper, sel uintptr)
	//c0:fn msgSendSuper2
	superV_Doubles6(s *ObjCSuper, sel uintptr, a0 Doubles6)
	//c0:fn msgSendSuper2
	superV_Point(s *ObjCSuper, sel uintptr, a0 CGPoint)
	//c0:fn msgSendSuper2
	superV_RectW(s *ObjCSuper, sel uintptr, a0 CGRect, a1 uintptr)
	//c0:fn msgSendSuper2
	superV_Size(s *ObjCSuper, sel uintptr, a0 CGSize)
	//c0:fn msgSendSuper2
	superV_Transform3D(s *ObjCSuper, sel uintptr, a0 Transform3D)
	//c0:fn msgSendSuper2
	superV_W(s *ObjCSuper, sel uintptr, a0 uintptr)
	//c0:fn msgSendSuper2
	superV_WW(s *ObjCSuper, sel uintptr, a0 uintptr, a1 uintptr)
	//c0:fn msgSendSuper2
	superW_(s *ObjCSuper, sel uintptr) uintptr
	//c0:fn msgSendSuper2
	superW_PointW(s *ObjCSuper, sel uintptr, a0 CGPoint, a1 uintptr) uintptr
	//c0:fn msgSendSuper2
	superW_Rect(s *ObjCSuper, sel uintptr, a0 CGRect) uintptr
	//c0:fn msgSendSuper2
	superW_W(s *ObjCSuper, sel uintptr, a0 uintptr) uintptr
	//c0:fn msgSendSuper2
	superW_WRangeW(s *ObjCSuper, sel uintptr, a0 uintptr, a1 NSRange, a2 uintptr) uintptr
	//c0:fn msgSendSuper2
	superW_WW(s *ObjCSuper, sel uintptr, a0 uintptr, a1 uintptr) uintptr
	//c0:fn msgSendSuper2
	superW_WWW(s *ObjCSuper, sel uintptr, a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_DDW(id, sel uintptr, a0 float64, a1 float64, a2 uintptr) uintptr
	//c0:fn msgSend
	msgW_WPointWDWWWWB8H16(id, sel uintptr, a0 uintptr, a1 CGPoint, a2 uintptr, a3 float64, a4 uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 bool, a9 uint16) uintptr
	//c0:fn msgSendBig
	msgWords3_(id, sel uintptr) Words3
	//c0:fn msgSendBig
	msgDoubles3_(id, sel uintptr) Doubles3
	//c0:fn msgSendBig
	msgShapeDDDI_(id, sel uintptr) ShapeDDDI
	//c0:fn msgSendBig
	msgRect_WP(id, sel uintptr, a0 uintptr, a1 unsafe.Pointer) CGRect
	//c0:fn msgSend
	msgV_WP(id, sel uintptr, a0 uintptr, a1 unsafe.Pointer)
	//c0:fn msgSend
	msgV_CMTime(id, sel uintptr, a0 CMTime)
	//c0:fn msgSend
	msgV_DP(id, sel uintptr, a0 float64, a1 unsafe.Pointer)
	//c0:fn msgSend
	msgV_WWRangeW(id, sel uintptr, a0 uintptr, a1 uintptr, a2 NSRange, a3 uintptr)
	//c0:fn msgSend
	msgW_DP(id, sel uintptr, a0 float64, a1 unsafe.Pointer) uintptr
	//c0:fn msgSend
	msgW_WCMTime(id, sel uintptr, a0 uintptr, a1 CMTime) uintptr
	//c0:fn msgSendBig
	msgCMTime_(id, sel uintptr) CMTime
	//c0:fn msgSend
	msgW_WD(id, sel uintptr, a0 uintptr, a1 float64) uintptr
}

func GetBool(id objc.ID, sel objc.SEL) bool { return byte(msgW_(uintptr(id), uintptr(sel))) != 0 }
func GetBoolOfBoolID(id objc.ID, sel objc.SEL, a0 bool, a1 objc.ID) bool {
	return byte(msgW_WW(uintptr(id), uintptr(sel), word(a0), uintptr(a1))) != 0
}
func GetBoolOfClass(id objc.ID, sel objc.SEL, a0 objc.Class) bool {
	return byte(msgW_W(uintptr(id), uintptr(sel), uintptr(a0))) != 0
}
func GetBoolOfFloatID(id objc.ID, sel objc.SEL, a0 float64, a1 objc.ID) bool {
	return byte(msgW_DW(uintptr(id), uintptr(sel), a0, uintptr(a1))) != 0
}
func GetBoolOfID(id objc.ID, sel objc.SEL, a0 objc.ID) bool {
	return byte(msgW_W(uintptr(id), uintptr(sel), uintptr(a0))) != 0
}
func GetBoolOfIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID) bool {
	return byte(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))) != 0
}
func GetBoolOfIDIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.Block) bool {
	return byte(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))) != 0
}
func GetBoolOfIDIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 unsafe.Pointer) bool {
	return byte(msgW_WWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2)) != 0
}
func GetBoolOfIDIDUintID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 uint, a3 objc.ID) bool {
	return byte(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3))) != 0
}
func GetBoolOfIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 unsafe.Pointer) bool {
	return byte(msgW_WP(uintptr(id), uintptr(sel), uintptr(a0), a1)) != 0
}
func GetBoolOfIDPtrPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 unsafe.Pointer, a2 unsafe.Pointer) bool {
	return byte(msgW_WPP(uintptr(id), uintptr(sel), uintptr(a0), a1, a2)) != 0
}
func GetBoolOfIDUintPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 unsafe.Pointer) bool {
	return byte(msgW_WWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2)) != 0
}
func GetBoolOfInt(id objc.ID, sel objc.SEL, a0 int) bool {
	return byte(msgW_W(uintptr(id), uintptr(sel), uintptr(a0))) != 0
}
func GetBoolOfIntID(id objc.ID, sel objc.SEL, a0 int, a1 objc.ID) bool {
	return byte(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))) != 0
}
func GetBoolOfIntIDUintPtr(id objc.ID, sel objc.SEL, a0 int, a1 objc.ID, a2 uint, a3 unsafe.Pointer) bool {
	return byte(msgW_WWWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), a3)) != 0
}
func GetBoolOfIntPtr(id objc.ID, sel objc.SEL, a0 int, a1 unsafe.Pointer) bool {
	return byte(msgW_WP(uintptr(id), uintptr(sel), uintptr(a0), a1)) != 0
}
func GetBoolOfPtr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer) bool {
	return byte(msgW_P(uintptr(id), uintptr(sel), a0)) != 0
}
func GetBoolOfPtrPtrPtrPtr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 unsafe.Pointer, a2 unsafe.Pointer, a3 unsafe.Pointer) bool {
	return byte(msgW_PPPP(uintptr(id), uintptr(sel), a0, a1, a2, a3)) != 0
}
func GetBoolOfRangeID(id objc.ID, sel objc.SEL, a0 NSRange, a1 objc.ID) bool {
	return byte(msgW_RangeW(uintptr(id), uintptr(sel), a0, uintptr(a1))) != 0
}
func GetBoolOfRectBool(id objc.ID, sel objc.SEL, a0 CGRect, a1 bool) bool {
	return byte(msgW_RectW(uintptr(id), uintptr(sel), a0, word(a1))) != 0
}
func GetBoolOfRectIDBool(id objc.ID, sel objc.SEL, a0 CGRect, a1 objc.ID, a2 bool) bool {
	return byte(msgW_RectWW(uintptr(id), uintptr(sel), a0, uintptr(a1), word(a2))) != 0
}
func GetBoolOfSel(id objc.ID, sel objc.SEL, a0 objc.SEL) bool {
	return byte(msgW_W(uintptr(id), uintptr(sel), uintptr(a0))) != 0
}
func GetBoolOfSelID(id objc.ID, sel objc.SEL, a0 objc.SEL, a1 objc.ID) bool {
	return byte(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))) != 0
}
func GetBoolOfSelIDID(id objc.ID, sel objc.SEL, a0 objc.SEL, a1 objc.ID, a2 objc.ID) bool {
	return byte(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))) != 0
}
func GetBoolOfShapeQIIQ(id objc.ID, sel objc.SEL, a0 ShapeQIIQ) bool {
	return byte(msgW_ShapeQIIQ(uintptr(id), uintptr(sel), a0)) != 0
}
func GetBoolOfShapeQIIQQIIQIDShapeQIIQPtr(id objc.ID, sel objc.SEL, a0 ShapeQIIQQIIQ, a1 objc.ID, a2 ShapeQIIQ, a3 unsafe.Pointer) bool {
	return byte(msgW_ShapeQIIQQIIQWShapeQIIQP(uintptr(id), uintptr(sel), a0, uintptr(a1), a2, a3)) != 0
}
func GetBoolOfUint(id objc.ID, sel objc.SEL, a0 uint) bool {
	return byte(msgW_W(uintptr(id), uintptr(sel), uintptr(a0))) != 0
}
func GetBoolOfUintID(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID) bool {
	return byte(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))) != 0
}
func GetBoolOfUintptr(id objc.ID, sel objc.SEL, a0 uintptr) bool {
	return byte(msgW_W(uintptr(id), uintptr(sel), a0)) != 0
}
func GetDoubles2(id objc.ID, sel objc.SEL) Doubles2 { return msgDoubles2_(uintptr(id), uintptr(sel)) }
func GetDoubles4(id objc.ID, sel objc.SEL) Doubles4 { return msgDoubles4_(uintptr(id), uintptr(sel)) }
func GetDoubles6(id objc.ID, sel objc.SEL) Doubles6 { return msgDoubles6_(uintptr(id), uintptr(sel)) }
func GetFloat(id objc.ID, sel objc.SEL) float64     { return msgD_(uintptr(id), uintptr(sel)) }
func GetFloat32(id objc.ID, sel objc.SEL) float32   { return msgF_(uintptr(id), uintptr(sel)) }
func GetFloatOfID(id objc.ID, sel objc.SEL, a0 objc.ID) float64 {
	return msgD_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func GetFloats3(id objc.ID, sel objc.SEL) Floats3 { return msgFloats3_(uintptr(id), uintptr(sel)) }
func GetID(id objc.ID, sel objc.SEL) objc.ID      { return objc.ID(msgW_(uintptr(id), uintptr(sel))) }
func GetIDOfBlock(id objc.ID, sel objc.SEL, a0 objc.Block) objc.ID {
	return objc.ID(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetIDOfBool(id objc.ID, sel objc.SEL, a0 bool) objc.ID {
	return objc.ID(msgW_W(uintptr(id), uintptr(sel), word(a0)))
}
func GetIDOfDoubles2FloatFloatFloatID(id objc.ID, sel objc.SEL, a0 Doubles2, a1 float64, a2 float64, a3 float64, a4 objc.ID) objc.ID {
	return objc.ID(msgW_Doubles2DDDW(uintptr(id), uintptr(sel), a0, a1, a2, a3, uintptr(a4)))
}
func GetIDOfDoubles2FloatID(id objc.ID, sel objc.SEL, a0 Doubles2, a1 float64, a2 objc.ID) objc.ID {
	return objc.ID(msgW_Doubles2DW(uintptr(id), uintptr(sel), a0, a1, uintptr(a2)))
}
func GetIDOfFloat(id objc.ID, sel objc.SEL, a0 float64) objc.ID {
	return objc.ID(msgW_D(uintptr(id), uintptr(sel), a0))
}
func GetIDOfFloat32Float32Float32Float32(id objc.ID, sel objc.SEL, a0 float32, a1 float32, a2 float32, a3 float32) objc.ID {
	return objc.ID(msgW_FFFF(uintptr(id), uintptr(sel), a0, a1, a2, a3))
}
func GetIDOfFloatBool(id objc.ID, sel objc.SEL, a0 float64, a1 bool) objc.ID {
	return objc.ID(msgW_DW(uintptr(id), uintptr(sel), a0, word(a1)))
}
func GetIDOfFloatBoolBlock(id objc.ID, sel objc.SEL, a0 float64, a1 bool, a2 objc.Block) objc.ID {
	return objc.ID(msgW_DWW(uintptr(id), uintptr(sel), a0, word(a1), uintptr(a2)))
}
func GetIDOfFloatFloat(id objc.ID, sel objc.SEL, a0 float64, a1 float64) objc.ID {
	return objc.ID(msgW_DD(uintptr(id), uintptr(sel), a0, a1))
}
func GetIDOfFloatFloatFloatFloat(id objc.ID, sel objc.SEL, a0 float64, a1 float64, a2 float64, a3 float64) objc.ID {
	return objc.ID(msgW_DDDD(uintptr(id), uintptr(sel), a0, a1, a2, a3))
}
func GetIDOfFloatIDSelIDBool(id objc.ID, sel objc.SEL, a0 float64, a1 objc.ID, a2 objc.SEL, a3 objc.ID, a4 bool) objc.ID {
	return objc.ID(msgW_DWWWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2), uintptr(a3), word(a4)))
}
func GetIDOfFloatUint(id objc.ID, sel objc.SEL, a0 float64, a1 uint) objc.ID {
	return objc.ID(msgW_DW(uintptr(id), uintptr(sel), a0, uintptr(a1)))
}
func GetIDOfID(id objc.ID, sel objc.SEL, a0 objc.ID) objc.ID {
	return objc.ID(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetIDOfIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.Block) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfIDBool(id objc.ID, sel objc.SEL, a0 objc.ID, a1 bool) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), word(a1)))
}
func GetIDOfIDFloat32(id objc.ID, sel objc.SEL, a0 objc.ID, a1 float32) objc.ID {
	return objc.ID(msgW_WF(uintptr(id), uintptr(sel), uintptr(a0), a1))
}
func GetIDOfIDFloatID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 float64, a2 objc.ID) objc.ID {
	return objc.ID(msgW_WDW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2)))
}
func GetIDOfIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfIDIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.Block) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDIDFloat(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 float64) objc.ID {
	return objc.ID(msgW_WWD(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2))
}
func GetIDOfIDIDFloatFloat(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 float64, a3 float64) objc.ID {
	return objc.ID(msgW_WWDD(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2, a3))
}
func GetIDOfIDIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDIDIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 objc.Block) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3)))
}
func GetIDOfIDIDIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 objc.ID) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3)))
}
func GetIDOfIDIDIDIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 objc.ID, a4 objc.ID) objc.ID {
	return objc.ID(msgW_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4)))
}
func GetIDOfIDIDIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WWWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), a3))
}
func GetIDOfIDIDIDUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 uint) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3)))
}
func GetIDOfIDIDIDUintID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 uint, a4 objc.ID) objc.ID {
	return objc.ID(msgW_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4)))
}
func GetIDOfIDIDInt(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 int) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2))
}
func GetIDOfIDIDSel(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.SEL) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDIDSelID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.SEL, a3 objc.ID) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3)))
}
func GetIDOfIDIDSelIDUintID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.SEL, a3 objc.ID, a4 uint, a5 objc.ID) objc.ID {
	return objc.ID(msgW_WWWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4), uintptr(a5)))
}
func GetIDOfIDIDShapeQIIQQIIQInt(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 ShapeQIIQQIIQ, a3 int) objc.ID {
	return objc.ID(msgW_WWShapeQIIQQIIQW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2, uintptr(a3)))
}
func GetIDOfIDIDUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 uint) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDIDUintIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 uint, a3 objc.ID, a4 objc.ID) objc.ID {
	return objc.ID(msgW_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4)))
}
func GetIDOfIDInt(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfIDIntBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 objc.Block) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDIntBool(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 bool) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), word(a2)))
}
func GetIDOfIDIntID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 objc.ID) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDIntIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 objc.ID, a3 objc.ID) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3)))
}
func GetIDOfIDIntIDSel(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 objc.ID, a3 objc.SEL) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3)))
}
func GetIDOfIDIntSel(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 objc.SEL) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDPoint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 CGPoint) objc.ID {
	return objc.ID(msgW_WPoint(uintptr(id), uintptr(sel), uintptr(a0), a1))
}
func GetIDOfIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WP(uintptr(id), uintptr(sel), uintptr(a0), a1))
}
func GetIDOfIDSel(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.SEL) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfIDSelID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.SEL, a2 objc.ID) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfIDUintID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 objc.ID) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDUintIDPtrPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 objc.ID, a3 unsafe.Pointer, a4 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WWWPP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), a3, a4))
}
func GetIDOfIDUintPtrPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 unsafe.Pointer, a3 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WWPP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2, a3))
}
func GetIDOfIDUintSel(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 objc.SEL) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIDUintUintptr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 uintptr) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2))
}
func GetIDOfIDUintptr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uintptr) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), a1))
}
func GetIDOfIDUintptrUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uintptr, a2 uint) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2)))
}
func GetIDOfInt(id objc.ID, sel objc.SEL, a0 int) objc.ID {
	return objc.ID(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetIDOfIntIDSel(id objc.ID, sel objc.SEL, a0 int, a1 objc.ID, a2 objc.SEL) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIntPointUintFloatIntIDIntIntFloat32(id objc.ID, sel objc.SEL, a0 int, a1 CGPoint, a2 uint, a3 float64, a4 int, a5 objc.ID, a6 int, a7 int, a8 float32) objc.ID {
	return objc.ID(msgW_WPointWDWWWWF(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2), a3, uintptr(a4), uintptr(a5), uintptr(a6), uintptr(a7), a8))
}
func GetIDOfPoint(id objc.ID, sel objc.SEL, a0 CGPoint) objc.ID {
	return objc.ID(msgW_Point(uintptr(id), uintptr(sel), a0))
}
func GetIDOfPointID(id objc.ID, sel objc.SEL, a0 CGPoint, a1 objc.ID) objc.ID {
	return objc.ID(msgW_PointW(uintptr(id), uintptr(sel), a0, uintptr(a1)))
}
func GetIDOfPtr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_P(uintptr(id), uintptr(sel), a0))
}
func GetIDOfPtrPtr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_PP(uintptr(id), uintptr(sel), a0, a1))
}
func GetIDOfPtrPtrUint(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 unsafe.Pointer, a2 uint) objc.ID {
	return objc.ID(msgW_PPW(uintptr(id), uintptr(sel), a0, a1, uintptr(a2)))
}
func GetIDOfPtrUint(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 uint) objc.ID {
	return objc.ID(msgW_PW(uintptr(id), uintptr(sel), a0, uintptr(a1)))
}
func GetIDOfPtrUintUint(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 uint, a2 uint) objc.ID {
	return objc.ID(msgW_PWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2)))
}
func GetIDOfPtrUintptr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 uintptr) objc.ID {
	return objc.ID(msgW_PW(uintptr(id), uintptr(sel), a0, a1))
}
func GetIDOfRange(id objc.ID, sel objc.SEL, a0 NSRange) objc.ID {
	return objc.ID(msgW_Range(uintptr(id), uintptr(sel), a0))
}
func GetIDOfRect(id objc.ID, sel objc.SEL, a0 CGRect) objc.ID {
	return objc.ID(msgW_Rect(uintptr(id), uintptr(sel), a0))
}
func GetIDOfRectFloatFloat(id objc.ID, sel objc.SEL, a0 CGRect, a1 float64, a2 float64) objc.ID {
	return objc.ID(msgW_RectDD(uintptr(id), uintptr(sel), a0, a1, a2))
}
func GetIDOfRectID(id objc.ID, sel objc.SEL, a0 CGRect, a1 objc.ID) objc.ID {
	return objc.ID(msgW_RectW(uintptr(id), uintptr(sel), a0, uintptr(a1)))
}
func GetIDOfRectUintIDID(id objc.ID, sel objc.SEL, a0 CGRect, a1 uint, a2 objc.ID, a3 objc.ID) objc.ID {
	return objc.ID(msgW_RectWWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2), uintptr(a3)))
}
func GetIDOfRectUintUintBool(id objc.ID, sel objc.SEL, a0 CGRect, a1 uint, a2 uint, a3 bool) objc.ID {
	return objc.ID(msgW_RectWWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2), word(a3)))
}
func GetIDOfSel(id objc.ID, sel objc.SEL, a0 objc.SEL) objc.ID {
	return objc.ID(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetIDOfSelIDID(id objc.ID, sel objc.SEL, a0 objc.SEL, a1 objc.ID, a2 objc.ID) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfShapeQIIQIDBlock(id objc.ID, sel objc.SEL, a0 ShapeQIIQ, a1 objc.ID, a2 objc.Block) objc.ID {
	return objc.ID(msgW_ShapeQIIQWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2)))
}
func GetIDOfShapeQIIQUintptr(id objc.ID, sel objc.SEL, a0 ShapeQIIQ, a1 uintptr) objc.ID {
	return objc.ID(msgW_ShapeQIIQW(uintptr(id), uintptr(sel), a0, a1))
}
func GetIDOfSize(id objc.ID, sel objc.SEL, a0 CGSize) objc.ID {
	return objc.ID(msgW_Size(uintptr(id), uintptr(sel), a0))
}
func GetIDOfSizeBlock(id objc.ID, sel objc.SEL, a0 CGSize, a1 objc.Block) objc.ID {
	return objc.ID(msgW_SizeW(uintptr(id), uintptr(sel), a0, uintptr(a1)))
}
func GetIDOfSizeID(id objc.ID, sel objc.SEL, a0 CGSize, a1 objc.ID) objc.ID {
	return objc.ID(msgW_SizeW(uintptr(id), uintptr(sel), a0, uintptr(a1)))
}
func GetIDOfTransform3D(id objc.ID, sel objc.SEL, a0 Transform3D) objc.ID {
	return objc.ID(msgW_Transform3D(uintptr(id), uintptr(sel), a0))
}
func GetIDOfUint(id objc.ID, sel objc.SEL, a0 uint) objc.ID {
	return objc.ID(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetIDOfUintBlock(id objc.ID, sel objc.SEL, a0 uint, a1 objc.Block) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfUintFloatPtr(id objc.ID, sel objc.SEL, a0 uint, a1 float64, a2 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WDP(uintptr(id), uintptr(sel), uintptr(a0), a1, a2))
}
func GetIDOfUintID(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfUintIDIDBool(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID, a2 objc.ID, a3 bool) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), word(a3)))
}
func GetIDOfUintIDIDPtr(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID, a2 objc.ID, a3 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WWWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), a3))
}
func GetIDOfUintPointUintFloatIntIDIDIDBoolUint(id objc.ID, sel objc.SEL, a0 uint, a1 CGPoint, a2 uint, a3 float64, a4 int, a5 objc.ID, a6 objc.ID, a7 objc.ID, a8 bool, a9 uint) objc.ID {
	return objc.ID(msgW_WPointWDWWWWWW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2), a3, uintptr(a4), uintptr(a5), uintptr(a6), uintptr(a7), word(a8), uintptr(a9)))
}
func GetIDOfUintPointUintFloatIntIDIntIntFloat32(id objc.ID, sel objc.SEL, a0 uint, a1 CGPoint, a2 uint, a3 float64, a4 int, a5 objc.ID, a6 int, a7 int, a8 float32) objc.ID {
	return objc.ID(msgW_WPointWDWWWWF(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2), a3, uintptr(a4), uintptr(a5), uintptr(a6), uintptr(a7), a8))
}
func GetIDOfUintPointUintFloatIntIDIntIntInt(id objc.ID, sel objc.SEL, a0 uint, a1 CGPoint, a2 uint, a3 float64, a4 int, a5 objc.ID, a6 int, a7 int, a8 int) objc.ID {
	return objc.ID(msgW_WPointWDWWWWW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2), a3, uintptr(a4), uintptr(a5), uintptr(a6), uintptr(a7), uintptr(a8)))
}
func GetIDOfUintPointUintFloatIntIDIntIntUintptr(id objc.ID, sel objc.SEL, a0 uint, a1 CGPoint, a2 uint, a3 float64, a4 int, a5 objc.ID, a6 int, a7 int, a8 uintptr) objc.ID {
	return objc.ID(msgW_WPointWDWWWWW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2), a3, uintptr(a4), uintptr(a5), uintptr(a6), uintptr(a7), a8))
}
func GetIDOfUintUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint) objc.ID {
	return objc.ID(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIDOfUintUintIDIntInt(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 objc.ID, a3 int, a4 int) objc.ID {
	return objc.ID(msgW_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4)))
}
func GetIDOfUintUintUintBool(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 uint, a3 bool) objc.ID {
	return objc.ID(msgW_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), word(a3)))
}
func GetIDOfUintptr(id objc.ID, sel objc.SEL, a0 uintptr) objc.ID {
	return objc.ID(msgW_W(uintptr(id), uintptr(sel), a0))
}
func GetIDOfUintptrFloatInt(id objc.ID, sel objc.SEL, a0 uintptr, a1 float64, a2 int) objc.ID {
	return objc.ID(msgW_WDW(uintptr(id), uintptr(sel), a0, a1, uintptr(a2)))
}
func GetIDOfUintptrIDID(id objc.ID, sel objc.SEL, a0 uintptr, a1 objc.ID, a2 objc.ID) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2)))
}
func GetIDOfUintptrIntIntIntIntBoolBoolIDIntInt(id objc.ID, sel objc.SEL, a0 uintptr, a1 int, a2 int, a3 int, a4 int, a5 bool, a6 bool, a7 objc.ID, a8 int, a9 int) objc.ID {
	return objc.ID(msgW_WWWWWWWWWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4), word(a5), word(a6), uintptr(a7), uintptr(a8), uintptr(a9)))
}
func GetIDOfUintptrSize(id objc.ID, sel objc.SEL, a0 uintptr, a1 CGSize) objc.ID {
	return objc.ID(msgW_WSize(uintptr(id), uintptr(sel), a0, a1))
}
func GetIDOfWords2(id objc.ID, sel objc.SEL, a0 Words2) objc.ID {
	return objc.ID(msgW_Words2(uintptr(id), uintptr(sel), a0))
}
func GetInt(id objc.ID, sel objc.SEL) int { return int(msgW_(uintptr(id), uintptr(sel))) }
func GetIntOfID(id objc.ID, sel objc.SEL, a0 objc.ID) int {
	return int(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetIntOfIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID) int {
	return int(msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1)))
}
func GetIntOfIDIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 unsafe.Pointer) int {
	return int(msgW_WWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2))
}
func GetIntOfIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 unsafe.Pointer) int {
	return int(msgW_WP(uintptr(id), uintptr(sel), uintptr(a0), a1))
}
func GetIntOfInt(id objc.ID, sel objc.SEL, a0 int) int {
	return int(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetIntOfPointInt(id objc.ID, sel objc.SEL, a0 CGPoint, a1 int) int {
	return int(msgW_PointW(uintptr(id), uintptr(sel), a0, uintptr(a1)))
}
func GetIntOfUintIDPtr(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID, a2 unsafe.Pointer) int {
	return int(msgW_WWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2))
}
func GetPoint(id objc.ID, sel objc.SEL) CGPoint { return msgPoint_(uintptr(id), uintptr(sel)) }
func GetPointOfID(id objc.ID, sel objc.SEL, a0 objc.ID) CGPoint {
	return msgPoint_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func GetPointOfPoint(id objc.ID, sel objc.SEL, a0 CGPoint) CGPoint {
	return msgPoint_Point(uintptr(id), uintptr(sel), a0)
}
func GetPointOfPointID(id objc.ID, sel objc.SEL, a0 CGPoint, a1 objc.ID) CGPoint {
	return msgPoint_PointW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func GetPtr(id objc.ID, sel objc.SEL) unsafe.Pointer { return msgP_(uintptr(id), uintptr(sel)) }
func GetRange(id objc.ID, sel objc.SEL) NSRange      { return msgRange_(uintptr(id), uintptr(sel)) }
func GetRangeOfID(id objc.ID, sel objc.SEL, a0 objc.ID) NSRange {
	return msgRange_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func GetRangeOfRangeUintptr(id objc.ID, sel objc.SEL, a0 NSRange, a1 uintptr) NSRange {
	return msgRange_RangeW(uintptr(id), uintptr(sel), a0, a1)
}
func GetRangeOfUint(id objc.ID, sel objc.SEL, a0 uint) NSRange {
	return msgRange_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func GetRect(id objc.ID, sel objc.SEL) CGRect { return msgRect_(uintptr(id), uintptr(sel)) }
func GetRectOfID(id objc.ID, sel objc.SEL, a0 objc.ID) CGRect {
	return msgRect_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func GetRectOfRangePtr(id objc.ID, sel objc.SEL, a0 NSRange, a1 unsafe.Pointer) CGRect {
	return msgRect_RangeP(uintptr(id), uintptr(sel), a0, a1)
}
func GetRectOfRangeUintptr(id objc.ID, sel objc.SEL, a0 NSRange, a1 uintptr) CGRect {
	return msgRect_RangeW(uintptr(id), uintptr(sel), a0, a1)
}
func GetRectOfRect(id objc.ID, sel objc.SEL, a0 CGRect) CGRect {
	return msgRect_Rect(uintptr(id), uintptr(sel), a0)
}
func GetRectOfRectID(id objc.ID, sel objc.SEL, a0 CGRect, a1 objc.ID) CGRect {
	return msgRect_RectW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func GetRectOfRectUint(id objc.ID, sel objc.SEL, a0 CGRect, a1 uint) CGRect {
	return msgRect_RectW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func GetSel(id objc.ID, sel objc.SEL) objc.SEL { return objc.SEL(msgW_(uintptr(id), uintptr(sel))) }
func GetShapeQIIQ(id objc.ID, sel objc.SEL) ShapeQIIQ {
	return msgShapeQIIQ_(uintptr(id), uintptr(sel))
}
func GetShapeQIIQOfFloat(id objc.ID, sel objc.SEL, a0 float64) ShapeQIIQ {
	return msgShapeQIIQ_D(uintptr(id), uintptr(sel), a0)
}
func GetShapeQIIQQIIQ(id objc.ID, sel objc.SEL) ShapeQIIQQIIQ {
	return msgShapeQIIQQIIQ_(uintptr(id), uintptr(sel))
}
func GetShapeQIIQQIIQOfID(id objc.ID, sel objc.SEL, a0 objc.ID) ShapeQIIQQIIQ {
	return msgShapeQIIQQIIQ_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func GetSize(id objc.ID, sel objc.SEL) CGSize { return msgSize_(uintptr(id), uintptr(sel)) }
func GetSizeOfSize(id objc.ID, sel objc.SEL, a0 CGSize) CGSize {
	return msgSize_Size(uintptr(id), uintptr(sel), a0)
}
func GetTransform3D(id objc.ID, sel objc.SEL) Transform3D {
	return msgTransform3D_(uintptr(id), uintptr(sel))
}
func GetUint(id objc.ID, sel objc.SEL) uint { return uint(msgW_(uintptr(id), uintptr(sel))) }
func GetUintOfFloat(id objc.ID, sel objc.SEL, a0 float64) uint {
	return uint(msgW_D(uintptr(id), uintptr(sel), a0))
}
func GetUintOfID(id objc.ID, sel objc.SEL, a0 objc.ID) uint {
	return uint(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetUintOfUint(id objc.ID, sel objc.SEL, a0 uint) uint {
	return uint(msgW_W(uintptr(id), uintptr(sel), uintptr(a0)))
}
func GetUintptr(id objc.ID, sel objc.SEL) uintptr { return msgW_(uintptr(id), uintptr(sel)) }
func GetUintptrOfIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.Block) uintptr {
	return msgW_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func GetUintptrOfIDRect(id objc.ID, sel objc.SEL, a0 objc.ID, a1 CGRect) uintptr {
	return msgW_WRect(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func GetUintptrOfPoint(id objc.ID, sel objc.SEL, a0 CGPoint) uintptr {
	return msgW_Point(uintptr(id), uintptr(sel), a0)
}
func GetUintptrOfShapeQIIQUintptr(id objc.ID, sel objc.SEL, a0 ShapeQIIQ, a1 uintptr) uintptr {
	return msgW_ShapeQIIQW(uintptr(id), uintptr(sel), a0, a1)
}
func GetUintptrOfShapeQIIQUintptrPtr(id objc.ID, sel objc.SEL, a0 ShapeQIIQ, a1 uintptr, a2 unsafe.Pointer) uintptr {
	return msgW_ShapeQIIQWP(uintptr(id), uintptr(sel), a0, a1, a2)
}
func GetWords3OfID(id objc.ID, sel objc.SEL, a0 objc.ID) Words3 {
	return msgWords3_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func Send(id objc.ID, sel objc.SEL) { msgV_(uintptr(id), uintptr(sel)) }
func SendBlock(id objc.ID, sel objc.SEL, a0 objc.Block) {
	msgV_W(uintptr(id), uintptr(sel), uintptr(a0))
}
func SendBlockBlock(id objc.ID, sel objc.SEL, a0 objc.Block, a1 objc.Block) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendBool(id objc.ID, sel objc.SEL, a0 bool) { msgV_W(uintptr(id), uintptr(sel), word(a0)) }
func SendBoolBlock(id objc.ID, sel objc.SEL, a0 bool, a1 objc.Block) {
	msgV_WW(uintptr(id), uintptr(sel), word(a0), uintptr(a1))
}
func SendBoolBool(id objc.ID, sel objc.SEL, a0 bool, a1 bool) {
	msgV_WW(uintptr(id), uintptr(sel), word(a0), word(a1))
}
func SendBoolID(id objc.ID, sel objc.SEL, a0 bool, a1 objc.ID) {
	msgV_WW(uintptr(id), uintptr(sel), word(a0), uintptr(a1))
}
func SendBoolUintID(id objc.ID, sel objc.SEL, a0 bool, a1 uint, a2 objc.ID) {
	msgV_WWW(uintptr(id), uintptr(sel), word(a0), uintptr(a1), uintptr(a2))
}
func SendDoubles4(id objc.ID, sel objc.SEL, a0 Doubles4) {
	msgV_Doubles4(uintptr(id), uintptr(sel), a0)
}
func SendDoubles6(id objc.ID, sel objc.SEL, a0 Doubles6) {
	msgV_Doubles6(uintptr(id), uintptr(sel), a0)
}
func SendFloat(id objc.ID, sel objc.SEL, a0 float64)   { msgV_D(uintptr(id), uintptr(sel), a0) }
func SendFloat32(id objc.ID, sel objc.SEL, a0 float32) { msgV_F(uintptr(id), uintptr(sel), a0) }
func SendFloat32Float32Float32(id objc.ID, sel objc.SEL, a0 float32, a1 float32, a2 float32) {
	msgV_FFF(uintptr(id), uintptr(sel), a0, a1, a2)
}
func SendFloat32Float32Float32Float32(id objc.ID, sel objc.SEL, a0 float32, a1 float32, a2 float32, a3 float32) {
	msgV_FFFF(uintptr(id), uintptr(sel), a0, a1, a2, a3)
}
func SendFloat32Int(id objc.ID, sel objc.SEL, a0 float32, a1 int) {
	msgV_FW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func SendFloatBlock(id objc.ID, sel objc.SEL, a0 float64, a1 objc.Block) {
	msgV_DW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func SendFloatBool(id objc.ID, sel objc.SEL, a0 float64, a1 bool) {
	msgV_DW(uintptr(id), uintptr(sel), a0, word(a1))
}
func SendFloatBoolBlock(id objc.ID, sel objc.SEL, a0 float64, a1 bool, a2 objc.Block) {
	msgV_DWW(uintptr(id), uintptr(sel), a0, word(a1), uintptr(a2))
}
func SendFloatID(id objc.ID, sel objc.SEL, a0 float64, a1 objc.ID) {
	msgV_DW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func SendFloats3(id objc.ID, sel objc.SEL, a0 Floats3) { msgV_Floats3(uintptr(id), uintptr(sel), a0) }
func SendID(id objc.ID, sel objc.SEL, a0 objc.ID)      { msgV_W(uintptr(id), uintptr(sel), uintptr(a0)) }
func SendIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.Block) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendIDBool(id objc.ID, sel objc.SEL, a0 objc.ID, a1 bool) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), word(a1))
}
func SendIDBoolBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 bool, a2 objc.Block) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), word(a1), uintptr(a2))
}
func SendIDBoolID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 bool, a2 objc.ID) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), word(a1), uintptr(a2))
}
func SendIDFloat(id objc.ID, sel objc.SEL, a0 objc.ID, a1 float64) {
	msgV_WD(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func SendIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendIDIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.Block) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendIDIDBool(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 bool) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), word(a2))
}
func SendIDIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendIDIDIDBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 objc.Block) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3))
}
func SendIDIDIDIDUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 objc.ID, a4 uint) {
	msgV_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4))
}
func SendIDIDIDUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID, a3 uint) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3))
}
func SendIDIDRange(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 NSRange) {
	msgV_WWRange(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2)
}
func SendIDIDUintIntBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 uint, a3 int, a4 objc.Block) {
	msgV_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4))
}
func SendIDIDUintUintID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 uint, a3 uint, a4 objc.ID) {
	msgV_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4))
}
func SendIDIDUintUintptr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 uint, a3 uintptr) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), a3)
}
func SendIDIDUintptr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 uintptr) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2)
}
func SendIDInt(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendIDIntID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 objc.ID) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendIDPoint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 CGPoint) {
	msgV_WPoint(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func SendIDPointID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 CGPoint, a2 objc.ID) {
	msgV_WPointW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2))
}
func SendIDRange(id objc.ID, sel objc.SEL, a0 objc.ID, a1 NSRange) {
	msgV_WRange(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func SendIDRangeRange(id objc.ID, sel objc.SEL, a0 objc.ID, a1 NSRange, a2 NSRange) {
	msgV_WRangeRange(uintptr(id), uintptr(sel), uintptr(a0), a1, a2)
}
func SendIDRect(id objc.ID, sel objc.SEL, a0 objc.ID, a1 CGRect) {
	msgV_WRect(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func SendIDSelIDID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.SEL, a2 objc.ID, a3 objc.ID) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3))
}
func SendIDSelUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 objc.SEL, a2 uint) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendIDShapeII(id objc.ID, sel objc.SEL, a0 objc.ID, a1 ShapeII) {
	msgV_WShapeII(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func SendIDShapeQIIQBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 ShapeQIIQ, a2 objc.Block) {
	msgV_WShapeQIIQW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2))
}
func SendIDUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendIDUintIDUintUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 objc.ID, a3 uint, a4 uint) {
	msgV_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4))
}
func SendIDUintUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 uint) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendIDUintUintUintWords3IDUintUintWords3(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 uint, a3 uint, a4 Words3, a5 objc.ID, a6 uint, a7 uint, a8 Words3) {
	msgV_WWWWWords3WWWWords3(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), a4, uintptr(a5), uintptr(a6), uintptr(a7), a8)
}
func SendIDUintUintWords3Words3IDUintUintUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 uint, a3 Words3, a4 Words3, a5 objc.ID, a6 uint, a7 uint, a8 uint) {
	msgV_WWWWords3Words3WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), a3, a4, uintptr(a5), uintptr(a6), uintptr(a7), uintptr(a8))
}
func SendIDUintUintWords3Words3IDUintUintWords3(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 uint, a3 Words3, a4 Words3, a5 objc.ID, a6 uint, a7 uint, a8 Words3) {
	msgV_WWWWords3Words3WWWWords3(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), a3, a4, uintptr(a5), uintptr(a6), uintptr(a7), a8)
}
func SendIDUintWords3(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 Words3) {
	msgV_WWWords3(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2)
}
func SendIDUintptr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uintptr) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func SendIDUintptrID(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uintptr, a2 objc.ID) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2))
}
func SendIDUintptrPtrBlock(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uintptr, a2 unsafe.Pointer, a3 objc.Block) {
	msgV_WWPW(uintptr(id), uintptr(sel), uintptr(a0), a1, a2, uintptr(a3))
}
func SendIDUintptrUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uintptr, a2 uint) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2))
}
func SendInt(id objc.ID, sel objc.SEL, a0 int) { msgV_W(uintptr(id), uintptr(sel), uintptr(a0)) }
func SendIntBlock(id objc.ID, sel objc.SEL, a0 int, a1 objc.Block) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendIntID(id objc.ID, sel objc.SEL, a0 int, a1 objc.ID) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendIntIDBlock(id objc.ID, sel objc.SEL, a0 int, a1 objc.ID, a2 objc.Block) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendIntIDID(id objc.ID, sel objc.SEL, a0 int, a1 objc.ID, a2 objc.ID) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendIntInt(id objc.ID, sel objc.SEL, a0 int, a1 int) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendPoint(id objc.ID, sel objc.SEL, a0 CGPoint) { msgV_Point(uintptr(id), uintptr(sel), a0) }
func SendPointBool(id objc.ID, sel objc.SEL, a0 CGPoint, a1 bool) {
	msgV_PointW(uintptr(id), uintptr(sel), a0, word(a1))
}
func SendPointID(id objc.ID, sel objc.SEL, a0 CGPoint, a1 objc.ID) {
	msgV_PointW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func SendPtr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer) { msgV_P(uintptr(id), uintptr(sel), a0) }
func SendPtrInt(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 int) {
	msgV_PW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func SendPtrPtr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 unsafe.Pointer) {
	msgV_PP(uintptr(id), uintptr(sel), a0, a1)
}
func SendPtrPtrPtrPtr(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 unsafe.Pointer, a2 unsafe.Pointer, a3 unsafe.Pointer) {
	msgV_PPPP(uintptr(id), uintptr(sel), a0, a1, a2, a3)
}
func SendPtrUintUint(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 uint, a2 uint) {
	msgV_PWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2))
}
func SendPtrUintWords6Uint(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 uint, a2 Words6, a3 uint) {
	msgV_PWWords6W(uintptr(id), uintptr(sel), a0, uintptr(a1), a2, uintptr(a3))
}
func SendRange(id objc.ID, sel objc.SEL, a0 NSRange) { msgV_Range(uintptr(id), uintptr(sel), a0) }
func SendRangeID(id objc.ID, sel objc.SEL, a0 NSRange, a1 objc.ID) {
	msgV_RangeW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func SendRect(id objc.ID, sel objc.SEL, a0 CGRect) { msgV_Rect(uintptr(id), uintptr(sel), a0) }
func SendRectBool(id objc.ID, sel objc.SEL, a0 CGRect, a1 bool) {
	msgV_RectW(uintptr(id), uintptr(sel), a0, word(a1))
}
func SendRectBoolBool(id objc.ID, sel objc.SEL, a0 CGRect, a1 bool, a2 bool) {
	msgV_RectWW(uintptr(id), uintptr(sel), a0, word(a1), word(a2))
}
func SendRectID(id objc.ID, sel objc.SEL, a0 CGRect, a1 objc.ID) {
	msgV_RectW(uintptr(id), uintptr(sel), a0, uintptr(a1))
}
func SendRectIDInt(id objc.ID, sel objc.SEL, a0 CGRect, a1 objc.ID, a2 int) {
	msgV_RectWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2))
}
func SendSel(id objc.ID, sel objc.SEL, a0 objc.SEL) { msgV_W(uintptr(id), uintptr(sel), uintptr(a0)) }
func SendSelID(id objc.ID, sel objc.SEL, a0 objc.SEL, a1 objc.ID) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendSelIDBool(id objc.ID, sel objc.SEL, a0 objc.SEL, a1 objc.ID, a2 bool) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), word(a2))
}
func SendSelIDID(id objc.ID, sel objc.SEL, a0 objc.SEL, a1 objc.ID, a2 objc.ID) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendSelIDIDID(id objc.ID, sel objc.SEL, a0 objc.SEL, a1 objc.ID, a2 objc.ID, a3 objc.ID) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3))
}
func SendShapeQIIQ(id objc.ID, sel objc.SEL, a0 ShapeQIIQ) {
	msgV_ShapeQIIQ(uintptr(id), uintptr(sel), a0)
}
func SendShapeQIIQShapeQIIQShapeQIIQ(id objc.ID, sel objc.SEL, a0 ShapeQIIQ, a1 ShapeQIIQ, a2 ShapeQIIQ) {
	msgV_ShapeQIIQShapeQIIQShapeQIIQ(uintptr(id), uintptr(sel), a0, a1, a2)
}
func SendShapeQIIQShapeQIIQShapeQIIQBlock(id objc.ID, sel objc.SEL, a0 ShapeQIIQ, a1 ShapeQIIQ, a2 ShapeQIIQ, a3 objc.Block) {
	msgV_ShapeQIIQShapeQIIQShapeQIIQW(uintptr(id), uintptr(sel), a0, a1, a2, uintptr(a3))
}
func SendSize(id objc.ID, sel objc.SEL, a0 CGSize) { msgV_Size(uintptr(id), uintptr(sel), a0) }
func SendTransform3D(id objc.ID, sel objc.SEL, a0 Transform3D) {
	msgV_Transform3D(uintptr(id), uintptr(sel), a0)
}
func SendUint(id objc.ID, sel objc.SEL, a0 uint) { msgV_W(uintptr(id), uintptr(sel), uintptr(a0)) }
func SendUintBlock(id objc.ID, sel objc.SEL, a0 uint, a1 objc.Block) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendUintID(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendUintIDBlock(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID, a2 objc.Block) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendUintIDIDBool(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID, a2 objc.ID, a3 bool) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), word(a3))
}
func SendUintIDUint(id objc.ID, sel objc.SEL, a0 uint, a1 objc.ID, a2 uint) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendUintUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
func SendUintUintIDBlock(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 objc.ID, a3 objc.Block) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3))
}
func SendUintUintIDUintIDUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 objc.ID, a3 uint, a4 objc.ID, a5 uint) {
	msgV_WWWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4), uintptr(a5))
}
func SendUintUintUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 uint) {
	msgV_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2))
}
func SendUintUintUintIDUintUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 uint, a3 objc.ID, a4 uint, a5 uint) {
	msgV_WWWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4), uintptr(a5))
}
func SendUintUintUintIDUintUintIntUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 uint, a3 objc.ID, a4 uint, a5 uint, a6 int, a7 uint) {
	msgV_WWWWWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4), uintptr(a5), uintptr(a6), uintptr(a7))
}
func SendUintUintUintUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 uint, a3 uint) {
	msgV_WWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3))
}
func SendUintUintUintUintUint(id objc.ID, sel objc.SEL, a0 uint, a1 uint, a2 uint, a3 uint, a4 uint) {
	msgV_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4))
}
func SendUintptr(id objc.ID, sel objc.SEL, a0 uintptr) { msgV_W(uintptr(id), uintptr(sel), a0) }
func SendWords3Words3(id objc.ID, sel objc.SEL, a0 Words3, a1 Words3) {
	msgV_Words3Words3(uintptr(id), uintptr(sel), a0, a1)
}
func SendWords4(id objc.ID, sel objc.SEL, a0 Words4) { msgV_Words4(uintptr(id), uintptr(sel), a0) }
func SendWords6UintPtrUint(id objc.ID, sel objc.SEL, a0 Words6, a1 uint, a2 unsafe.Pointer, a3 uint) {
	msgV_Words6WPW(uintptr(id), uintptr(sel), a0, uintptr(a1), a2, uintptr(a3))
}
func SendWords6UintUintptrUint(id objc.ID, sel objc.SEL, a0 Words6, a1 uint, a2 uintptr, a3 uint) {
	msgV_Words6WWW(uintptr(id), uintptr(sel), a0, uintptr(a1), a2, uintptr(a3))
}
func Super(self objc.ID, class objc.Class, sel objc.SEL) {
	superV_(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel))
}
func SuperBool(self objc.ID, class objc.Class, sel objc.SEL, a0 bool) {
	superV_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), word(a0))
}
func SuperDoubles6(self objc.ID, class objc.Class, sel objc.SEL, a0 Doubles6) {
	superV_Doubles6(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0)
}
func SuperGetBool(self objc.ID, class objc.Class, sel objc.SEL) bool {
	return byte(superW_(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel))) != 0
}
func SuperGetBoolOfID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID) bool {
	return byte(superW_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0))) != 0
}
func SuperGetBoolOfIDID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID, a1 objc.ID) bool {
	return byte(superW_WW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0), uintptr(a1))) != 0
}
func SuperGetBoolOfIDRangeID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID, a1 NSRange, a2 objc.ID) bool {
	return byte(superW_WRangeW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0), a1, uintptr(a2))) != 0
}
func SuperGetBoolOfSel(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.SEL) bool {
	return byte(superW_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0))) != 0
}
func SuperGetBoolOfSelID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.SEL, a1 objc.ID) bool {
	return byte(superW_WW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0), uintptr(a1))) != 0
}
func SuperGetID(self objc.ID, class objc.Class, sel objc.SEL) objc.ID {
	return objc.ID(superW_(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel)))
}
func SuperGetIDOfID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID) objc.ID {
	return objc.ID(superW_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0)))
}
func SuperGetIDOfIDID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID, a1 objc.ID) objc.ID {
	return objc.ID(superW_WW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0), uintptr(a1)))
}
func SuperGetIDOfIDIDID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID) objc.ID {
	return objc.ID(superW_WWW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func SuperGetIDOfPointID(self objc.ID, class objc.Class, sel objc.SEL, a0 CGPoint, a1 objc.ID) objc.ID {
	return objc.ID(superW_PointW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0, uintptr(a1)))
}
func SuperGetIDOfRect(self objc.ID, class objc.Class, sel objc.SEL, a0 CGRect) objc.ID {
	return objc.ID(superW_Rect(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0))
}
func SuperGetIDOfSel(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.SEL) objc.ID {
	return objc.ID(superW_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0)))
}
func SuperGetRange(self objc.ID, class objc.Class, sel objc.SEL) NSRange {
	return superRange_(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel))
}
func SuperGetRect(self objc.ID, class objc.Class, sel objc.SEL) CGRect {
	return superRect_(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel))
}
func SuperGetRectOfID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID) CGRect {
	return superRect_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0))
}
func SuperGetRectOfRangePtr(self objc.ID, class objc.Class, sel objc.SEL, a0 NSRange, a1 unsafe.Pointer) CGRect {
	return superRect_RangeP(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0, a1)
}
func SuperGetUint(self objc.ID, class objc.Class, sel objc.SEL) uint {
	return uint(superW_(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel)))
}
func SuperID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID) {
	superV_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0))
}
func SuperIDID(self objc.ID, class objc.Class, sel objc.SEL, a0 objc.ID, a1 objc.ID) {
	superV_WW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0), uintptr(a1))
}
func SuperInt(self objc.ID, class objc.Class, sel objc.SEL, a0 int) {
	superV_W(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0))
}
func SuperIntInt(self objc.ID, class objc.Class, sel objc.SEL, a0 int, a1 int) {
	superV_WW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), uintptr(a0), uintptr(a1))
}
func SuperPoint(self objc.ID, class objc.Class, sel objc.SEL, a0 CGPoint) {
	superV_Point(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0)
}
func SuperRectID(self objc.ID, class objc.Class, sel objc.SEL, a0 CGRect, a1 objc.ID) {
	superV_RectW(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0, uintptr(a1))
}
func SuperSize(self objc.ID, class objc.Class, sel objc.SEL, a0 CGSize) {
	superV_Size(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0)
}
func SuperTransform3D(self objc.ID, class objc.Class, sel objc.SEL, a0 Transform3D) {
	superV_Transform3D(&ObjCSuper{Receiver: self, Class: class}, uintptr(sel), a0)
}
func GetIDOfFloatFloatInt(id objc.ID, sel objc.SEL, a0 float64, a1 float64, a2 int) objc.ID {
	return objc.ID(msgW_DDW(uintptr(id), uintptr(sel), a0, a1, uintptr(a2)))
}
func GetIDOfFloatIntInt(id objc.ID, sel objc.SEL, a0 float64, a1 int, a2 int) objc.ID {
	return objc.ID(msgW_DWW(uintptr(id), uintptr(sel), a0, uintptr(a1), uintptr(a2)))
}
func GetIDOfUintPointUintFloatIntIDIDIDBool8Uint16(id objc.ID, sel objc.SEL, a0 uint, a1 CGPoint, a2 uint, a3 float64, a4 int, a5 objc.ID, a6 objc.ID, a7 objc.ID, a8 bool, a9 uint16) objc.ID {
	return objc.ID(msgW_WPointWDWWWWB8H16(uintptr(id), uintptr(sel), uintptr(a0), a1, uintptr(a2), a3, uintptr(a4), uintptr(a5), uintptr(a6), uintptr(a7), a8, a9))
}
func GetWords3(id objc.ID, sel objc.SEL) Words3     { return msgWords3_(uintptr(id), uintptr(sel)) }
func GetDoubles3(id objc.ID, sel objc.SEL) Doubles3 { return msgDoubles3_(uintptr(id), uintptr(sel)) }
func GetShapeDDDI(id objc.ID, sel objc.SEL) ShapeDDDI {
	return msgShapeDDDI_(uintptr(id), uintptr(sel))
}
func GetRectOfUintPtr(id objc.ID, sel objc.SEL, a0 uint, a1 unsafe.Pointer) CGRect {
	return msgRect_WP(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func SendIDPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 unsafe.Pointer) {
	msgV_WP(uintptr(id), uintptr(sel), uintptr(a0), a1)
}
func GetBoolOfFloatPtr(id objc.ID, sel objc.SEL, a0 float64, a1 unsafe.Pointer) bool {
	return byte(msgW_DP(uintptr(id), uintptr(sel), a0, a1)) != 0
}
func GetBoolOfIDIntUintptrPtr(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 uintptr, a3 unsafe.Pointer) bool {
	return byte(msgW_WWWP(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2, a3)) != 0
}
func GetBoolOfUintptrCMTime(id objc.ID, sel objc.SEL, a0 uintptr, a1 CMTime) bool {
	return byte(msgW_WCMTime(uintptr(id), uintptr(sel), a0, a1)) != 0
}
func GetCMTime(id objc.ID, sel objc.SEL) CMTime { return msgCMTime_(uintptr(id), uintptr(sel)) }
func GetIDOfIDIntInt(id objc.ID, sel objc.SEL, a0 objc.ID, a1 int, a2 int) objc.ID {
	return objc.ID(msgW_WWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2)))
}
func GetIDOfIntPtr(id objc.ID, sel objc.SEL, a0 int, a1 unsafe.Pointer) objc.ID {
	return objc.ID(msgW_WP(uintptr(id), uintptr(sel), uintptr(a0), a1))
}
func SendBoolBoolBlock(id objc.ID, sel objc.SEL, a0 bool, a1 bool, a2 objc.Block) {
	msgV_WWW(uintptr(id), uintptr(sel), word(a0), word(a1), uintptr(a2))
}
func SendCMTime(id objc.ID, sel objc.SEL, a0 CMTime) { msgV_CMTime(uintptr(id), uintptr(sel), a0) }
func SendFloatPtr(id objc.ID, sel objc.SEL, a0 float64, a1 unsafe.Pointer) {
	msgV_DP(uintptr(id), uintptr(sel), a0, a1)
}
func SendIntIntRangeBlock(id objc.ID, sel objc.SEL, a0 int, a1 int, a2 NSRange, a3 objc.Block) {
	msgV_WWRangeW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), a2, uintptr(a3))
}
func SendIntUintIDIDBlock(id objc.ID, sel objc.SEL, a0 int, a1 uint, a2 objc.ID, a3 objc.ID, a4 objc.Block) {
	msgV_WWWWW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1), uintptr(a2), uintptr(a3), uintptr(a4))
}
func GetIDOfIDFloat(id objc.ID, sel objc.SEL, a0 objc.ID, a1 float64) objc.ID {
	return objc.ID(msgW_WD(uintptr(id), uintptr(sel), uintptr(a0), a1))
}
func SendClassBlock(id objc.ID, sel objc.SEL, a0 objc.Class, a1 objc.Block) {
	msgV_WW(uintptr(id), uintptr(sel), uintptr(a0), uintptr(a1))
}
