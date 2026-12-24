//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestLayoutCodeNamesFollowTheLayout translates the French (AZERTY), German (QWERTZ) and Russian keyboard layouts by their input sources, selecting none: the key in QWERTY's W position keeps its physical code KeyW while the name the layout gives it follows the layout (#1242).
func TestLayoutCodeNamesFollowTheLayout(t *testing.T) {
	onMain(func() { layoutCodeNamesFollowTheLayout(t) })
}

func layoutCodeNamesFollowTheLayout(t *testing.T) {
	for _, c := range []struct {
		source string
		want   map[string]string
	}{
		{"com.apple.keylayout.US", map[string]string{"KeyW": "w", "KeyQ": "q", "KeyY": "y", "KeyZ": "z", "ArrowLeft": "left", "ShiftRight": "shift"}},
		{"com.apple.keylayout.French", map[string]string{"KeyW": "z", "KeyQ": "a", "KeyA": "q", "KeyZ": "w", "ArrowLeft": "left", "ShiftRight": "shift"}},
		{"com.apple.keylayout.German", map[string]string{"KeyW": "w", "KeyY": "z", "KeyZ": "y", "ArrowLeft": "left", "ShiftRight": "shift"}},
		{"com.apple.keylayout.Russian", map[string]string{"KeyC": "с", "KeyW": "ц", "Comma": "б", "ArrowLeft": "left"}},
	} {
		t.Run(c.source, func(t *testing.T) {
			tis := inputSources()
			filter := objc.ID(apple.Class("NSDictionary")).Send(sel("dictionaryWithObject:forKey:"), apple.NSString(c.source), tis.id)
			found := objc.ID(tis.find(uintptr(filter), true))
			if found == 0 || found.Send(sel("count")) == 0 {
				t.Skipf("the %s input source is not installed", c.source)
			}
			defer apple.Release(uintptr(found))
			names := layoutCodeNames(uintptr(found.Send(sel("firstObject"))), keyboardLayout().typeOf())
			for code, want := range c.want {
				if got := names[code]; got != want {
					t.Errorf("%s names %s %q, want %q", c.source, code, got, want)
				}
			}
		})
	}
}

// TestShortcutsOnARussianLayout presses es, at C's position, with Command: the key has its own letter's name and matches a shortcut by its Latin position too. The event is a stand-in for AppKit's, whose characters follow the layout selected on this Mac.
func TestShortcutsOnARussianLayout(t *testing.T) {
	onMain(func() {
		loadAppKit()
		class := apple.RegisterClass("NsgoTestRussianKey", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("keyCode"), Fn: func(objc.ID, objc.SEL) uint16 { return 8 }},
			{Cmd: sel("modifierFlags"), Fn: func(objc.ID, objc.SEL) uint { return 1 << 20 }},
			{Cmd: sel("isARepeat"), Fn: func(objc.ID, objc.SEL) bool { return false }},
			{Cmd: sel("charactersByApplyingModifiers:"), Fn: func(objc.ID, objc.SEL, uint) objc.ID { return apple.NSString("С") }},
		})
		event := objc.ID(class).Send(selNew)
		defer event.Send(selRelease)
		if got := keyName(event); got != "с" {
			t.Errorf("the key is named %q, want es", got)
		}
		for _, key := range []string{"mod+c", "mod+с"} {
			s := &surface{keys: []driver.KeyBinding{{Key: key, ID: 7}}}
			s.keyMatcher.SetKeymap(s.keys)
			if id, consumed := s.binding(event); id != 7 || !consumed {
				t.Errorf("%q matches %d, %v; want 7", key, id, consumed)
			}
		}
	})
}
