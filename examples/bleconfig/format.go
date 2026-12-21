package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
)

func adapterStateText(cx *core.Scope, s ble.AdapterState) string {
	switch s {
	case ble.AdapterPoweredOn:
		return locales.AdapterOn(cx)
	case ble.AdapterPoweredOff:
		return locales.AdapterOff(cx)
	case ble.AdapterUnauthorized:
		return locales.AdapterDenied(cx)
	case ble.AdapterUnsupported:
		return locales.AdapterUnsupported(cx)
	default:
		return locales.AdapterUnknown(cx)
	}
}

func transportText(cx *core.Scope, t ble.Transport) string {
	if t == ble.TransportClassic {
		return locales.TransportClassic(cx)
	}
	return "BLE"
}

func connectionStateText(cx *core.Scope, state ble.ConnectionState, err error, system bool, paired, bonded, trusted bool) string {
	switch state {
	case ble.ConnectionConnected:
		return locales.Connected(cx)
	case ble.ConnectionConnecting:
		return locales.Connecting(cx)
	default:
		if err != nil {
			return locales.ConnectionError(cx)
		}
		if system && (paired || bonded || trusted) {
			return locales.Remembered(cx)
		}
		return locales.Disconnected(cx)
	}
}

func displayName(cx *core.Scope, name string) string {
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		return trimmed
	}
	return locales.UnnamedDevice(cx)
}

func shortDeviceID(id ble.DeviceID) string {
	s := string(id)
	const limit = 17
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "…"
}

func testIDPart(s string) string {
	return strings.NewReplacer(":", "-", "/", "-", " ", "-").Replace(s)
}

func signalLevel(rssi int) int {
	if rssi == 0 {
		return 0
	}
	switch {
	case rssi >= -55:
		return 4
	case rssi >= -67:
		return 3
	case rssi >= -78:
		return 2
	default:
		return 1
	}
}

func rssiText(cx *core.Scope, rssi int) string {
	if rssi == 0 {
		return locales.NoRSSI(cx)
	}
	return fmt.Sprintf("%d dBm", rssi)
}

func formatHex(data []byte) string {
	if len(data) == 0 {
		return "—"
	}
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, " ")
}

func formatUTF8(cx *core.Scope, data []byte) string {
	if len(data) == 0 {
		return "—"
	}
	if !utf8.Valid(data) {
		return locales.BinaryBytes(cx, strconv.Itoa(len(data)))
	}
	var b strings.Builder
	for _, r := range string(data) {
		if unicode.IsPrint(r) || r == '\n' || r == '\r' || r == '\t' {
			b.WriteRune(r)
		} else {
			b.WriteRune('.')
		}
	}
	return b.String()
}

func parseHex(cx *core.Scope, s string) ([]byte, error) {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsSpace(r) || r == ',' || r == ':' || r == '-' || r == '_':
			continue
		default:
			b.WriteRune(r)
		}
	}
	clean := strings.TrimSpace(b.String())
	clean = strings.TrimPrefix(clean, "0x")
	clean = strings.TrimPrefix(clean, "0X")
	if clean == "" {
		return nil, nil
	}
	if len(clean)%2 != 0 {
		return nil, errors.New(locales.ErrOddHex(cx))
	}
	out, err := hex.DecodeString(clean)
	if err != nil {
		return nil, errors.New(locales.ErrInvalidHex(cx, err.Error()))
	}
	return out, nil
}

func parseUUIDList(cx *core.Scope, s string) ([]ble.UUID, error) {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || unicode.IsSpace(r)
	})
	out := make([]ble.UUID, 0, len(parts))
	for _, part := range parts {
		u, err := ble.ParseUUID(part)
		if err != nil {
			return nil, errors.New(locales.ErrInvalidUUID(cx, part))
		}
		out = append(out, u)
	}
	return out, nil
}

func parseCompanyID(cx *core.Scope, s string) (uint16, error) {
	clean := strings.TrimSpace(s)
	if clean == "" {
		return 0, errors.New(locales.ErrEmptyCompany(cx))
	}
	clean = strings.TrimPrefix(clean, "0x")
	clean = strings.TrimPrefix(clean, "0X")
	if clean == "" {
		return 0, errors.New(locales.ErrEmptyCompany(cx))
	}
	v, err := strconv.ParseUint(clean, 16, 16)
	if err != nil {
		return 0, errors.New(locales.ErrInvalidCompany(cx, s))
	}
	return uint16(v), nil
}

func formatManufacturer(data []ble.ManufacturerData) string {
	if len(data) == 0 {
		return ""
	}
	parts := make([]string, len(data))
	for i, d := range data {
		if len(d.Data) == 0 {
			parts[i] = fmt.Sprintf("0x%04X", d.CompanyID)
			continue
		}
		parts[i] = fmt.Sprintf("0x%04X: %s", d.CompanyID, formatHex(d.Data))
	}
	return strings.Join(parts, " · ")
}

func formatUUIDs(uuids []ble.UUID) string {
	if len(uuids) == 0 {
		return ""
	}
	parts := make([]string, len(uuids))
	for i, u := range uuids {
		parts[i] = u.String()
	}
	return strings.Join(parts, ", ")
}

func propertiesText(cx *core.Scope, props ble.Properties) string {
	var out []string
	if props&ble.PropertyRead != 0 {
		out = append(out, "Read")
	}
	if props&ble.PropertyWrite != 0 {
		out = append(out, "Write")
	}
	if props&ble.PropertyWriteWithoutResponse != 0 {
		out = append(out, "WriteNoResp")
	}
	if props&ble.PropertyNotify != 0 {
		out = append(out, "Notify")
	}
	if props&ble.PropertyIndicate != 0 {
		out = append(out, "Indicate")
	}
	if len(out) == 0 {
		return locales.NoProperties(cx)
	}
	return strings.Join(out, " · ")
}

func formatClock(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("15:04:05")
}

func errorText(cx *core.Scope, err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if strings.Contains(msg, "pairing timed out") {
		return locales.ErrPairingTimeout(cx)
	}
	switch {
	case errors.Is(err, ble.ErrUnsupported):
		return locales.ErrUnsupported(cx)
	case errors.Is(err, ble.ErrDenied), core.ErrorCode(err) == core.CodeAccessDenied:
		return locales.ErrDenied(cx)
	case errors.Is(err, ble.ErrPoweredOff):
		return locales.ErrPoweredOff(cx)
	case errors.Is(err, ble.ErrBusy):
		return locales.ErrBusy(cx)
	case errors.Is(err, ble.ErrTimeout):
		return locales.ErrTimeout(cx)
	case errors.Is(err, ble.ErrDisconnected):
		return locales.ErrDisconnected(cx)
	case errors.Is(err, ble.ErrClosed):
		return locales.ErrClosed(cx)
	case errors.Is(err, ble.ErrUnknownDevice):
		return locales.ErrUnknownDevice(cx)
	case errors.Is(err, ble.ErrNotFound):
		return locales.ErrNotFound(cx)
	case errors.Is(err, ble.ErrNotAllowed):
		return locales.ErrNotAllowed(cx)
	case errors.Is(err, ble.ErrInvalidOptions):
		return locales.ErrInvalidOptions(cx)
	case errors.Is(err, ble.ErrPayloadTooLarge):
		return locales.ErrPayloadTooLarge(cx)
	}
	switch {
	case strings.Contains(msg, "AuthenticationTimeout"), strings.Contains(msg, "AuthenticationFailed"),
		strings.Contains(msg, "AuthenticationRejected"), strings.Contains(msg, "ConnectionAttemptFailed"),
		strings.Contains(msg, "br-connection-page-timeout"):
		return locales.ErrPairingFailed(cx)
	case strings.Contains(msg, "br-connection-key-missing"):
		return locales.ErrPairingKeyMissing(cx)
	case strings.Contains(msg, "br-connection-profile-unavailable"):
		return locales.ErrNoClassicProfile(cx)
	case strings.Contains(msg, "br-connection-create-socket"):
		return locales.ErrClassicSocket(cx)
	default:
		return msg
	}
}

func bleText(content string, size core.Points, weight core.FontWeight, c func() core.Color) core.Text {
	return core.Text{
		Content: content,
		Style:   core.Style{FontSize: size, FontWeight: weight},
		StyleFunc: func() core.Style {
			return core.Style{}.WithColor(c())
		},
	}
}

func bleTextf(fn func() string, size core.Points, weight core.FontWeight, c func() core.Color) core.Text {
	t := bleText("", size, weight, c)
	t.ContentFunc = fn
	return t
}

func bleIcon(svg func() *core.SVG, size core.Points, tint func() core.Color) core.Icon {
	return core.Icon{
		SVG:   svg(),
		Style: core.Style{Width: core.Pt(size), Height: core.Pt(size)},
		StyleFunc: func() core.Style {
			return core.Style{}.WithColor(tint())
		},
	}
}

func bleColored(c func() core.Color) func() core.Style {
	return func() core.Style { return core.Style{}.WithColor(c()) }
}

func bleFilled(c func() core.Color) func() core.Style {
	return func() core.Style { return core.Style{}.WithBg(c()) }
}
