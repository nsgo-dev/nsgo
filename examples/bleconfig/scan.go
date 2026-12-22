package main

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type scanMode uint8

const (
	scanBLE scanMode = iota
	scanClassic
	scanAll
)

func (m scanMode) title(cx *core.Scope) string {
	switch m {
	case scanClassic:
		return locales.TransportClassic(cx)
	case scanAll:
		return "BLE + " + locales.TransportClassic(cx)
	default:
		return "BLE"
	}
}

func (m scanMode) detail(cx *core.Scope) string {
	switch m {
	case scanClassic:
		return locales.ScanDetailClassic(cx)
	case scanAll:
		return locales.ScanDetailAll(cx)
	default:
		return locales.ScanDetailLE(cx)
	}
}

func (m scanMode) transport() ble.Transport {
	if m == scanClassic {
		return ble.TransportClassic
	}
	return ble.TransportLE
}

func buildFilterOptions(cx *core.Scope, nameText, servicesText, companyText, dataText, maskText, kindText string) (ble.ScanOptions, error) {
	var opts ble.ScanOptions
	if name := strings.TrimSpace(nameText); name != "" {
		q := strings.ToLower(name)
		opts.Name = func(s string) bool { return strings.Contains(strings.ToLower(s), q) }
	}
	if kindText = strings.TrimSpace(kindText); kindText != "" {
		if kind, ok := ble.ParseDeviceKind(kindText); ok {
			opts.Kinds = []ble.DeviceKind{kind}
		}
	}
	uuids, err := parseUUIDList(cx, servicesText)
	if err != nil {
		return opts, errors.New(locales.ErrServicesPrefix(cx, err.Error()))
	}
	opts.Services = uuids
	companyText = strings.TrimSpace(companyText)
	dataText = strings.TrimSpace(dataText)
	maskText = strings.TrimSpace(maskText)
	if companyText != "" || dataText != "" || maskText != "" {
		company, err := parseCompanyID(cx, companyText)
		if err != nil {
			return opts, err
		}
		data, err := parseHex(cx, dataText)
		if err != nil {
			return opts, errors.New(locales.ErrManufacturerDataPrefix(cx, err.Error()))
		}
		mask, err := parseHex(cx, maskText)
		if err != nil {
			return opts, errors.New(locales.ErrManufacturerMaskPrefix(cx, err.Error()))
		}
		if len(mask) > 0 && len(mask) != len(data) {
			return opts, errors.New(locales.FilterMaskLength(cx, strconv.Itoa(len(data))))
		}
		opts.ManufacturerData = []ble.ManufacturerFilter{{CompanyID: company, Data: data, Mask: mask}}
	}
	return opts, nil
}

func (a *app) buildScanOptions(mode scanMode) (ble.ScanOptions, error) {
	opts, err := buildFilterOptions(
		a.cx,
		a.filterName.Get(),
		a.filterServices.Get(),
		a.filterCompany.Get(),
		a.filterData.Get(),
		a.filterMask.Get(),
		a.filterKind.Get(),
	)
	if err != nil {
		return opts, err
	}
	if mode != scanAll {
		opts.Transport = mode.transport()
	}
	return opts, nil
}

func (a *app) filterProblem() string {
	_, err := a.buildScanOptions(a.scanMode.Get())
	if err == nil {
		return ""
	}
	return err.Error()
}

func (a *app) clearFilters() {
	a.filterName.Set("")
	a.filterServices.Set("")
	a.filterCompany.Set("")
	a.filterData.Set("")
	a.filterMask.Set("")
	a.filterKind.Set("")
}

func (a *app) scanCard() core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	scanning := a.scanActive.Get
	statusText := func() string { return a.scanStatusText(cx) }
	statusColor := func() core.Color {
		st := a.scanStatus.Get()
		if a.scanActive.Get() {
			return colors.Accent()
		}
		if st.kind == scanStatusError {
			return colors.Danger()
		}
		return colors.Muted()
	}
	blocked := func() bool {
		return !a.ready() || a.filterProblem() != ""
	}
	modeTabs := ui.Tabs[scanMode]{
		Equal:  true,
		Size:   ui.SizeSmall,
		Label:  locales.ScanType(cx),
		TestID: "scan-mode",
		Options: []ui.Option[scanMode]{
			{Value: scanBLE, Label: scanBLE.title(cx), TestID: "scan-mode-ble"},
			{Value: scanClassic, Label: scanClassic.title(cx), TestID: "scan-mode-classic"},
			{Value: scanAll, Label: scanAll.title(cx), TestID: "scan-mode-all"},
		},
		Value:    a.scanMode.Get,
		OnChange: a.selectScanMode,
	}
	filterDefs := []struct {
		label, testID, placeholder string
		signal                     *core.Signal[string]
	}{
		{locales.FilterName(cx), "filter-name", locales.FilterNamePlaceholder(cx), a.filterName},
		{locales.FilterServices(cx), "filter-services", "180D, 180F", a.filterServices},
		{locales.FilterCompany(cx), "filter-company", "0x004C", a.filterCompany},
		{locales.FilterData(cx), "filter-data", "01 02", a.filterData},
		{locales.FilterMask(cx), "filter-mask", "FF FF", a.filterMask},
	}
	filterChildren := make([]core.Node, 0, len(filterDefs))
	for _, f := range filterDefs {
		sig := f.signal
		filterChildren = append(filterChildren, core.View{
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(140), MinWidth: core.Pt(120), Gap: 4},
			Children: []core.Node{
				bleText(f.label, 11.5, ui.Medium, colors.Muted),
				ui.Input{TestID: f.testID, Placeholder: f.placeholder, Value: sig.Get, OnChange: sig.Set},
			},
		})
	}
	filterChildren = append(filterChildren, deviceKindFilter(cx, "filter-kind", a.filterKind.Get, a.filterKind.Set))
	filters := core.View{
		TestID: "filters",
		Style:  core.Style{Gap: 8},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				core.Text{Content: locales.ScanFilters(cx), Style: core.Style{FlexGrow: 1, FontSize: 12, FontWeight: ui.Medium}, StyleFunc: bleColored(colors.Muted)},
				ui.Button{Text: locales.ClearFilters(cx), TestID: "filter-clear", Size: ui.SizeSmall, Variant: ui.ButtonSecondary, OnPress: a.clearFilters},
			}},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8}, Children: filterChildren},
		},
	}
	return core.View{
		TestID: "scan-card",
		Style:  ui.CardStyle.Merge(core.Style{Padding: core.All(16), Gap: 12}),
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 10},
				Children: []core.Node{
					core.View{
						Style:     core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 9, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
						StyleFunc: bleFilled(ui.TintsOf(cx).Accent),
						Children:  []core.Node{bleIcon(lucide.Radar, 18, colors.Accent)},
					},
					core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(150), Gap: 1}, Children: []core.Node{
						core.Text{Content: locales.Scan(cx), Role: core.RoleHeader,
							Style: core.Style{FontSize: 15, LineHeight: 20, FontWeight: ui.Semibold, Color: colors.Text()}},
						core.Text{
							ContentFunc: func() string { return a.scanMode.Get().detail(cx) },
							Style:       core.Style{FontSize: 12, LineHeight: 16},
							StyleFunc:   bleColored(colors.Muted),
						},
					}},
					ui.Badge{
						TestID: "scan-badge",
						TextFunc: func() string {
							if a.scanActive.Get() {
								return locales.Scanning(cx)
							}
							switch a.scanStatus.Get().kind {
							case scanStatusError:
								return locales.Error(cx)
							case scanStatusStopped:
								return locales.Stopped(cx)
							default:
								return locales.Idle(cx)
							}
						},
						VariantFunc: func() ui.BadgeVariant {
							if a.scanActive.Get() {
								return ui.BadgeAccent
							}
							if a.scanStatus.Get().kind == scanStatusError {
								return ui.BadgeDanger
							}
							return ui.BadgeNeutral
						},
					},
				},
			},
			modeTabs,
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8},
				Children: []core.Node{
					ui.Button{
						Text: locales.Start(cx), Icon: lucide.Play, TestID: "scan", Variant: ui.ButtonPrimary, Size: ui.SizeSmall,
						Disabled: blocked,
						OnPress:  func() { a.startScan(a.scanMode.GetUntracked()) },
					},
					ui.Button{
						Text: locales.Stop(cx), Icon: lucide.Square, TestID: "stop", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
						Disabled: func() bool { return !a.scanActive.Get() },
						OnPress:  a.stopScan,
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
				Children: []core.Node{
					core.Show{
						When: scanning,
						Then: func(*core.Scope) core.Node {
							return ui.ProgressRing{Indeterminate: scanning, Size: 16, Label: locales.Scanning(cx), TestID: "scan-spinner"}
						},
					},
					core.Text{
						TestID:      "scan-status",
						ContentFunc: statusText,
						Style:       core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), FontSize: 12, LineHeight: 16},
						StyleFunc:   func() core.Style { return core.Style{Color: statusColor()} },
					},
				},
			},
			filters,
			core.View{
				TestID: "filter-error",
				Children: []core.Node{core.Show{
					When: func() bool { return a.filterProblem() != "" },
					Then: func(cx *core.Scope) core.Node {
						return core.Text{
							TestID:      "filter-error-text",
							ContentFunc: a.filterProblem,
							Style:       core.Style{FontSize: 12, LineHeight: 16},
							StyleFunc:   bleColored(ui.ColorsOf(cx).Danger),
						}
					},
				}},
			},
		},
	}
}

func (a *app) selectScanMode(mode scanMode) {
	if a.scanMode.GetUntracked() == mode {
		return
	}
	if a.activeScan != nil {
		a.activeScan.Stop()
	}
	a.scanMode.Set(mode)
	a.scanStatus.Set(scanStatus{kind: scanStatusIdle})
}

func (a *app) startScan(mode scanMode) {
	if !a.ready() {
		a.scanStatus.Set(scanStatus{kind: scanStatusError, errText: locales.ErrPoweredOff(a.cx)})
		return
	}
	opts, err := a.buildScanOptions(mode)
	if err != nil {
		a.scanStatus.Set(scanStatus{kind: scanStatusError, errText: err.Error()})
		return
	}
	a.scanSeq++
	attempt := a.scanSeq
	var ended bool
	onResult := func(res ble.ScanResult) { a.addResult(res) }
	onEnded := func(err error) {
		ended = true
		a.endScan(mode, attempt, err)
	}
	var scan *ble.Scan
	if mode == scanAll {
		scan, err = ble.StartScanAll(a.cx, opts, onResult, onEnded)
	} else {
		scan, err = ble.StartScan(a.cx, opts, onResult, onEnded)
	}
	if err != nil {
		a.scanStatus.Set(scanStatus{kind: scanStatusError, errText: errorText(a.cx, err)})
		a.toastError(locales.Scan(a.cx), err)
		return
	}
	if ended {
		return
	}
	a.activeID = attempt
	a.activeScan = scan
	a.scanActive.Set(true)
	a.scanStart = time.Now()
	a.scanElapsed.Set(0)
	a.scanStatus.Set(scanStatus{kind: scanStatusScanning})
	a.results.Set(nil)
	a.scheduleScanTick(attempt, time.Second)
}

func (a *app) scheduleScanTick(attempt int, delay time.Duration) {
	a.cx.AfterFunc(delay, func() {
		if a.activeID != attempt || !a.scanActive.GetUntracked() {
			return
		}
		a.scanElapsed.Set(int(time.Since(a.scanStart).Seconds()))
		a.scheduleScanTick(attempt, time.Second)
	})
}

func (a *app) endScan(mode scanMode, attempt int, err error) {
	var scan *ble.Scan
	if a.activeID == attempt {
		scan = a.activeScan
		a.activeID = 0
		a.activeScan = nil
		a.scanActive.Set(false)
		a.scanElapsed.Set(0)
	}
	if err == nil && scan != nil {
		err = scan.Err()
	}
	if err != nil {
		a.scanStatus.Set(scanStatus{kind: scanStatusError, errText: errorText(a.cx, err)})
		return
	}
	a.scanStatus.Set(scanStatus{kind: scanStatusStopped})
}

func (a *app) scanStatusText(cx *core.Scope) string {
	st := a.scanStatus.Get()
	if a.scanActive.Get() {
		return locales.ScanningStatus(cx, strconv.Itoa(a.scanElapsed.Get()), strconv.Itoa(len(a.results.Get())))
	}
	switch st.kind {
	case scanStatusScanning:
		return locales.Scanning(cx)
	case scanStatusStopped:
		return locales.Stopped(cx)
	case scanStatusError:
		if st.errText != "" {
			return st.errText
		}
		return locales.Error(cx)
	default:
		return locales.Idle(cx)
	}
}

func (a *app) clearScanError() {
	st := a.scanStatus.GetUntracked()
	if st.kind == scanStatusError {
		a.scanStatus.Set(scanStatus{kind: scanStatusStopped})
	}
}

func (a *app) stopScan() {
	if a.activeScan == nil {
		return
	}
	a.activeScan.Stop()
}

func (a *app) addResult(res ble.ScanResult) {
	now := time.Now()
	next := append([]scanRow(nil), a.results.GetUntracked()...)
	id := string(res.DeviceID)
	for i := range next {
		if string(next[i].device) != id {
			continue
		}
		if next[i].transport != res.Transport && res.Transport == ble.TransportClassic {
			next[i].transport = res.Transport
		}
		if res.Name != "" {
			next[i].name = res.Name
		}
		if res.RSSI != 0 {
			next[i].rssi = res.RSSI
		}
		if res.Kind != ble.DeviceKindUnknown {
			next[i].kind = res.Kind
		}
		if res.KindIcon != nil {
			next[i].kindIcon = res.KindIcon
		}
		if len(res.ServiceUUIDs) > 0 {
			next[i].serviceUUIDs = append([]ble.UUID(nil), res.ServiceUUIDs...)
		}
		if len(res.ManufacturerData) > 0 {
			next[i].manufacturerData = cloneManufacturer(res.ManufacturerData)
		}
		if res.ConnectableKnown {
			next[i].connectable = res.Connectable
			next[i].connectableKnown = true
		}
		next[i].lastSeen = now
		a.results.Set(next)
		return
	}
	next = append(next, scanRow{
		transport:        res.Transport,
		device:           res.DeviceID,
		name:             res.Name,
		rssi:             res.RSSI,
		serviceUUIDs:     append([]ble.UUID(nil), res.ServiceUUIDs...),
		manufacturerData: cloneManufacturer(res.ManufacturerData),
		kind:             res.Kind,
		kindIcon:         res.KindIcon,
		connectable:      res.Connectable,
		connectableKnown: res.ConnectableKnown,
		lastSeen:         now,
	})
	a.results.Set(next)
}

func cloneManufacturer(in []ble.ManufacturerData) []ble.ManufacturerData {
	if len(in) == 0 {
		return nil
	}
	out := make([]ble.ManufacturerData, len(in))
	for i, m := range in {
		out[i] = ble.ManufacturerData{CompanyID: m.CompanyID, Data: append([]byte(nil), m.Data...)}
	}
	return out
}
