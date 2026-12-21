//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestSymbolsMeasureOffTheMainThread(t *testing.T) {
	onMain(loadAppKit)
	var s surface
	heart, ok := s.MeasureSymbol(driver.SymbolConfig{Name: "heart.fill", Size: 20, Weight: driver.FontWeightNormal})
	if !ok || heart.Size.Width <= 0 || heart.Size.Height <= 0 {
		t.Fatalf("heart.fill = %+v, %v", heart, ok)
	}
	if heart.Baseline <= 0 || heart.Baseline >= heart.Size.Height {
		t.Errorf("heart.fill's baseline %v is not inside its height %v", heart.Baseline, heart.Size.Height)
	}
	large, _ := s.MeasureSymbol(driver.SymbolConfig{Name: "heart.fill", Size: 40, Weight: driver.FontWeightNormal})
	if large.Size.Height <= heart.Size.Height*1.5 {
		t.Errorf("at 40 points heart.fill is %v, at 20 %v", large.Size, heart.Size)
	}
	scaled, _ := s.MeasureSymbol(driver.SymbolConfig{Name: "heart.fill", Size: 20, Weight: driver.FontWeightNormal, Scale: driver.SymbolScaleLarge})
	if scaled.Size.Height <= heart.Size.Height {
		t.Errorf("the large scale is %v, the medium %v", scaled.Size, heart.Size)
	}
	if _, ok := s.MeasureSymbol(driver.SymbolConfig{Name: "nsgo.no-such-symbol", Size: 20}); ok {
		t.Error("measured a symbol the system has not")
	}
}

func TestSymbolViewShowsItsConfig(t *testing.T) {
	onMain(func() {
		loadAppKit()
		c := newSymbol(nil)
		defer c.Close()
		view := c.View().(objc.ID)
		red := driver.RGB(0xff0000)
		config := driver.SymbolConfig{Name: "speaker.wave.3.fill", Mode: driver.SymbolPalette,
			Colors: []driver.Color{red, driver.RGB(0x0000ff)}, Size: 24, Weight: driver.FontWeightBold, Variable: true, Value: 0.5}
		c.SetProp("symbol", config)
		img := ffi.GetID(view, sel("image"))
		if img == 0 {
			t.Fatal("no image shown")
		}
		if ffi.GetID(view, sel("symbolConfiguration")) == 0 {
			t.Error("no symbol configuration")
		}
		if tint := ffi.GetID(view, sel("contentTintColor")); tint == 0 || ffi.GetFloat(tint, sel("redComponent")) < 0.99 {
			t.Error("the tint is not the first color")
		}
		config.Name, config.Effect = "speaker.slash.fill", driver.SymbolPulse
		c.SetProp("symbol", config)
		if next := ffi.GetID(view, sel("image")); next == 0 || next == img {
			t.Error("the new name did not replace the image")
		}
		c.Command("play", driver.SymbolBounce)
		config.Effect = driver.SymbolNoEffect
		c.SetProp("symbol", config)
		if desc := apple.GoString(ffi.GetID(ffi.GetID(view, sel("image")), sel("description"))); desc == "" {
			t.Error("no image after removing the effect")
		}
	})
}
