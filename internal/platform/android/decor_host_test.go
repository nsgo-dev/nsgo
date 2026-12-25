//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWriteDecorBackgroundClipTextWireCompat verifies that BackgroundClipText
// rides on bit 1 of writeDecor's existing filter-flags byte rather than adding
// a new byte, so older prebuilt classes.dex runtimes that test only bit 0 stay
// synchronized with the rest of the decor payload.
func TestWriteDecorBackgroundClipTextWireCompat(t *testing.T) {
	readAfterGradients := func(t *testing.T, buf []byte) (filterFlags byte, hasMatrix bool, blur driver.Points, hasDropShadow bool, hasClipPath bool) {
		t.Helper()
		r := reader{buf}
		for range 4 {
			_ = r.points() // corners
		}
		_ = r.byte() // borderStyle
		_, _, _, _ = r.points(), r.points(), r.u32(), r.byte()
		_, _ = r.float(), r.float()
		_, _, _, _ = r.points(), r.points(), r.points(), r.points()
		_ = r.byte() // blend
		nShadows := int(r.byte())
		for range nShadows {
			_, _, _, _, _, _ = r.points(), r.points(), r.points(), r.points(), r.u32(), r.byte()
		}
		nGradients := int(r.byte())
		for range nGradients {
			_ = r.byte()
			for range 9 {
				_ = r.float()
			}
			nStops := int(r.u32())
			for range nStops {
				_, _ = r.float(), r.u32()
			}
		}
		filterFlags = r.byte()
		// Legacy prebuilt runtimes inspect only bit 0 of filterFlags.
		hasMatrix = filterFlags&1 != 0
		if hasMatrix {
			for range 20 {
				_ = r.float()
			}
		}
		blur = r.points()
		hasDropShadow = r.byte() != 0
		if hasDropShadow {
			_, _, _, _ = r.points(), r.points(), r.points(), r.u32()
		}
		hasClipPath = r.byte() != 0
		if hasClipPath {
			for range 12 {
				_ = r.points()
			}
		}
		// Keyframes footer: duration, delay, iterations (3 u32) + step count byte.
		_, _, _ = r.u32(), r.u32(), r.u32()
		if steps := r.byte(); steps != 0 {
			t.Fatalf("keyframes steps = %d, want 0", steps)
		}
		if len(r.buf) != 0 {
			t.Fatalf("trailing decor bytes = %d, want 0 (wire stream desynced)", len(r.buf))
		}
		return
	}

	grad := driver.GradientPaint{
		Kind: driver.GradientLinear,
		X1:   1,
		Stops: []driver.GradientStop{
			{Offset: 0, Color: driver.RGB(0xff0000)},
			{Offset: 1, Color: driver.RGB(0x0000ff)},
		},
	}
	clipPath := &driver.ClipPath{Insets: driver.All(4)}

	for _, withColorFilter := range []bool{false, true} {
		filters := []driver.Filter{
			{Kind: driver.FilterBlur, Amount: 6},
			{Kind: driver.FilterDropShadow, Shadow: driver.BoxShadow{Offset: driver.Point{X: 1, Y: 2}, Blur: 4, Color: driver.RGB(0x112233)}},
		}
		if withColorFilter {
			filters = append(filters, driver.Filter{Kind: driver.FilterGrayscale, Amount: 1})
		}

		base := driver.ViewStyle{
			Background: driver.RGB(0x223344),
			Effects: &driver.Effects{
				Gradients: []driver.GradientPaint{grad},
				Filters:   filters,
				ClipPath:  clipPath,
			},
		}
		clipped := base
		e := *base.Effects
		e.BackgroundClipText = true
		clipped.Effects = &e

		var wBase, wClipped writer
		writeDecor(&wBase, &base)
		writeDecor(&wClipped, &clipped)

		if len(wClipped.buf) != len(wBase.buf) {
			t.Fatalf("withColorFilter=%v: writeDecor length with BackgroundClipText = %d, want %d (must not add wire bytes)",
				withColorFilter, len(wClipped.buf), len(wBase.buf))
		}

		flagsBase, matBase, blurBase, dropBase, cpBase := readAfterGradients(t, wBase.buf)
		flagsClip, matClip, blurClip, dropClip, cpClip := readAfterGradients(t, wClipped.buf)

		if matBase != withColorFilter || matClip != withColorFilter {
			t.Fatalf("withColorFilter=%v: colorMatrix bit base=%v clip=%v", withColorFilter, matBase, matClip)
		}
		if flagsBase&2 != 0 {
			t.Fatalf("withColorFilter=%v: base filterFlags=%#x has clipText bit set", withColorFilter, flagsBase)
		}
		if flagsClip&2 == 0 {
			t.Fatalf("withColorFilter=%v: clipped filterFlags=%#x missing clipText bit 1", withColorFilter, flagsClip)
		}
		if flagsClip != flagsBase|2 {
			t.Fatalf("withColorFilter=%v: filterFlags base=%#x clip=%#x, want %#x", withColorFilter, flagsBase, flagsClip, flagsBase|2)
		}
		if blurBase != 6 || blurClip != 6 || !dropBase || !dropClip || !cpBase || !cpClip {
			t.Fatalf("withColorFilter=%v: post-flag fields corrupted: blur=(%v,%v) drop=(%v,%v) clipPath=(%v,%v)",
				withColorFilter, blurBase, blurClip, dropBase, dropClip, cpBase, cpClip)
		}
	}
}
