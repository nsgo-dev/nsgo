//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestShortcutsOnOtherLayouts presses keys as GDK reports them on layouts without Latin letters, whose letters have keyvals of their own, and on a French one.
func TestShortcutsOnOtherLayouts(t *testing.T) {
	const title = "nsgo-layout-keys"
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		log := core.NewSignal(cx, "")
		cx.Effect(func() { cx.SetTitle(title + "|" + log.Get()) })
		for _, key := range []string{"mod+c", "mod+,", "mod+w", "mod+1", "mod+left", "mod+ю"} {
			cx.OnKey(key, func() { log.Update(func(l string) string { return l + key + " " }) })
		}
		return core.View{}
	}, Options{Title: title, Width: 200, Height: 100})
	waitForTitle(t, w, title+"|")
	want := title + "|"
	for _, c := range []struct {
		what            string
		keyval, keycode uint32
		want            string
	}{
		{"Russian es at C", 0x6d3, 54, "mod+c "},
		{"Russian be at comma", 0x6c2, 59, "mod+, "},
		{"Russian yu, bound itself", 0x6c0, 60, "mod+ю "},
		{"Hebrew shin at A", 0xcf9, 38, ""},
		{"Hebrew apostrophe at W", '\'', 25, "mod+w "},
		{"French a at Q", 'a', 24, ""},
		{"French comma at M", ',', 58, "mod+, "},
		{"French ampersand at 1", '&', 10, "mod+1 "},
		{"keypad Left", 0xff96, 83, "mod+left "},
	} {
		w.onLoop(t, func() {
			keyPressedCallback(0, c.keyval, c.keycode, gdkControl, w.handle)
			keyReleasedCallback(0, c.keyval, c.keycode, gdkControl, w.handle)
		})
		t.Log(c.what)
		want += c.want
		waitForTitle(t, w, want)
	}
}
