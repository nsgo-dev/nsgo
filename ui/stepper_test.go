package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestStepper marks completed steps with the accent and reads each
// step's status, returns to a completed step with a press but not to
// one ahead, and shows a failed step's error in place of its
// description.
func TestStepper(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var current *core.Signal[int]
		words := map[StepStatus]string{StepUpcoming: "upcoming", StepCurrent: "current", StepComplete: "completed", StepFailed: "failed"}
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			current = core.NewSignal(cx, 2)
			return Stepper{TestID: "steps", Label: "Progress", Current: current.Get, OnSelect: current.Set,
				StatusText: func(s StepStatus) string { return words[s] },
				Steps: []StepperStep{{Label: "Account"}, {Label: "Profile", Description: "Your name"},
					{Label: "Plan"}, {Label: "Pay", Description: "Card", Error: "Card declined"}}}
		})
		disc := func(i int) core.Color {
			return app.Find("steps-" + string(rune('0'+i))).Children[0].Children[1].Style.Background
		}
		if disc(0) != p.AccentFill || disc(2) == p.AccentFill {
			t.Fatal("only the completed steps are filled with the accent")
		}
		if got := app.Find("steps-1").Props.Label; got != "Profile, completed" {
			t.Fatalf("a completed step reads %q", got)
		}
		app.Find("Card declined")
		if app.Exists("Card") {
			t.Fatal("a failed step shows its description beside its error")
		}
		if !app.Find("steps-3").Props.Disabled {
			t.Fatal("a step ahead can be pressed")
		}
		app.Press("steps-0")
		app.Settle()
		if current.Get() != 0 || app.Find("steps-0").Props.Label != "Account, current" {
			t.Fatalf("pressing a completed step went to %d", current.Get())
		}
	})
}

func TestStepperFailedProgress(t *testing.T) {
	headless(t)
	for _, layout := range []struct {
		name              string
		vertical, compact bool
	}{
		{"row", false, false},
		{"column", true, false},
		{"compact-row", false, true},
		{"compact-column", true, true},
	} {
		t.Run(layout.name, func(t *testing.T) {
			var current *core.Signal[int]
			app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
				current = core.NewSignal(cx, -3)
				steps := Stepper{TestID: "default", Vertical: layout.vertical, Compact: layout.compact,
					Steps: []StepperStep{{Label: "Account", Error: "Invalid"}, {Label: "Pay"}}}
				bound := steps
				bound.TestID, bound.Current, bound.CompleteLabel = "bound", current.Get, "Done"
				return core.Group{steps, bound}
			})
			check := func(id string, done bool) {
				t.Helper()
				first := app.Find(id + "-0")
				marker := first.Children[0]
				ring := marker.Children[0].Style.Opacity
				alert := marker.Children[1].Children[2].Style.Opacity
				fill := first.Parent.Children[1].Children[0].Style.Transform
				scale := fill.ScaleX
				if layout.vertical {
					scale = fill.ScaleY
				}
				if alert != 1 {
					t.Fatalf("%s: failed step alert opacity = %v", id, alert)
				}
				if done {
					if ring != 0 || scale != 1 {
						t.Fatalf("%s: past failed step, ring opacity=%v, connector scale=%v", id, ring, scale)
					}
				} else if ring != 1 || scale <= 0 || scale >= 0.001 {
					t.Fatalf("%s: on failed step, ring opacity=%v, connector scale=%v", id, ring, scale)
				}
			}
			check("default", false)
			check("bound", false)
			current.Set(10)
			app.Settle()
			check("bound", true)
			if layout.compact && !layout.vertical {
				app.Find("text:Invalid")
				app.Find("text:Done")
			}
			if app.Find("bound-1").Props.Role == core.RoleButton {
				t.Fatal("completed step without OnSelect is a button")
			}
		})
	}
}

func TestStepperSelection(t *testing.T) {
	headless(t)
	var current *core.Signal[int]
	selected := -1
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		current = core.NewSignal(cx, 2)
		words := [...]string{StepUpcoming: "upcoming", StepCurrent: "current", StepComplete: "completed", StepFailed: "failed"}
		return Stepper{TestID: "steps", Current: current.Get, OnSelect: func(i int) { selected = i },
			StatusText: func(s StepStatus) string { return words[s] },
			Steps:      []StepperStep{{Label: "Cart"}, {Label: "Account", Error: "Invalid"}, {Label: "Pay"}, {Label: "Review"}}}
	})
	check := func(id, label string, want int) {
		t.Helper()
		enabled := want >= 0
		step := app.Find(id)
		if p := step.Props; p.Label != label || p.Role != core.RoleButton || p.Disabled == enabled {
			t.Fatalf("%s: label=%q role=%v disabled=%v, want %q button enabled=%v", id, p.Label, p.Role, p.Disabled, label, enabled)
		}
		selected = -1
		if enabled {
			app.AccessibilityAction(id, core.ActionActivate)
		} else {
			// A press already sent by the platform must not select a disabled step.
			app.Report(nsgotest.Event{Kind: nsgotest.EventPress, ID: step.ID, Count: 1})
		}
		if selected != want {
			t.Fatalf("%s: selected %d, want %d", id, selected, want)
		}
	}
	check("steps-0", "Cart, completed", 0)
	check("steps-1", "Account, failed", -1)
	check("steps-2", "Pay, current", -1)
	check("steps-3", "Review, upcoming", -1)
	current.Set(9)
	app.Settle()
	check("steps-1", "Account, failed", -1)
	check("steps-2", "Pay, completed", 2)
	current.Set(-1)
	app.Settle()
	check("steps-0", "Cart, current", -1)
}
