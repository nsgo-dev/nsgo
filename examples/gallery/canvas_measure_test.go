package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestCanvasMeasuring shows the measured paths at a progress, then plays
// them for a moment.
func TestCanvasMeasuring(t *testing.T) {
	app := startDesktop(t, nsgotest.Size(1500, 1400))
	open(app, "Canvas")
	app.Find("id:measuring")
	app.Screenshot("canvas-measuring")
	app.Press("text:Play")
	app.Find("text:Pause")
	app.Press("text:Pause")
	app.Find("text:Play")
}
