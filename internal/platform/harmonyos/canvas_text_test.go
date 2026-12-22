//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestCanvasMarksGeometricText checks that the host learns which text ops
// place their glyphs with geometric precision, which it shears, and that
// other ops, and text drawn after the setting is restored, are left alone.
func TestCanvasMarksGeometricText(t *testing.T) {
	font := driver.Font{Size: 16}
	d := driver.NewDrawing(nil).
		FillText("auto", 0, 20, font).
		Save().
		SetTextRendering(driver.TextRenderingGeometricPrecision).
		FillText("filled", 0, 40, font).
		StrokeText("stroked", 0, 60, font).
		FillRect(0, 0, 10, 10).
		Restore().
		FillText("restored", 0, 80, font)
	var ops []canvasOp
	if err := json.Unmarshal([]byte(canvasJSON(d, d.Ops, true)), &ops); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, o := range ops {
		if o.T != "" {
			got[o.T] = o.GP
		} else if o.GP {
			t.Errorf("op %d is marked geometric, but draws no text", o.K)
		}
	}
	want := map[string]bool{"auto": false, "filled": true, "stroked": true, "restored": false}
	for text, gp := range want {
		if g, ok := got[text]; !ok || g != gp {
			t.Errorf("%q: geometric %v (sent %v), want %v", text, g, ok, gp)
		}
	}
}
