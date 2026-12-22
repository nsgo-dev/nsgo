package ble

import "testing"

func TestDeviceKindFromClass(t *testing.T) {
	tests := []struct {
		name  string
		class uint32
		want  DeviceKind
	}{
		{"phone", 0x005a020c, DeviceKindPhone},
		{"gamepad", 0x00000508, DeviceKindGamepad},
		{"gamepad with service class", 0x00002508, DeviceKindGamepad},
		{"computer", 0x0000010c, DeviceKindComputer},
		{"wearable computer", 0x00000118, DeviceKindWearable},
		{"tablet", 0x0000011c, DeviceKindTablet},
		{"network", 0x00000300, DeviceKindNetwork},
		{"headset", 0x00000404, DeviceKindHeadset},
		{"speaker", 0x00000414, DeviceKindSpeaker},
		{"headphones", 0x00000418, DeviceKindHeadphones},
		{"audio", 0x0000041c, DeviceKindAudio},
		{"camera", 0x00000430, DeviceKindCamera},
		{"display", 0x00000438, DeviceKindDisplay},
		{"keyboard", 0x00000540, DeviceKindKeyboard},
		{"mouse", 0x00000580, DeviceKindMouse},
		{"tablet pointer", 0x00000594, DeviceKindTablet},
		{"remote", 0x0000050c, DeviceKindRemote},
		{"printer", 0x00000680, DeviceKindPrinter},
		{"camera imaging", 0x00000620, DeviceKindCamera},
		{"watch", 0x00000704, DeviceKindWatch},
		{"wearable", 0x00000708, DeviceKindWearable},
		{"toy", 0x00000800, DeviceKindToy},
		{"health", 0x00000900, DeviceKindHealth},
		{"unknown", 0x00000000, DeviceKindUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := deviceKindFromClass(tt.class); got != tt.want {
				t.Fatalf("deviceKindFromClass(%#x) = %v, want %v", tt.class, got, tt.want)
			}
		})
	}
}

func TestDeviceKindFromAppearance(t *testing.T) {
	tests := []struct {
		name       string
		appearance uint16
		want       DeviceKind
	}{
		{"unknown", 0x0000, DeviceKindUnknown},
		{"phone", 0x0040, DeviceKindPhone},
		{"computer", 0x0080, DeviceKindComputer},
		{"watch", 0x00c0, DeviceKindWatch},
		{"display", 0x0140, DeviceKindDisplay},
		{"remote", 0x0180, DeviceKindRemote},
		{"keyboard", 0x03c1, DeviceKindKeyboard},
		{"mouse", 0x03c2, DeviceKindMouse},
		{"joystick", 0x03c3, DeviceKindGamepad},
		{"gamepad", 0x03c4, DeviceKindGamepad},
		{"tablet", 0x03c5, DeviceKindTablet},
		{"health", 0x0340, DeviceKindHealth},
		{"network", 0x0500, DeviceKindNetwork},
		{"gaming", 0x0a80, DeviceKindGamepad},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := deviceKindFromAppearance(tt.appearance); got != tt.want {
				t.Fatalf("deviceKindFromAppearance(%#x) = %v, want %v", tt.appearance, got, tt.want)
			}
		})
	}
}

func TestClassifyDevice(t *testing.T) {
	if got := classifyDevice(TransportClassic, 0x00000508, 0x0040, nil); got != DeviceKindGamepad {
		t.Fatalf("Classic class precedence = %v, want gamepad", got)
	}
	if got := classifyDevice(TransportLE, 0x00000508, 0x0040, nil); got != DeviceKindPhone {
		t.Fatalf("LE appearance precedence = %v, want phone", got)
	}
	if got := classifyDevice(TransportLE, 0, 0, []UUID{MustParseUUID("1108")}); got != DeviceKindHeadset {
		t.Fatalf("service fallback headset = %v", got)
	}
	if got := classifyDevice(TransportLE, 0, 0, []UUID{MustParseUUID("110b")}); got != DeviceKindAudio {
		t.Fatalf("service fallback audio = %v", got)
	}
	if got := classifyDevice(TransportLE, 0, 0, []UUID{MustParseUUID("1115")}); got != DeviceKindNetwork {
		t.Fatalf("service fallback network = %v", got)
	}
	if got := classifyDevice(TransportLE, 0, 0, []UUID{MustParseUUID("1812")}); got != DeviceKindUnknown {
		t.Fatalf("generic HID fallback = %v, want unknown", got)
	}
}

func TestDeviceKindString(t *testing.T) {
	tests := map[DeviceKind]string{
		DeviceKindUnknown:    "unknown",
		DeviceKindPhone:      "phone",
		DeviceKindGamepad:    "gamepad",
		DeviceKindHeadphones: "headphones",
		DeviceKindHeadset:    "headset",
		DeviceKindAudio:      "audio",
		DeviceKindComputer:   "computer",
	}
	for kind, want := range tests {
		if got := kind.String(); got != want {
			t.Errorf("DeviceKind(%d).String() = %q, want %q", kind, got, want)
		}
		if got, ok := ParseDeviceKind(want); !ok || got != kind {
			t.Errorf("ParseDeviceKind(%q) = (%v, %v), want (%v, true)", want, got, ok, kind)
		}
	}
	if _, ok := ParseDeviceKind("not-a-kind"); ok {
		t.Fatal("ParseDeviceKind accepted an invalid kind")
	}
}
