//go:build windows && 386

package microphone

import "syscall"

// micNotifyPropertyChangedSlot returns IMMNotificationClient::OnPropertyValueChanged.
// On 32-bit Windows stdcall, PROPERTYKEY (20 bytes) is passed by value as five 32-bit stack words.
func micNotifyPropertyChangedSlot() uintptr {
	return syscall.NewCallback(func(_ *micDeviceNotifier, _, _, _, _, _, _ uintptr) uintptr { return sOK })
}
