//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSystemControlsViewPropsAndEvents(t *testing.T) {
	svg, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none"><path d="M4 12H20" stroke="currentColor" stroke-width="2"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("button", func(t *testing.T) {
		var emitted string
		cx := driver.NewNativeContext(func(name string, _ any) { emitted = name }, func(driver.Size) {})
		b := &systemButton{cx: cx}
		if b.View() != "dev.oneo.nsgo.SystemButton" {
			t.Fatalf("View = %v", b.View())
		}
		if props := b.ViewProps("tint", driver.RGB(0x6750a4)); len(props) != 1 || props[0].Name != "tint" || props[0].Value != int64(0xff6750a4) {
			t.Fatalf("tint props = %+v", props)
		}
		if props := b.ViewProps("icon", driver.MenuIcon{SVG: svg}); len(props) != 2 || props[0].Name != "iconTemplate" || props[0].Value != true || props[1].Name != "iconDrawing" || props[1].Value == "" {
			t.Fatalf("icon props = %+v", props)
		}
		if props := b.ViewProps("icon", nil); len(props) != 2 || props[1].Value != "" {
			t.Fatalf("cleared icon props = %+v", props)
		}
		b.ViewEvent("onPress", nil)
		if emitted != "press" {
			t.Fatalf("emitted = %q, want press", emitted)
		}
	})

	t.Run("segmented", func(t *testing.T) {
		var emittedName string
		var emittedData any
		cx := driver.NewNativeContext(func(name string, data any) { emittedName, emittedData = name, data }, func(driver.Size) {})
		s := &systemSegmented{cx: cx}
		if s.View() != "dev.oneo.nsgo.SegmentedButton" {
			t.Fatalf("View = %v", s.View())
		}
		if props := s.ViewProps("items", []driver.SegmentItem{{Title: "A"}, {Title: "B", Disabled: true}}); len(props) != 1 || props[0].Name != "items" || props[0].Value == "" {
			t.Fatalf("items props = %+v", props)
		}
		if props := s.ViewProps("selectedContainer", driver.RGB(0xe8def8)); len(props) != 1 || props[0].Value != int64(0xffe8def8) {
			t.Fatalf("selectedContainer props = %+v", props)
		}
		s.ViewEvent("onChange", []any{float64(1)})
		if emittedName != "change" || emittedData != 1 {
			t.Fatalf("emitted = (%q, %#v), want (change, int(1))", emittedName, emittedData)
		}
	})

	t.Run("progress", func(t *testing.T) {
		var size driver.Size
		cx := driver.NewNativeContext(func(string, any) {}, func(sz driver.Size) { size = sz })
		p := newSystemProgress(cx).(*systemProgress)
		if p.View() != "dev.oneo.nsgo.ProgressIndicator" || size != (driver.Size{Height: 4}) {
			t.Fatalf("View = %v, initial size = %v", p.View(), size)
		}
		if props := p.ViewProps("value", 0.45); len(props) != 1 || props[0].Name != "value" || props[0].Value != 0.45 {
			t.Fatalf("value props = %+v", props)
		}
		if props := p.ViewProps("track", driver.RGB(0x4a4458)); len(props) != 1 || props[0].Value != int64(0xff4a4458) {
			t.Fatalf("track props = %+v", props)
		}
	})
}
