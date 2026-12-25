package android

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestSelectionHandlesMatchGo checks that the runtime's handles of a
// highlight Go sends are driver.Color.SelectionHandle's: the color made
// opaque, a transparent one kept.
func TestSelectionHandlesMatchGo(t *testing.T) {
	colors := []driver.Color{
		driver.RGB(0x2563eb).SelectionHighlight(highlightTint),
		driver.RGBA(0x2563eb, 0.2),
		driver.Color(0x2563eb01),
		driver.Color(0x2563eb00),
		driver.RGB(0xffffff),
	}
	var in writer
	var want strings.Builder
	for _, c := range colors {
		in.u32(argb(c))
		fmt.Fprintf(&want, "%08x\n", argb(c.SelectionHandle()))
	}
	if got := string(runJavaAlgorithm(t, "selectioncolors", "SelectionColorsCheck", in.buf, "SelectionColors")); got != want.String() {
		t.Fatalf("handles = %q, want %q", got, want.String())
	}
}
