//go:build ios && nsgotest

package ios

import (
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestNativeSymbolsMeasureOffTheMainThread(t *testing.T) {
	if _, err := purego.Dlopen(uikitPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Fatal(err)
	}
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
	if _, ok := s.MeasureSymbol(driver.SymbolConfig{Name: "nsgo.no-such-symbol", Size: 20}); ok {
		t.Error("measured a symbol the system has not")
	}
}

func TestNativeSymbolViewShowsItsConfig(t *testing.T) {
	onMainSync(func() {
		c := newSymbol(nil)
		defer c.Close()
		view := c.View().(objc.ID)
		config := driver.SymbolConfig{Name: "speaker.wave.3.fill", Mode: driver.SymbolHierarchical,
			Colors: []driver.Color{driver.RGB(0xff0000)}, Size: 24, Weight: driver.FontWeightBold, Variable: true, Value: 0.5}
		c.SetProp("symbol", config)
		img := ffi.GetID(view, sel("image"))
		if img == 0 {
			t.Fatal("no image shown")
		}
		if ffi.GetID(view, sel("preferredSymbolConfiguration")) == 0 {
			t.Error("no symbol configuration")
		}
		var r, g, b, a float64
		ffi.SendPtrPtrPtrPtr(ffi.GetID(view, sel("tintColor")), sel("getRed:green:blue:alpha:"), unsafe.Pointer(&r), unsafe.Pointer(&g), unsafe.Pointer(&b), unsafe.Pointer(&a))
		if r < 0.99 || g > 0.01 {
			t.Errorf("tint = %v %v %v, want red", r, g, b)
		}
		config.Name, config.Effect = "speaker.slash.fill", driver.SymbolPulse
		c.SetProp("symbol", config)
		if next := ffi.GetID(view, sel("image")); next == 0 || next == img {
			t.Error("the new name did not replace the image")
		}
		c.Command("play", driver.SymbolBounce)
		config.Effect = driver.SymbolNoEffect
		c.SetProp("symbol", config)
	})
}
