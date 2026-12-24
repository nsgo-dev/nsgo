package geometry

import (
	"math"
	"strconv"
	"testing"
)

func TestFadesReuseBaseExpression(t *testing.T) {
	const ink = Color(0x123456ff)
	if got, want := ResolveColor(CurrentColor.Faded(0.7), ink, nil), ink.Faded(0.7); got != want {
		t.Fatalf("deferred fade = %#x, literal fade = %#x", got, want)
	}
	zero := ColorAccent.Faded(0)
	if zero == 0 || !zero.IsDeferred() {
		t.Fatalf("ColorAccent.Faded(0) = %#x, want non-zero deferred color", zero)
	}
	if neg := ColorAccent.Faded(-1); neg != zero {
		t.Fatalf("ColorAccent.Faded(-1) = %#x, want %#x", neg, zero)
	}
	if nan := ColorAccent.Faded(float32(math.NaN())); nan != zero {
		t.Fatalf("ColorAccent.Faded(NaN) = %#x, want %#x", nan, zero)
	}
	bases := []Color{ColorAccent, CurrentColor, ThemeColor("custom")}
	before := deferredLen.Load()
	for _, base := range bases {
		baseID := uint32(base >> 32)
		for i := range 10000 {
			faded := base.Faded(float32(i) / 9999).Faded(0.5)
			if uint32(faded>>32) != baseID {
				t.Fatalf("fade step %d replaced the base expression", i)
			}
		}
	}
	if after := deferredLen.Load(); after != before {
		t.Fatalf("deferred table grew during fades: %d -> %d", before, after)
	}
}

func TestDeferredColorsBeyond16BitIDs(t *testing.T) {
	colors := make([]Color, 1<<16)
	for i := range colors {
		colors[i] = ThemeColor("role-" + strconv.Itoa(i))
		if !colors[i].IsDeferred() {
			t.Fatalf("role %d was dropped", i)
		}
	}
	for i, color := range colors {
		name := "role-" + strconv.Itoa(i)
		if deferredValue(uint32(color>>32)).name != name || color != ThemeColor(name) {
			t.Fatalf("role %d lost its identity", i)
		}
	}
}
