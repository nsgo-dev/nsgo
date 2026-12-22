package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

var deviceKinds = []ble.DeviceKind{
	ble.DeviceKindPhone,
	ble.DeviceKindComputer,
	ble.DeviceKindHandheld,
	ble.DeviceKindTablet,
	ble.DeviceKindModem,
	ble.DeviceKindWatch,
	ble.DeviceKindHeadphones,
	ble.DeviceKindHeadset,
	ble.DeviceKindSpeaker,
	ble.DeviceKindMicrophone,
	ble.DeviceKindAudio,
	ble.DeviceKindMediaPlayer,
	ble.DeviceKindKeyboard,
	ble.DeviceKindMouse,
	ble.DeviceKindGamepad,
	ble.DeviceKindRemote,
	ble.DeviceKindPen,
	ble.DeviceKindCardReader,
	ble.DeviceKindScanner,
	ble.DeviceKindPrinter,
	ble.DeviceKindCamera,
	ble.DeviceKindDisplay,
	ble.DeviceKindGlasses,
	ble.DeviceKindWearable,
	ble.DeviceKindTag,
	ble.DeviceKindToy,
	ble.DeviceKindHealth,
	ble.DeviceKindSensor,
	ble.DeviceKindLight,
	ble.DeviceKindFan,
	ble.DeviceKindClimate,
	ble.DeviceKindLock,
	ble.DeviceKindPower,
	ble.DeviceKindAppliance,
	ble.DeviceKindCovering,
	ble.DeviceKindVehicle,
	ble.DeviceKindHearingAid,
	ble.DeviceKindNetwork,
	ble.DeviceKindUnknown,
}

func kindOrDefaultIcon(kind ble.DeviceKind, icon *core.SVG) *core.SVG {
	if icon != nil {
		return icon
	}
	return kind.Icon()
}

func deviceKindLabel(kind ble.DeviceKind) string {
	name := kind.String()
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func (a *app) deviceKindTable() core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	rows := make([]core.Node, 0, len(deviceKinds))
	for _, kind := range deviceKinds {
		rows = append(rows, core.View{
			TestID: "kind-table-row-" + kind.String(),
			Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(7, 9), CornerRadius: 7, FlexGrow: 1, FlexBasis: core.Pt(150), MinWidth: core.Pt(140)},
			Children: []core.Node{
				core.Icon{
					TestID:    "kind-table-icon-" + kind.String(),
					Style:     core.Style{Width: core.Pt(17), Height: core.Pt(17)},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Accent()} },
					SVG:       kind.Icon(),
					Label:     kind.String(),
				},
				core.Text{
					Content:   kind.String(),
					Class:     "capitalize",
					Style:     core.Style{FontSize: 12.5, LineHeight: 17, FlexShrink: core.Shrink(1)},
					StyleFunc: bleColored(colors.Text),
				},
			},
		})
	}
	return core.View{
		TestID: "device-kinds-card",
		Style:  ui.CardStyle.Merge(core.Style{Padding: core.All(16), Gap: 10}),
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
				Children: []core.Node{
					core.View{
						Style:     core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 9, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
						StyleFunc: bleFilled(ui.TintsOf(cx).Accent),
						Children:  []core.Node{bleIcon(lucide.Table2, 18, colors.Accent)},
					},
					core.Text{
						Content: locales.DeviceKinds(cx),
						Role:    core.RoleHeader,
						Style:   core.Style{FontSize: 15, LineHeight: 20, FontWeight: ui.Semibold, Color: colors.Text()},
					},
				},
			},
			core.View{
				TestID:   "kind-table",
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 4},
				Children: rows,
			},
		},
	}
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
			Value:   kind.String(),
			Label:   deviceKindLabel(kind),
			TestID:  testID + "-" + kind.String(),
			Leading: bleIcon(func() *core.SVG { return kind.Icon() }, 15, ui.ColorsOf(cx).Muted),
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
