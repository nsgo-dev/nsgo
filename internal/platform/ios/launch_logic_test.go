package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWindowBackdropStateTransitionsFromLaunchColor(t *testing.T) {
	var st windowBackdropState
	if !st.showsLaunchColor() {
		t.Fatal("new window should start showing launch color")
	}

	// Unmounted root keeps the launch screen color.
	if _, changed := st.resolve(false, false, 0); changed || !st.showsLaunchColor() {
		t.Fatalf("unmounted root changed=%v showsLaunch=%v, want false/true", changed, st.showsLaunchColor())
	}

	// Initial root still animating in keeps the launch screen color.
	if _, changed := st.resolve(true, true, 0); changed || !st.showsLaunchColor() {
		t.Fatalf("animating root changed=%v showsLaunch=%v, want false/true", changed, st.showsLaunchColor())
	}

	// First settled unstyled frame switches from launch color to white so
	// unstyled default black text remains readable.
	got, changed := st.resolve(true, false, 0)
	if !changed || got != whiteBackdrop || st.showsLaunchColor() {
		t.Fatalf("first unstyled settle = (%#x, %v, launch=%v), want (%#x, true, false)", got, changed, st.showsLaunchColor(), whiteBackdrop)
	}

	// Repeated unstyled frame is a no-op.
	if _, changed := st.resolve(true, false, 0); changed {
		t.Fatal("second unstyled settle should be a no-op")
	}

	// Subsequent opaque color updates directly.
	dark := driver.RGB(0x0a0a0a)
	if got, changed := st.resolve(true, false, dark); !changed || got != dark {
		t.Fatalf("dark root = (%#x, %v), want (%#x, true)", got, changed, dark)
	}
	if _, changed := st.resolve(true, false, dark); changed {
		t.Fatal("same dark color should be a no-op")
	}
}

func TestWindowBackdropStateDirectToOpaqueColor(t *testing.T) {
	var st windowBackdropState
	dark := driver.RGB(0x0a0a0a)
	got, changed := st.resolve(true, false, dark)
	if !changed || got != dark || st.showsLaunchColor() {
		t.Fatalf("first opaque settle = (%#x, %v, launch=%v), want (%#x, true, false)", got, changed, st.showsLaunchColor(), dark)
	}
}

func TestOpaqueRootBackdrop(t *testing.T) {
	vp := driver.Bounds{Size: driver.Size{Width: 390, Height: 844}}
	dark := driver.RGB(0x112233)
	if got := opaqueRootBackdrop(dark, 1, false, vp, vp); got != dark {
		t.Fatalf("opaque full-bounds = %#x, want %#x", got, dark)
	}
	if got := opaqueRootBackdrop(dark, 0.5, false, vp, vp); got != 0 {
		t.Fatalf("translucent view = %#x, want 0", got)
	}
	if got := opaqueRootBackdrop(dark, 1, true, vp, vp); got != 0 {
		t.Fatalf("hidden view = %#x, want 0", got)
	}
	if got := opaqueRootBackdrop(driver.RGBA(0x112233, 0.8), 1, false, vp, vp); got != 0 {
		t.Fatalf("non-opaque background = %#x, want 0", got)
	}
	partial := driver.Bounds{Size: driver.Size{Width: 390, Height: 400}}
	if got := opaqueRootBackdrop(dark, 1, false, partial, vp); got != 0 {
		t.Fatalf("partial frame = %#x, want 0", got)
	}
}

func TestPaintsBackground(t *testing.T) {
	for _, c := range []struct {
		name string
		st   driver.ViewStyle
		want bool
	}{
		{"nothing", driver.DefaultViewStyle, false},
		{"a clear color", driver.ViewStyle{Background: driver.RGBA(0x112233, 0)}, false},
		{"a see-through color", driver.ViewStyle{Background: driver.RGBA(0x112233, 0.5)}, true},
		{"a gradient", driver.ViewStyle{Effects: &driver.Effects{Gradients: make([]driver.GradientPaint, 1)}}, true},
		{"a backdrop blur", driver.ViewStyle{Effects: &driver.Effects{BackdropFilters: make([]driver.Filter, 1)}}, true},
		{"a shadow", driver.ViewStyle{Effects: &driver.Effects{Shadows: make([]driver.BoxShadow, 1)}}, false},
	} {
		if got := paintsBackground(&c.st); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
