//go:build windows

package ffi

import "structs"

// Point2F is D2D1_POINT_2F, passed by value.
type Point2F struct {
	_    structs.HostLayout
	X, Y float32
}

// SizeU is D2D1_SIZE_U, passed by value.
type SizeU struct {
	_             structs.HostLayout
	Width, Height uint32
}

// TextRange is DWRITE_TEXT_RANGE, passed by value.
type TextRange struct {
	_             structs.HostLayout
	Start, Length uint32
}

// Point is POINT and POINTL, passed by value.
type Point struct {
	_    structs.HostLayout
	X, Y int32
}

// Rect is RECT, passed by value.
type Rect struct {
	_                        structs.HostLayout
	Left, Top, Right, Bottom int32
}

// UiaPoint is UI Automation's UiaPoint.
type UiaPoint struct {
	_    structs.HostLayout
	X, Y float64
}
