//go:build nsgotui || nsgoandroidhost || android || (!linux && !windows)

package ble

import "time"

type unsupportedBackend struct{}

func newPlatformBackend() platformBackend { return unsupportedBackend{} }

func (unsupportedBackend) supported() bool { return false }
func (unsupportedBackend) setPowered(bool) error {
	return ErrUnsupported
}
func (unsupportedBackend) watchState(func(AdapterState)) func() {
	return func() {}
}
func (unsupportedBackend) startScan(ScanOptions, func(ScanResult), func(error)) (func(), error) {
	return nil, ErrUnsupported
}
func (unsupportedBackend) startScanAll(ScanOptions, func(ScanResult), func(error)) (func(), error) {
	return nil, ErrUnsupported
}
func (unsupportedBackend) listDevices() ([]Device, error) {
	return nil, ErrUnsupported
}
func (unsupportedBackend) watchDevices(func()) func() {
	return func() {}
}
func (unsupportedBackend) connect(DeviceID, Transport, time.Duration, func(ConnectionState, error)) (uint64, func() error, error) {
	return 0, nil, ErrUnsupported
}
func (unsupportedBackend) disconnectDevice(DeviceID) error { return ErrUnsupported }
func (unsupportedBackend) forgetDevice(DeviceID) error     { return ErrUnsupported }
func (unsupportedBackend) discoverServices(uint64, func([]serviceInfo, error)) error {
	return ErrUnsupported
}
func (unsupportedBackend) discoverCharacteristics(uint64, uint64, func([]characteristicInfo, error)) error {
	return ErrUnsupported
}
func (unsupportedBackend) read(uint64, uint64, func([]byte, error)) error {
	return ErrUnsupported
}
func (unsupportedBackend) write(uint64, uint64, []byte, bool, func(error)) error {
	return ErrUnsupported
}
func (unsupportedBackend) maxWriteLength(uint64) int { return 0 }
func (unsupportedBackend) subscribe(uint64, uint64, func([]byte), func(error)) (func() error, error) {
	return nil, ErrUnsupported
}
func (unsupportedBackend) startAdvertising(AdvertiseOptions, func(error)) (func() error, error) {
	return nil, ErrUnsupported
}
func (unsupportedBackend) startServer([]localServiceInfo, func(error)) (uint64, func() error, error) {
	return 0, nil, ErrUnsupported
}
func (unsupportedBackend) notify(uint64, uint64, []byte) error { return ErrUnsupported }
func (unsupportedBackend) close()                              {}
