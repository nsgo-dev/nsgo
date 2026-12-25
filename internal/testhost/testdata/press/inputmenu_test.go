package press_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// An input with OnContextMenu has the secondary click in place of the
// platform's menu, with the edit actions it can take, and runs Ref's edit
// actions in the platform's own field; one without keeps the platform's menu.
func TestInputContextMenuAndEditActions(t *testing.T) {
	desktopPointer(t)
	var ref core.Ref
	var menus []core.EditAction
	var text string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.All(20), Gap: 10}, Children: []core.Node{
			core.Input{TestID: "own", Ref: &ref, Style: core.Style{Width: core.Pt(200), Height: core.Pt(28)},
				OnChange:      func(s string) { text = s },
				OnContextMenu: func(core.ContextMenuEvent) { menus = append(menus, ref.EditActions()) }},
			core.Input{TestID: "plain", Style: core.Style{Width: core.Pt(200), Height: core.Pt(28)}},
		}}
	}, nsgotest.Size(300, 200))
	if app.Find("plain").Events.Has(nsgotest.EventContextMenu) {
		t.Fatal("an input without OnContextMenu asks for its menus")
	}
	app.Type("own", "Hello world")
	app.Select("own", 6, 11)
	app.RightClick("own")
	app.WaitUntil(5*time.Second, func() bool { return len(menus) == 1 })
	if got := menus[0]; got&(core.EditCut|core.EditCopy|core.EditSelectAll) != core.EditCut|core.EditCopy|core.EditSelectAll {
		t.Fatalf("the menu offered %b, want Cut, Copy and Select All", got)
	}
	app.Post(ref.Cut)
	app.WaitUntil(5*time.Second, func() bool { return text == "Hello " })
	if nsgotest.Target() == "web" {
		return // a page reads the clipboard only with the browser's leave
	}
	app.Post(func() {
		ref.SelectAll()
		ref.Paste()
	})
	app.WaitUntil(5*time.Second, func() bool { return text == "world" })
}
