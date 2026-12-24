package driver

import (
	"slices"
	"testing"
)

func TestKeyLayoutLatinName(t *testing.T) {
	type press struct{ name, code, want string }
	for layout, presses := range map[string][]press{
		"Russian": {{"с", "KeyC", "c"}, {"б", "Comma", ","}, {".", "Slash", ""}, {"1", "Digit1", ""}, {"enter", "Enter", ""}, {"", "KeyC", ""}},
		"Greek":   {{"σ", "KeyS", "s"}, {";", "KeyQ", "q"}},
		"Hebrew":  {{"ש", "KeyA", "a"}, {"'", "KeyW", "w"}, {"/", "KeyQ", "q"}, {"ת", "Comma", ","}},
		"French":  {{"a", "KeyQ", ""}, {",", "KeyM", ""}, {"&", "Digit1", "1"}, {"é", "Digit2", "2"}, {"m", "Semicolon", ""}},
		"German":  {{"y", "KeyZ", ""}, {"ö", "Semicolon", ""}, {"ß", "Minus", ""}},
		"Arabic":  {{"لا", "KeyB", "b"}},
		"Thai":    {{"ั", "KeyY", "y"}, {"ๅ", "Digit1", "1"}},
		"Polish":  {{"ł", "KeyL", ""}},
		"Dvorak":  {{"o", "KeyS", ""}, {",", "KeyW", ""}},
		// Before a letter shows the layout, punctuation keeps its own name.
		"unknown": {{"'", "KeyW", ""}},
	} {
		var l KeyLayout
		for _, p := range presses {
			l.Saw(p.name)
			if got := l.LatinName(p.name, p.code); got != p.want {
				t.Errorf("%s: LatinName(%q, %q) = %q, want %q", layout, p.name, p.code, got, p.want)
			}
		}
	}
	// Switching layouts follows the next letter.
	var l KeyLayout
	l.Saw("ש")
	l.Saw("a")
	if got := l.LatinName(",", "KeyM"); got != "" {
		t.Errorf("a Latin layout after a Hebrew one names %q", got)
	}
}

func TestKeyLayoutShortcutNames(t *testing.T) {
	var l KeyLayout
	want := []string{"mod+с", "ctrl+с", "mod+c", "ctrl+c"}
	if got := l.ShortcutNames("с", "KeyC", Modifiers{Control: true}, false); !slices.Equal(got, want) {
		t.Errorf("Ctrl and Russian es = %q, want %q", got, want)
	}
	want = []string{"mod+c", "ctrl+c"}
	if got := l.ShortcutNames("c", "KeyC", Modifiers{Control: true}, false); !slices.Equal(got, want) {
		t.Errorf("Ctrl+C = %q, want %q", got, want)
	}
}
