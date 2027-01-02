package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain hands the main thread to the platform under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// A phone's status bar covers nothing, and every control is on its screen.
func TestFitsAPhone(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a phone's insets are headless")
	}
	app := nsgotest.Start(t, Root, nsgotest.Size(414, 896), nsgotest.Environment(core.Environment{
		OS: core.OSIOS, Idiom: core.IdiomPhone, SafeArea: core.Edges{Top: 48, Bottom: 34}}))
	if y := app.Find("id:title").WindowFrame().Origin.Y; y < 48 {
		t.Errorf("the top is at %v, under the status bar", y)
	}
	for _, id := range []string{"draft"} {
		if f := app.Find("id:" + id).WindowFrame(); f.Origin.X < 0 || f.Origin.X+f.Size.Width > 414 {
			t.Errorf("%s is at %v, off the screen", id, f)
		}
	}
}
