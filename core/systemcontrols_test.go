package core_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func systemSegmented(selected func() int, onChange func(int)) core.SystemSegmented {
	return core.SystemSegmented{
		TestID:   "filter",
		Label:    "Filter",
		Selected: selected,
		OnChange: onChange,
		Segments: func() []core.SystemSegment {
			return []core.SystemSegment{{Label: "All"}, {Label: "Mine"}, {Label: "Failed"}}
		},
	}
}

var iosSystemEnv = driver.Environment{OS: driver.OSIOS}

func TestSystemSegmentedFollowsTheApp(t *testing.T) {
	var at *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		at = core.NewSignal(cx, 0)
		return systemSegmented(at.Get, at.Set)
	}, nsgotest.Environment(iosSystemEnv))
	app.Emit("id:filter", "change", 2)
	if got := app.FindMounted("id:filter").NativeProps["selectedIndex"]; at.GetUntracked() != 2 || got != 2 {
		t.Fatalf("selected %d with %v after the app took the change", at.GetUntracked(), got)
	}
}

func TestSystemSegmentedGoesBackWhenTheAppKeepsItsValue(t *testing.T) {
	heard := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		at := core.NewSignal(cx, 0)
		return systemSegmented(at.Get, func(int) { heard = true })
	}, nsgotest.Environment(iosSystemEnv))
	app.Emit("id:filter", "change", 2)
	if !heard {
		t.Fatal("OnChange was not called")
	}
	if got := app.FindMounted("id:filter").NativeProps["selectedIndex"]; got != 0 {
		t.Fatalf("selectedIndex = %v after the app refused the change", got)
	}
}
