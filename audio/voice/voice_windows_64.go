//go:build windows && !386 && !nsgotui && !nsgoandroidhost

package voice

import "syscall"

// winNotifyPropertyChangedSlot returns IMMNotificationClient::OnPropertyValueChanged.
// PROPERTYKEY is 20 bytes, passed by pointer as a single register argument on amd64 and arm64.
func winNotifyPropertyChangedSlot() uintptr {
	return syscall.NewCallback(func(_, _, _ uintptr) uintptr { return 0 })
}
