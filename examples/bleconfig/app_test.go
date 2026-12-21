package main

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain hands the main thread to the platform under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

func startApp(t *testing.T, w, h core.Points) (*nsgotest.App, *core.Scope) {
	t.Helper()
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return Root(cx)
	}, nsgotest.Size(w, h))
	return app, scope
}

func TestRendersSingleBluetoothWorkbench(t *testing.T) {
	app, _ := startApp(t, 820, 900)
	if !app.Exists("id:bleconfig") {
		t.Fatal("missing root")
	}
	for _, id := range []string{
		"id:header", "id:power", "id:adapter-state",
		"id:scan-card", "id:scan-mode", "id:scan-mode-ble", "id:scan-mode-classic", "id:scan-mode-all",
		"id:scan-status", "id:stop", "id:filters", "id:filter-name", "id:filter-services",
		"id:known-devices-section", "id:known-devices", "id:refresh-devices",
		"id:results-section", "id:scan-results",
		"id:advertising", "id:adv-name", "id:adv-start", "id:adv-stop",
		"id:gatt-server", "id:srv-service", "id:srv-start", "id:srv-notify",
	} {
		if !app.Exists(id) {
			t.Errorf("missing %s", id)
		}
	}
	if got := app.Find("id:scan-status").Text; got != "Idle" {
		t.Errorf("initial scan status = %q, want Idle", got)
	}
	if app.Enabled("id:stop") {
		t.Error("Detener is enabled with no active scan")
	}
	if app.Enabled("id:adv-stop") {
		t.Error("adv-stop is enabled with no active advertising")
	}
	app.Type("id:adv-name", " 2")
	if got := app.Find("id:adv-name").Text; !strings.Contains(got, "2") {
		t.Fatalf("advertising name input did not update: %q", got)
	}
	if app.Enabled("id:srv-stop") {
		t.Error("srv-stop is enabled with no active server")
	}
	if app.Enabled("id:srv-notify") {
		t.Error("srv-notify is enabled with no active server")
	}

	// Scan mode tabs update the description without leaving the screen.
	app.Press("id:scan-mode-classic")
	if !app.Exists(`text:"Discover Classic Bluetooth (BR/EDR) devices."`) {
		t.Error("selecting Classic did not update the scan description")
	}
	app.Press("id:scan-mode-all")
	if !app.Exists(`text:"BLE advertisements and Classic discovery together."`) {
		t.Error("selecting BLE + Classic did not update the scan description")
	}
	app.Press("id:scan-mode-ble")
	if !app.Exists(`text:"Discover Bluetooth Low Energy advertisements."`) {
		t.Error("selecting BLE did not update the scan description")
	}

	// Filters are directly editable on the scan card and validate inline.
	for _, id := range []string{"id:filter-name", "id:filter-services", "id:filter-company", "id:filter-data", "id:filter-mask"} {
		if !app.Exists(id) {
			t.Fatalf("missing filter input %s", id)
		}
	}
	app.Type("id:filter-services", "not-a-uuid")
	if !app.Exists("id:filter-error-text") {
		t.Fatal("invalid service UUID did not show a filter error")
	}
	if app.Enabled("id:scan") {
		t.Error("scan actions stayed enabled with invalid filters")
	}
	app.Press("id:filter-clear")
	if app.Exists("id:filter-error-text") {
		t.Error("clearing filters did not clear the filter error")
	}
}

func TestResponsiveSingleScreen(t *testing.T) {
	app, _ := startApp(t, 1100, 900)
	left := app.Find("id:left-column").Frame
	right := app.Find("id:right-column").Frame
	if right.Origin.X <= left.Origin.X {
		t.Fatalf("wide layout did not place the peripheral column beside the scan column: left.x=%v right.x=%v", left.Origin.X, right.Origin.X)
	}
	if abs(right.Origin.Y-left.Origin.Y) > 1 {
		t.Fatalf("wide columns are not top aligned: left.y=%v right.y=%v", left.Origin.Y, right.Origin.Y)
	}

	app.Resize(420, 900)
	left = app.Find("id:left-column").Frame
	right = app.Find("id:right-column").Frame
	if abs(right.Origin.X-left.Origin.X) > 1 || right.Origin.Y <= left.Origin.Y {
		t.Fatalf("compact layout did not stack the columns: left=(%v,%v) right=(%v,%v)", left.Origin.X, left.Origin.Y, right.Origin.X, right.Origin.Y)
	}
	for _, id := range []string{"id:scan-card", "id:known-devices-section", "id:results-section", "id:advertising", "id:gatt-server"} {
		if !app.Exists(id) {
			t.Errorf("compact layout lost %s", id)
		}
	}

	app.Resize(1000, 900)
	left = app.Find("id:left-column").Frame
	right = app.Find("id:right-column").Frame
	if right.Origin.X <= left.Origin.X {
		t.Fatalf("resizing back to wide did not restore two columns: left.x=%v right.x=%v", left.Origin.X, right.Origin.X)
	}
}

func abs(v core.Points) core.Points {
	if v < 0 {
		return -v
	}
	return v
}

func TestFormattingAndValidationHelpers(t *testing.T) {
	_, cx := startApp(t, 820, 900)
	if got := formatHex([]byte{0x0a, 0xff, 0x01}); got != "0A FF 01" {
		t.Fatalf("formatHex = %q", got)
	}
	if got := formatHex(nil); got != "—" {
		t.Fatalf("formatHex(nil) = %q", got)
	}
	data, err := parseHex(cx, "0x0a ff:01")
	if err != nil || string(data) != "\x0a\xff\x01" {
		t.Fatalf("parseHex = %x, %v", data, err)
	}
	if _, err := parseHex(cx, "abc"); err == nil {
		t.Fatal("parseHex accepted odd-length input")
	}
	if got := formatUTF8(cx, []byte("hola\x00")); got != "hola." {
		t.Fatalf("formatUTF8 = %q", got)
	}
	if got := formatUTF8(cx, []byte{0xff, 0xfe}); got != "(2 binary bytes)" {
		t.Fatalf("formatUTF8 binary = %q", got)
	}
	uuids, err := parseUUIDList(cx, "180D, 180F 2A37")
	if err != nil || len(uuids) != 3 {
		t.Fatalf("parseUUIDList = %v, %v", uuids, err)
	}
	if _, err := parseUUIDList(cx, "180D, nope"); err == nil {
		t.Fatal("parseUUIDList accepted an invalid UUID")
	}
	if id, err := parseCompanyID(cx, "0x004C"); err != nil || id != 0x004C {
		t.Fatalf("parseCompanyID = %x, %v", id, err)
	}
	if _, err := parseCompanyID(cx, "zz"); err == nil {
		t.Fatal("parseCompanyID accepted invalid hex")
	}
	if got := rssiText(cx, 0); got != "no RSSI" {
		t.Fatalf("rssiText(0) = %q", got)
	}
	if got := rssiText(cx, -50); got != "-50 dBm" {
		t.Fatalf("rssiText(-50) = %q", got)
	}
	if signalLevel(-50) != 4 || signalLevel(-70) != 2 || signalLevel(0) != 0 {
		t.Fatalf("signalLevel unexpected: %d %d %d", signalLevel(-50), signalLevel(-70), signalLevel(0))
	}
	if got := propertiesText(cx, ble.PropertyRead|ble.PropertyNotify); got != "Read · Notify" {
		t.Fatalf("propertiesText = %q", got)
	}
	if got := connectionStateText(cx, ble.ConnectionConnected, nil, false, false, false, false); got != "Connected" {
		t.Fatalf("connectionStateText connected = %q", got)
	}
	if got := connectionStateText(cx, ble.ConnectionDisconnected, nil, true, true, false, false); got != "Remembered" {
		t.Fatalf("connectionStateText remembered = %q", got)
	}
	if got := errorText(cx, ble.ErrPayloadTooLarge); got != "The value exceeds the write limit" {
		t.Fatalf("errorText payload = %q", got)
	}
	if got := formatClock(time.Date(2026, 12, 20, 9, 5, 7, 0, time.UTC)); got != "09:05:07" {
		t.Fatalf("formatClock = %q", got)
	}
}

func TestLanguageSelectorSwitchesLanguages(t *testing.T) {
	app, _ := startApp(t, 820, 900)
	app.Press("id:language")
	for _, tag := range languageTags {
		if !app.Exists("id:language-" + testIDPart(tag)) {
			t.Fatalf("language selector is missing %s", tag)
		}
	}
	app.Press("id:language-es")
	if got := app.Find("id:scan-status").Text; got != "Inactivo" {
		t.Fatalf("Spanish scan status = %q, want Inactivo", got)
	}
	if !app.Exists(`text:"Dispositivos conocidos"`) {
		t.Fatal("switching to Spanish did not translate the known devices card")
	}
	if got, _ := app.Storage().GetItem(languageKey); got != "es" {
		t.Fatalf("stored language = %q, want es", got)
	}

	app.Press("id:language")
	app.Press("id:language-ja")
	if got := app.Find("id:scan-status").Text; got != "待機中" {
		t.Fatalf("Japanese scan status = %q, want 待機中", got)
	}
	if !app.Exists(`text:"既知のデバイス"`) {
		t.Fatal("switching to Japanese did not translate the known devices card")
	}

	app.Press("id:language")
	app.Press("id:language-en")
	if got := app.Find("id:scan-status").Text; got != "Idle" {
		t.Fatalf("English scan status = %q, want Idle", got)
	}
}
