package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

type scanStatusKind uint8

const (
	scanStatusIdle scanStatusKind = iota
	scanStatusScanning
	scanStatusStopped
	scanStatusError
)

type scanStatus struct {
	kind    scanStatusKind
	errText string
}

type scanRow struct {
	transport        ble.Transport
	device           ble.DeviceID
	name             string
	rssi             int
	serviceUUIDs     []ble.UUID
	manufacturerData []ble.ManufacturerData
	kind             ble.DeviceKind
	kindIcon         *core.SVG
	connectable      bool
	connectableKnown bool
	lastSeen         time.Time
}

func (r scanRow) key() string { return deviceKey(r.transport, r.device) }

type connRow struct {
	key       string
	attempt   int
	conn      *ble.Connection
	transport ble.Transport
	device    ble.DeviceID
	name      string
	kind      ble.DeviceKind
	kindIcon  *core.SVG
	state     ble.ConnectionState
	err       error
}

type deviceRow struct {
	key              string
	transport        ble.Transport
	device           ble.DeviceID
	name             string
	rssi             int
	serviceUUIDs     []ble.UUID
	manufacturerData []ble.ManufacturerData
	kind             ble.DeviceKind
	kindIcon         *core.SVG
	connectable      bool
	connectableKnown bool
	lastSeen         time.Time
	discovered       bool
	system           bool
	paired           bool
	bonded           bool
	trusted          bool
	systemConnected  bool
}

type rowState struct {
	connected       bool
	connecting      bool
	systemConnected bool
	hasConn         bool
	conn            *ble.Connection
	err             error
}

func (s rowState) state() ble.ConnectionState {
	switch {
	case s.connecting:
		return ble.ConnectionConnecting
	case s.connected:
		return ble.ConnectionConnected
	default:
		return ble.ConnectionDisconnected
	}
}

type app struct {
	cx        *core.Scope
	supported bool
	toaster   *ui.Toaster

	language  *core.Signal[string]
	perm      *core.Signal[core.PermissionStatus]
	powerBusy *core.Signal[bool]
	powerErr  *core.Signal[string]

	scanMode    *core.Signal[scanMode]
	scanStatus  *core.Signal[scanStatus]
	scanActive  *core.Signal[bool]
	scanElapsed *core.Signal[int]
	activeScan  *ble.Scan
	activeID    int
	scanSeq     int
	scanStart   time.Time
	results     *core.Signal[[]scanRow]

	filterName     *core.Signal[string]
	filterServices *core.Signal[string]
	filterCompany  *core.Signal[string]
	filterData     *core.Signal[string]
	filterMask     *core.Signal[string]
	filterKind     *core.Signal[string]

	known       *core.Signal[[]ble.Device]
	devicesSeq  int
	connections *core.Signal[[]connRow]
	nextConn    int

	expandedKey   *core.Signal[string]
	menuOpenKey   *core.Signal[string]
	siblingTarget *core.Signal[string]

	siblingFilterName     *core.Signal[string]
	siblingFilterServices *core.Signal[string]
	siblingFilterCompany  *core.Signal[string]
	siblingFilterData     *core.Signal[string]
	siblingFilterMask     *core.Signal[string]
	siblingFilterKind     *core.Signal[string]

	gatt *gattPanel
	adv  *advPanel
	srv  *serverPanel
}

func newApp(cx *core.Scope) *app {
	lang := rememberLanguage(cx)
	a := &app{
		cx:             cx,
		supported:      ble.Supported(cx),
		toaster:        ui.NewToaster(cx),
		language:       core.NewSignal(cx, lang),
		perm:           core.NewSignal(cx, core.PermissionUnknown),
		powerBusy:      core.NewSignal(cx, false),
		powerErr:       core.NewSignal(cx, ""),
		scanMode:       core.NewSignal(cx, scanBLE),
		scanStatus:     core.NewSignal(cx, scanStatus{kind: scanStatusIdle}),
		scanActive:     core.NewSignal(cx, false),
		scanElapsed:    core.NewSignal(cx, 0),
		results:        core.NewSignalFunc(cx, []scanRow(nil), nil),
		filterName:     core.NewSignal(cx, ""),
		filterServices: core.NewSignal(cx, ""),
		filterCompany:  core.NewSignal(cx, ""),
		filterData:     core.NewSignal(cx, ""),
		filterMask:     core.NewSignal(cx, ""),
		filterKind:     core.NewSignal(cx, ""),
		known:          core.NewSignalFunc(cx, []ble.Device(nil), nil),
		connections:    core.NewSignalFunc(cx, []connRow(nil), nil),
		expandedKey:    core.NewSignal(cx, ""),
		menuOpenKey:    core.NewSignal(cx, ""),
		siblingTarget:  core.NewSignal(cx, ""),

		siblingFilterName:     core.NewSignal(cx, ""),
		siblingFilterServices: core.NewSignal(cx, ""),
		siblingFilterCompany:  core.NewSignal(cx, ""),
		siblingFilterData:     core.NewSignal(cx, ""),
		siblingFilterMask:     core.NewSignal(cx, ""),
		siblingFilterKind:     core.NewSignal(cx, ""),
	}
	a.gatt = newGattPanel(cx, a)
	a.adv = newAdvPanel(cx, a)
	a.srv = newServerPanel(cx, a)
	a.refreshPermission()
	ble.OnDevicesChange(cx, func(list []ble.Device) {
		a.known.Set(list)
	})
	ble.OnStateChange(cx, a.onAdapterState)
	if a.supported {
		a.refreshDevices()
	}
	return a
}

func (a *app) refreshPermission() {
	a.cx.PermissionStatus(core.PermissionBluetooth, func(st core.PermissionStatus) {
		a.perm.Set(st)
	})
}

func (a *app) requestPermission() {
	a.cx.RequestPermission(core.PermissionBluetooth, func(st core.PermissionStatus) {
		a.perm.Set(st)
		if st.Allowed() {
			a.refreshDevices()
			a.toast(ui.ToastSuccess, locales.PermissionGranted(a.cx), "")
		}
	})
}

func (a *app) openPermissionSettings() {
	a.cx.OpenPermissionSettings(core.PermissionBluetooth, nil)
}

func (a *app) toast(kind ui.ToastType, title, desc string) {
	if a.toaster == nil {
		return
	}
	a.toaster.Show(ui.ToastContent{Type: kind, Title: title, Description: desc})
}

func (a *app) toastError(title string, err error) {
	if err == nil {
		return
	}
	a.toast(ui.ToastError, title, errorText(a.cx, err))
}

func (a *app) setPower(on bool) {
	if !a.supported || a.powerBusy.GetUntracked() {
		return
	}
	a.powerBusy.Set(true)
	a.powerErr.Set("")
	err := ble.SetPowered(a.cx, on, func(err error) {
		a.powerBusy.Set(false)
		if err != nil {
			a.powerErr.Set(errorText(a.cx, err))
			a.toastError(locales.Bluetooth(a.cx), err)
			return
		}
		if on {
			a.toast(ui.ToastSuccess, locales.BluetoothOnToast(a.cx), locales.AdapterOn(a.cx))
		} else {
			a.toast(ui.ToastInfo, locales.BluetoothOffToast(a.cx), locales.AdapterOff(a.cx))
		}
		a.refreshDevices()
	})
	if err != nil {
		a.powerBusy.Set(false)
		a.powerErr.Set(errorText(a.cx, err))
		a.toastError(locales.Bluetooth(a.cx), err)
	}
}

func (a *app) onAdapterState(st ble.AdapterState) {
	if st != ble.AdapterPoweredOn {
		if a.activeScan != nil {
			a.stopScan()
		}
		a.adv.onAdapterState(st)
		a.srv.onAdapterState(st)
		return
	}
	a.refreshDevices()
}

func (a *app) ready() bool {
	return a.supported && ble.State(a.cx) == ble.AdapterPoweredOn
}

func (a *app) refreshDevices() {
	if !a.supported {
		return
	}
	a.devicesSeq++
	seq := a.devicesSeq
	if err := ble.Devices(a.cx, func(list []ble.Device, err error) {
		if seq != a.devicesSeq || err != nil {
			return
		}
		a.known.Set(list)
	}); err != nil {
		return
	}
}

func deviceKey(t ble.Transport, id ble.DeviceID) string {
	return fmt.Sprintf("%d:%s", t, id)
}

func (a *app) connFor(key string) (connRow, bool) {
	for _, c := range a.connections.Get() {
		if c.key == key {
			return c, true
		}
	}
	return connRow{}, false
}

func (a *app) stateFor(r deviceRow) rowState {
	if c, ok := a.connFor(r.key); ok {
		return rowState{
			connected:       c.state == ble.ConnectionConnected,
			connecting:      c.state == ble.ConnectionConnecting,
			systemConnected: r.systemConnected,
			hasConn:         true,
			conn:            c.conn,
			err:             c.err,
		}
	}
	return rowState{connected: r.systemConnected, systemConnected: r.systemConnected}
}

func (a *app) knownDeviceRows() []deviceRow {
	known := a.known.Get()
	results := a.results.Get()
	conns := a.connections.Get()
	resByID := make(map[string]scanRow, len(results))
	for _, res := range results {
		resByID[string(res.device)] = res
	}
	rows := make([]deviceRow, 0, len(known))
	seen := make(map[string]bool, len(known))
	for _, d := range known {
		id := string(d.DeviceID)
		if seen[id] {
			continue
		}
		seen[id] = true
		key := deviceKey(d.Transport, d.DeviceID)
		r := deviceRow{
			key:             key,
			transport:       d.Transport,
			device:          d.DeviceID,
			name:            d.Name,
			rssi:            d.RSSI,
			kind:            d.Kind,
			kindIcon:        d.KindIcon,
			system:          true,
			paired:          d.Paired,
			bonded:          d.Bonded,
			trusted:         d.Trusted,
			systemConnected: d.Connected,
		}
		if res, ok := resByID[string(d.DeviceID)]; ok {
			mergeScanIntoDevice(&r, res)
		}
		rows = append(rows, r)
	}
	sortDeviceRows(rows, conns, false)
	return rows
}

func (a *app) scanDeviceRows() []deviceRow {
	results := a.results.Get()
	known := a.known.Get()
	conns := a.connections.Get()
	knownIDs := make(map[string]bool, len(known))
	for _, d := range known {
		knownIDs[string(d.DeviceID)] = true
	}
	rows := make([]deviceRow, 0, len(results))
	index := make(map[string]int, len(results))
	for _, res := range results {
		id := string(res.device)
		if knownIDs[id] {
			continue
		}
		if i, ok := index[id]; ok {
			mergeScanIntoDevice(&rows[i], res)
			continue
		}
		index[id] = len(rows)
		rows = append(rows, deviceRow{
			key:              res.key(),
			transport:        res.transport,
			device:           res.device,
			name:             res.name,
			rssi:             res.rssi,
			serviceUUIDs:     res.serviceUUIDs,
			manufacturerData: res.manufacturerData,
			kind:             res.kind,
			kindIcon:         res.kindIcon,
			connectable:      res.connectable,
			connectableKnown: res.connectableKnown,
			lastSeen:         res.lastSeen,
			discovered:       true,
		})
	}
	for _, c := range conns {
		id := string(c.device)
		if knownIDs[id] {
			continue
		}
		if i, ok := index[id]; ok {
			if rows[i].name == "" && c.name != "" {
				rows[i].name = c.name
			}
			continue
		}
		if c.state == ble.ConnectionDisconnected {
			continue
		}
		index[id] = len(rows)
		rows = append(rows, deviceRow{
			key:       c.key,
			transport: c.transport,
			device:    c.device,
			name:      c.name,
			kind:      c.kind,
			kindIcon:  c.kindIcon,
		})
	}
	sortDeviceRows(rows, conns, true)
	return rows
}

func mergeScanIntoDevice(r *deviceRow, res scanRow) {
	if r.name == "" && res.name != "" {
		r.name = res.name
	}
	if r.rssi == 0 && res.rssi != 0 {
		r.rssi = res.rssi
	}
	if len(res.serviceUUIDs) > 0 {
		r.serviceUUIDs = res.serviceUUIDs
	}
	if len(res.manufacturerData) > 0 {
		r.manufacturerData = res.manufacturerData
	}
	if res.kind != ble.DeviceKindUnknown {
		r.kind = res.kind
	}
	if res.kindIcon != nil {
		r.kindIcon = res.kindIcon
	}
	if res.connectableKnown {
		r.connectable = res.connectable
		r.connectableKnown = true
	}
	r.lastSeen = res.lastSeen
	r.discovered = true
}

func sortDeviceRows(rows []deviceRow, conns []connRow, byRSSI bool) {
	connByKey := make(map[string]connRow, len(conns))
	for _, c := range conns {
		connByKey[c.key] = c
	}
	rank := func(r deviceRow) int {
		if c, ok := connByKey[r.key]; ok {
			if c.state == ble.ConnectionConnected {
				return 0
			}
			if c.state == ble.ConnectionConnecting {
				return 1
			}
		} else if r.systemConnected {
			return 0
		}
		return 2
	}
	slices.SortStableFunc(rows, func(x, y deviceRow) int {
		xr, yr := rank(x), rank(y)
		if xr != yr {
			return xr - yr
		}
		if byRSSI && xr == 2 && x.rssi != y.rssi {
			if x.rssi > y.rssi {
				return -1
			}
			return 1
		}
		xn, yn := strings.ToLower(x.name), strings.ToLower(y.name)
		if xn != yn {
			return strings.Compare(xn, yn)
		}
		return strings.Compare(x.key, y.key)
	})
}

func (a *app) connectDevice(r deviceRow) {
	st := a.stateFor(r)
	if st.connected || st.connecting {
		return
	}
	if !a.ready() {
		a.toast(ui.ToastWarning, locales.BluetoothNotOn(a.cx), "")
		return
	}
	a.nextConn++
	attempt := a.nextConn
	next := append([]connRow(nil), a.connections.GetUntracked()...)
	found := false
	row := connRow{
		key:       r.key,
		attempt:   attempt,
		transport: r.transport,
		device:    r.device,
		name:      r.name,
		kind:      r.kind,
		kindIcon:  r.kindIcon,
		state:     ble.ConnectionConnecting,
	}
	for i := range next {
		if next[i].key == r.key {
			next[i] = row
			found = true
			break
		}
	}
	if !found {
		next = append(next, row)
	}
	a.connections.Set(next)
	opts := ble.ConnectionOptions{
		Transport: r.transport,
		Timeout:   20 * time.Second,
		OnState: func(state ble.ConnectionState, err error) {
			a.updateConnection(r.key, attempt, func(c *connRow) {
				c.state = state
				c.err = err
			})
			if state == ble.ConnectionConnected {
				a.toast(ui.ToastSuccess, locales.Connected(a.cx), displayName(a.cx, r.name))
			}
			if state == ble.ConnectionDisconnected && err != nil {
				a.toastError(locales.ConnectionTitle(a.cx), err)
			}
			if state != ble.ConnectionConnecting {
				a.refreshDevices()
				a.gatt.onConnectionState(r.key, state, err)
			}
		},
	}
	var conn *ble.Connection
	var err error
	conn, err = ble.Connect(a.cx, r.device, opts)
	if err != nil {
		a.updateConnection(r.key, attempt, func(c *connRow) {
			c.state = ble.ConnectionDisconnected
			c.err = err
		})
		a.toastError(locales.ConnectionTitle(a.cx), err)
		a.gatt.onConnectionState(r.key, ble.ConnectionDisconnected, err)
		return
	}
	if conn == nil {
		a.updateConnection(r.key, attempt, func(c *connRow) {
			c.state = ble.ConnectionDisconnected
			c.err = ble.ErrClosed
		})
		a.gatt.onConnectionState(r.key, ble.ConnectionDisconnected, ble.ErrClosed)
		return
	}
	a.updateConnection(r.key, attempt, func(c *connRow) {
		c.conn = conn
	})
}

func (a *app) updateConnection(key string, attempt int, fn func(*connRow)) {
	next := append([]connRow(nil), a.connections.GetUntracked()...)
	for i := range next {
		if next[i].key == key && next[i].attempt == attempt {
			fn(&next[i])
			a.connections.Set(next)
			return
		}
	}
}

func (a *app) connectOrDisconnect(r deviceRow) {
	st := a.stateFor(r)
	if st.connecting {
		return
	}
	if st.connected {
		if st.conn != nil {
			st.conn.Close()
		} else if st.systemConnected {
			a.disconnectSystem(r)
		}
		return
	}
	a.connectDevice(r)
}

func (a *app) disconnectSystem(r deviceRow) {
	if !a.ready() {
		return
	}
	err := ble.Disconnect(a.cx, r.device, func(err error) {
		if err != nil {
			a.toastError(locales.DisconnectionTitle(a.cx), err)
		}
		a.refreshDevices()
	})
	if err != nil {
		a.toastError(locales.DisconnectionTitle(a.cx), err)
	}
}

func (a *app) cancelConnection(key string) {
	c, ok := a.connFor(key)
	if !ok {
		return
	}
	if c.conn != nil {
		c.conn.Cancel()
	}
	a.updateConnection(key, c.attempt, func(r *connRow) {
		r.state = ble.ConnectionDisconnected
		r.err = nil
	})
	a.refreshDevices()
}

func (a *app) disconnectDevice(r deviceRow) {
	if !a.ready() {
		a.toast(ui.ToastWarning, locales.BluetoothNotOn(a.cx), "")
		return
	}
	err := ble.Disconnect(a.cx, r.device, func(err error) {
		if err != nil {
			a.toastError(locales.DisconnectionTitle(a.cx), err)
		}
		a.refreshDevices()
	})
	if err != nil {
		a.toastError(locales.DisconnectionTitle(a.cx), err)
	}
}

func (a *app) forgetDevice(r deviceRow) {
	if !a.ready() {
		a.toast(ui.ToastWarning, locales.BluetoothNotOn(a.cx), "")
		return
	}
	err := ble.Forget(a.cx, r.device, func(err error) {
		if err != nil {
			a.toastError(locales.DisconnectionTitle(a.cx), err)
			a.refreshDevices()
			return
		}
		a.dropDeviceConnections(r.device)
		a.refreshDevices()
	})
	if err != nil {
		a.toastError(locales.DisconnectionTitle(a.cx), err)
	}
}

func (a *app) dropDeviceConnections(device ble.DeviceID) {
	rows := a.connections.GetUntracked()
	next := make([]connRow, 0, len(rows))
	for _, r := range rows {
		if r.device != device {
			next = append(next, r)
		}
	}
	if len(next) != len(rows) {
		a.connections.Set(next)
	}
}

func (a *app) removeConnection(key string) {
	rows := a.connections.GetUntracked()
	var conn *ble.Connection
	next := make([]connRow, 0, len(rows))
	for _, r := range rows {
		if r.key == key {
			conn = r.conn
			continue
		}
		next = append(next, r)
	}
	if len(next) == len(rows) {
		return
	}
	a.connections.Set(next)
	if conn != nil {
		conn.Close()
	}
	a.refreshDevices()
}

func (a *app) openGATTFor(r deviceRow) {
	if r.transport != ble.TransportLE {
		a.toast(ui.ToastInfo, locales.GattInspectorTitle(a.cx), locales.GattOnlyBLE(a.cx))
		return
	}
	st := a.stateFor(r)
	if !st.connected || st.conn == nil {
		a.toast(ui.ToastInfo, locales.GattInspectorTitle(a.cx), locales.GattConnectHint(a.cx))
		return
	}
	if !a.gatt.openFor(r.key, r.name) {
		a.toast(ui.ToastWarning, locales.GattInspectorTitle(a.cx), locales.GattUnavailable(a.cx))
	}
}

func (a *app) toggleDetails(key string) {
	if a.expandedKey.GetUntracked() == key {
		a.expandedKey.Set("")
		return
	}
	a.expandedKey.Set(key)
}

func (a *app) copyID(r deviceRow) {
	a.cx.SetClipboard(string(r.device))
	a.toast(ui.ToastSuccess, locales.IdCopied(a.cx), string(r.device))
}
