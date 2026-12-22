// Command bleconfig is a single-screen Bluetooth workbench. It turns the
// adapter on or off, scans BLE, Classic or both with filters, lists discovered
// and remembered devices, connects or saves them, inspects GATT services and
// characteristics in an adaptive dialog, and advertises or runs a local GATT
// server.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func main() {
	nsgo.Run(Root, nsgo.WindowSize(820, 900))
}

// Root renders the Bluetooth workbench on one adaptive screen.
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto, System: ui.SystemAuto})
	a := newApp(cx)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		// Rebuild the screen when the shown language changes so every label,
		// including static text nodes, follows the selector.
		_ = i18n.Language(cx)
		return a.view(cx)
	})
}

func (a *app) view(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.Group{
		core.View{
			TestID: "bleconfig",
			Style:  core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: colors.Background()},
			Children: []core.Node{
				core.Scroll{
					TestID: "scroller",
					Style:  core.Style{FlexGrow: 1},
					Children: []core.Node{
						core.View{
							Style: core.Style{
								Width: core.Pct(100), MaxWidth: core.Pt(1180), AlignSelf: core.AlignCenter,
								Padding: core.All(20), Gap: 16,
								PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
							},
							Children: []core.Node{
								a.header(),
								core.View{
									TestID: "columns",
									Style:  core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignStart, Gap: 16},
									Children: []core.Node{
										core.View{TestID: "left-column", Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(320), MinWidth: core.Pt(0), Gap: 16}, Children: []core.Node{
											a.scanCard(),
											a.knownDevicesCard(),
											a.scanResultsCard(),
											a.siblingCard(),
										}},
										core.View{TestID: "right-column", Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(320), MinWidth: core.Pt(0), Gap: 16}, Children: []core.Node{
											a.advertisingCard(),
											a.serverCard(),
											a.deviceKindTable(),
										}},
									},
								},
							},
						},
					},
				},
			},
		},
		a.gatt.dialog(),
		ui.Toasts{Toaster: a.toaster, Placement: ui.ToastBottomEnd, TestID: "toasts"},
	}
}

func (a *app) header() core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	power := ui.Switch{
		TestID: "power",
		Label:  locales.Bluetooth(cx),
		Checked: func() bool {
			return ble.State(cx) == ble.AdapterPoweredOn
		},
		Disabled: func() bool {
			if !a.supported || a.powerBusy.Get() {
				return true
			}
			st := ble.State(cx)
			return st == ble.AdapterUnsupported || st == ble.AdapterUnauthorized
		},
		OnChange: a.setPower,
	}
	return core.View{
		TestID: "header",
		Style:  ui.CardStyle.Merge(core.Style{Padding: core.All(18), Gap: 10}),
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 12},
				Children: []core.Node{
					core.View{
						Style:     core.Style{Width: core.Pt(42), Height: core.Pt(42), CornerRadius: 11, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
						StyleFunc: bleFilled(ui.TintsOf(cx).Accent),
						Children:  []core.Node{bleIcon(lucide.Bluetooth, 23, colors.Accent)},
					},
					core.View{
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(170), Gap: 2},
						Children: []core.Node{
							core.Text{Content: locales.Bluetooth(cx), Role: core.RoleHeader,
								Style: core.Style{FontSize: 20, LineHeight: 26, FontWeight: ui.Semibold, Color: colors.Text()}},
							core.Text{
								TestID:      "adapter-state",
								ContentFunc: func() string { return adapterStateText(cx, ble.State(cx)) },
								Style:       core.Style{FontSize: 12.5, LineHeight: 17},
								StyleFunc:   bleColored(colors.Muted),
							},
						},
					},
					core.View{
						Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignEnd, Gap: 10, FlexShrink: core.NoShrink},
						Children: []core.Node{
							a.languageField(),
							core.Show{
								When: a.powerBusy.Get,
								Then: func(*core.Scope) core.Node {
									return ui.ProgressRing{Indeterminate: a.powerBusy.Get, Size: 18, Label: locales.ChangingBluetooth(cx), TestID: "power-spinner"}
								},
							},
							power,
						},
					},
				},
			},
			core.Show{
				When: func() bool { return a.powerErr.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return bleTextf(a.powerErr.Get, 12, ui.Regular, ui.ColorsOf(cx).Danger)
				},
			},
			core.Show{
				When: func() bool { return !a.supported },
				Then: func(cx *core.Scope) core.Node {
					return bleText(locales.NoBackend(cx), 12.5, ui.Regular, ui.ColorsOf(cx).Muted)
				},
			},
			core.Show{
				When: func() bool {
					st := a.perm.Get()
					return !st.Allowed() && st != core.PermissionUnavailable
				},
				Then: a.permissionRow,
			},
		},
	}
}

func (a *app) permissionRow(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	st := a.perm.Get()
	label := locales.PermissionLabel(cx, st.String())
	action := locales.PermissionAllow(cx)
	press := a.requestPermission
	if st == core.PermissionDenied {
		action = locales.PermissionOpenSettings(cx)
		press = a.openPermissionSettings
	}
	return core.View{
		TestID: "permission-row",
		Style:  core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8},
		Children: []core.Node{
			bleIcon(lucide.ShieldAlert, 15, colors.Warn),
			core.Text{ContentFunc: func() string { return label }, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(160), FontSize: 12.5, LineHeight: 17},
				StyleFunc: bleColored(colors.Muted)},
			ui.Button{Text: action, Size: ui.SizeSmall, Variant: ui.ButtonSecondary, TestID: "permission-action", OnPress: press},
		},
	}
}
