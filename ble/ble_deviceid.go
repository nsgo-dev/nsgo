//go:build (linux && !android && !nsgoandroidhost && !nsgotui) || (windows && !nsgotui && !nsgoandroidhost)

package ble

import (
	"encoding/base64"
	"strings"
)

var deviceKey = []byte("nsgo-ble-device-v1")

func encodeDeviceID(mac string) DeviceID {
	raw := []byte(strings.ToUpper(mac))
	out := make([]byte, len(raw))
	for i := range raw {
		out[i] = raw[i] ^ deviceKey[i%len(deviceKey)]
	}
	return DeviceID("ble1:" + base64.RawURLEncoding.EncodeToString(out))
}

func decodeDeviceID(id DeviceID) (string, error) {
	enc, ok := strings.CutPrefix(string(id), "ble1:")
	if !ok {
		return "", ErrUnknownDevice
	}
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return "", ErrUnknownDevice
	}
	for i := range raw {
		raw[i] ^= deviceKey[i%len(deviceKey)]
	}
	mac := strings.ToUpper(string(raw))
	if !validMAC(mac) {
		return "", ErrUnknownDevice
	}
	return mac, nil
}

func validMAC(mac string) bool {
	if len(mac) != 17 {
		return false
	}
	for i := range len(mac) {
		c := mac[i]
		if i%3 == 2 {
			if c != ':' {
				return false
			}
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
