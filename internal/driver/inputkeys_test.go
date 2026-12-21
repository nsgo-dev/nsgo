package driver

import "testing"

func TestInputPassesKey(t *testing.T) {
	none, shift, ctrl := Modifiers{}, Modifiers{Shift: true}, Modifiers{Control: true}
	for _, c := range []struct {
		key       string
		mods      Modifiers
		multiline bool
		composing bool
		want      bool
	}{
		{"tab", none, false, false, true},
		{"tab", shift, false, false, true},
		{"tab", none, true, false, false},
		{"tab", ctrl, false, false, false},
		{"tab", Modifiers{Alt: true}, false, false, false},
		{"tab", Modifiers{Platform: true}, false, false, false},
		{"tab", none, false, true, false},
		{"f1", none, false, false, true},
		{"f6", shift, true, false, true},
		{"f24", ctrl, false, false, true},
		{"f25", none, false, false, false},
		{"f0", none, false, false, false},
		{"f05", none, false, false, false},
		{"f6", none, false, true, false},
		{"f", none, false, false, false},
		{"a", none, false, false, false},
		{"enter", none, false, false, false},
		{"escape", none, false, false, false},
		{"home", none, false, false, false},
	} {
		if got := InputPassesKey(c.key, c.mods, c.multiline, c.composing); got != c.want {
			t.Errorf("InputPassesKey(%q, %+v, multiline %v, composing %v) = %v, want %v", c.key, c.mods, c.multiline, c.composing, got, c.want)
		}
	}
}
