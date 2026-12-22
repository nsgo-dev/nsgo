package ble

import (
	"slices"
	"strings"
)

// DeviceKind is the category of a Bluetooth device, derived from its Classic
// Class of Device, LE Appearance or standard service UUIDs.
type DeviceKind uint8

const (
	DeviceKindUnknown DeviceKind = iota
	DeviceKindPhone
	DeviceKindComputer
	DeviceKindTablet
	DeviceKindWatch
	DeviceKindHeadphones
	DeviceKindHeadset
	DeviceKindSpeaker
	DeviceKindAudio
	DeviceKindKeyboard
	DeviceKindMouse
	DeviceKindGamepad
	DeviceKindRemote
	DeviceKindPrinter
	DeviceKindCamera
	DeviceKindDisplay
	DeviceKindWearable
	DeviceKindToy
	DeviceKindHealth
	DeviceKindNetwork
)

// ParseDeviceKind parses a device kind name such as "gamepad" or "phone".
func ParseDeviceKind(value string) (DeviceKind, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "phone":
		return DeviceKindPhone, true
	case "computer":
		return DeviceKindComputer, true
	case "tablet":
		return DeviceKindTablet, true
	case "watch":
		return DeviceKindWatch, true
	case "headphones":
		return DeviceKindHeadphones, true
	case "headset":
		return DeviceKindHeadset, true
	case "speaker":
		return DeviceKindSpeaker, true
	case "audio":
		return DeviceKindAudio, true
	case "keyboard":
		return DeviceKindKeyboard, true
	case "mouse":
		return DeviceKindMouse, true
	case "gamepad":
		return DeviceKindGamepad, true
	case "remote":
		return DeviceKindRemote, true
	case "printer":
		return DeviceKindPrinter, true
	case "camera":
		return DeviceKindCamera, true
	case "display":
		return DeviceKindDisplay, true
	case "wearable":
		return DeviceKindWearable, true
	case "toy":
		return DeviceKindToy, true
	case "health":
		return DeviceKindHealth, true
	case "network":
		return DeviceKindNetwork, true
	case "unknown":
		return DeviceKindUnknown, true
	default:
		return DeviceKindUnknown, false
	}
}

// String returns the kind's lowercase name.
func (k DeviceKind) String() string {
	switch k {
	case DeviceKindPhone:
		return "phone"
	case DeviceKindComputer:
		return "computer"
	case DeviceKindTablet:
		return "tablet"
	case DeviceKindWatch:
		return "watch"
	case DeviceKindHeadphones:
		return "headphones"
	case DeviceKindHeadset:
		return "headset"
	case DeviceKindSpeaker:
		return "speaker"
	case DeviceKindAudio:
		return "audio"
	case DeviceKindKeyboard:
		return "keyboard"
	case DeviceKindMouse:
		return "mouse"
	case DeviceKindGamepad:
		return "gamepad"
	case DeviceKindRemote:
		return "remote"
	case DeviceKindPrinter:
		return "printer"
	case DeviceKindCamera:
		return "camera"
	case DeviceKindDisplay:
		return "display"
	case DeviceKindWearable:
		return "wearable"
	case DeviceKindToy:
		return "toy"
	case DeviceKindHealth:
		return "health"
	case DeviceKindNetwork:
		return "network"
	default:
		return "unknown"
	}
}

var (
	uuidHeadset        = MustParseUUID("1108")
	uuidAudioSource    = MustParseUUID("110a")
	uuidAudioSink      = MustParseUUID("110b")
	uuidAVRCP          = MustParseUUID("110e")
	uuidHeadsetGateway = MustParseUUID("1112")
	uuidHandsfree      = MustParseUUID("111e")
	uuidHandsfreeGW    = MustParseUUID("111f")
	uuidPANU           = MustParseUUID("1115")
	uuidNAP            = MustParseUUID("1116")
	uuidGN             = MustParseUUID("1117")
)

func classifyDevice(transport Transport, class uint32, appearance uint16, services []UUID) DeviceKind {
	if transport == TransportClassic && class != 0 {
		if kind := deviceKindFromClass(class); kind != DeviceKindUnknown {
			return kind
		}
	}
	if appearance != 0 {
		if kind := deviceKindFromAppearance(appearance); kind != DeviceKindUnknown {
			return kind
		}
	}
	if class != 0 {
		if kind := deviceKindFromClass(class); kind != DeviceKindUnknown {
			return kind
		}
	}
	return deviceKindFromServices(services)
}

func deviceKindFromClass(class uint32) DeviceKind {
	switch (class & 0x1f00) >> 8 {
	case 0x01: // Computer
		switch (class & 0xfc) >> 2 {
		case 0x06:
			return DeviceKindWearable
		case 0x07:
			return DeviceKindTablet
		}
		return DeviceKindComputer
	case 0x02: // Phone
		return DeviceKindPhone
	case 0x03: // LAN / Network Access Point
		return DeviceKindNetwork
	case 0x04: // Audio/Video
		switch (class & 0xfc) >> 2 {
		case 0x01, 0x02:
			return DeviceKindHeadset
		case 0x05:
			return DeviceKindSpeaker
		case 0x06:
			return DeviceKindHeadphones
		case 0x0b, 0x0c, 0x0d:
			return DeviceKindCamera
		case 0x0e:
			return DeviceKindDisplay
		case 0x0f:
			return DeviceKindToy
		}
		return DeviceKindAudio
	case 0x05: // Peripheral
		switch (class & 0xc0) >> 6 {
		case 0x00:
			switch (class & 0x1e) >> 2 {
			case 0x01, 0x02:
				return DeviceKindGamepad
			case 0x03:
				return DeviceKindRemote
			}
		case 0x01:
			return DeviceKindKeyboard
		case 0x02:
			if (class&0x1e)>>2 == 0x05 {
				return DeviceKindTablet
			}
			return DeviceKindMouse
		}
	case 0x06: // Imaging
		if class&0x80 != 0 {
			return DeviceKindPrinter
		}
		if class&0x20 != 0 {
			return DeviceKindCamera
		}
	case 0x07: // Wearable
		if (class&0xfc)>>2 == 0x01 {
			return DeviceKindWatch
		}
		return DeviceKindWearable
	case 0x08:
		return DeviceKindToy
	case 0x09:
		return DeviceKindHealth
	}
	return DeviceKindUnknown
}

func deviceKindFromAppearance(appearance uint16) DeviceKind {
	switch (appearance & 0xffc0) >> 6 {
	case 0x01:
		return DeviceKindPhone
	case 0x02:
		return DeviceKindComputer
	case 0x03, 0x04:
		return DeviceKindWatch
	case 0x05:
		return DeviceKindDisplay
	case 0x06, 0x13:
		return DeviceKindRemote
	case 0x07, 0x08, 0x09:
		return DeviceKindWearable
	case 0x0a:
		return DeviceKindAudio
	case 0x0c, 0x0d, 0x0e, 0x10, 0x11, 0x12:
		return DeviceKindHealth
	case 0x0f:
		switch appearance & 0x3f {
		case 0x01:
			return DeviceKindKeyboard
		case 0x02:
			return DeviceKindMouse
		case 0x03, 0x04:
			return DeviceKindGamepad
		case 0x05:
			return DeviceKindTablet
		}
	case 0x14:
		return DeviceKindNetwork
	case 0x2a:
		return DeviceKindGamepad
	}
	return DeviceKindUnknown
}

func deviceKindFromServices(services []UUID) DeviceKind {
	switch {
	case slices.Contains(services, uuidHeadset),
		slices.Contains(services, uuidHeadsetGateway),
		slices.Contains(services, uuidHandsfree),
		slices.Contains(services, uuidHandsfreeGW):
		return DeviceKindHeadset
	case slices.Contains(services, uuidAudioSource),
		slices.Contains(services, uuidAudioSink),
		slices.Contains(services, uuidAVRCP):
		return DeviceKindAudio
	case slices.Contains(services, uuidPANU),
		slices.Contains(services, uuidNAP),
		slices.Contains(services, uuidGN):
		return DeviceKindNetwork
	default:
		return DeviceKindUnknown
	}
}
