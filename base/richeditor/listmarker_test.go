package richeditor_test

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestListNumbersGrowAwayFromTheirItems keeps a list's numbers on one line and 4 points before their items, however many digits they have.
func TestListNumbersGrowAwayFromTheirItems(t *testing.T) {
	const size = 14
	for name, rtl := range map[string]bool{"left to right": false, "right to left": true} {
		t.Run(name, func(t *testing.T) {
			s := session(t, "8. eight\n9. nine\n10. ten\n\nthen\n\n999. many\n1000. more\n")
			app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
				v.Styles.Content = core.Style{FontSize: size, LineHeight: 20, Padding: core.All(60)}
				if rtl {
					v.Style.LayoutDirection = core.DirectionRTL
				}
			}), desktop())
			for number, item := range map[string]string{"8.": "eight", "10.": "ten", "999.": "many", "1000.": "more"} {
				marker, text := pageFrame(app.Find("text:"+number)), pageFrame(app.Find("text:"+item))
				gap := text.Origin.X - marker.Origin.X - marker.Size.Width
				if rtl {
					gap = marker.Origin.X - text.Origin.X - text.Size.Width
				}
				// The headless engine's characters are 0.6 of the font size wide.
				need := max(20, core.Points(len(number))*0.6*size)
				if math.Abs(float64(gap-4)) > 1 || marker.Size.Width < need-1 || marker.Size.Height != 20 {
					t.Errorf("%s is %v, %v points before its item %v: want 4 points before it, on one line at least %v wide", number, marker, gap, text, need)
				}
			}
		})
	}
}
