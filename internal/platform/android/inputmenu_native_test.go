//go:build android && nsgotest

package android

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A long press selecting a word in an input with OnContextMenu keeps
// Android's selection, but the app's menu replaces the floating toolbar,
// and Ref's edit actions run in the field.
func TestInputContextMenuReplacesTheFloatingToolbar(t *testing.T) {
	const wait = 10 * time.Second
	var ref core.Ref
	var menus []core.EditAction
	var text string
	var selected core.TextRange
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.All(40)}, Children: []core.Node{
			core.Input{TestID: "own", Ref: &ref, DefaultValue: "Wonderful", Style: core.Style{Width: core.Pt(140), Height: core.Pt(48), FontSize: 20},
				OnChange:          func(s string) { text = s },
				OnSelectionChange: func(r core.TextRange) { selected = r },
				OnContextMenu:     func(core.ContextMenuEvent) { menus = append(menus, ref.EditActions()) }},
		}}
	})
	// The word starts the field: a finger past its end would place the caret.
	app.LongPressAt("id:own", driver.Point{X: 30, Y: 24})
	app.WaitUntil(wait, func() bool { return len(menus) > 0 })
	if selected != (core.TextRange{Start: 0, End: 9}) {
		t.Errorf("the long press selected %v, want the word", selected)
	}
	if got := menus[len(menus)-1]; got&(core.EditCut|core.EditCopy|core.EditSelectAll) != core.EditCut|core.EditCopy|core.EditSelectAll {
		t.Errorf("the menu offered %b, want Cut, Copy and Select All", got)
	}
	app.Post(ref.Cut)
	app.WaitUntil(wait, func() bool { return text == "" })
	app.Post(ref.Undo)
	app.WaitUntil(wait, func() bool { return text == "Wonderful" })
}
