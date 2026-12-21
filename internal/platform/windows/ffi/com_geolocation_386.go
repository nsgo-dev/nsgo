//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func GeoAddPositionChanged(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 15, handler, uintptr(token))
}

func GeoAsyncCancel(self uintptr) {
	comCall(self, 9)
}

func GeoAsyncClose(self uintptr) {
	comCall(self, 10)
}

func GeoAsyncGetResults(self uintptr, results unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(results))
}

func GeoAsyncPutCompleted(self uintptr, handler uintptr) uintptr {
	return comCall(self, 6, handler)
}

func GeoChangedPosition(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func GeoCoordinateAccuracy(self uintptr, value *float64) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(value)))
}

func GeoCoordinateLatitude(self uintptr, value *float64) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(value)))
}

func GeoCoordinateLongitude(self uintptr, value *float64) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(value)))
}

func GeoCoordinateTimestamp(self uintptr, value *int64) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(value)))
}

func GeoPositionCoordinate(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func GeoRemovePositionChanged(self uintptr, token uintptr) {
	comCall(self, 16, token)
}

func GeoRequestAccess(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(result))
}

func GeolocatorGetPosition(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 13, uintptr(value))
}

func GeolocatorLocationStatus(self uintptr, value *int32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(value)))
}

func GeolocatorPutAccuracy(self uintptr, value uintptr) {
	comCall(self, 7, value)
}

func GeolocatorPutMovement(self uintptr, value float64) {
	comCall(self, 9, uintptr(uint32(math.Float64bits(value))), uintptr(math.Float64bits(value)>>32))
}

func GeolocatorPutReportInterval(self uintptr, value uintptr) {
	comCall(self, 11, value)
}
