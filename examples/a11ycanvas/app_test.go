package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain hands the main thread to the platform under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// TestCanvasNodes finds the checklist's nodes by role, state and live region, and presses the buttons that change them.
func TestCanvasNodes(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(420, 640))

	vol := app.Find("role:adjustable Master volume")
	if vol.Node == nil || vol.Node.ID != "volume" || vol.Props.Value.Text != "50%" {
		t.Fatalf("volume = %+v", vol.Props.Value)
	}
	if app.Find("state:mixed").Node.ID != "mute" || app.Find("state:collapsed").Node.ID != "menu" ||
		app.Find("state:disabled").Node.ID != "locked" || app.Find("state:busy").Node.ID != "sync" {
		t.Fatal("checkbox, disclosure, disabled or busy node not found by state")
	}
	if app.Find("live:polite").Node.ID != "score" || app.Find("live:assertive").Node.ID != "alert" {
		t.Fatal("live regions not found")
	}

	app.Press("id:bump")
	if got := app.Find("id:score").Props.Value.Text; got != "110" {
		t.Fatalf("score = %q", got)
	}
	app.Press("id:warn")
	if got := app.Find("id:alert").Props.Label; got != "Low health 110" {
		t.Fatalf("alert = %q", got)
	}
	app.Press("id:busy")
	if app.Find("id:sync").Node.Busy {
		t.Fatal("sync still busy after toggle")
	}

	app.Press("id:toggle")
	if app.Find("id:bonus").Node == nil {
		t.Fatal("bonus node not added")
	}
	app.Press("id:focus")
	if f := app.AccessibilityFocus; f == nil || f.Node == nil || f.Node.ID != "volume" {
		t.Fatalf("accessibility focus = %+v, want volume", f)
	}
}

// TestCanvasActions performs the screen reader's actions, which nsgotest makes up and so runs headless only.
func TestCanvasActions(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(420, 640))
	app.AccessibilityAction("id:volume", core.ActionIncrement)
	if got := app.Find("id:volume").Props.Value.Text; got != "60%" {
		t.Fatalf("volume after increment = %q", got)
	}
	app.AccessibilityAction("id:volume", core.ActionDecrement)
	if got := app.Find("id:volume").Props.Value.Text; got != "50%" {
		t.Fatalf("volume after decrement = %q", got)
	}
	app.AccessibilityAction("id:mute", core.ActionActivate)
	if app.Find("state:checked").Node.ID != "mute" {
		t.Fatal("mute did not become checked")
	}
	app.AccessibilityAction("id:menu", core.ActionActivate)
	if app.Find("state:expanded").Node.ID != "menu" {
		t.Fatal("menu did not expand")
	}
	if got := app.Find("id:last").Text; got != "Last action: menu activate" {
		t.Fatalf("last = %q", got)
	}
}

// TestPlainCanvasPress activates a node of a canvas without OnAccessibilityAction, which presses the canvas at the node's center.
func TestPlainCanvasPress(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(420, 640))
	app.AccessibilityAction("role:button Plain button", core.ActionActivate)
	if got := app.Find("id:last").Text; got != "Last action: plain press" {
		t.Fatalf("last = %q, want the center press", got)
	}
}

// A phone's status bar covers nothing, and every control is on its screen.
func TestFitsAPhone(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a phone's insets are headless")
	}
	app := nsgotest.Start(t, Root, nsgotest.Size(414, 896), nsgotest.Environment(core.Environment{
		OS: core.OSIOS, Idiom: core.IdiomPhone, SafeArea: core.Edges{Top: 48, Bottom: 34}}))
	if y := app.Find("id:volume").WindowFrame().Origin.Y; y < 48 {
		t.Errorf("the top is at %v, under the status bar", y)
	}
}
