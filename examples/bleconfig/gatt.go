package main

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type gattValue struct {
	charIndex int
	data      []byte
	at        time.Time
}

type gattNote struct {
	uuid ble.UUID
	data []byte
	at   time.Time
}

type gattPanel struct {
	cx  *core.Scope
	app *app

	open         *core.Signal[bool]
	key          *core.Signal[string]
	name         *core.Signal[string]
	services     *core.Signal[[]ble.Service]
	chars        *core.Signal[[]ble.Characteristic]
	serviceIndex *core.Signal[int]
	charIndex    *core.Signal[int]
	busy         *core.Signal[string]
	err          *core.Signal[string]
	notice       *core.Signal[string]
	read         *core.Signal[gattValue]
	writeInput   *core.Signal[string]
	writeHex     *core.Signal[bool]
	writeType    *core.Signal[ble.WriteType]
	notes        *core.Signal[[]gattNote]
	subKeys      *core.Signal[[]string]
	maxWrite     *core.Signal[int]

	conn *ble.Connection
	subs map[string]*ble.Subscription
	seq  int
}

func newGattPanel(cx *core.Scope, a *app) *gattPanel {
	g := &gattPanel{
		cx:           cx,
		app:          a,
		open:         core.NewSignal(cx, false),
		key:          core.NewSignal(cx, ""),
		name:         core.NewSignal(cx, ""),
		services:     core.NewSignalFunc(cx, []ble.Service(nil), nil),
		chars:        core.NewSignalFunc(cx, []ble.Characteristic(nil), nil),
		serviceIndex: core.NewSignal(cx, 0),
		charIndex:    core.NewSignal(cx, 0),
		busy:         core.NewSignal(cx, ""),
		err:          core.NewSignal(cx, ""),
		notice:       core.NewSignal(cx, ""),
		read:         core.NewSignalFunc(cx, gattValue{}, nil),
		writeInput:   core.NewSignal(cx, ""),
		writeHex:     core.NewSignal(cx, true),
		writeType:    core.NewSignal(cx, ble.WriteWithResponse),
		notes:        core.NewSignalFunc(cx, []gattNote(nil), nil),
		subKeys:      core.NewSignalFunc(cx, []string(nil), nil),
		maxWrite:     core.NewSignal(cx, 0),
		subs:         map[string]*ble.Subscription{},
	}
	return g
}

func (g *gattPanel) connected() bool {
	return g.conn != nil && g.conn.State() == ble.ConnectionConnected
}

func (g *gattPanel) openFor(key, name string) bool {
	c, ok := g.app.connFor(key)
	if !ok || c.transport != ble.TransportLE || c.conn == nil || c.state != ble.ConnectionConnected {
		return false
	}
	g.closeSubs()
	g.seq++
	g.conn = c.conn
	g.key.Set(key)
	g.name.Set(name)
	g.services.Set(nil)
	g.chars.Set(nil)
	g.serviceIndex.Set(0)
	g.charIndex.Set(0)
	g.busy.Set("")
	g.err.Set("")
	g.notice.Set("")
	g.read.Set(gattValue{})
	g.writeInput.Set("")
	g.writeHex.Set(true)
	g.writeType.Set(ble.WriteWithResponse)
	g.notes.Set(nil)
	g.subKeys.Set(nil)
	g.maxWrite.Set(c.conn.MaxWriteLength())
	g.open.Set(true)
	g.discoverServices()
	return true
}

func (g *gattPanel) close() {
	g.seq++
	g.closeSubs()
	g.open.Set(false)
	g.conn = nil
	g.key.Set("")
	g.name.Set("")
	g.services.Set(nil)
	g.chars.Set(nil)
	g.busy.Set("")
	g.err.Set("")
	g.notice.Set("")
	g.read.Set(gattValue{})
	g.notes.Set(nil)
}

func (g *gattPanel) closeSubs() {
	for key, sub := range g.subs {
		if sub != nil {
			sub.Close()
		}
		delete(g.subs, key)
	}
	g.subKeys.Set(nil)
}

func (g *gattPanel) updateSubKeys() {
	keys := make([]string, 0, len(g.subs))
	for key := range g.subs {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	g.subKeys.Set(keys)
}

func (g *gattPanel) clearTransient() {
	g.err.Set("")
	g.notice.Set("")
}

func (g *gattPanel) onConnectionState(key string, state ble.ConnectionState, err error) {
	if !g.open.GetUntracked() || g.key.GetUntracked() != key {
		return
	}
	if state == ble.ConnectionConnected {
		return
	}
	g.closeSubs()
	g.busy.Set("")
	if state == ble.ConnectionDisconnected {
		if err != nil {
			g.err.Set(errorText(g.cx, err))
		} else {
			g.err.Set(locales.GattClosed(g.cx))
		}
	}
}

func (g *gattPanel) discoverServices() {
	if !g.connected() {
		g.err.Set(errorText(g.cx, ble.ErrDisconnected))
		return
	}
	g.seq++
	seq := g.seq
	g.closeSubs()
	g.busy.Set("services")
	g.err.Set("")
	g.notice.Set("")
	g.chars.Set(nil)
	g.charIndex.Set(0)
	g.read.Set(gattValue{})
	g.notes.Set(nil)
	err := g.conn.DiscoverServices(func(list []ble.Service, err error) {
		if seq != g.seq {
			return
		}
		g.busy.Set("")
		if err != nil {
			g.err.Set(errorText(g.cx, err))
			return
		}
		g.services.Set(list)
		if len(list) == 0 {
			g.serviceIndex.Set(0)
			g.notice.Set(locales.GattNoServices(g.cx))
			return
		}
		g.selectService(0)
	})
	if err != nil && seq == g.seq {
		g.busy.Set("")
		g.err.Set(errorText(g.cx, err))
	}
}

func (g *gattPanel) selectService(i int) {
	services := g.services.GetUntracked()
	if i < 0 || i >= len(services) {
		return
	}
	g.seq++
	seq := g.seq
	g.closeSubs()
	g.serviceIndex.Set(i)
	g.chars.Set(nil)
	g.charIndex.Set(0)
	g.read.Set(gattValue{})
	g.notes.Set(nil)
	g.err.Set("")
	g.notice.Set("")
	g.busy.Set("chars")
	svc := services[i]
	err := svc.DiscoverCharacteristics(func(list []ble.Characteristic, err error) {
		if seq != g.seq {
			return
		}
		g.busy.Set("")
		if err != nil {
			g.err.Set(errorText(g.cx, err))
			return
		}
		g.chars.Set(list)
		if len(list) == 0 {
			g.notice.Set(locales.GattNoCharacteristics(g.cx))
			return
		}
		g.prepareChar(0)
	})
	if err != nil && seq == g.seq {
		g.busy.Set("")
		g.err.Set(errorText(g.cx, err))
	}
}

func (g *gattPanel) selectChar(i int) {
	chars := g.chars.GetUntracked()
	if i < 0 || i >= len(chars) {
		return
	}
	g.seq++
	g.busy.Set("")
	g.err.Set("")
	g.prepareChar(i)
}

func (g *gattPanel) prepareChar(i int) {
	chars := g.chars.GetUntracked()
	if i < 0 || i >= len(chars) {
		return
	}
	g.charIndex.Set(i)
	g.read.Set(gattValue{})
	g.writeInput.Set("")
	g.writeType.Set(defaultWriteType(chars[i]))
	g.notice.Set("")
	g.err.Set("")
}

func defaultWriteType(ch ble.Characteristic) ble.WriteType {
	if ch.Properties&ble.PropertyWrite != 0 {
		return ble.WriteWithResponse
	}
	return ble.WriteWithoutResponse
}

func (g *gattPanel) selectedChar() (ble.Characteristic, int, bool) {
	chars := g.chars.GetUntracked()
	idx := g.charIndex.GetUntracked()
	if idx < 0 || idx >= len(chars) {
		return ble.Characteristic{}, 0, false
	}
	return chars[idx], idx, true
}

func (g *gattPanel) selectedCharTracked() (ble.Characteristic, int, bool) {
	chars := g.chars.Get()
	idx := g.charIndex.Get()
	if idx < 0 || idx >= len(chars) {
		return ble.Characteristic{}, 0, false
	}
	return chars[idx], idx, true
}

func charKey(idx int, u ble.UUID) string {
	return fmt.Sprintf("%d:%s", idx, u)
}

func (g *gattPanel) subscribed(idx int, u ble.UUID) bool {
	return slices.Contains(g.subKeys.Get(), charKey(idx, u))
}

func (g *gattPanel) readSelected() {
	if !g.connected() {
		g.err.Set(errorText(g.cx, ble.ErrDisconnected))
		return
	}
	ch, idx, ok := g.selectedChar()
	if !ok {
		return
	}
	if ch.Properties&ble.PropertyRead == 0 {
		g.err.Set(errorText(g.cx, ble.ErrNotAllowed))
		return
	}
	seq := g.seq
	g.busy.Set("read")
	g.err.Set("")
	g.notice.Set("")
	err := ch.Read(func(data []byte, err error) {
		if seq != g.seq {
			return
		}
		g.busy.Set("")
		if err != nil {
			g.err.Set(errorText(g.cx, err))
			return
		}
		g.read.Set(gattValue{charIndex: idx, data: append([]byte(nil), data...), at: time.Now()})
		g.notice.Set(fmt.Sprintf("%s: %s", locales.Read(g.cx), locales.BytesCount(g.cx, strconv.Itoa(len(data)))))
	})
	if err != nil && seq == g.seq {
		g.busy.Set("")
		g.err.Set(errorText(g.cx, err))
	}
}

func (g *gattPanel) writeSummary() string {
	input := g.writeInput.Get()
	var n int
	if g.writeHex.Get() {
		data, err := parseHex(g.cx, input)
		if err != nil {
			return err.Error()
		}
		n = len(data)
	} else {
		n = len([]byte(input))
	}
	return fmt.Sprintf("%s · %s", locales.BytesCount(g.cx, strconv.Itoa(n)), maxWriteText(g.cx, g.maxWrite.Get()))
}

func (g *gattPanel) writeSelected() {
	if !g.connected() {
		g.err.Set(errorText(g.cx, ble.ErrDisconnected))
		return
	}
	ch, _, ok := g.selectedChar()
	if !ok {
		return
	}
	input := g.writeInput.GetUntracked()
	var data []byte
	var err error
	if g.writeHex.GetUntracked() {
		data, err = parseHex(g.cx, input)
	} else {
		data = []byte(input)
	}
	if err != nil {
		g.err.Set(locales.GattValueError(g.cx, err.Error()))
		return
	}
	if len(data) == 0 {
		g.err.Set(locales.GattWriteEmpty(g.cx))
		return
	}
	wt := g.writeType.GetUntracked()
	if wt == ble.WriteWithResponse && ch.Properties&ble.PropertyWrite == 0 {
		wt = ble.WriteWithoutResponse
	}
	if wt == ble.WriteWithoutResponse && ch.Properties&ble.PropertyWriteWithoutResponse == 0 {
		wt = ble.WriteWithResponse
	}
	if wt == ble.WriteWithResponse && ch.Properties&ble.PropertyWrite == 0 ||
		wt == ble.WriteWithoutResponse && ch.Properties&ble.PropertyWriteWithoutResponse == 0 {
		g.err.Set(errorText(g.cx, ble.ErrNotAllowed))
		return
	}
	max := g.conn.MaxWriteLength()
	if max > 0 && len(data) > max {
		g.err.Set(locales.GattWriteTooLarge(g.cx, strconv.Itoa(len(data)), strconv.Itoa(max)))
		return
	}
	seq := g.seq
	g.busy.Set("write")
	g.err.Set("")
	g.notice.Set("")
	err = ch.Write(data, ble.WriteOptions{Type: wt}, func(err error) {
		if seq != g.seq {
			return
		}
		g.busy.Set("")
		if err != nil {
			g.err.Set(errorText(g.cx, err))
			return
		}
		g.notice.Set(fmt.Sprintf("%s: %s", locales.Write(g.cx), locales.BytesCount(g.cx, strconv.Itoa(len(data)))))
		g.app.toast(ui.ToastSuccess, locales.GattWriteToast(g.cx), fmt.Sprintf("%s · %s", locales.BytesCount(g.cx, strconv.Itoa(len(data))), shortUUID(ch.UUID)))
	})
	if err != nil && seq == g.seq {
		g.busy.Set("")
		g.err.Set(errorText(g.cx, err))
	}
}

func (g *gattPanel) toggleSubscribe() {
	ch, idx, ok := g.selectedChar()
	if !ok {
		return
	}
	key := charKey(idx, ch.UUID)
	if sub, exists := g.subs[key]; exists {
		if sub != nil {
			sub.Close()
		}
		delete(g.subs, key)
		g.updateSubKeys()
		g.notice.Set(locales.GattSubClosed(g.cx))
		return
	}
	if !g.connected() {
		g.err.Set(errorText(g.cx, ble.ErrDisconnected))
		return
	}
	if ch.Properties&(ble.PropertyNotify|ble.PropertyIndicate) == 0 {
		g.err.Set(errorText(g.cx, ble.ErrNotAllowed))
		return
	}
	u := ch.UUID
	sub, err := ch.Subscribe(func(data []byte) {
		g.addNote(u, data)
	}, func(err error) {
		g.subEnded(key, err)
	})
	if err != nil {
		g.err.Set(errorText(g.cx, err))
		return
	}
	if sub == nil {
		g.err.Set(errorText(g.cx, ble.ErrClosed))
		return
	}
	g.subs[key] = sub
	g.updateSubKeys()
	g.err.Set("")
	g.notice.Set(locales.GattSubActive(g.cx))
}

func (g *gattPanel) addNote(u ble.UUID, data []byte) {
	next := append([]gattNote(nil), g.notes.GetUntracked()...)
	next = append(next, gattNote{uuid: u, data: append([]byte(nil), data...), at: time.Now()})
	if len(next) > 100 {
		next = next[len(next)-100:]
	}
	g.notes.Set(next)
}

func (g *gattPanel) subEnded(key string, err error) {
	if _, ok := g.subs[key]; !ok {
		return
	}
	delete(g.subs, key)
	g.updateSubKeys()
	if err != nil && err != ble.ErrClosed {
		g.err.Set(errorText(g.cx, err))
		return
	}
	g.notice.Set(locales.GattNotifyEnded(g.cx))
}

func (g *gattPanel) busyLabel() string {
	switch g.busy.Get() {
	case "services":
		return locales.GattBusyServices(g.cx)
	case "chars":
		return locales.GattBusyChars(g.cx)
	case "read":
		return fmt.Sprintf("%s…", locales.Read(g.cx))
	case "write":
		return fmt.Sprintf("%s…", locales.Write(g.cx))
	default:
		return ""
	}
}

func (g *gattPanel) dialog() core.Node {
	return ui.Dialog{
		Open: g.open.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				g.close()
			}
		},
		TitleFunc:       func() string { return locales.GattTitle(g.cx, displayName(g.cx, g.name.Get())) },
		DescriptionFunc: func() string { return fmt.Sprintf("BLE · %s", maxWriteText(g.cx, g.maxWrite.Get())) },
		TestID:          "gatt-dialog",
		Footer: []core.Node{
			ui.Button{Text: locales.Close(g.cx), Variant: ui.ButtonSecondary, TestID: "gatt-close", OnPress: g.close},
		},
		Children: []core.Node{
			core.Scroll{
				TestID: "gatt-scroll",
				Style:  core.Style{MaxHeight: core.Pt(560)},
				Children: []core.Node{
					core.View{TestID: "gatt-body", Style: core.Style{Gap: 12}, Children: []core.Node{
						g.toolbar(),
						g.statusViews(),
						g.browser(),
						g.operationPanel(),
						g.notesPanel(),
					}},
				},
			},
		},
	}
}

func (g *gattPanel) toolbar() core.Node {
	colors := ui.ColorsOf(g.cx)
	return core.View{
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8},
		Children: []core.Node{
			ui.Button{
				Text: locales.DiscoverServices(g.cx), Icon: lucide.RefreshCw, TestID: "gatt-discover",
				Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
				Busy:     func() bool { return g.busy.Get() == "services" },
				Disabled: func() bool { return !g.connected() },
				OnPress:  g.discoverServices,
			},
			bleTextf(func() string {
				if label := g.busyLabel(); label != "" {
					return label
				}
				if g.connected() {
					return locales.ConnectionActive(g.cx)
				}
				return locales.NoConnection(g.cx)
			}, 12, ui.Regular, colors.Muted),
		},
	}
}

func (g *gattPanel) statusViews() core.Node {
	return core.View{
		Style: core.Style{Gap: 4},
		Children: []core.Node{
			core.Show{
				When: func() bool { return g.err.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.View{TestID: "gatt-error", Children: []core.Node{bleTextf(g.err.Get, 12, ui.Regular, ui.ColorsOf(cx).Danger)}}
				},
			},
			core.Show{
				When: func() bool { return g.notice.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.View{TestID: "gatt-notice", Children: []core.Node{bleTextf(g.notice.Get, 12, ui.Regular, ui.ColorsOf(cx).Muted)}}
				},
			},
		},
	}
}

func (g *gattPanel) browser() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		services := g.services.Get()
		chars := g.chars.Get()
		_ = g.serviceIndex.Get()
		_ = g.charIndex.Get()
		colors := ui.ColorsOf(cx)
		serviceRows := make([]core.Node, 0, len(services)+1)
		if len(services) == 0 {
			serviceRows = append(serviceRows, core.View{Style: core.Style{Padding: core.Symmetric(10, 12)},
				Children: []core.Node{bleText(locales.DiscoverHint(cx), 12, ui.Regular, colors.Muted)}})
		} else {
			for i, svc := range services {
				primary := locales.Secondary(cx)
				if svc.Primary {
					primary = locales.Primary(cx)
				}
				serviceRows = append(serviceRows, ui.ListRow{
					TestID:   fmt.Sprintf("gatt-service-%d", i),
					Title:    svc.UUID.String(),
					Subtitle: primary,
					Selected: func() bool { return g.serviceIndex.Get() == i },
					OnPress:  func() { g.selectService(i) },
				})
			}
		}
		charRows := make([]core.Node, 0, len(chars)+1)
		if len(chars) == 0 {
			charRows = append(charRows, core.View{Style: core.Style{Padding: core.Symmetric(10, 12)},
				Children: []core.Node{bleText(locales.SelectServiceHint(cx), 12, ui.Regular, colors.Muted)}})
		} else {
			for i, ch := range chars {
				charRows = append(charRows, ui.ListRow{
					TestID: fmt.Sprintf("gatt-char-%d", i),
					Title:  ch.UUID.String(),
					SubtitleFunc: func() string {
						text := propertiesText(cx, ch.Properties)
						if g.subscribed(i, ch.UUID) {
							text += " · " + locales.Subscribed(cx)
						}
						return text
					},
					Selected: func() bool { return g.charIndex.Get() == i },
					OnPress:  func() { g.selectChar(i) },
				})
			}
		}
		return core.View{
			Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignStart, Gap: 12},
			Children: []core.Node{
				core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(210), MinWidth: core.Pt(0)},
					Children: []core.Node{ui.FormSection{Title: locales.Services(cx), TestID: "gatt-services", Children: serviceRows}}},
				core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(210), MinWidth: core.Pt(0)},
					Children: []core.Node{ui.FormSection{Title: locales.Characteristics(cx), TestID: "gatt-chars", Children: charRows}}},
			},
		}
	})
}

func (g *gattPanel) operationPanel() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		ch, idx, ok := g.selectedCharTracked()
		colors := ui.ColorsOf(cx)
		if !ok {
			return core.View{
				TestID: "gatt-operation",
				Style:  core.Style{Padding: core.All(12)},
				Children: []core.Node{
					bleText(locales.SelectCharHint(cx), 12.5, ui.Regular, colors.Muted),
				},
			}
		}
		children := []core.Node{
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				core.Text{Content: locales.SelectedCharacteristic(cx), Style: core.Style{FlexGrow: 1, FontSize: 12, FontWeight: ui.Medium}, StyleFunc: bleColored(colors.Muted)},
				ui.Badge{Text: ch.UUID.String(), Variant: ui.BadgeAccent},
				ui.Badge{Text: propertiesText(cx, ch.Properties)},
			}},
		}
		if ch.Properties&ble.PropertyRead != 0 {
			children = append(children, core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				ui.Button{
					Text: locales.Read(cx), Icon: lucide.Download, TestID: "gatt-read", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
					Busy:     func() bool { return g.busy.Get() == "read" },
					Disabled: func() bool { return !g.connected() || (g.busy.Get() != "" && g.busy.Get() != "read") },
					OnPress:  g.readSelected,
				},
				bleTextf(func() string {
					r := g.read.Get()
					if r.charIndex != idx || r.at.IsZero() {
						return locales.NoRead(cx)
					}
					return locales.ReadAt(cx, formatClock(r.at))
				}, 12, ui.Regular, colors.Muted),
			}})
			children = append(children, core.Dynamic(func(cx *core.Scope) core.Node {
				r := g.read.Get()
				if r.charIndex != idx || r.at.IsZero() {
					return core.Group{}
				}
				return core.View{
					TestID: "gatt-read-result",
					Style:  core.Style{Gap: 2, Padding: core.All(10), CornerRadius: 8},
					StyleFunc: func() core.Style {
						return core.Style{Background: ui.ColorsOf(cx).Inset(), Gap: 2, Padding: core.All(10), CornerRadius: 8}
					},
					Children: []core.Node{
						bleText("Hex", 10.5, ui.Medium, ui.ColorsOf(cx).Faint),
						core.Text{Content: formatHex(r.data), Style: core.Style{FontFamily: ui.Mono, FontSize: 12, LineHeight: 16}, StyleFunc: bleColored(ui.ColorsOf(cx).Text)},
						bleText("UTF-8", 10.5, ui.Medium, ui.ColorsOf(cx).Faint),
						core.Text{Content: formatUTF8(cx, r.data), Style: core.Style{FontSize: 12, LineHeight: 16}, StyleFunc: bleColored(ui.ColorsOf(cx).Muted)},
					},
				}
			}))
		}
		if ch.Properties&(ble.PropertyWrite|ble.PropertyWriteWithoutResponse) != 0 {
			writeOpts := make([]ui.Option[ble.WriteType], 0, 2)
			if ch.Properties&ble.PropertyWrite != 0 {
				writeOpts = append(writeOpts, ui.Option[ble.WriteType]{Value: ble.WriteWithResponse, Label: locales.WithResponse(cx)})
			}
			if ch.Properties&ble.PropertyWriteWithoutResponse != 0 {
				writeOpts = append(writeOpts, ui.Option[ble.WriteType]{Value: ble.WriteWithoutResponse, Label: locales.WithoutResponse(cx)})
			}
			children = append(children, core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
				core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
					core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(180), MinWidth: core.Pt(0)}, Children: []core.Node{
						ui.Input{TestID: "gatt-write-input", Placeholder: "01 02 0A", Value: g.writeInput.Get, OnChange: g.writeInput.Set},
					}},
					ui.Tabs[bool]{
						Size: ui.SizeSmall, Label: locales.WriteFormat(cx), TestID: "gatt-write-format",
						Options: []ui.Option[bool]{
							{Value: true, Label: "Hex", TestID: "gatt-write-hex"},
							{Value: false, Label: locales.Text(cx), TestID: "gatt-write-text"},
						},
						Value: g.writeHex.Get, OnChange: g.writeHex.Set,
					},
					ui.Select[ble.WriteType]{
						Label: locales.WriteType(cx), TestID: "gatt-write-type",
						Options: writeOpts, Value: g.writeType.Get, OnChange: g.writeType.Set,
						Style: core.Style{Width: core.Pt(160)},
					},
				}},
				core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
					ui.Button{
						Text: locales.Write(cx), Icon: lucide.Upload, TestID: "gatt-write", Variant: ui.ButtonPrimary, Size: ui.SizeSmall,
						Busy:     func() bool { return g.busy.Get() == "write" },
						Disabled: func() bool { return !g.connected() || (g.busy.Get() != "" && g.busy.Get() != "write") },
						OnPress:  g.writeSelected,
					},
					bleTextf(g.writeSummary, 12, ui.Regular, colors.Muted),
				}},
			}})
		}
		if ch.Properties&(ble.PropertyNotify|ble.PropertyIndicate) != 0 {
			children = append(children, core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				ui.Button{
					TestID: "gatt-subscribe", Size: ui.SizeSmall, Variant: ui.ButtonSecondary,
					TextFunc: func() string {
						if g.subscribed(idx, ch.UUID) {
							return locales.Unsubscribe(cx)
						}
						return locales.Subscribe(cx)
					},
					Disabled: func() bool { return !g.connected() || g.busy.Get() != "" },
					OnPress:  g.toggleSubscribe,
				},
				core.Text{
					ContentFunc: func() string {
						if g.subscribed(idx, ch.UUID) {
							return locales.ReceivingNotifications(cx)
						}
						return locales.NotSubscribed(cx)
					},
					Style:     core.Style{FontSize: 12, LineHeight: 16},
					StyleFunc: bleColored(colors.Muted),
				},
			}})
		}
		return core.View{
			TestID: "gatt-operation",
			Style:  core.Style{Gap: 10, Padding: core.All(12), CornerRadius: 10},
			StyleFunc: func() core.Style {
				return core.Style{Background: ui.ColorsOf(cx).Inset(), Gap: 10, Padding: core.All(12), CornerRadius: 10}
			},
			Children: children,
		}
	})
}

func (g *gattPanel) notesPanel() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		notes := g.notes.Get()
		colors := ui.ColorsOf(cx)
		if len(notes) == 0 {
			return core.View{
				TestID: "gatt-notes",
				Style:  core.Style{Padding: core.All(4), Gap: 4},
				Children: []core.Node{
					bleText(locales.Notifications(cx), 12, ui.Medium, colors.Muted),
					bleText(locales.NoNotifications(cx), 12, ui.Regular, colors.Muted),
				},
			}
		}
		rows := make([]core.Node, 0, len(notes))
		for _, n := range slices.Backward(notes) {
			rows = append(rows, core.View{
				Style: core.Style{Gap: 2, Padding: core.Symmetric(6, 8)},
				Children: []core.Node{
					core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
						bleText(formatClock(n.at), 11, ui.Medium, colors.Muted),
						ui.Badge{Text: shortUUID(n.uuid), Variant: ui.BadgeAccent},
						core.Text{Content: formatHex(n.data), Style: core.Style{FontFamily: ui.Mono, FontSize: 11.5, LineHeight: 16}, StyleFunc: bleColored(colors.Text)},
					}},
					core.Text{Content: formatUTF8(cx, n.data), Style: core.Style{FontSize: 11.5, LineHeight: 16}, StyleFunc: bleColored(colors.Muted)},
				},
			})
		}
		return core.View{
			TestID: "gatt-notes",
			Style:  core.Style{Gap: 6},
			Children: []core.Node{
				core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
					bleTextf(func() string {
						return fmt.Sprintf("%s (%s)", locales.Notifications(cx), strconv.Itoa(len(g.notes.Get())))
					}, 12, ui.Medium, colors.Muted),
					core.View{Style: core.Style{FlexGrow: 1}},
					ui.Button{Text: locales.Clear(cx), TestID: "gatt-notes-clear", Size: ui.SizeSmall, Variant: ui.ButtonSecondary, OnPress: func() { g.notes.Set(nil) }},
				}},
				ui.FormSection{TestID: "gatt-notes-list", Children: rows},
			},
		}
	})
}

func maxWriteText(cx *core.Scope, n int) string {
	if n <= 0 {
		return locales.MaxWriteNoLimit(cx)
	}
	return locales.MaxWriteLimit(cx, strconv.Itoa(n))
}

func shortUUID(u ble.UUID) string {
	s := u.String()
	if len(s) > 13 {
		return s[:8] + "…"
	}
	return s
}
