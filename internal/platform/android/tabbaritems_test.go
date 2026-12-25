package android

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTabBarItemsEncodeCanvasIcons(t *testing.T) {
	svg, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 48 24"><path d="M0 12H48" stroke="currentColor" stroke-width="2"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	d := &driver.Drawing{}
	svg.Draw(d, driver.Size{Width: 24, Height: 24}, driver.Color(0xffffffff))
	source := map[string]any{"title": "Home", "icon": "fallback", "testID": "tab-home", "drawing": d, "iconColor": float64(driver.RGB(0xff9500))}
	data, err := tabBarItems([]any{source, map[string]any{"title": "Search", "icon": "android:ic_menu_search"}})
	if err != nil {
		t.Fatal(err)
	}
	var tabs []struct {
		Icon, Drawing, TestID string
		// As ARGB, the opaque orange, 0 without one.
		IconColor int64
	}
	if err := json.Unmarshal(data, &tabs); err != nil {
		t.Fatal(err)
	}
	ops, err := base64.StdEncoding.DecodeString(tabs[0].Drawing)
	if err != nil {
		t.Fatal(err)
	}
	w := &writer{}
	writeDrawing(w, d)
	n := binary.BigEndian.Uint32(w.buf)
	if len(ops) == 0 || !bytes.Equal(ops, w.buf[4:4+n]) {
		t.Fatal("the native icon did not receive the canvas player's operations")
	}
	if tabs[0].IconColor != 0xffff9500 || tabs[1].IconColor != 0 {
		t.Fatalf("icon colors = %#x, %#x, want 0xffff9500 and none", tabs[0].IconColor, tabs[1].IconColor)
	}
	if source["drawing"] != d || tabs[0].Icon != "fallback" || tabs[0].TestID != "tab-home" || tabs[1].Icon != "android:ic_menu_search" || tabs[1].Drawing != "" || tabs[1].TestID != "" {
		t.Fatal("encoding changed the source, test IDs, or resource icons")
	}
}
