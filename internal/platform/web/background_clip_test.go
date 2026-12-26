//go:build js && wasm

package web

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestViewCSSBackgroundClipTextOnlyOnTextViews(t *testing.T) {
	vs := &driver.ViewStyle{
		Opacity:    1,
		Background: driver.RGB(0xff0000),
		Effects: &driver.Effects{
			BackgroundClipText: true,
			Gradients: []driver.GradientPaint{{
				Kind: driver.GradientLinear,
				X1:   1,
				Stops: []driver.GradientStop{
					{Offset: 0, Color: driver.RGB(0x00ff00)},
					{Offset: 1, Color: driver.RGB(0x0000ff)},
				},
			}},
		},
	}
	size := driver.Size{Width: 120, Height: 30}

	var textCSS cssText
	viewCSS(&textCSS, vs, size, driver.KindText, false, false, false)
	gotText := string(textCSS)
	for _, want := range []string{
		"background-color:",
		"background-image:",
		"background-clip:text;",
		"-webkit-background-clip:text;",
	} {
		if !strings.Contains(gotText, want) {
			t.Errorf("KindText viewCSS missing %q in %q", want, gotText)
		}
	}

	var boxCSS cssText
	viewCSS(&boxCSS, vs, size, driver.KindView, false, false, false)
	gotBox := string(boxCSS)
	for _, forbid := range []string{
		"background-color:",
		"background-image:",
		"background-clip:",
		"-webkit-background-clip:",
	} {
		if strings.Contains(gotBox, forbid) {
			t.Errorf("KindView viewCSS unexpectedly contains %q in %q", forbid, gotBox)
		}
	}
}
