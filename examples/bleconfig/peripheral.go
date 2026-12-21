package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type advPanel struct {
	cx  *core.Scope
	app *app

	running     *core.Signal[bool]
	busy        *core.Signal[bool]
	err         *core.Signal[string]
	activeName  *core.Signal[string]
	name        *core.Signal[string]
	services    *core.Signal[string]
	company     *core.Signal[string]
	data        *core.Signal[string]
	connectable *core.Signal[bool]
	timeout     *core.Signal[string]

	handle *ble.Advertising
	seq    int
}

func newAdvPanel(cx *core.Scope, a *app) *advPanel {
	return &advPanel{
		cx:          cx,
		app:         a,
		running:     core.NewSignal(cx, false),
		busy:        core.NewSignal(cx, false),
		err:         core.NewSignal(cx, ""),
		activeName:  core.NewSignal(cx, ""),
		name:        core.NewSignal(cx, "NSGo BLE"),
		services:    core.NewSignal(cx, "180D"),
		company:     core.NewSignal(cx, ""),
		data:        core.NewSignal(cx, ""),
		connectable: core.NewSignal(cx, true),
		timeout:     core.NewSignal(cx, "0"),
	}
}

func (p *advPanel) start() {
	if p.busy.GetUntracked() || p.running.GetUntracked() {
		return
	}
	name := strings.TrimSpace(p.name.GetUntracked())
	if name == "" {
		p.err.Set(locales.AdvErrName(p.cx))
		return
	}
	services, err := parseUUIDList(p.cx, p.services.GetUntracked())
	if err != nil {
		p.err.Set(locales.ErrServicesPrefix(p.cx, err.Error()))
		return
	}
	companyText := strings.TrimSpace(p.company.GetUntracked())
	dataText := strings.TrimSpace(p.data.GetUntracked())
	var manufacturer []ble.ManufacturerData
	if companyText != "" || dataText != "" {
		if companyText == "" {
			p.err.Set(locales.AdvErrCompany(p.cx))
			return
		}
		company, err := parseCompanyID(p.cx, companyText)
		if err != nil {
			p.err.Set(err.Error())
			return
		}
		data, err := parseHex(p.cx, dataText)
		if err != nil {
			p.err.Set(locales.ErrManufacturerDataPrefix(p.cx, err.Error()))
			return
		}
		manufacturer = []ble.ManufacturerData{{CompanyID: company, Data: data}}
	}
	var timeout time.Duration
	if text := strings.TrimSpace(p.timeout.GetUntracked()); text != "" {
		secs, err := strconv.Atoi(text)
		if err != nil || secs < 0 {
			p.err.Set(locales.AdvErrTimeout(p.cx))
			return
		}
		timeout = time.Duration(secs) * time.Second
	}
	opts := ble.AdvertiseOptions{
		Name:             name,
		ServiceUUIDs:     services,
		ManufacturerData: manufacturer,
		Connectable:      p.connectable.GetUntracked(),
		Timeout:          timeout,
	}
	p.seq++
	seq := p.seq
	p.busy.Set(true)
	p.err.Set("")
	ended := false
	handle, err := ble.StartAdvertising(p.cx, opts, func(err error) {
		ended = true
		if seq != p.seq {
			return
		}
		p.running.Set(false)
		p.busy.Set(false)
		p.handle = nil
		if err != nil {
			p.err.Set(errorText(p.cx, err))
			if !errors.Is(err, ble.ErrPoweredOff) {
				p.app.toastError(locales.AdvTitle(p.cx), err)
			}
			return
		}
	})
	if err != nil {
		p.busy.Set(false)
		p.err.Set(errorText(p.cx, err))
		if !errors.Is(err, ble.ErrPoweredOff) {
			p.app.toastError(locales.AdvTitle(p.cx), err)
		}
		return
	}
	if ended {
		return
	}
	if handle == nil {
		p.busy.Set(false)
		p.err.Set(errorText(p.cx, ble.ErrClosed))
		return
	}
	p.handle = handle
	p.activeName.Set(name)
	p.running.Set(true)
	p.busy.Set(false)
	p.app.toast(ui.ToastSuccess, locales.AdvStarted(p.cx), name)
}

func (p *advPanel) stop() {
	if p.handle == nil {
		p.running.Set(false)
		p.busy.Set(false)
		return
	}
	handle := p.handle
	handle.Stop()
	if err := handle.Err(); err != nil {
		p.err.Set(errorText(p.cx, err))
	}
	p.running.Set(false)
	p.handle = nil
	p.busy.Set(false)
	p.app.toast(ui.ToastInfo, locales.AdvStopped(p.cx), "")
}

func (p *advPanel) clearTransient() {
	p.err.Set("")
}

func (p *advPanel) onAdapterState(st ble.AdapterState) {
	if st == ble.AdapterPoweredOn {
		return
	}
	p.seq++
	p.busy.Set(false)
	if p.handle != nil {
		p.handle.Stop()
	}
	p.handle = nil
	p.running.Set(false)
	p.err.Set("")
}

func (p *advPanel) statusText(cx *core.Scope) string {
	if p.busy.Get() {
		return locales.AdvStarting(cx)
	}
	if p.running.Get() {
		return locales.AdvAdvertisingAs(cx, p.activeName.Get())
	}
	return locales.Stopped(cx)
}

func editableField(cx *core.Scope, label string, input ui.Input) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(140), MinWidth: core.Pt(120), Gap: 4},
		Children: []core.Node{
			bleText(label, 11.5, ui.Medium, colors.Muted),
			input,
		},
	}
}

func (a *app) advertisingCard() core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	p := a.adv
	return core.View{
		TestID: "advertising",
		Style:  ui.CardStyle(cx).Merge(core.Style{Padding: core.All(16), Gap: 12}),
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 10},
				Children: []core.Node{
					core.View{
						Style:     core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 9, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
						StyleFunc: bleFilled(ui.TintsOf(cx).Accent),
						Children:  []core.Node{bleIcon(lucide.RadioTower, 18, colors.Accent)},
					},
					core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(150), Gap: 1}, Children: []core.Node{
						core.Text{Content: locales.AdvTitle(cx), Role: core.RoleHeader,
							Style: core.Style{FontSize: 15, LineHeight: 20, FontWeight: ui.Semibold, Color: colors.Text()}},
						core.Text{Content: locales.AdvSubtitle(cx), Style: core.Style{FontSize: 12, LineHeight: 16}, StyleFunc: bleColored(colors.Muted)},
					}},
					ui.Badge{
						TestID: "adv-badge",
						TextFunc: func() string {
							if p.running.Get() {
								return locales.Advertising(cx)
							}
							return locales.Stopped(cx)
						},
						VariantFunc: func() ui.BadgeVariant {
							if p.running.Get() {
								return ui.BadgeSuccess
							}
							return ui.BadgeNeutral
						},
					},
				},
			},
			core.View{
				TestID: "adv-form",
				Style:  core.Style{Gap: 8},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8},
						Children: []core.Node{
							editableField(cx, locales.Name(cx), ui.Input{TestID: "adv-name", Placeholder: "NSGo BLE", Value: p.name.Get, OnChange: p.name.Set}),
							editableField(cx, locales.Services(cx), ui.Input{TestID: "adv-services", Placeholder: "180D, 180F", Value: p.services.Get, OnChange: p.services.Set}),
							editableField(cx, "Company ID", ui.Input{TestID: "adv-company", Placeholder: "0x004C", Value: p.company.Get, OnChange: p.company.Set}),
							editableField(cx, locales.Data(cx), ui.Input{TestID: "adv-data", Placeholder: "01 02", Value: p.data.Get, OnChange: p.data.Set}),
							editableField(cx, "Timeout (s)", ui.Input{TestID: "adv-timeout", Placeholder: "0", Value: p.timeout.Get, OnChange: p.timeout.Set}),
						},
					},
					ui.FormSection{
						TestID: "adv-connectable-section",
						Children: []core.Node{
							ui.FormRow{
								Title: locales.Connectable(cx), Detail: locales.AdvConnectableDetail(cx),
								Control: ui.Switch{TestID: "adv-connectable", Label: locales.Connectable(cx), Checked: p.connectable.Get, OnChange: p.connectable.Set},
							},
						},
					},
				},
			},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				ui.Button{
					Text: locales.Start(cx), Icon: lucide.Play, TestID: "adv-start", Variant: ui.ButtonPrimary, Size: ui.SizeSmall,
					Busy: p.busy.Get,
					Disabled: func() bool {
						return !a.ready() || p.running.Get() || p.busy.Get()
					},
					OnPress: p.start,
				},
				ui.Button{
					Text: locales.Stop(cx), Icon: lucide.Square, TestID: "adv-stop", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
					Disabled: func() bool { return !p.running.Get() || p.busy.Get() },
					OnPress:  p.stop,
				},
			}},
			core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
				bleTextf(func() string { return p.statusText(cx) }, 12, ui.Regular, colors.Muted),
				core.Show{When: func() bool { return p.err.Get() != "" }, Then: func(cx *core.Scope) core.Node {
					return core.View{TestID: "adv-error", Children: []core.Node{bleTextf(p.err.Get, 12, ui.Regular, ui.ColorsOf(cx).Danger)}}
				}},
			}},
		},
	}
}

type serverPanel struct {
	cx  *core.Scope
	app *app

	running    *core.Signal[bool]
	busy       *core.Signal[bool]
	err        *core.Signal[string]
	notice     *core.Signal[string]
	activeUUID *core.Signal[string]
	service    *core.Signal[string]
	charUUID   *core.Signal[string]
	propRead   *core.Signal[bool]
	propWrite  *core.Signal[bool]
	propNotify *core.Signal[bool]
	value      *core.Signal[string]
	hexMode    *core.Signal[bool]
	lastRead   *core.Signal[string]
	lastWrite  *core.Signal[string]
	writes     *core.Signal[[]string]

	server     *ble.Server
	char       *ble.LocalCharacteristic
	valueBytes []byte
	seq        int
}

func newServerPanel(cx *core.Scope, a *app) *serverPanel {
	return &serverPanel{
		cx:         cx,
		app:        a,
		running:    core.NewSignal(cx, false),
		busy:       core.NewSignal(cx, false),
		err:        core.NewSignal(cx, ""),
		notice:     core.NewSignal(cx, ""),
		activeUUID: core.NewSignal(cx, ""),
		service:    core.NewSignal(cx, "180D"),
		charUUID:   core.NewSignal(cx, "2A37"),
		propRead:   core.NewSignal(cx, true),
		propWrite:  core.NewSignal(cx, true),
		propNotify: core.NewSignal(cx, true),
		value:      core.NewSignal(cx, "Hola NSGo"),
		hexMode:    core.NewSignal(cx, false),
		lastRead:   core.NewSignal(cx, ""),
		lastWrite:  core.NewSignal(cx, ""),
		writes:     core.NewSignalFunc(cx, []string(nil), nil),
		valueBytes: []byte("Hola NSGo"),
	}
}

func (s *serverPanel) currentValueBytes() ([]byte, error) {
	if s.hexMode.GetUntracked() {
		return parseHex(s.cx, s.value.GetUntracked())
	}
	return []byte(s.value.GetUntracked()), nil
}

func (s *serverPanel) start() {
	if s.busy.GetUntracked() || s.running.GetUntracked() {
		return
	}
	svcUUID, err := ble.ParseUUID(s.service.GetUntracked())
	if err != nil {
		s.err.Set(fmt.Sprintf("%s UUID: %s", locales.Service(s.cx), err.Error()))
		return
	}
	chUUID, err := ble.ParseUUID(s.charUUID.GetUntracked())
	if err != nil {
		s.err.Set(fmt.Sprintf("%s UUID: %s", locales.Characteristic(s.cx), err.Error()))
		return
	}
	var props ble.Properties
	if s.propRead.GetUntracked() {
		props |= ble.PropertyRead
	}
	if s.propWrite.GetUntracked() {
		props |= ble.PropertyWrite
	}
	if s.propNotify.GetUntracked() {
		props |= ble.PropertyNotify
	}
	if props == 0 {
		s.err.Set(locales.ServerErrProps(s.cx))
		return
	}
	data, err := s.currentValueBytes()
	if err != nil {
		s.err.Set(locales.GattValueError(s.cx, err.Error()))
		return
	}
	s.valueBytes = append([]byte(nil), data...)
	s.seq++
	seq := s.seq
	s.busy.Set(true)
	s.err.Set("")
	s.notice.Set("")
	s.lastRead.Set("")
	s.lastWrite.Set("")
	s.writes.Set(nil)
	ch := ble.NewLocalCharacteristic(ble.CharacteristicSpec{
		UUID:       chUUID,
		Properties: props,
		OnRead: func(offset, mtu int) ([]byte, error) {
			return s.onRead(offset, mtu)
		},
		OnWrite: func(data []byte, offset int, response bool) error {
			return s.onWrite(data, offset, response)
		},
	})
	svc := ble.LocalService{UUID: svcUUID, Primary: true, Characteristics: []*ble.LocalCharacteristic{ch}}
	var srv *ble.Server
	started := false
	var startErr error
	finished := false
	finish := func(err error) {
		if finished || seq != s.seq {
			return
		}
		finished = true
		s.busy.Set(false)
		if err != nil {
			s.running.Set(false)
			s.server = nil
			s.char = nil
			s.err.Set(errorText(s.cx, err))
			s.app.toastError(locales.ServerTitle(s.cx), err)
			return
		}
		s.server = srv
		s.char = ch
		s.activeUUID.Set(chUUID.String())
		s.running.Set(true)
		s.err.Set("")
		s.app.toast(ui.ToastSuccess, locales.ServerActiveWith(s.cx, chUUID.String()), "")
	}
	srv, err = ble.StartServer(s.cx, ble.ServerOptions{Services: []ble.LocalService{svc}}, func(err error) {
		started = true
		startErr = err
		if err != nil || srv != nil {
			finish(err)
		}
	})
	if err != nil {
		finish(err)
		return
	}
	if started {
		finish(startErr)
	}
}

func (s *serverPanel) stop() {
	s.seq++
	s.busy.Set(false)
	if s.server != nil {
		s.server.Close()
	}
	s.server = nil
	s.char = nil
	s.running.Set(false)
	s.notice.Set("")
	s.app.toast(ui.ToastInfo, locales.ServerStoppedToast(s.cx), "")
}

func (s *serverPanel) clearTransient() {
	s.err.Set("")
	s.notice.Set("")
	s.lastRead.Set("")
	s.lastWrite.Set("")
	s.writes.Set(nil)
}

func (s *serverPanel) onAdapterState(st ble.AdapterState) {
	if st == ble.AdapterPoweredOn {
		return
	}
	s.seq++
	s.busy.Set(false)
	if s.server != nil {
		s.server.Close()
	}
	s.server = nil
	s.char = nil
	s.running.Set(false)
	s.err.Set("")
	s.notice.Set("")
}

func (s *serverPanel) statusText(cx *core.Scope) string {
	if s.busy.Get() {
		return locales.ServerStarting(cx)
	}
	if s.running.Get() {
		return locales.ServerActiveWith(cx, s.activeUUID.Get())
	}
	return locales.Stopped(cx)
}

func (s *serverPanel) onRead(offset, mtu int) ([]byte, error) {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(s.valueBytes) {
		s.lastRead.Set(fmt.Sprintf("%s · %s (offset %d, mtu %d)", formatHex(nil), locales.BytesCount(s.cx, "0"), offset, mtu))
		return []byte{}, nil
	}
	end := len(s.valueBytes)
	if mtu > 0 && offset+mtu < end {
		end = offset + mtu
	}
	data := append([]byte(nil), s.valueBytes[offset:end]...)
	s.lastRead.Set(fmt.Sprintf("%s · %s (offset %d, mtu %d)", formatHex(data), locales.BytesCount(s.cx, strconv.Itoa(len(data))), offset, mtu))
	return data, nil
}

func (s *serverPanel) onWrite(data []byte, offset int, response bool) error {
	if offset < 0 {
		offset = 0
	}
	if offset > len(s.valueBytes) {
		s.valueBytes = append(s.valueBytes, make([]byte, offset-len(s.valueBytes))...)
	}
	end := offset + len(data)
	if end > len(s.valueBytes) {
		s.valueBytes = append(s.valueBytes, make([]byte, end-len(s.valueBytes))...)
	}
	copy(s.valueBytes[offset:], data)
	if s.hexMode.GetUntracked() {
		s.value.Set(formatHex(s.valueBytes))
	} else {
		s.value.Set(formatUTF8(s.cx, s.valueBytes))
	}
	mode := locales.WithResponse(s.cx)
	if !response {
		mode = locales.WithoutResponse(s.cx)
	}
	s.lastWrite.Set(fmt.Sprintf("%s · %s (offset %d, %s)", formatHex(data), locales.BytesCount(s.cx, strconv.Itoa(len(data))), offset, mode))
	entry := fmt.Sprintf("%s · %s · offset %d · %s", formatClock(time.Now()), formatHex(data), offset, mode)
	next := append([]string{entry}, s.writes.GetUntracked()...)
	if len(next) > 20 {
		next = next[:20]
	}
	s.writes.Set(next)
	return nil
}

func (s *serverPanel) notify() {
	if !s.running.GetUntracked() || s.char == nil {
		s.err.Set(locales.ServerNotifyNotRunning(s.cx))
		return
	}
	data, err := s.currentValueBytes()
	if err != nil {
		s.err.Set(locales.GattValueError(s.cx, err.Error()))
		return
	}
	if err := s.char.Notify(data); err != nil {
		s.err.Set(errorText(s.cx, err))
		s.app.toastError(locales.GattNotificationToast(s.cx), err)
		return
	}
	s.valueBytes = append([]byte(nil), data...)
	s.err.Set("")
	s.notice.Set(locales.ServerNotifySent(s.cx, strconv.Itoa(len(data))))
}

func (a *app) serverCard() core.Node {
	cx := a.cx
	colors := ui.ColorsOf(cx)
	s := a.srv
	return core.View{
		TestID: "gatt-server",
		Style:  ui.CardStyle(cx).Merge(core.Style{Padding: core.All(16), Gap: 12}),
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 10},
				Children: []core.Node{
					core.View{
						Style:     core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 9, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
						StyleFunc: bleFilled(ui.TintsOf(cx).Accent),
						Children:  []core.Node{bleIcon(lucide.Server, 18, colors.Accent)},
					},
					core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(150), Gap: 1}, Children: []core.Node{
						core.Text{Content: locales.ServerTitle(cx), Role: core.RoleHeader,
							Style: core.Style{FontSize: 15, LineHeight: 20, FontWeight: ui.Semibold, Color: colors.Text()}},
						core.Text{Content: locales.ServerSubtitle(cx), Style: core.Style{FontSize: 12, LineHeight: 16}, StyleFunc: bleColored(colors.Muted)},
					}},
					ui.Badge{
						TestID: "srv-badge",
						TextFunc: func() string {
							if s.running.Get() {
								return locales.Active(cx)
							}
							return locales.Stopped(cx)
						},
						VariantFunc: func() ui.BadgeVariant {
							if s.running.Get() {
								return ui.BadgeSuccess
							}
							return ui.BadgeNeutral
						},
					},
				},
			},
			ui.FormSection{
				TestID: "srv-form",
				Children: []core.Node{
					ui.FormField{Title: locales.Service(cx), TestID: "srv-service-row", Input: base.Input{TestID: "srv-service", Placeholder: "180D", Value: s.service.Get, OnChange: s.service.Set}},
					ui.FormField{Title: locales.Characteristic(cx), TestID: "srv-char-row", Input: base.Input{TestID: "srv-char", Placeholder: "2A37", Value: s.charUUID.Get, OnChange: s.charUUID.Set}},
					ui.FormRow{Title: locales.Read(cx), Control: ui.Switch{TestID: "srv-read", Label: locales.Read(cx), Checked: s.propRead.Get, OnChange: s.propRead.Set}},
					ui.FormRow{Title: locales.Write(cx), Control: ui.Switch{TestID: "srv-write", Label: locales.Write(cx), Checked: s.propWrite.Get, OnChange: s.propWrite.Set}},
					ui.FormRow{Title: locales.Notify(cx), Control: ui.Switch{TestID: "srv-notify-prop", Label: locales.Notify(cx), Checked: s.propNotify.Get, OnChange: s.propNotify.Set}},
					ui.FormField{Title: locales.Value(cx), TestID: "srv-value-row", Input: base.Input{TestID: "srv-value", Placeholder: "Hola NSGo", Value: s.value.Get, OnChange: s.value.Set}},
					ui.FormRow{Title: locales.ServerValueHex(cx), Detail: locales.ServerValueHexDetail(cx), Control: ui.Switch{TestID: "srv-hex", Label: locales.ServerValueHex(cx), Checked: s.hexMode.Get, OnChange: s.hexMode.Set}},
				},
			},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				ui.Button{
					Text: locales.ServerStart(cx), Icon: lucide.Play, TestID: "srv-start", Variant: ui.ButtonPrimary, Size: ui.SizeSmall,
					Busy: s.busy.Get,
					Disabled: func() bool {
						return !a.ready() || s.running.Get() || s.busy.Get()
					},
					OnPress: s.start,
				},
				ui.Button{
					Text: locales.Stop(cx), Icon: lucide.Square, TestID: "srv-stop", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
					Disabled: func() bool { return !s.running.Get() || s.busy.Get() },
					OnPress:  s.stop,
				},
				ui.Button{
					Text: locales.Notify(cx), Icon: lucide.Bell, TestID: "srv-notify", Variant: ui.ButtonTinted, Size: ui.SizeSmall,
					Disabled: func() bool { return !s.running.Get() || !s.propNotify.Get() || s.busy.Get() },
					OnPress:  s.notify,
				},
			}},
			core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
				bleTextf(func() string { return s.statusText(cx) }, 12, ui.Regular, colors.Muted),
				core.Show{When: func() bool { return s.notice.Get() != "" }, Then: func(cx *core.Scope) core.Node {
					return bleTextf(s.notice.Get, 12, ui.Regular, ui.ColorsOf(cx).Muted)
				}},
				core.Show{When: func() bool { return s.err.Get() != "" }, Then: func(cx *core.Scope) core.Node {
					return core.View{TestID: "srv-error", Children: []core.Node{bleTextf(s.err.Get, 12, ui.Regular, ui.ColorsOf(cx).Danger)}}
				}},
				core.Show{When: func() bool { return s.lastRead.Get() != "" }, Then: func(cx *core.Scope) core.Node {
					return bleTextf(func() string { return locales.LastRead(cx, s.lastRead.Get()) }, 11.5, ui.Regular, ui.ColorsOf(cx).Muted)
				}},
				core.Show{When: func() bool { return s.lastWrite.Get() != "" }, Then: func(cx *core.Scope) core.Node {
					return bleTextf(func() string { return locales.LastWrite(cx, s.lastWrite.Get()) }, 11.5, ui.Regular, ui.ColorsOf(cx).Muted)
				}},
			}},
			core.Dynamic(func(cx *core.Scope) core.Node {
				writes := s.writes.Get()
				if len(writes) == 0 {
					return core.Group{}
				}
				colors := ui.ColorsOf(cx)
				rows := make([]core.Node, 0, len(writes))
				for _, line := range writes {
					rows = append(rows, core.Text{Content: line, Style: core.Style{FontFamily: ui.Mono, FontSize: 11, LineHeight: 15}, StyleFunc: bleColored(colors.Muted)})
				}
				return core.View{TestID: "srv-writes", Style: core.Style{Gap: 2}, Children: []core.Node{
					bleText(locales.ServerWritesReceived(cx), 11.5, ui.Medium, colors.Muted),
					core.View{Style: core.Style{Gap: 2}, Children: rows},
				}}
			}),
		},
	}
}
