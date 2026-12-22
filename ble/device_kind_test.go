package ble

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/icons/lucide"
)

func TestDeviceKindFromClass(t *testing.T) {
	tests := []struct {
		name  string
		class uint32
		want  DeviceKind
	}{
		{"phone", 0x005a020c, DeviceKindPhone},
		{"computer", 0x0000010c, DeviceKindComputer},
		{"handheld pc", 0x00000110, DeviceKindHandheld},
		{"palm-size pda", 0x00000114, DeviceKindHandheld},
		{"wearable computer", 0x00000118, DeviceKindWearable},
		{"tablet", 0x0000011c, DeviceKindTablet},
		{"modem", 0x00000210, DeviceKindModem},
		{"network", 0x00000300, DeviceKindNetwork},
		{"headset", 0x00000404, DeviceKindHeadset},
		{"microphone", 0x00000410, DeviceKindMicrophone},
		{"speaker", 0x00000414, DeviceKindSpeaker},
		{"headphones", 0x00000418, DeviceKindHeadphones},
		{"portable audio", 0x0000041c, DeviceKindMediaPlayer},
		{"car audio", 0x00000420, DeviceKindAudio},
		{"set-top box", 0x00000424, DeviceKindMediaPlayer},
		{"hifi audio", 0x00000428, DeviceKindAudio},
		{"vcr", 0x0000042c, DeviceKindMediaPlayer},
		{"video camera", 0x00000430, DeviceKindCamera},
		{"camcorder", 0x00000434, DeviceKindCamera},
		{"video monitor", 0x00000438, DeviceKindDisplay},
		{"smart tv", 0x0028043c, DeviceKindDisplay},
		{"video conferencing", 0x00000440, DeviceKindCamera},
		{"gaming toy", 0x00000448, DeviceKindGamepad},
		{"hearing aid", 0x0000044c, DeviceKindHearingAid},
		{"glasses", 0x00000450, DeviceKindGlasses},
		{"joystick", 0x00000504, DeviceKindGamepad},
		{"gamepad", 0x00000508, DeviceKindGamepad},
		{"gamepad with service class", 0x00002508, DeviceKindGamepad},
		{"remote", 0x0000050c, DeviceKindRemote},
		{"sensing device", 0x00000510, DeviceKindSensor},
		{"digitizer tablet", 0x00000514, DeviceKindTablet},
		{"card reader", 0x00000518, DeviceKindCardReader},
		{"digital pen", 0x0000051c, DeviceKindPen},
		{"handheld scanner", 0x00000520, DeviceKindScanner},
		{"gestural input", 0x00000524, DeviceKindRemote},
		{"keyboard", 0x00000540, DeviceKindKeyboard},
		{"mouse", 0x00000580, DeviceKindMouse},
		{"tablet pointer", 0x00000594, DeviceKindTablet},
		{"keyboard pointer combo", 0x000005c0, DeviceKindKeyboard},
		{"imaging display", 0x00000610, DeviceKindDisplay},
		{"imaging camera", 0x00000620, DeviceKindCamera},
		{"imaging scanner", 0x00000640, DeviceKindScanner},
		{"imaging printer", 0x00000680, DeviceKindPrinter},
		{"watch", 0x00000704, DeviceKindWatch},
		{"wearable pager", 0x00000708, DeviceKindWearable},
		{"wearable jacket", 0x0000070c, DeviceKindWearable},
		{"wearable helmet", 0x00000710, DeviceKindWearable},
		{"wearable glasses", 0x00000714, DeviceKindGlasses},
		{"wearable pin", 0x00000718, DeviceKindWearable},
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
		{"handheld computer", 0x0084, DeviceKindHandheld},
		{"wearable computer", 0x0086, DeviceKindWearable},
		{"tablet computer", 0x0087, DeviceKindTablet},
		{"iot gateway", 0x008d, DeviceKindNetwork},
		{"watch", 0x00c0, DeviceKindWatch},
		{"clock", 0x0100, DeviceKindWatch},
		{"display", 0x0140, DeviceKindDisplay},
		{"remote", 0x0180, DeviceKindRemote},
		{"glasses", 0x01c0, DeviceKindGlasses},
		{"tag", 0x0200, DeviceKindTag},
		{"keyring", 0x0240, DeviceKindTag},
		{"media player", 0x0280, DeviceKindMediaPlayer},
		{"barcode scanner", 0x02c0, DeviceKindScanner},
		{"thermometer", 0x0300, DeviceKindHealth},
		{"heart rate", 0x0340, DeviceKindHealth},
		{"keyboard", 0x03c1, DeviceKindKeyboard},
		{"mouse", 0x03c2, DeviceKindMouse},
		{"joystick", 0x03c3, DeviceKindGamepad},
		{"gamepad", 0x03c4, DeviceKindGamepad},
		{"tablet", 0x03c5, DeviceKindTablet},
		{"card reader", 0x03c6, DeviceKindCardReader},
		{"digital pen", 0x03c7, DeviceKindPen},
		{"hid scanner", 0x03c8, DeviceKindScanner},
		{"touchpad", 0x03c9, DeviceKindMouse},
		{"presentation remote", 0x03ca, DeviceKindRemote},
		{"glucose meter", 0x0400, DeviceKindHealth},
		{"walking sensor", 0x0440, DeviceKindHealth},
		{"cycling sensor", 0x0480, DeviceKindHealth},
		{"control device", 0x04c0, DeviceKindRemote},
		{"network", 0x0500, DeviceKindNetwork},
		{"sensor", 0x0540, DeviceKindSensor},
		{"light fixtures", 0x0580, DeviceKindLight},
		{"fan", 0x05c0, DeviceKindFan},
		{"hvac", 0x0600, DeviceKindClimate},
		{"air conditioning", 0x0640, DeviceKindClimate},
		{"humidifier", 0x0680, DeviceKindClimate},
		{"heating", 0x06c0, DeviceKindClimate},
		{"access control", 0x0700, DeviceKindLock},
		{"motorized device", 0x0740, DeviceKindAppliance},
		{"power device", 0x0780, DeviceKindPower},
		{"light source", 0x07c0, DeviceKindLight},
		{"window covering", 0x0800, DeviceKindCovering},
		{"audio sink", 0x0840, DeviceKindSpeaker},
		{"microphone source", 0x0881, DeviceKindMicrophone},
		{"alarm source", 0x0882, DeviceKindAudio},
		{"vehicle", 0x08c0, DeviceKindVehicle},
		{"domestic appliance", 0x0900, DeviceKindAppliance},
		{"earbud", 0x0941, DeviceKindHeadphones},
		{"wearable headset", 0x0942, DeviceKindHeadset},
		{"wearable headphones", 0x0943, DeviceKindHeadphones},
		{"aircraft", 0x0980, DeviceKindVehicle},
		{"audio amplifier", 0x09c1, DeviceKindAudio},
		{"cd player", 0x09c6, DeviceKindMediaPlayer},
		{"av set-top box", 0x09ca, DeviceKindMediaPlayer},
		{"television", 0x0a01, DeviceKindDisplay},
		{"hearing aid", 0x0a40, DeviceKindHearingAid},
		{"gaming", 0x0a80, DeviceKindGamepad},
		{"signage", 0x0ac0, DeviceKindDisplay},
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

func TestDeviceKindNames(t *testing.T) {
	for i, info := range deviceKindNames {
		kind := DeviceKind(i)
		if info.name == "" || info.icon == nil {
			t.Errorf("DeviceKind(%d) table entry incomplete: %+v", i, info)
		}
		if got := kind.String(); got != info.name {
			t.Errorf("DeviceKind(%d).String() = %q, want %q", i, got, info.name)
		}
		if got, ok := ParseDeviceKind(info.name); !ok || got != kind {
			t.Errorf("ParseDeviceKind(%q) = (%v, %v), want (%v, true)", info.name, got, ok, kind)
		}
		if got, ok := ParseDeviceKind(" " + strings.ToUpper(info.name) + " "); !ok || got != kind {
			t.Errorf("ParseDeviceKind(%q) = (%v, %v), want (%v, true)", info.name, got, ok, kind)
		}
		if kind.Icon() != info.icon() {
			t.Errorf("DeviceKind(%d).Icon() does not match table icon", i)
		}
	}
	if DeviceKindPhone.Icon() != lucide.Smartphone() {
		t.Fatal("phone icon does not match lucide.Smartphone")
	}
	if DeviceKindGamepad.Icon() != lucide.Gamepad2() {
		t.Fatal("gamepad icon does not match lucide.Gamepad2")
	}
	if DeviceKindUnknown.Icon() != lucide.Bluetooth() {
		t.Fatal("unknown icon does not match lucide.Bluetooth")
	}
	if _, ok := ParseDeviceKind("not-a-kind"); ok {
		t.Fatal("ParseDeviceKind accepted an invalid kind")
	}
	if got := DeviceKind(255).String(); got != "unknown" {
		t.Fatalf("DeviceKind(255).String() = %q, want unknown", got)
	}
}
