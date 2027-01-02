package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain hands the main thread to the platform under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestStreamsTheReply(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(860, 760))
	app.Press("id:pace-fast")
	app.Advance(time.Second)
	if app.Exists("text:Fade in new characters") {
		t.Fatal("the reply arrived at once")
	}
	app.Advance(30 * time.Second)
	app.Find("text:Fade in new characters")
	app.Find("role:header Streaming Markdown smoothly")
	app.Press("id:replay")
	app.Advance(100 * time.Millisecond)
	if app.Exists("text:Fade in new characters") {
		t.Error("replaying kept the reply")
	}
}

// A phone's status bar covers nothing, and every control is on its screen.
func TestFitsAPhone(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a phone's insets are headless")
	}
	app := nsgotest.Start(t, Root, nsgotest.Size(414, 896), nsgotest.Environment(core.Environment{
		OS: core.OSIOS, Idiom: core.IdiomPhone, SafeArea: core.Edges{Top: 48, Bottom: 34}}))
	if y := app.Find("text:Markdown Stream").WindowFrame().Origin.Y; y < 48 {
		t.Errorf("the top is at %v, under the status bar", y)
	}
	for _, id := range []string{"pace-slow", "pace-bursts", "fade", "replay"} {
		if f := app.Find("id:" + id).WindowFrame(); f.Origin.X < 0 || f.Origin.X+f.Size.Width > 414 {
			t.Errorf("%s is at %v, off the screen", id, f)
		}
	}
}
