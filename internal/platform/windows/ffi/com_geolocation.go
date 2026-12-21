//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of geolocation.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type geolocationMethods interface {
	//c0:slot 15
	GeoAddPositionChanged(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 9
	GeoAsyncCancel(self uintptr)
	//c0:slot 10
	GeoAsyncClose(self uintptr)
	//c0:slot 8
	GeoAsyncGetResults(self uintptr, results unsafe.Pointer) uintptr
	//c0:slot 6
	GeoAsyncPutCompleted(self uintptr, handler uintptr) uintptr
	//c0:slot 6
	GeoChangedPosition(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 9
	GeoCoordinateAccuracy(self uintptr, value *float64) uintptr
	//c0:slot 6
	GeoCoordinateLatitude(self uintptr, value *float64) uintptr
	//c0:slot 7
	GeoCoordinateLongitude(self uintptr, value *float64) uintptr
	//c0:slot 13
	GeoCoordinateTimestamp(self uintptr, value *int64) uintptr
	//c0:slot 6
	GeoPositionCoordinate(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 16
	GeoRemovePositionChanged(self uintptr, token uintptr)
	//c0:slot 6
	GeoRequestAccess(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 13
	GeolocatorGetPosition(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 12
	GeolocatorLocationStatus(self uintptr, value *int32) uintptr
	//c0:slot 7
	GeolocatorPutAccuracy(self uintptr, value uintptr)
	//c0:slot 9
	GeolocatorPutMovement(self uintptr, value float64)
	//c0:slot 11
	GeolocatorPutReportInterval(self uintptr, value uintptr)
}
