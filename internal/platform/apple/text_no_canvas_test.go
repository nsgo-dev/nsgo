//go:build darwin

package apple

import (
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Text loads the canvas's functions it draws with itself: an app may never draw a canvas. This package's tests load them as they start, so each drawing starts by forgetting them.
func TestTextDrawsBeforeAnyCanvas(t *testing.T) {
	size := driver.Size{Width: 120, Height: 40}
	text := func(style driver.TextDecorationStyle) *driver.AttributedText {
		return &driver.AttributedText{Text: "gypsy", Style: driver.TextStyle{Font: driver.Font{Size: 18}, Color: driver.RGB(0),
			Decoration: driver.TextDecorationUnderline, DecorationStyle: style}}
	}
	for _, tc := range []struct {
		name string
		draw func(t *testing.T)
	}{
		{"wavy", func(t *testing.T) { render(t, text(driver.DecorationWavy), size) }},
		{"zigzag", func(t *testing.T) { render(t, text(driver.DecorationZigzag), size) }},
		{"clipped background", func(t *testing.T) {
			clippedBackgroundImage(t, text(driver.DecorationSolid), size, driver.RGB(0xff0000), nil)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ensureCanvas()
			canvasOnce = sync.Once{}
			cgContextSetLineCap, cgContextSetLineJoin, cgContextIsPathEmpty = nil, nil, nil
			defer ensureCanvas()
			defer func() {
				if err := recover(); err != nil {
					t.Errorf("drawing without a canvas: %v", err)
				}
			}()
			tc.draw(t)
		})
	}
}
