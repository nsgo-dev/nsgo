package geometry

import "testing"

func TestSelectionHighlightTintsOnlyAnOpaqueColor(t *testing.T) {
	for _, c := range []struct{ set, want Color }{
		{0, 0},
		{RGB(0x2563eb), RGB(0x2563eb).Faded(0.3)},
		{RGBA(0x2563eb, 0.2), RGBA(0x2563eb, 0.2)},
		{Color(0x2563ebfe), Color(0x2563ebfe)},
		{Color(0x2563eb00), Color(0x2563eb00)},
	} {
		if got := c.set.SelectionHighlight(0.3); got != c.want {
			t.Errorf("SelectionHighlight(%08x) = %08x, want %08x", uint32(c.set), uint32(got), uint32(c.want))
		}
	}
}

func TestSelectionHandleIsTheColorMadeOpaque(t *testing.T) {
	for _, c := range []struct{ set, want Color }{
		{RGBA(0x2563eb, 0.2), RGB(0x2563eb)},
		{Color(0x2563eb01), RGB(0x2563eb)},
		{RGB(0x2563eb), RGB(0x2563eb)},
		{Color(0x2563eb00), Color(0x2563eb00)},
	} {
		if got := c.set.SelectionHandle(); got != c.want {
			t.Errorf("SelectionHandle(%08x) = %08x, want %08x", uint32(c.set), uint32(got), uint32(c.want))
		}
		if got := c.set.SelectionHighlight(0.3).SelectionHandle(); got != c.want {
			t.Errorf("a highlight of %08x has handles %08x, want %08x", uint32(c.set), uint32(got), uint32(c.want))
		}
	}
}
