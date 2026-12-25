package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestPressFollowsKeyboardShouldPersistTaps presses a button in a scroll view while a field in it shows the software keyboard: by default the press puts the keyboard away, as on iOS and Android, while KeyboardTapsHandled and KeyboardTapsAlways keep it. The press reaches the button either way, as on the platforms. A desktop has no software keyboard to put away.
func TestPressFollowsKeyboardShouldPersistTaps(t *testing.T) {
	for _, c := range []struct {
		name    string
		os      driver.OS
		idiom   driver.Idiom
		taps    driver.KeyboardTaps
		pressed bool
	}{
		{"ios never", driver.OSIOS, driver.IdiomPhone, driver.KeyboardTapsNever, true},
		{"android never", driver.OSAndroid, driver.IdiomPhone, driver.KeyboardTapsNever, true},
		{"ios handled", driver.OSIOS, driver.IdiomPhone, driver.KeyboardTapsHandled, true},
		{"ios always", driver.OSIOS, driver.IdiomPhone, driver.KeyboardTapsAlways, true},
		{"macos never", driver.OSMacOS, driver.IdiomDesktop, driver.KeyboardTapsNever, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			presses := 0
			a := Start(t, func(*core.Scope) core.Node {
				return core.Scroll{TestID: "scroll", Style: core.Style{Height: core.Pt(300)}, Behavior: core.ScrollBehavior{KeyboardShouldPersistTaps: c.taps}, Children: []core.Node{
					core.Input{TestID: "field", Style: core.Style{Height: core.Pt(40)}},
					core.View{TestID: "send", Role: core.RoleButton, Label: "Send", Style: core.Style{Height: core.Pt(40)}, OnPress: func(core.PressEvent) { presses++ }},
				}}
			}, Environment(driver.Environment{OS: c.os, Idiom: c.idiom}))
			a.Press("id:field")
			if !a.Find("id:field").Focused {
				t.Fatal("the field took no focus")
			}
			a.Press("id:send")
			if got := presses == 1; got != c.pressed {
				t.Fatalf("the press reached the button: %v, want %v", got, c.pressed)
			}
			soft := c.os == driver.OSIOS || c.os == driver.OSAndroid
			if want := !soft || c.taps != driver.KeyboardTapsNever; soft && a.Find("id:field").Focused != want {
				t.Fatalf("the field kept the focus: %v, want %v", a.Find("id:field").Focused, want)
			}
		})
	}
}
