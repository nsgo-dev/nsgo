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

func GeoAsyncGetResults(self uintptr, position unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(position))
}

func GeoAsyncPutCompleted(self uintptr, completed uintptr) uintptr {
	return comCall(self, 6, completed)
}

func GeoChangedPosition(self uintptr, position unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(position))
}

func GeoCoordinateAccuracy(self uintptr, accuracy *float64) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(accuracy)))
}

func GeoCoordinateLatitude(self uintptr, lat *float64) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(lat)))
}

func GeoCoordinateLongitude(self uintptr, lon *float64) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(lon)))
}

func GeoCoordinateTimestamp(self uintptr, rawTimestamp *int64) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(rawTimestamp)))
}

func GeoPositionCoordinate(self uintptr, coordinate unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(coordinate))
}

func GeoRemovePositionChanged(self uintptr, value uintptr) {
	comCall(self, 16, value)
}

func GeoRequestAccess(self uintptr, operation unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(operation))
}

func GeolocatorGetPosition(self uintptr, operation unsafe.Pointer) uintptr {
	return comCall(self, 13, uintptr(operation))
}

func GeolocatorLocationStatus(self uintptr, status *int32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(status)))
}

func GeolocatorPutAccuracy(self uintptr, a0 uintptr) {
	comCall(self, 7, a0)
}

func GeolocatorPutMovement(self uintptr, a0 float64) {
	comCall(self, 9, uintptr(uint32(math.Float64bits(a0))), uintptr(math.Float64bits(a0)>>32))
}

func GeolocatorPutReportInterval(self uintptr, a0 uintptr) {
	comCall(self, 11, a0)
}
