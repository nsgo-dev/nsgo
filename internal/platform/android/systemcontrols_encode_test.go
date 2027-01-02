package android

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestARGBColor(t *testing.T) {
	if got := argbColor(driver.Color(0)); got != 0 {
		t.Fatalf("argbColor(0) = %#x, want 0", got)
	}
	if got := argbColor(driver.RGB(0x6750a4)); got != 0xff6750a4 {
		t.Fatalf("argbColor(RGB) = %#x, want 0xff6750a4", got)
	}
	if got := argbColor(driver.RGBA(0x1d1b20, 0.5)); got != 0x801d1b20 {
		t.Fatalf("argbColor(RGBA) = %#x, want 0x801d1b20", got)
	}
	if got := argbColor(float64(driver.RGB(0xd0bcff))); got != 0xffd0bcff {
		t.Fatalf("argbColor(float64) = %#x, want 0xffd0bcff", got)
	}
}

func TestEncodeButtonIconAndSegmentItems(t *testing.T) {
	mono, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none"><path d="M4 12H20" stroke="currentColor" stroke-width="2"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	colorSVG, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect width="12" height="24" fill="#ff0000"/><rect x="12" width="12" height="24" fill="#00ff00"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}

	drawing, template := encodeButtonIcon(driver.MenuIcon{SVG: mono}, true)
	if !template || drawing == "" {
		t.Fatalf("mono icon = (len=%d, template=%v), want non-empty template", len(drawing), template)
	}
	if ops, err := base64.StdEncoding.DecodeString(drawing); err != nil || len(ops) == 0 {
		t.Fatalf("invalid base64 drawing ops: %v (len=%d)", err, len(ops))
	}

	drawing, template = encodeButtonIcon(driver.MenuIcon{SVG: colorSVG}, true)
	if template || drawing == "" {
		t.Fatalf("multi-color icon = (len=%d, template=%v), want non-empty non-template", len(drawing), template)
	}

	emptyDrawing, emptyTemplate := encodeButtonIcon(driver.MenuIcon{}, true)
	if emptyDrawing != "" || !emptyTemplate {
		t.Fatalf("empty icon = (%q, %v), want empty true", emptyDrawing, emptyTemplate)
	}

	raw, err := encodeSegmentItems([]driver.SegmentItem{
		{Title: "Day", Icon: driver.MenuIcon{SVG: mono}},
		{Title: "Week", Disabled: true},
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	var got []struct {
		Title        string `json:"title"`
		Drawing      string `json:"drawing"`
		IconTemplate bool   `json:"iconTemplate"`
		Disabled     bool   `json:"disabled"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Title != "Day" || got[0].Drawing == "" || !got[0].IconTemplate || got[0].Disabled ||
		got[1].Title != "Week" || got[1].Drawing != "" || !got[1].Disabled {
		t.Fatalf("encoded segments = %+v", got)
	}
}
