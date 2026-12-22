package main

import (
	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

var deviceKinds = []ble.DeviceKind{
	ble.DeviceKindPhone,
	ble.DeviceKindComputer,
	ble.DeviceKindTablet,
	ble.DeviceKindWatch,
	ble.DeviceKindHeadphones,
	ble.DeviceKindHeadset,
	ble.DeviceKindSpeaker,
	ble.DeviceKindAudio,
	ble.DeviceKindKeyboard,
	ble.DeviceKindMouse,
	ble.DeviceKindGamepad,
	ble.DeviceKindRemote,
	ble.DeviceKindPrinter,
	ble.DeviceKindCamera,
	ble.DeviceKindDisplay,
	ble.DeviceKindWearable,
	ble.DeviceKindToy,
	ble.DeviceKindHealth,
	ble.DeviceKindNetwork,
	ble.DeviceKindUnknown,
}

func deviceKindFilter(cx *core.Scope, testID string, value func() string, onChange func(string)) core.Node {
	options := make([]ui.Option[string], 0, len(deviceKinds)+1)
	options = append(options, ui.Option[string]{
		Value:  "",
		Label:  locales.AnyKind(cx),
		TestID: testID + "-any",
	})
	for _, kind := range deviceKinds {
		options = append(options, ui.Option[string]{
			Value:  kind.String(),
			Label:  kind.String(),
			TestID: testID + "-" + kind.String(),
		})
	}
	return core.View{
		Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(140), MinWidth: core.Pt(120), Gap: 4},
		Children: []core.Node{
			bleText(locales.DeviceKind(cx), 11.5, ui.Medium, ui.ColorsOf(cx).Muted),
			ui.Select[string]{
				TestID:   testID,
				Label:    locales.DeviceKind(cx),
				Options:  options,
				Value:    value,
				OnChange: onChange,
				Style:    core.Style{Width: core.Pt(140)},
			},
		},
	}
}
