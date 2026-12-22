package ble

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// DeviceKind is the category of a Bluetooth device, derived from its Classic
// Class of Device, LE Appearance or standard service UUIDs.
type DeviceKind uint8

const (
	DeviceKindUnknown DeviceKind = iota
	DeviceKindPhone
	DeviceKindComputer
	DeviceKindHandheld
	DeviceKindTablet
	DeviceKindModem
	DeviceKindWatch
	DeviceKindHeadphones
	DeviceKindHeadset
	DeviceKindSpeaker
	DeviceKindMicrophone
	DeviceKindAudio
	DeviceKindMediaPlayer
	DeviceKindKeyboard
	DeviceKindMouse
	DeviceKindGamepad
	DeviceKindRemote
	DeviceKindPen
	DeviceKindCardReader
	DeviceKindScanner
	DeviceKindPrinter
	DeviceKindCamera
	DeviceKindDisplay
	DeviceKindGlasses
	DeviceKindWearable
	DeviceKindTag
	DeviceKindToy
	DeviceKindHealth
	DeviceKindSensor
	DeviceKindLight
	DeviceKindFan
	DeviceKindClimate
	DeviceKindLock
	DeviceKindPower
	DeviceKindAppliance
	DeviceKindCovering
	DeviceKindVehicle
	DeviceKindHearingAid
	DeviceKindNetwork
)

type deviceKindInfo struct {
	name string
	icon func() *core.SVG
}

var deviceKindNames = [...]deviceKindInfo{
	{"unknown", lucide.Bluetooth},
	{"phone", lucide.Smartphone},
	{"computer", lucide.Laptop},
	{"handheld", lucide.TabletSmartphone},
	{"tablet", lucide.Tablet},
	{"modem", lucide.Router},
	{"watch", lucide.Watch},
	{"headphones", lucide.Headphones},
	{"headset", lucide.Headset},
	{"speaker", lucide.Speaker},
	{"microphone", lucide.Mic},
	{"audio", lucide.AudioLines},
	{"media-player", lucide.TvMinimalPlay},
	{"keyboard", lucide.Keyboard},
	{"mouse", lucide.Mouse},
	{"gamepad", lucide.Gamepad2},
	{"remote", lucide.TvMinimal},
	{"pen", lucide.Pen},
	{"card-reader", lucide.CreditCardReader},
	{"scanner", lucide.ScanBarcode},
	{"printer", lucide.Printer},
	{"camera", lucide.Camera},
	{"display", lucide.Tv},
	{"glasses", lucide.Glasses},
	{"wearable", lucide.Glasses},
	{"tag", lucide.Tag},
	{"toy", lucide.ToyBrick},
	{"health", lucide.HeartPulse},
	{"sensor", lucide.Activity},
	{"light", lucide.Lightbulb},
	{"fan", lucide.Fan},
	{"climate", lucide.Thermometer},
	{"lock", lucide.Lock},
	{"power", lucide.Plug},
	{"appliance", lucide.Refrigerator},
	{"covering", lucide.Blinds},
	{"vehicle", lucide.Car},
	{"hearing-aid", lucide.Ear},
	{"network", lucide.Network},
}

// ParseDeviceKind parses a device kind name such as "gamepad" or "phone".
func ParseDeviceKind(value string) (DeviceKind, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	for i, info := range deviceKindNames {
		if info.name == value {
			return DeviceKind(i), true
		}
	}
	return DeviceKindUnknown, false
}

// String returns the kind's lowercase name.
func (k DeviceKind) String() string {
	if int(k) < len(deviceKindNames) {
		return deviceKindNames[k].name
	}
	return "unknown"
}

// Icon returns the Lucide icon for kind.
func (k DeviceKind) Icon() *core.SVG {
	if int(k) < len(deviceKindNames) && deviceKindNames[k].icon != nil {
		return deviceKindNames[k].icon()
	}
	return lucide.Bluetooth()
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
		case 0x04, 0x05:
			return DeviceKindHandheld
		case 0x06:
			return DeviceKindWearable
		case 0x07:
			return DeviceKindTablet
		}
		return DeviceKindComputer
	case 0x02: // Phone
		if (class&0xfc)>>2 == 0x04 {
			return DeviceKindModem
		}
		return DeviceKindPhone
	case 0x03: // LAN / Network Access Point
		return DeviceKindNetwork
	case 0x04: // Audio/Video
		switch (class & 0xfc) >> 2 {
		case 0x01, 0x02:
			return DeviceKindHeadset
		case 0x04:
			return DeviceKindMicrophone
		case 0x05:
			return DeviceKindSpeaker
		case 0x06:
			return DeviceKindHeadphones
		case 0x07, 0x09, 0x0b:
			return DeviceKindMediaPlayer
		case 0x0c, 0x0d, 0x10:
			return DeviceKindCamera
		case 0x0e, 0x0f:
			return DeviceKindDisplay
		case 0x12:
			return DeviceKindGamepad
		case 0x13:
			return DeviceKindHearingAid
		case 0x14:
			return DeviceKindGlasses
		}
		return DeviceKindAudio
	case 0x05: // Peripheral
		input := (class & 0xc0) >> 6
		subtype := (class & 0x3c) >> 2
		switch input {
		case 0x00:
			switch subtype {
			case 0x01, 0x02:
				return DeviceKindGamepad
			case 0x03, 0x09:
				return DeviceKindRemote
			case 0x04:
				return DeviceKindSensor
			case 0x05:
				return DeviceKindTablet
			case 0x06:
				return DeviceKindCardReader
			case 0x07:
				return DeviceKindPen
			case 0x08:
				return DeviceKindScanner
			}
		case 0x01, 0x03:
			return DeviceKindKeyboard
		case 0x02:
			if subtype == 0x05 {
				return DeviceKindTablet
			}
			return DeviceKindMouse
		}
	case 0x06: // Imaging
		switch {
		case class&0x80 != 0:
			return DeviceKindPrinter
		case class&0x40 != 0:
			return DeviceKindScanner
		case class&0x20 != 0:
			return DeviceKindCamera
		case class&0x10 != 0:
			return DeviceKindDisplay
		}
	case 0x07: // Wearable
		switch (class & 0xfc) >> 2 {
		case 0x01:
			return DeviceKindWatch
		case 0x05:
			return DeviceKindGlasses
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
	category := (appearance & 0xffc0) >> 6
	subtype := appearance & 0x3f
	switch category {
	case 0x01:
		return DeviceKindPhone
	case 0x02:
		switch subtype {
		case 0x04, 0x05:
			return DeviceKindHandheld
		case 0x06:
			return DeviceKindWearable
		case 0x07:
			return DeviceKindTablet
		case 0x0d:
			return DeviceKindNetwork
		}
		return DeviceKindComputer
	case 0x03, 0x04:
		return DeviceKindWatch
	case 0x05:
		return DeviceKindDisplay
	case 0x06:
		return DeviceKindRemote
	case 0x07:
		return DeviceKindGlasses
	case 0x08, 0x09:
		return DeviceKindTag
	case 0x0a:
		return DeviceKindMediaPlayer
	case 0x0b:
		return DeviceKindScanner
	case 0x0c, 0x0d, 0x0e, 0x10, 0x11, 0x12:
		return DeviceKindHealth
	case 0x0f:
		switch subtype {
		case 0x01:
			return DeviceKindKeyboard
		case 0x02, 0x09:
			return DeviceKindMouse
		case 0x03, 0x04:
			return DeviceKindGamepad
		case 0x05:
			return DeviceKindTablet
		case 0x06:
			return DeviceKindCardReader
		case 0x07:
			return DeviceKindPen
		case 0x08:
			return DeviceKindScanner
		case 0x0a:
			return DeviceKindRemote
		}
	case 0x13:
		return DeviceKindRemote
	case 0x14:
		return DeviceKindNetwork
	case 0x15:
		return DeviceKindSensor
	case 0x16, 0x1f:
		return DeviceKindLight
	case 0x17:
		return DeviceKindFan
	case 0x18, 0x19, 0x1a, 0x1b:
		return DeviceKindClimate
	case 0x1c:
		return DeviceKindLock
	case 0x1d:
		return DeviceKindAppliance
	case 0x1e:
		return DeviceKindPower
	case 0x20:
		return DeviceKindCovering
	case 0x21:
		return DeviceKindSpeaker
	case 0x22:
		if subtype == 0x01 {
			return DeviceKindMicrophone
		}
		return DeviceKindAudio
	case 0x23, 0x26:
		return DeviceKindVehicle
	case 0x24:
		return DeviceKindAppliance
	case 0x25:
		if subtype == 0x02 {
			return DeviceKindHeadset
		}
		return DeviceKindHeadphones
	case 0x27:
		switch subtype {
		case 0x01, 0x02, 0x03, 0x04:
			return DeviceKindAudio
		}
		return DeviceKindMediaPlayer
	case 0x28:
		return DeviceKindDisplay
	case 0x29:
		return DeviceKindHearingAid
	case 0x2a:
		return DeviceKindGamepad
	case 0x2b:
		return DeviceKindDisplay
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
