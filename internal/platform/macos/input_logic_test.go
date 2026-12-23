package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestContinuousSpellCheckingEnabled(t *testing.T) {
	cases := []struct {
		name string
		cfg  driver.InputConfig
		want bool
	}{
		{name: "default input enables spell checking", cfg: driver.InputConfig{}, want: true},
		{name: "NoAutoCorrect disables spell checking", cfg: driver.InputConfig{NoAutoCorrect: true}, want: false},
		{name: "HideCaret disables spell checking even when NoAutoCorrect is false", cfg: driver.InputConfig{HideCaret: true}, want: false},
		{name: "HideCaret and NoAutoCorrect disables spell checking", cfg: driver.InputConfig{HideCaret: true, NoAutoCorrect: true}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := continuousSpellCheckingEnabled(tc.cfg); got != tc.want {
				t.Fatalf("continuousSpellCheckingEnabled(%+v) = %v, want %v", tc.cfg, got, tc.want)
			}
		})
	}
}

func TestShouldFallbackCaretRect(t *testing.T) {
	cases := []struct {
		name       string
		rectHeight float64
		loc, ln    uint
		textLen    uint
		pointWide  bool
		want       bool
	}{
		{"non-zero height regular editor skips fallback", 18, 0, 0, 5, false, false},
		{"zero height in range triggers fallback", 0, 5, 0, 5, false, true},
		{"zero height range within text triggers fallback", 0, 2, 3, 5, false, true},
		{"out-of-range location skips fallback", 0, 6, 0, 5, false, false},
		{"range overflow skips fallback", 0, 3, 3, 5, false, false},
		{"NSNotFound location skips fallback", 0, ^uint(0) >> 1, 0, 5, false, false},
		{"point-wide sink in range falls back even with non-zero height", 18, 2, 0, 5, true, true},
		{"point-wide sink out of range skips fallback", 18, 6, 0, 5, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldFallbackCaretRect(tc.rectHeight, tc.loc, tc.ln, tc.textLen, tc.pointWide); got != tc.want {
				t.Fatalf("shouldFallbackCaretRect(%v, %d, %d, %d, %v) = %v, want %v",
					tc.rectHeight, tc.loc, tc.ln, tc.textLen, tc.pointWide, got, tc.want)
			}
		})
	}
}

func TestIsIdleKeyboardSink(t *testing.T) {
	if !isIdleKeyboardSink(true, true, false) {
		t.Fatal("multiline HideCaret without marked text must be an idle sink")
	}
	if isIdleKeyboardSink(true, true, true) {
		t.Fatal("composing keyboard sink must not be treated as idle")
	}
	if isIdleKeyboardSink(true, false, false) {
		t.Fatal("visible-caret multiline input must not be treated as an idle sink")
	}
	if isIdleKeyboardSink(false, true, false) {
		t.Fatal("single-line input must not be treated as a multiline keyboard sink")
	}
}

func TestUnionViewportBounds(t *testing.T) {
	x, y, w, h, ok := unionViewportBounds(true, 0, 0, 100, 20, true, 0, 10, 100, 50)
	if !ok || x != 0 || y != 0 || w != 100 || h != 60 {
		t.Fatalf("union = (%v,%v,%v,%v,%v), want (0,0,100,60,true)", x, y, w, h, ok)
	}
	x, y, w, h, ok = unionViewportBounds(true, 0, 0, 0, 0, true, 0, 20, 120, 40)
	if !ok || x != 0 || y != 20 || w != 120 || h != 40 {
		t.Fatalf("empty own fallback = (%v,%v,%v,%v,%v), want (0,20,120,40,true)", x, y, w, h, ok)
	}
	x, y, w, h, ok = unionViewportBounds(true, 5, 10, 80, 30, false, 0, 0, 0, 0)
	if !ok || x != 5 || y != 10 || w != 80 || h != 30 {
		t.Fatalf("own only = (%v,%v,%v,%v,%v), want (5,10,80,30,true)", x, y, w, h, ok)
	}
	if _, _, _, _, ok := unionViewportBounds(false, 0, 0, 0, 0, false, 0, 0, 0, 0); ok {
		t.Fatal("both invalid should return ok=false")
	}
}

func TestBackspaceMenuShortcutUsesNSDeleteCharacter(t *testing.T) {
	const option, command = 1 << 19, 1 << 20
	if key, mods := keyEquivalent("mod+backspace"); key != "\x7f" || mods != command {
		t.Fatalf("mod+backspace = (%q, %#x), want (\\x7f, %#x)", key, mods, command)
	}
	if key, mods := keyEquivalent("backspace"); key != "\x7f" || mods != 0 {
		t.Fatalf("backspace = (%q, %#x), want (\\x7f, 0)", key, mods)
	}
	if key, mods := keyEquivalent("mod+alt+backspace"); key != "\x7f" || mods != command|option {
		t.Fatalf("mod+alt+backspace = (%q, %#x), want (\\x7f, %#x)", key, mods, command|option)
	}
	// Forward Delete stays NSDeleteFunctionKey (0xF728), distinct from Backspace.
	if key, mods := keyEquivalent("mod+delete"); key != "\uf728" || mods != command {
		t.Fatalf("mod+delete = (%q, %#x), want (\\uf728, %#x)", key, mods, command)
	}
}

func TestMatchEditMenuBinding(t *testing.T) {
	keys := []driver.KeyBinding{
		{ID: 1, Key: "mod+z"},
		{ID: 2, Key: "mod+shift+z"},
		{ID: 3, Key: "mod+c"},
		{ID: 4, Key: "mod+z mod+x", InText: true},
	}
	if id, ok := matchEditMenuBinding(keys, driver.MenuUndo, 0, false); !ok || id != 1 {
		t.Fatalf("MenuUndo unfocused = (%d, %v), want (1, true)", id, ok)
	}
	if id, ok := matchEditMenuBinding(keys, driver.MenuRedo, 0, false); !ok || id != 2 {
		t.Fatalf("MenuRedo unfocused = (%d, %v), want (2, true)", id, ok)
	}
	if id, ok := matchEditMenuBinding(keys, driver.MenuCopy, 0, false); !ok || id != 3 {
		t.Fatalf("MenuCopy unfocused = (%d, %v), want (3, true)", id, ok)
	}
	// While editing text, KeyNotEditing bindings yield to the text editor.
	if id, ok := matchEditMenuBinding(keys, driver.MenuUndo, driver.KeyUseText, false); ok || id != 0 {
		t.Fatalf("MenuUndo while editing = (%d, %v), want (0, false)", id, ok)
	}
	// While composing, bindings yield to the input method.
	if id, ok := matchEditMenuBinding(keys, driver.MenuUndo, 0, true); ok || id != 0 {
		t.Fatalf("MenuUndo while composing = (%d, %v), want (0, false)", id, ok)
	}
	// Unbound role returns false.
	if id, ok := matchEditMenuBinding(keys, driver.MenuPaste, 0, false); ok || id != 0 {
		t.Fatalf("MenuPaste unbound = (%d, %v), want (0, false)", id, ok)
	}
}
