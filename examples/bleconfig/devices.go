package main

import (
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func (a *app) knownDevicesCard() core.Node {
	return a.deviceListCard(
		"known-devices-section", "known-devices", "known-",
		locales.KnownDevices(a.cx),
		lucide.BluetoothConnected, locales.KnownSummary, true, a.knownDeviceRows,
		locales.KnownDevicesEmpty(a.cx),
	)
}

func (a *app) scanResultsCard() core.Node {
	return a.deviceListCard(
		"results-section", "scan-results", "result-",
		locales.ScanResults(a.cx),
		lucide.BluetoothSearching, locales.ScanResultsSummary, false, a.scanDeviceRows,
		locales.ScanResultsEmpty(a.cx),
	)
}

func (a *app) deviceListCard(sectionID, listID, prefix, title string, icon func() *core.SVG, summary func(*core.Scope, string, string) string, refresh bool, rowsFn func() []deviceRow, emptyText string) core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	rows := core.Each(
		func() []deviceRow { return rowsFn() },
		func(r deviceRow) string { return r.key },
		func(cx *core.Scope, item func() deviceRow, _ func() int) core.Node {
			key := item().key
			part := testIDPart(key)
			return core.View{
				TestID: prefix + "device-" + part,
				Style:  core.Style{Gap: 0},
				Children: []core.Node{
					a.deviceMainRow(item, key, prefix, part),
					core.Show{
						When: func() bool { return a.expandedKey.Get() == key },
						Then: func(cx *core.Scope) core.Node {
							return core.Dynamic(func(cx *core.Scope) core.Node {
								return a.deviceDetails(cx, item, prefix)
							})
						},
					},
				},
			}
		},
	)
	content := core.Show{
		When: func() bool { return len(rowsFn()) > 0 },
		Then: func(*core.Scope) core.Node { return rows },
		Else: func(cx *core.Scope) core.Node {
			msg := emptyText
			if !a.supported {
				msg = locales.BluetoothUnavailable(cx)
			}
			return core.View{
				Style: core.Style{Padding: core.All(14)},
				Children: []core.Node{
					bleText(msg, 13, ui.Regular, ui.ColorsOf(cx).Muted),
				},
			}
		},
	}
	header := []core.Node{
		core.View{
			Style:     core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 9, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			StyleFunc: bleFilled(ui.TintsOf(cx).Accent),
			Children:  []core.Node{bleIcon(icon, 18, colors.Accent)},
		},
		core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(160), Gap: 1}, Children: []core.Node{
			core.Text{Content: title, Role: core.RoleHeader,
				Style: core.Style{FontSize: 15, LineHeight: 20, FontWeight: ui.Semibold, Color: colors.Text()}},
			core.Text{
				TestID: prefix + "summary",
				ContentFunc: func() string {
					rows := rowsFn()
					connected := 0
					for _, r := range rows {
						if a.stateFor(r).connected {
							connected++
						}
					}
					return summary(cx, strconv.Itoa(len(rows)), strconv.Itoa(connected))
				},
				Style:     core.Style{FontSize: 12, LineHeight: 16},
				StyleFunc: bleColored(colors.Muted),
			},
		}},
	}
	if refresh {
		header = append(header, ui.IconButton{
			Icon: lucide.RefreshCw, Label: locales.RefreshKnown(cx), TestID: "refresh-devices",
			Disabled: func() bool { return !a.supported },
			OnPress:  a.refreshDevices,
		})
	}
	return core.View{
		TestID: sectionID,
		Style:  ui.CardStyle.Merge(core.Style{Padding: core.All(16), Gap: 12}),
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 10}, Children: header},
			ui.FormSection{TestID: listID, Children: []core.Node{content}},
		},
	}
}

func (a *app) deviceMenuChildren(item func() deviceRow, key, prefix, part string) []core.Node {
	cx := a.cx
	children := []core.Node{}
	if prefix == "known-" {
		children = append(children, ui.MenuItem{
			Text: locales.Forget(cx), Icon: lucide.Trash, Variant: ui.MenuItemDanger, TestID: prefix + "forget-" + part,
			Disabled: func() bool { return !a.ready() },
			OnSelect: func() { a.forgetDevice(item()) },
		})
	} else {
		children = append(children,
			ui.MenuItem{
				Text: locales.Disconnect(cx), Icon: lucide.Unlink, TestID: prefix + "menu-disconnect-" + part,
				Disabled: func() bool {
					st := a.stateFor(item())
					return !st.connected || !a.ready()
				},
				OnSelect: func() { a.disconnectDevice(item()) },
			},
			ui.MenuItem{
				Text: locales.CancelConnection(cx), Icon: lucide.X, TestID: prefix + "menu-cancel-" + part,
				Disabled: func() bool { return !a.stateFor(item()).connecting },
				OnSelect: func() { a.cancelConnection(key) },
			},
		)
	}
	children = append(children,
		ui.MenuItem{
			Text: locales.OpenGattInspector(cx), Icon: lucide.Search, TestID: prefix + "menu-gatt-" + part,
			Disabled: func() bool {
				r := item()
				st := a.stateFor(r)
				return r.transport != ble.TransportLE || !st.connected || st.conn == nil
			},
			OnSelect: func() { a.openGATTFor(item()) },
		},
		ui.MenuItem{
			Text: locales.CopyID(cx), Icon: lucide.Copy, TestID: prefix + "copy-" + part,
			OnSelect: func() { a.copyID(item()) },
		},
	)
	return children
}

func (a *app) deviceMainRow(item func() deviceRow, key, prefix, part string) core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	statusText := func() string {
		r := item()
		st := a.stateFor(r)
		return connectionStateText(cx, st.state(), st.err, r.system, r.paired, r.bonded, r.trusted)
	}
	statusColor := func() core.Color {
		st := a.stateFor(item())
		switch {
		case st.connected:
			return colors.Up()
		case st.connecting:
			return colors.Accent()
		case st.err != nil:
			return colors.Danger()
		default:
			return colors.Muted()
		}
	}
	connectButton := ui.Button{
		TestID:  prefix + "connect-" + part,
		Size:    ui.SizeSmall,
		Variant: ui.ButtonSecondary,
		TextFunc: func() string {
			st := a.stateFor(item())
			if st.connecting || !st.connected {
				return locales.Connect(cx)
			}
			return locales.Disconnect(cx)
		},
		Busy: func() bool { return a.stateFor(item()).connecting },
		Disabled: func() bool {
			st := a.stateFor(item())
			if st.connecting {
				return true
			}
			return !st.connected && !a.ready()
		},
		OnPress: func() { a.connectOrDisconnect(item()) },
	}
	menu := ui.Menu{
		TestID: prefix + "menu-" + part,
		Open:   func() bool { return a.menuOpenKey.Get() == key },
		OnOpenChange: func(open bool, _ base.Reason) {
			if open {
				a.menuOpenKey.Set(key)
				return
			}
			if a.menuOpenKey.GetUntracked() == key {
				a.menuOpenKey.Set("")
			}
		},
		Trigger:  ui.Button{Icon: lucide.Ellipsis, Label: locales.MoreActions(cx), Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: prefix + "menu-button-" + part},
		Children: a.deviceMenuChildren(item, key, prefix, part),
	}
	actions := []core.Node{connectButton}
	actions = append(actions, core.Show{
		When: func() bool {
			r := item()
			st := a.stateFor(r)
			return r.transport == ble.TransportLE && st.connected
		},
		Then: func(*core.Scope) core.Node {
			return ui.Button{
				Text: "GATT", TestID: prefix + "gatt-" + part, Size: ui.SizeSmall, Variant: ui.ButtonTinted,
				OnPress: func() { a.openGATTFor(item()) },
			}
		},
	})
	actions = append(actions,
		ui.IconButton{
			Icon: lucide.ChevronDown, Label: locales.Details(cx), TestID: prefix + "details-" + part,
			Selected: func() bool { return a.expandedKey.Get() == key },
			OnPress:  func() { a.toggleDetails(key) },
		},
		menu,
	)
	return core.View{
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(10, 12), MinHeight: core.Pt(58)},
		Children: []core.Node{
			core.View{
				Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(190), MinWidth: core.Pt(0), Gap: 4},
				Children: []core.Node{
					core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
						core.Icon{
							TestID: prefix + "kind-" + part,
							Style:  core.Style{Width: core.Pt(15), Height: core.Pt(15)},
							StyleFunc: func() core.Style {
								return core.Style{Color: colors.Muted()}
							},
							SVGFunc:   func() *core.SVG { return kindOrDefaultIcon(item().kind, item().kindIcon) },
							LabelFunc: func() string { return item().kind.String() },
						},
						core.Text{
							ContentFunc: func() string { return displayName(cx, item().name) },
							MaxLines:    1,
							Style:       core.Style{FlexShrink: core.Shrink(1), FontSize: 13.5, FontWeight: ui.Medium},
							StyleFunc:   bleColored(colors.Text),
						},
						ui.Badge{TextFunc: func() string { return transportText(cx, item().transport) }, VariantFunc: func() ui.BadgeVariant {
							if item().transport == ble.TransportClassic {
								return ui.BadgeWarn
							}
							return ui.BadgeAccent
						}},
					}},
					core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
						core.Text{
							TestID:      prefix + "state-" + part,
							ContentFunc: statusText,
							Style:       core.Style{FontSize: 11.5, LineHeight: 15},
							StyleFunc:   func() core.Style { return core.Style{Color: statusColor()} },
						},
						signalBars(cx, func() int { return signalLevel(item().rssi) }),
						bleTextf(func() string { return rssiText(cx, item().rssi) }, 11.5, ui.Regular, colors.Muted),
						bleTextf(func() string { return shortDeviceID(item().device) }, 11.5, ui.Regular, colors.Faint),
						core.Show{When: func() bool { return item().paired }, Then: func(*core.Scope) core.Node {
							return ui.Badge{Text: locales.Paired(cx), Variant: ui.BadgeSuccess}
						}},
						core.Show{When: func() bool { return item().bonded && !item().paired }, Then: func(*core.Scope) core.Node {
							return ui.Badge{Text: locales.Bonded(cx), Variant: ui.BadgeSuccess}
						}},
						core.Show{When: func() bool { return item().trusted && !item().paired && !item().bonded }, Then: func(*core.Scope) core.Node {
							return ui.Badge{Text: locales.Trusted(cx), Variant: ui.BadgeNeutral}
						}},
					}},
					core.Show{When: func() bool { return a.stateFor(item()).err != nil }, Then: func(cx *core.Scope) core.Node {
						return core.Text{
							ContentFunc: func() string {
								if err := a.stateFor(item()).err; err != nil {
									return errorText(cx, err)
								}
								return ""
							},
							Style:     core.Style{FontSize: 11.5, LineHeight: 15},
							StyleFunc: bleColored(ui.ColorsOf(cx).Danger),
						}
					}},
				},
			},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.NoShrink}, Children: actions},
		},
	}
}

func signalBars(cx *core.Scope, level func() int) core.Node {
	colors := ui.ColorsOf(cx)
	heights := []core.Points{4, 7, 10, 13}
	children := make([]core.Node, len(heights))
	for i, h := range heights {
		idx, height := i, h
		children[idx] = core.View{
			Style: core.Style{Width: core.Pt(3), Height: core.Pt(height), CornerRadius: 1.5},
			StyleFunc: func() core.Style {
				if level() > idx {
					return core.Style{Background: colors.Accent()}
				}
				return core.Style{Background: ui.Alpha(colors.Text(), 0.18)}
			},
		}
	}
	return core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignEnd, Gap: 2, Height: core.Pt(14)},
		Children: children,
	}
}

func (a *app) deviceDetails(cx *core.Scope, item func() deviceRow, prefix string) core.Node {
	r := item()
	st := a.stateFor(r)
	colors := ui.ColorsOf(cx)
	connectable := locales.Unknown(cx)
	if r.connectableKnown {
		if r.connectable {
			connectable = locales.Yes(cx)
		} else {
			connectable = locales.No(cx)
		}
	}
	flags := []string{}
	if r.discovered {
		flags = append(flags, locales.Discovered(cx))
	}
	if r.system {
		flags = append(flags, locales.System(cx))
	}
	if r.paired {
		flags = append(flags, locales.Paired(cx))
	}
	if r.bonded {
		flags = append(flags, locales.Bonded(cx))
	}
	if r.trusted {
		flags = append(flags, locales.Trusted(cx))
	}
	if len(flags) == 0 {
		flags = []string{"—"}
	}
	cells := []core.Node{
		infoCell(cx, "ID", string(r.device)),
		infoCell(cx, locales.Transport(cx), transportText(cx, r.transport)),
		infoCellClass(cx, locales.DeviceKind(cx), r.kind.String(), "capitalize"),
		infoCell(cx, "RSSI", rssiText(cx, r.rssi)),
		infoCell(cx, locales.Connectable(cx), connectable),
		infoCell(cx, locales.State(cx), strings.Join(flags, ", ")),
		infoCell(cx, locales.LastSeen(cx), formatClock(r.lastSeen)),
	}
	if len(r.serviceUUIDs) > 0 {
		cells = append(cells, infoCell(cx, locales.Services(cx), formatUUIDs(r.serviceUUIDs)))
	}
	if len(r.manufacturerData) > 0 {
		cells = append(cells, infoCell(cx, locales.Manufacturer(cx), formatManufacturer(r.manufacturerData)))
	}
	children := []core.Node{
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 10}, Children: cells},
	}
	if st.err != nil {
		children = append(children, bleText(errorText(cx, st.err), 12, ui.Regular, colors.Danger))
	} else if st.conn != nil {
		if err := st.conn.Err(); err != nil {
			children = append(children, bleText(errorText(cx, err), 12, ui.Regular, colors.Danger))
		}
	}
	if r.transport == ble.TransportClassic {
		children = append(children, bleText(locales.ClassicNoGatt(cx), 12, ui.Regular, colors.Muted))
	} else if st.connected && st.conn == nil {
		children = append(children, bleText(locales.ConnectForGatt(cx), 12, ui.Regular, colors.Muted))
	}
	return core.View{
		TestID:   prefix + "details-body-" + testIDPart(r.key),
		Style:    core.Style{Padding: core.Edges{Top: 0, Right: 12, Bottom: 12, Left: 12}, Gap: 8},
		Children: children,
	}
}

func infoCell(cx *core.Scope, label, value string) core.Node {
	return infoCellClass(cx, label, value, "")
}

func infoCellClass(cx *core.Scope, label, value, class string) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{MinWidth: core.Pt(0), FlexGrow: 1, FlexShrink: core.Shrink(1), FlexBasis: core.Pt(140), Gap: 1, Overflow: core.Hidden},
		Children: []core.Node{
			bleText(label, 10.5, ui.Medium, colors.Faint),
			core.Text{
				Content:       value,
				Class:         class,
				MaxLines:      1,
				EllipsizeMode: core.EllipsizeTail,
				Style:         core.Style{FontSize: 12, LineHeight: 16, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				StyleFunc:     bleColored(colors.Text),
			},
		},
	}
}
