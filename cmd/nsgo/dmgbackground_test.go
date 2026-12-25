package main

import (
	"fmt"
	"hash/crc32"
	"testing"
)

// TestArrowBackgroundMatchesAcrossArchitectures holds the built-in picture to checksums computed on amd64, so a multiply-add that arm64 fuses where amd64 does not shows as a changed one (#6163).
func TestArrowBackgroundMatchesAcrossArchitectures(t *testing.T) {
	l := layoutFor(160, 100)
	for scale, want := range map[int]string{1: "d21b7333", 2: "d8bb2446"} {
		if got := fmt.Sprintf("%08x", crc32.ChecksumIEEE(arrowBackground(l, scale).Pix)); got != want {
			t.Errorf("@%dx: checksum %s, want %s", scale, got, want)
		}
	}
}
