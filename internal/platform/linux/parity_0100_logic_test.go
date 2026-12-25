package linux

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func init() {
	maximizedTestMode = true
}

func TestGTKMenuAcceleratorAndCanonicalLabel(t *testing.T) {
	cases := []struct {
		shortcut  string
		wantAccel string
		wantLabel string
	}{
		{"mod+shift+d", "<Control><Shift>d", "Ctrl+Shift+D"},
		{"shift+ctrl+d", "<Control><Shift>d", "Ctrl+Shift+D"},
		{"ctrl+alt+shift+meta+k", "<Control><Alt><Shift><Super>k", "Ctrl+Alt+Shift+Super+K"},
		{"mod+enter", "<Control>Return", "Ctrl+Enter"},
		{"mod+escape", "<Control>Escape", "Ctrl+Esc"},
		{"mod+pageup", "<Control>Page_Up", "Ctrl+PgUp"},
		{"mod+pagedown", "<Control>Page_Down", "Ctrl+PgDn"},
		{"mod+delete", "<Control>Delete", "Ctrl+Del"},
		{"mod+printscreen", "<Control>Print", "Ctrl+PrtSc"},
		{"mod++", "<Control>plus", "Ctrl++"},
		{"mod+shift+/", "<Control><Shift>slash", "Ctrl+Shift+/"},
		{"f11", "F11", "F11"},
		{"ctrl+k ctrl+u", "", ""}, // multi-stroke
	}
	for _, tc := range cases {
		if got := gtkMenuAccelerator(tc.shortcut); got != tc.wantAccel {
			t.Errorf("gtkMenuAccelerator(%q) = %q, want %q", tc.shortcut, got, tc.wantAccel)
		}
		if got := linuxMenuShortcutLabel(tc.shortcut); got != tc.wantLabel {
			t.Errorf("linuxMenuShortcutLabel(%q) = %q, want %q", tc.shortcut, got, tc.wantLabel)
		}
	}
}

func TestGTKMenuSyncReplacesRowWhenShortcutChanges(t *testing.T) {
	ops := newFakeGTKMenuOps()
	root := ops.newMenu()
	makeTree := func(shortcut string) []gtkMenuNode {
		return buildGTKMenuTree([]driver.MenuEntry{
			{Label: "Edit", Items: []driver.MenuEntry{
				{Label: "Duplicate", ID: 1, Shortcut: shortcut},
			}},
		}, "en", false, gtkMenuIconLook{size: 16})
	}

	tree1 := makeTree("mod+shift+d")
	syncGTKMenuItems(ops, root, nil, tree1)
	if got := tree1[0].sections[0].items[0].accel; got != "<Control><Shift>d" {
		t.Fatalf("accel = %q, want <Control><Shift>d", got)
	}
	if got := tree1[0].sections[0].items[0].accelLabel; got != "Ctrl+Shift+D" {
		t.Fatalf("accelLabel = %q, want Ctrl+Shift+D", got)
	}
	labels := collectGTKMenuAccelLabels(tree1, nil)
	if labels["<Control><Shift>d"] != "Ctrl+Shift+D" {
		t.Fatalf("collectGTKMenuAccelLabels = %v", labels)
	}

	ops.menuMutations = 0
	tree2 := makeTree("mod+alt+d")
	syncGTKMenuItems(ops, root, tree1, tree2)
	if ops.menuMutations != 2 {
		t.Errorf("changing shortcut: menuMutations = %d, want 2 (remove+insert)", ops.menuMutations)
	}
	releaseGTKMenuTree(ops, tree2)
	ops.unrefMenu(root)
}

func TestShiftedKeyFallbackAndShortcutNames(t *testing.T) {
	nameOf := func(kv uint32, shifted bool) string {
		if kv == 0xfe20 || kv == 0xff09 {
			return "tab"
		}
		if kv >= 'A' && kv <= 'Z' {
			return strings.ToLower(string(rune(kv)))
		}
		if kv >= 0x21 && kv <= 0x7e {
			return string(rune(kv))
		}
		return ""
	}

	// German QWERTZ subset: level-0 has letters, digits, '.', ',', '+', '#', '-', 'ß' (non-ASCII),
	// while '/', '=', ';', ':' are shifted (no level-0 base).
	deLevel0 := map[uint32]bool{
		'0': true, '1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true, '8': true, '9': true,
		'.': true, ',': true, '+': true, '#': true, '-': true, 'a': true, 'd': true,
	}
	deLayout := keyShiftLayout{
		available: true,
		baseKeyval: func(keycode uint32) uint32 {
			switch keycode {
			case 16: // 7 / '/'
				return '7'
			case 20: // ß / '?'
				return 0x00df // GDK_KEY_ssharp
			case 60: // '.' / ':'
				return '.'
			case 35: // '+' / '*'
				return '+'
			default:
				return 0
			}
		},
		hasLevel0: func(kv uint32) bool { return deLevel0[kv] },
	}

	// 1. German Ctrl+Shift+ß (produces '?'): '/' has no level-0 key -> falls back to US shift+/.
	got := shortcutNamesForKey(20, '?', true, false, true, false, nameOf, deLayout)
	if !slices.Contains(got, "mod+shift+/") {
		t.Errorf("German Ctrl+Shift+ß ('?') = %v, want mod+shift+/", got)
	}

	// 2. German Ctrl+Shift+7 (produces '/'): base is '7' -> matches mod+shift+7 and unshifted mod+/,
	// must NOT steal mod+shift+/.
	got = shortcutNamesForKey(16, '/', true, false, true, false, nameOf, deLayout)
	if !slices.Contains(got, "mod+shift+7") || !slices.Contains(got, "mod+/") {
		t.Errorf("German Ctrl+Shift+7 ('/') = %v, want mod+shift+7 and mod+/", got)
	}
	if slices.Contains(got, "mod+shift+/") {
		t.Errorf("German Ctrl+Shift+7 ('/') unexpectedly matched mod+shift+/: %v", got)
	}

	// 3. German Ctrl++ ('+' lives at level 0, '=' has no level-0 key): matches mod++ and mod+shift+=.
	got = shortcutNamesForKey(35, '+', true, false, false, false, nameOf, deLayout)
	if !slices.Contains(got, "mod++") || !slices.Contains(got, "mod+shift+=") {
		t.Errorf("German Ctrl++ = %v, want mod++ and mod+shift+=", got)
	}

	// 4. German Ctrl+Shift+. (produces ':'): matches mod+shift+. AND US fallback mod+shift+;
	// (since ';' has no level-0 key on German).
	got = shortcutNamesForKey(60, ':', true, false, true, false, nameOf, deLayout)
	if !slices.Contains(got, "mod+shift+.") || !slices.Contains(got, "mod+shift+;") {
		t.Errorf("German Ctrl+Shift+. (':') = %v, want mod+shift+. and mod+shift+;", got)
	}

	// 5. French AZERTY: digits live at level 1, '!' lives at level 0.
	frLevel0 := map[uint32]bool{'&': true, '!': true, 'a': true, ';': true, ':': true}
	frLayout := keyShiftLayout{
		available: true,
		baseKeyval: func(keycode uint32) uint32 {
			if keycode == 10 {
				return '&'
			}
			if keycode == 61 {
				return '!'
			}
			return 0
		},
		hasLevel0: func(kv uint32) bool { return frLevel0[kv] },
	}
	// Ctrl+Shift+& (produces '1') stays mod+shift+1.
	got = shortcutNamesForKey(10, '1', true, false, true, false, nameOf, frLayout)
	if !slices.Contains(got, "mod+shift+1") {
		t.Errorf("AZERTY Ctrl+Shift+& ('1') = %v, want mod+shift+1", got)
	}
	// Ctrl+! must NOT match mod+shift+1 (digits are excluded from US punctuation fallback).
	got = shortcutNamesForKey(61, '!', true, false, false, false, nameOf, frLayout)
	if slices.Contains(got, "mod+shift+1") {
		t.Errorf("AZERTY Ctrl+! unexpectedly matched mod+shift+1: %v", got)
	}

	// 6. resolveShiftedKey directly verifies US fallback and Shift dropping when fallback is level 0.
	if kv, keepShift, ok := resolveShiftedKey('/', nil, func(kv uint32) bool { return deLevel0[kv] }); !ok || kv != '?' || !keepShift {
		t.Errorf("resolveShiftedKey('/' on DE) = (%q, %v, %v), want ('?', true, true)", rune(kv), keepShift, ok)
	}
	if kv, keepShift, ok := resolveShiftedKey('=', nil, func(kv uint32) bool { return deLevel0[kv] }); !ok || kv != '+' || keepShift {
		t.Errorf("resolveShiftedKey('=' on DE) = (%q, %v, %v), want ('+', false, true)", rune(kv), keepShift, ok)
	}
	if _, _, ok := resolveShiftedKey('1', nil, func(kv uint32) bool { return frLevel0[kv] }); ok {
		t.Errorf("resolveShiftedKey('1' on AZERTY) unexpectedly fell back")
	}
}

func TestHyprlandMaximizedMeaninglessLogic(t *testing.T) {
	if !hyprlandMaximizedMeaningless(func(k string) (string, bool) {
		if k == "HYPRLAND_INSTANCE_SIGNATURE" {
			return "abc123_1700000000", true
		}
		return "", false
	}) {
		t.Error("expected HYPRLAND_INSTANCE_SIGNATURE to mark maximized meaningless")
	}
	if hyprlandMaximizedMeaningless(func(string) (string, bool) { return "", true }) {
		t.Error("empty HYPRLAND_INSTANCE_SIGNATURE should not mark maximized meaningless")
	}
	if hyprlandMaximizedMeaningless(func(string) (string, bool) { return "", false }) {
		t.Error("missing HYPRLAND_INSTANCE_SIGNATURE should not mark maximized meaningless")
	}
	if reportedMaximized(true, true) {
		t.Error("reportedMaximized(true, true) = true, want false")
	}
	if !reportedMaximized(true, false) {
		t.Error("reportedMaximized(true, false) = false, want true")
	}
	if reportedMaximized(false, false) {
		t.Error("reportedMaximized(false, false) = true, want false")
	}
}
