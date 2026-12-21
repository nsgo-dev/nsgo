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
	GeoAsyncGetResults(self uintptr, position unsafe.Pointer) uintptr
	//c0:slot 6
	GeoAsyncPutCompleted(self uintptr, completed uintptr) uintptr
	//c0:slot 6
	GeoChangedPosition(self uintptr, position unsafe.Pointer) uintptr
	//c0:slot 9
	GeoCoordinateAccuracy(self uintptr, accuracy *float64) uintptr
	//c0:slot 6
	GeoCoordinateLatitude(self uintptr, lat *float64) uintptr
	//c0:slot 7
	GeoCoordinateLongitude(self uintptr, lon *float64) uintptr
	//c0:slot 13
	GeoCoordinateTimestamp(self uintptr, rawTimestamp *int64) uintptr
	//c0:slot 6
	GeoPositionCoordinate(self uintptr, coordinate unsafe.Pointer) uintptr
	//c0:slot 16
	GeoRemovePositionChanged(self uintptr, value uintptr)
	//c0:slot 6
	GeoRequestAccess(self uintptr, operation unsafe.Pointer) uintptr
	//c0:slot 13
	GeolocatorGetPosition(self uintptr, operation unsafe.Pointer) uintptr
	//c0:slot 12
	GeolocatorLocationStatus(self uintptr, status *int32) uintptr
	//c0:slot 7
	GeolocatorPutAccuracy(self uintptr, a0 uintptr)
	//c0:slot 9
	GeolocatorPutMovement(self uintptr, a0 float64)
	//c0:slot 11
	GeolocatorPutReportInterval(self uintptr, a0 uintptr)
}
