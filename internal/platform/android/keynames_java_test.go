package android

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestKeyNamesJava runs NsgoView's naming of hardware keys on a JVM, with a Russian key character map.
func TestKeyNamesJava(t *testing.T) {
	testhost.RequireSource(t)
	source, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	var methods strings.Builder
	for _, start := range []string{"private static String[] names(KeyEvent e) {", "private static String latinName(int code, String name) {", "private static String latinKey(int code) {", "private static boolean otherScript(int c) {", "private static String keyName(KeyEvent e) {"} {
		_, rest, ok := strings.Cut(string(source), start)
		body, _, found := strings.Cut(rest, "\n    }\n")
		if !ok || !found {
			t.Fatalf("NsgoView has no %q", start)
		}
		methods.WriteString("    " + start + body + "\n    }\n")
	}
	runJava(t, "KeyNamesCheck", `package dev.oneo.nsgo;
import java.util.Arrays;
import java.util.Locale;
final class KeyCharacterMap {
    static final int COMBINING_ACCENT = 0x80000000;
    int get(int code, int meta) { return code == KeyEvent.KEYCODE_COMMA ? 0x431 : code == KeyEvent.KEYCODE_C ? 0x441 : code == KeyEvent.KEYCODE_A ? 'a' : code == KeyEvent.KEYCODE_Z ? '/' : code == KeyEvent.KEYCODE_0 ? 0xe0 : code == KeyEvent.KEYCODE_SLASH ? '.' : 0; }
}
final class KeyEvent {
    static final int KEYCODE_0 = 7, KEYCODE_9 = 16, KEYCODE_DPAD_UP = 19, KEYCODE_DPAD_DOWN = 20, KEYCODE_DPAD_LEFT = 21, KEYCODE_DPAD_RIGHT = 22,
        KEYCODE_A = 29, KEYCODE_C = 31, KEYCODE_Z = 54, KEYCODE_COMMA = 55, KEYCODE_PERIOD = 56, KEYCODE_TAB = 61, KEYCODE_SPACE = 62,
        KEYCODE_ENTER = 66, KEYCODE_DEL = 67, KEYCODE_GRAVE = 68, KEYCODE_MINUS = 69, KEYCODE_EQUALS = 70, KEYCODE_LEFT_BRACKET = 71,
        KEYCODE_RIGHT_BRACKET = 72, KEYCODE_BACKSLASH = 73, KEYCODE_SEMICOLON = 74, KEYCODE_APOSTROPHE = 75, KEYCODE_SLASH = 76,
        KEYCODE_PAGE_UP = 92, KEYCODE_PAGE_DOWN = 93, KEYCODE_ESCAPE = 111, KEYCODE_FORWARD_DEL = 112, KEYCODE_MOVE_HOME = 122,
        KEYCODE_MOVE_END = 123, KEYCODE_INSERT = 124, KEYCODE_F1 = 131, KEYCODE_F12 = 142, KEYCODE_NUMPAD_0 = 144, KEYCODE_NUMPAD_9 = 153,
        KEYCODE_NUMPAD_ENTER = 160;
    final int code;
    KeyEvent(int code) { this.code = code; }
    int getKeyCode() { return code; }
    boolean isCtrlPressed() { return true; }
    boolean isAltPressed() { return false; }
    boolean isShiftPressed() { return true; }
    boolean isMetaPressed() { return false; }
    KeyCharacterMap getKeyCharacterMap() { return new KeyCharacterMap(); }
}
public final class KeyNamesCheck {
`+methods.String()+`
    static void check(int code, String... want) {
        java.util.List<String> got = Arrays.asList(names(new KeyEvent(code)));
        for (String w : want) if (!got.contains("mod+shift+" + w) || !got.contains("ctrl+shift+" + w)) throw new AssertionError(code + " is " + got + ", want " + w);
        if (new java.util.HashSet<>(got).size() != 2 * want.length) throw new AssertionError(code + " is " + got);
    }
    public static void main(String[] args) {
        check(KeyEvent.KEYCODE_INSERT, "insert");
        check(KeyEvent.KEYCODE_A, "a");
        check(KeyEvent.KEYCODE_C, "\u0441", "c");
        check(KeyEvent.KEYCODE_Z, "/", "z"); // as Hebrew at Q
        check(KeyEvent.KEYCODE_0, "0"); // French "à"
        check(KeyEvent.KEYCODE_COMMA, "\u0431", ",");
        check(KeyEvent.KEYCODE_SLASH, ".");
        System.out.println("ok");
    }
}
`)
}
