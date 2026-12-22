package ble

import "fmt"

// FindSiblingDevices returns the devices that are siblings of device and
// match filter, in input order. A zero filter matches every sibling.
//
// Siblings share the last three bytes of their 48-bit address and differ in
// exactly one of the first three bytes.
func FindSiblingDevices(device Device, devices []Device, filter ScanOptions) (bool, []Device, error) {
	if err := validateScanFilters(filter); err != nil {
		return false, nil, err
	}
	mac, err := decodeMACBytes(device.DeviceID)
	if err != nil {
		return false, nil, fmt.Errorf("%w: %v", ErrUnknownDevice, err)
	}
	var matches []Device
	for _, candidate := range devices {
		if candidate.DeviceID == device.DeviceID {
			continue
		}
		other, err := decodeMACBytes(candidate.DeviceID)
		if err != nil {
			continue
		}
		if !siblingAddresses(mac, other) {
			continue
		}
		if !matchesDeviceFilter(filter, candidate.Name, candidate.Kind, candidate.ServiceUUIDs, candidate.ManufacturerData) {
			continue
		}
		matches = append(matches, candidate)
	}
	return len(matches) > 0, matches, nil
}

func decodeMACBytes(id DeviceID) ([6]byte, error) {
	var out [6]byte
	mac, err := decodeDeviceID(id)
	if err != nil {
		return out, err
	}
	for i := range 6 {
		hi, okHi := fromHex(mac[i*3])
		lo, okLo := fromHex(mac[i*3+1])
		if !okHi || !okLo {
			return out, ErrUnknownDevice
		}
		out[i] = hi<<4 | lo
	}
	return out, nil
}

// siblingAddresses matches addresses that share their last three bytes and
// differ in exactly one of their first three bytes.
func siblingAddresses(a, b [6]byte) bool {
	if a[3] != b[3] || a[4] != b[4] || a[5] != b[5] {
		return false
	}
	differences := 0
	for i := range 3 {
		if a[i] != b[i] {
			differences++
		}
	}
	return differences == 1
}
