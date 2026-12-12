package terminal

import "testing"

func TestUTF16Byte(t *testing.T) {
	s := "a你😀b"
	for units, want := range map[int]int{0: 0, 1: 1, 2: 4, 4: 8, 5: 9, 9: 9} {
		if got := utf16Byte(s, units); got != want {
			t.Errorf("utf16Byte(%q, %d) = %d, want %d", s, units, got, want)
		}
	}
}
