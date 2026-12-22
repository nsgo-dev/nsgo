package ble

import "testing"

func TestClassifyDevice(t *testing.T) {
	headsetService := []UUID{MustParseUUID("1108")}
	audioService := []UUID{MustParseUUID("110a")}
	networkService := []UUID{MustParseUUID("1116")}
	cases := []struct {
		name       string
		class      uint32
		appearance uint16
		services   []UUID
		want       DeviceKind
	}{
		{"unknown", 0, 0, nil, DeviceKindUnknown},
		{"classic computer", 0x0100, 0, nil, DeviceKindComputer},
		{"classic handheld", 0x0110, 0, nil, DeviceKindHandheld},
		{"classic tablet", 0x011c, 0, nil, DeviceKindTablet},
		{"classic phone", 0x0200, 0, nil, DeviceKindPhone},
		{"classic modem", 0x0210, 0, nil, DeviceKindModem},
		{"classic network", 0x0300, 0, nil, DeviceKindNetwork},
		{"classic headphones", 0x0418, 0, nil, DeviceKindHeadphones},
		{"classic gamepad", 0x0448, 0, nil, DeviceKindGamepad},
		{"classic keyboard", 0x0540, 0, nil, DeviceKindKeyboard},
		{"classic printer", 0x0680, 0, nil, DeviceKindPrinter},
		{"classic watch", 0x0704, 0, nil, DeviceKindWatch},
		{"classic health", 0x0900, 0, nil, DeviceKindHealth},
		{"appearance phone", 0, 0x0040, nil, DeviceKindPhone},
		{"appearance computer", 0, 0x0080, nil, DeviceKindComputer},
		{"appearance watch", 0, 0x00c0, nil, DeviceKindWatch},
		{"appearance headphones", 0, 0x0941, nil, DeviceKindHeadphones},
		{"appearance headset", 0, 0x0942, nil, DeviceKindHeadset},
		{"appearance gamepad", 0, 0x03c3, nil, DeviceKindGamepad},
		{"appearance light", 0, 0x0580, nil, DeviceKindLight},
		{"appearance wins over class and services", 0x0100, 0x0040, headsetService, DeviceKindPhone},
		{"class wins over services", 0x0100, 0, headsetService, DeviceKindComputer},
		{"headset service", 0, 0, headsetService, DeviceKindHeadset},
		{"audio service", 0, 0, audioService, DeviceKindAudio},
		{"network service", 0, 0, networkService, DeviceKindNetwork},
		{"unclassified service", 0, 0, []UUID{MustParseUUID("180d")}, DeviceKindUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := classifyDevice(tc.class, tc.appearance, tc.services); got != tc.want {
				t.Fatalf("classifyDevice(%#x, %#x, %v) = %v, want %v", tc.class, tc.appearance, tc.services, got, tc.want)
			}
		})
	}
}

func TestDeviceKindString(t *testing.T) {
	if got := DeviceKindUnknown.String(); got != "unknown" {
		t.Errorf("DeviceKindUnknown.String() = %q, want unknown", got)
	}
	if got := DeviceKindPhone.String(); got != "phone" {
		t.Errorf("DeviceKindPhone.String() = %q, want phone", got)
	}
	if got := DeviceKind(255).String(); got != "unknown" {
		t.Errorf("DeviceKind(255).String() = %q, want unknown", got)
	}
}
