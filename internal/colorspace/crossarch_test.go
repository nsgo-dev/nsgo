package colorspace

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateCrossArch = flag.Bool("update", false, "rewrite testdata/crossarch.golden; run it on amd64, whose compiler fuses no multiply-adds")

// crossArchLine converts the ith color of a fixed table through OKLab mixing, OKLCH gamut mapping, HCT's solver and luminance, and writes each result at 16 bits a channel: fine enough to see a multiply-add that one architecture fuses and another does not, coarse enough to leave out the last bit the math package's functions may round differently between architectures.
func crossArchLine(i int) string {
	c := RGB{float64(i*37%256) / 255, float64((i*91+13)%256) / 255, float64((i*53+101)%256) / 255}
	other := RGB{float64((i*29+200)%256) / 255, float64(i*71%256) / 255, float64((i*17+40)%256) / 255}
	a, b := c.OKLab(), other.OKLab()
	mix := Lab{lerp(a.L, b.L, 0.37), lerp(a.A, b.A, 0.37), lerp(a.B, b.B, 0.37)}.RGB().Clamped()
	lch := a.LCh()
	mapped := LCh{lch.L, lch.C + 0.15, math.Mod(lch.H+40, 360)}.RGB()
	h := c.HCT()
	solved := HCT{math.Mod(h.H+30, 360), h.C * 1.4, 100 - h.T}.RGB()
	q := func(v float64) uint16 { return uint16(math.Round(min(max(v, 0), 1) * 65535)) }
	lum := c.Luminance()
	return fmt.Sprintf("%04x %04x %04x  %04x %04x %04x  %04x %04x %04x  %04x %04x",
		q(mix[0]), q(mix[1]), q(mix[2]), q(mapped[0]), q(mapped[1]), q(mapped[2]),
		q(solved[0]), q(solved[1]), q(solved[2]), q(lum), q(LstarFromY(lum*100)/100))
}

// TestConversionsMatchAcrossArchitectures holds the conversions to results computed on amd64, so a multiply-add that arm64 or another target fuses where amd64 does not shows as a changed line (#5914).
func TestConversionsMatchAcrossArchitectures(t *testing.T) {
	var got strings.Builder
	for i := range 64 {
		fmt.Fprintln(&got, crossArchLine(i))
	}
	path := filepath.Join("testdata", "crossarch.golden")
	if *updateCrossArch {
		if err := os.WriteFile(path, []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gotLines, wantLines := strings.Split(got.String(), "\n"), strings.Split(string(want), "\n")
	if len(gotLines) != len(wantLines) {
		t.Fatalf("%d lines, want %d", len(gotLines), len(wantLines))
	}
	for i := range gotLines {
		if gotLines[i] != wantLines[i] {
			t.Errorf("color %d: %s, want %s", i, gotLines[i], wantLines[i])
		}
	}
}
