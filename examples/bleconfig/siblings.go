package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type siblingSource uint8

const (
	siblingConnected siblingSource = 1 << iota
	siblingSaved
	siblingScanned
)

type siblingEntry struct {
	device  ble.Device
	sources siblingSource
}

func collectSiblingEntries(known []ble.Device, results []scanRow, connections []connRow) []siblingEntry {
	index := make(map[string]int, len(known)+len(results)+len(connections))
	entries := make([]siblingEntry, 0, len(known)+len(results)+len(connections))
	add := func(id ble.DeviceID) *siblingEntry {
		key := string(id)
		if i, ok := index[key]; ok {
			return &entries[i]
		}
		index[key] = len(entries)
		entries = append(entries, siblingEntry{device: ble.Device{DeviceID: id}})
		return &entries[len(entries)-1]
	}

	for _, d := range known {
		entry := add(d.DeviceID)
		if d.Name != "" {
			entry.device.Name = d.Name
		}
		entry.device.Transport = d.Transport
		if d.RSSI != 0 {
			entry.device.RSSI = d.RSSI
		}
		if d.Kind != ble.DeviceKindUnknown {
			entry.device.Kind = d.Kind
		}
		if d.KindIcon != nil {
			entry.device.KindIcon = d.KindIcon
		}
		if d.Connected {
			entry.sources |= siblingConnected
			entry.device.Connected = true
		}
		if d.Paired || d.Bonded || d.Trusted || !d.Connected {
			entry.sources |= siblingSaved
		}
		mergeSiblingMetadata(entry, d.ServiceUUIDs, d.ManufacturerData)
	}

	for _, r := range results {
		entry := add(r.device)
		if entry.sources == 0 {
			entry.device.Transport = r.transport
		}
		if entry.device.Name == "" {
			entry.device.Name = r.name
		}
		if entry.device.RSSI == 0 {
			entry.device.RSSI = r.rssi
		}
		if r.kind != ble.DeviceKindUnknown {
			entry.device.Kind = r.kind
		}
		if r.kindIcon != nil {
			entry.device.KindIcon = r.kindIcon
		}
		mergeSiblingMetadata(entry, r.serviceUUIDs, r.manufacturerData)
		entry.sources |= siblingScanned
	}

	for _, c := range connections {
		entry := add(c.device)
		if entry.sources == 0 {
			entry.device.Transport = c.transport
		}
		if entry.device.Name == "" {
			entry.device.Name = c.name
		}
		if entry.device.Kind == ble.DeviceKindUnknown && c.kind != ble.DeviceKindUnknown {
			entry.device.Kind = c.kind
		}
		if entry.device.KindIcon == nil && c.kindIcon != nil {
			entry.device.KindIcon = c.kindIcon
		}
		if c.state == ble.ConnectionConnected || c.state == ble.ConnectionConnecting {
			entry.sources |= siblingConnected
		}
		if c.state == ble.ConnectionConnected {
			entry.device.Connected = true
		}
	}

	for i := range entries {
		entries[i].device.KindIcon = kindOrDefaultIcon(entries[i].device.Kind, entries[i].device.KindIcon)
	}
	slices.SortStableFunc(entries, func(a, b siblingEntry) int {
		ar, br := siblingRank(a), siblingRank(b)
		if ar != br {
			return ar - br
		}
		an, bn := strings.ToLower(a.device.Name), strings.ToLower(b.device.Name)
		if an != bn {
			return strings.Compare(an, bn)
		}
		return strings.Compare(string(a.device.DeviceID), string(b.device.DeviceID))
	})
	return entries
}

func mergeSiblingMetadata(entry *siblingEntry, serviceUUIDs []ble.UUID, manufacturerData []ble.ManufacturerData) {
	for _, uuid := range serviceUUIDs {
		if !slices.Contains(entry.device.ServiceUUIDs, uuid) {
			entry.device.ServiceUUIDs = append(entry.device.ServiceUUIDs, uuid)
		}
	}
	for _, manufacturer := range manufacturerData {
		duplicate := false
		for _, existing := range entry.device.ManufacturerData {
			if existing.CompanyID == manufacturer.CompanyID && slices.Equal(existing.Data, manufacturer.Data) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			entry.device.ManufacturerData = append(entry.device.ManufacturerData, ble.ManufacturerData{
				CompanyID: manufacturer.CompanyID,
				Data:      slices.Clone(manufacturer.Data),
			})
		}
	}
}

func siblingRank(entry siblingEntry) int {
	switch {
	case entry.sources&siblingConnected != 0:
		return 0
	case entry.sources&siblingSaved != 0:
		return 1
	default:
		return 2
	}
}

func (a *app) siblingEntries() []siblingEntry {
	return collectSiblingEntries(a.known.Get(), a.results.Get(), a.connections.Get())
}

func (a *app) siblingFilterOptions() (ble.ScanOptions, error) {
	return buildFilterOptions(
		a.cx,
		a.siblingFilterName.Get(),
		a.siblingFilterServices.Get(),
		a.siblingFilterCompany.Get(),
		a.siblingFilterData.Get(),
		a.siblingFilterMask.Get(),
		a.siblingFilterKind.Get(),
	)
}

func (a *app) siblingFilterProblem() string {
	_, err := a.siblingFilterOptions()
	if err != nil {
		return err.Error()
	}
	return ""
}

func (a *app) setSiblingFilter(sig *core.Signal[string], value string) {
	sig.Set(value)
}

func (a *app) clearSiblingFilters() {
	a.siblingFilterName.Set("")
	a.siblingFilterServices.Set("")
	a.siblingFilterCompany.Set("")
	a.siblingFilterData.Set("")
	a.siblingFilterMask.Set("")
	a.siblingFilterKind.Set("")
}

func (a *app) siblingFiltersActive() bool {
	for _, sig := range []*core.Signal[string]{
		a.siblingFilterName,
		a.siblingFilterServices,
		a.siblingFilterCompany,
		a.siblingFilterData,
		a.siblingFilterMask,
		a.siblingFilterKind,
	} {
		if strings.TrimSpace(sig.Get()) != "" {
			return true
		}
	}
	return false
}

func siblingMatches(target ble.DeviceID, entries []siblingEntry, filter ble.ScanOptions) ([]siblingEntry, error) {
	var selected ble.Device
	found := false
	devices := make([]ble.Device, 0, len(entries))
	byID := make(map[string]siblingEntry, len(entries))
	for _, entry := range entries {
		if entry.device.DeviceID == target {
			selected = entry.device
			found = true
		}
		devices = append(devices, entry.device)
		byID[string(entry.device.DeviceID)] = entry
	}
	if !found {
		return nil, nil
	}
	_, matches, err := ble.FindSiblingDevices(selected, devices, filter)
	if err != nil {
		return nil, err
	}
	out := make([]siblingEntry, 0, len(matches))
	for _, device := range matches {
		if entry, ok := byID[string(device.DeviceID)]; ok {
			out = append(out, entry)
		}
	}
	return out, nil
}

func (a *app) selectedSiblingMatches() ([]siblingEntry, error) {
	target := a.siblingTarget.Get()
	if target == "" {
		return nil, nil
	}
	filter, err := a.siblingFilterOptions()
	if err != nil {
		return nil, err
	}
	return siblingMatches(ble.DeviceID(target), a.siblingEntries(), filter)
}

func (a *app) siblingSummaryText(cx *core.Scope) string {
	if a.siblingTarget.Get() == "" {
		return locales.SiblingSelectHint(cx)
	}
	matches, err := a.selectedSiblingMatches()
	if err != nil {
		return errorText(cx, err)
	}
	if len(matches) == 0 {
		if a.siblingFiltersActive() {
			return locales.SiblingNoFilteredMatches(cx)
		}
		return locales.SiblingNoMatches(cx)
	}
	return locales.SiblingSummary(cx, strconv.Itoa(len(matches)))
}

func siblingOptionLabel(cx *core.Scope, entry siblingEntry) string {
	return displayName(cx, entry.device.Name) + " · " + transportText(cx, entry.device.Transport)
}

func (a *app) siblingCard() core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	filterDefs := []struct {
		label, testID, placeholder string
		signal                     *core.Signal[string]
	}{
		{locales.FilterName(cx), "sibling-filter-name", locales.FilterNamePlaceholder(cx), a.siblingFilterName},
		{locales.FilterServices(cx), "sibling-filter-services", "180D, 180F", a.siblingFilterServices},
		{locales.FilterCompany(cx), "sibling-filter-company", "0x004C", a.siblingFilterCompany},
		{locales.FilterData(cx), "sibling-filter-data", "01 02", a.siblingFilterData},
		{locales.FilterMask(cx), "sibling-filter-mask", "FF FF", a.siblingFilterMask},
	}
	filterChildren := make([]core.Node, 0, len(filterDefs))
	for _, f := range filterDefs {
		sig := f.signal
		filterChildren = append(filterChildren, core.View{
			Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(140), MinWidth: core.Pt(120), Gap: 4},
			Children: []core.Node{
				bleText(f.label, 11.5, ui.Medium, colors.Muted),
				ui.Input{
					TestID:      f.testID,
					Placeholder: f.placeholder,
					Value:       sig.Get,
					OnChange:    func(value string) { a.setSiblingFilter(sig, value) },
				},
			},
		})
	}
	filterChildren = append(filterChildren, deviceKindFilter(cx, "sibling-filter-kind", a.siblingFilterKind.Get, func(value string) {
		a.setSiblingFilter(a.siblingFilterKind, value)
	}))
	filters := core.View{
		TestID: "sibling-filters",
		Style:  core.Style{Gap: 8},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				core.Text{Content: locales.Filters(cx), Style: core.Style{FlexGrow: 1, FontSize: 12, FontWeight: ui.Medium}, StyleFunc: bleColored(colors.Muted)},
				ui.Button{Text: locales.ClearFilters(cx), TestID: "sibling-filter-clear", Size: ui.SizeSmall, Variant: ui.ButtonSecondary, OnPress: a.clearSiblingFilters},
			}},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8}, Children: filterChildren},
			core.Show{
				When: func() bool { return a.siblingFilterProblem() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						TestID:    "sibling-filter-error",
						Content:   a.siblingFilterProblem(),
						Style:     core.Style{FontSize: 12, LineHeight: 16},
						StyleFunc: bleColored(ui.ColorsOf(cx).Danger),
					}
				},
			},
		},
	}
	return core.View{
		TestID: "sibling-card",
		Style:  ui.CardStyle.Merge(core.Style{Padding: core.All(16), Gap: 10}),
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
				Children: []core.Node{
					core.View{
						Style:     core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 9, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
						StyleFunc: bleFilled(ui.TintsOf(cx).Accent),
						Children:  []core.Node{bleIcon(lucide.Network, 18, colors.Accent)},
					},
					core.View{
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(160), Gap: 1},
						Children: []core.Node{
							core.Text{
								Content: locales.SiblingDevices(cx),
								Role:    core.RoleHeader,
								Style:   core.Style{FontSize: 15, LineHeight: 20, FontWeight: ui.Semibold, Color: colors.Text()},
							},
							core.Text{
								TestID:      "sibling-summary",
								ContentFunc: func() string { return a.siblingSummaryText(cx) },
								Style:       core.Style{FontSize: 12, LineHeight: 16},
								StyleFunc:   bleColored(colors.Muted),
							},
						},
					},
				},
			},
			ui.Select[string]{
				Label:             locales.SiblingSelectLabel(cx),
				TestID:            "sibling-select",
				Value:             a.siblingTarget.Get,
				OnChange:          a.siblingTarget.Set,
				Placeholder:       locales.SiblingSelectPlaceholder(cx),
				Searchable:        true,
				SearchPlaceholder: locales.SiblingSearchPlaceholder(cx),
				Empty:             locales.SiblingSearchEmpty(cx),
				OptionsFunc: func() []ui.Option[string] {
					entries := a.siblingEntries()
					options := make([]ui.Option[string], len(entries))
					for i, entry := range entries {
						id := string(entry.device.DeviceID)
						options[i] = ui.Option[string]{
							Value:  id,
							Label:  siblingOptionLabel(cx, entry),
							TestID: "sibling-option-" + testIDPart(id),
						}
					}
					return options
				},
				OnClear:  func() { a.siblingTarget.Set("") },
				Disabled: func() bool { return len(a.siblingEntries()) == 0 },
			},
			filters,
			core.Dynamic(func(cx *core.Scope) core.Node { return a.siblingResults(cx) }),
		},
	}
}

func (a *app) siblingResults(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	if a.siblingTarget.Get() == "" {
		return core.View{TestID: "sibling-empty"}
	}
	matches, err := a.selectedSiblingMatches()
	if err != nil {
		return core.Text{
			TestID:    "sibling-error",
			Content:   errorText(cx, err),
			Style:     core.Style{FontSize: 12, LineHeight: 16},
			StyleFunc: bleColored(colors.Danger),
		}
	}
	if len(matches) == 0 {
		if a.siblingFiltersActive() {
			return core.Text{
				TestID:    "sibling-no-filtered-matches",
				Content:   locales.SiblingNoFilteredMatches(cx),
				Style:     core.Style{FontSize: 12, LineHeight: 16},
				StyleFunc: bleColored(colors.Muted),
			}
		}
		return core.Text{
			TestID:    "sibling-no-matches",
			Content:   locales.SiblingNoMatches(cx),
			Style:     core.Style{FontSize: 12, LineHeight: 16},
			StyleFunc: bleColored(colors.Muted),
		}
	}
	rows := make([]core.Node, 0, len(matches))
	for _, match := range matches {
		rows = append(rows, siblingMatchRow(cx, match))
	}
	return core.View{
		Style: core.Style{Gap: 6},
		Children: []core.Node{
			core.Text{
				Content:   locales.SiblingMatches(cx),
				Style:     core.Style{FontSize: 11.5, FontWeight: ui.Medium},
				StyleFunc: bleColored(colors.Muted),
			},
			core.View{TestID: "sibling-results", Style: core.Style{Gap: 4}, Children: rows},
		},
	}
}

func siblingMatchRow(cx *core.Scope, entry siblingEntry) core.Node {
	colors := ui.ColorsOf(cx)
	id := string(entry.device.DeviceID)
	badges := []core.Node{
		ui.Badge{
			TextFunc: func() string { return transportText(cx, entry.device.Transport) },
			VariantFunc: func() ui.BadgeVariant {
				if entry.device.Transport == ble.TransportClassic {
					return ui.BadgeWarn
				}
				return ui.BadgeAccent
			},
		},
	}
	if entry.sources&siblingConnected != 0 {
		badges = append(badges, ui.Badge{Text: locales.Connected(cx), Variant: ui.BadgeSuccess})
	}
	if entry.sources&siblingSaved != 0 {
		badges = append(badges, ui.Badge{Text: locales.Saved(cx), Variant: ui.BadgeNeutral})
	}
	if entry.sources&siblingScanned != 0 {
		badges = append(badges, ui.Badge{Text: locales.Discovered(cx), Variant: ui.BadgeAccent})
	}
	icon := bleIcon(func() *core.SVG { return entry.device.KindIcon }, 15, colors.Muted)
	icon.TestID = "sibling-kind-" + testIDPart(id)
	icon.LabelFunc = func() string { return entry.device.Kind.String() }
	children := []core.Node{
		icon,
		core.Text{
			Content:   displayName(cx, entry.device.Name),
			MaxLines:  1,
			Style:     core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(120), FontSize: 13, FontWeight: ui.Medium},
			StyleFunc: bleColored(colors.Text),
		},
		bleText(shortDeviceID(entry.device.DeviceID), 11.5, ui.Regular, colors.Faint),
	}
	children = append(children, badges...)
	return core.View{
		TestID:   "sibling-match-" + testIDPart(id),
		Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(8, 10), CornerRadius: 8},
		Children: children,
	}
}
