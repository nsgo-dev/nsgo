//go:build windows && 386 && !nsgotui && !nsgoandroidhost

package voice

import "syscall"

// winNotifyPropertyChangedSlot returns IMMNotificationClient::OnPropertyValueChanged.
// On 386 stdcall, the 20-byte PROPERTYKEY parameter is passed by value as five 32-bit words.
func winNotifyPropertyChangedSlot() uintptr {
	return syscall.NewCallback(func(_, _, _, _, _, _, _ uintptr) uintptr { return 0 })
}
