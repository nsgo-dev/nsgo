package tui

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// row returns row y of g as text.
func row(g *grid, y int) string {
	var b strings.Builder
	for x := range g.width {
		b.WriteString(g.at(x, y).text)
	}
	return b.String()
}

func screenText(g *grid) string {
	var rows []string
	for y := range g.height {
		rows = append(rows, row(g, y))
	}
	return strings.Join(rows, "\n")
}

// find returns the cell where s starts on the screen.
func find(t *testing.T, g *grid, s string) (int, int) {
	t.Helper()
	for y := range g.height {
		if i := strings.Index(row(g, y), s); i >= 0 {
			return len([]rune(row(g, y)[:i])), y
		}
	}
	t.Fatalf("%q is not on the screen:\n%s", s, screenText(g))
	return 0, 0
}

func cellPoint(x, y int) driver.Point {
	return driver.Point{X: (driver.Points(x) + .5) * cellWidth, Y: (driver.Points(y) + .5) * cellHeight}
}

func TestCellAlertIsDrawnNavigatedAndAnswered(t *testing.T) {
	tr, events := fixture()
	last := func() driver.Event { return (*events)[len(*events)-1] }
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{
		ID: 4, Title: "Delete file?", Message: "The file goes for good.",
		Actions: []driver.AlertAction{{Label: "Delete", Role: driver.AlertDestructive}, {Label: "Keep"}, {Label: "Cancel", Role: driver.AlertCancel}},
	}}}})
	g := tr.render(60, 20)
	find(t, g, "Delete file?")
	find(t, g, "The file goes for good.")
	cx, cy := find(t, g, "< Cancel >")
	dx, _ := find(t, g, "< Delete >")
	kx, _ := find(t, g, "< Keep >")
	if !(cx < dx && dx < kx) {
		t.Fatalf("buttons not cancel first:\n%s", screenText(g))
	}
	if c := g.at(kx, cy); !c.reverse || !c.bold {
		t.Fatalf("the default button is not focused and bold: %+v", c)
	}
	if c := g.at(dx+2, cy); c.fg != destructiveColor {
		t.Fatalf("the destructive button is not red: %+v", c)
	}
	// Keys go to the alert, not the app.
	n := len(*events)
	tr.key("k", "k", driver.Modifiers{Control: true}, false)
	tr.key("left", "", driver.Modifiers{}, false)
	if len(*events) != n {
		t.Fatalf("the app heard keys behind an alert: %+v", (*events)[n:])
	}
	tr.key("enter", "", driver.Modifiers{}, false)
	if ev := last(); ev.Kind != driver.EventAlert || ev.Count != 4 || ev.Index != 0 {
		t.Fatalf("Enter answered %+v, want Delete (0)", ev)
	}
	if tr.overlay() {
		t.Fatal("the alert stayed")
	}

	// A press chooses; Escape chooses cancel; a press beside a cancelable
	// alert dismisses it.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{ID: 5, Title: "One", Actions: []driver.AlertAction{{Label: "A"}, {Label: "B"}}}},
		{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{ID: 6, Title: "Two", Actions: []driver.AlertAction{{Label: "Go"}, {Label: "Stop", Role: driver.AlertCancel}}}},
		{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{ID: 7, Title: "Three", Cancelable: true}},
	}})
	g = tr.render(60, 20)
	bx, by := find(t, g, "< B >")
	tr.mouseDown(cellPoint(bx+1, by), driver.Modifiers{})
	tr.mouseUp(cellPoint(bx+1, by), driver.Modifiers{})
	if ev := last(); ev.Count != 5 || ev.Index != 1 {
		t.Fatalf("press answered %+v", ev)
	}
	tr.render(60, 20)
	tr.key("escape", "", driver.Modifiers{}, false)
	if ev := last(); ev.Count != 6 || ev.Index != 1 {
		t.Fatalf("Escape answered %+v", ev)
	}
	g = tr.render(60, 20)
	find(t, g, "< OK >")
	tr.mouseDown(cellPoint(0, 0), driver.Modifiers{})
	if ev := last(); ev.Count != 7 || ev.Index != -1 {
		t.Fatalf("a press beside the alert answered %+v", ev)
	}
}

func TestCellSheetListsActionsCancelLast(t *testing.T) {
	tr, _ := fixture()
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{
		ID: 1, Title: "Share", Sheet: true,
		Actions: []driver.AlertAction{{Label: "Cancel", Role: driver.AlertCancel}, {Label: "Mail"}, {Label: "Messages"}},
	}}}})
	g := tr.render(60, 20)
	_, cy := find(t, g, "< Cancel >")
	_, my := find(t, g, "< Mail >")
	_, sy := find(t, g, "< Messages >")
	if !(my < sy && sy < cy) {
		t.Fatalf("sheet rows:\n%s", screenText(g))
	}
}

func TestCellPopupMenu(t *testing.T) {
	tr, events := fixture()
	tr.render(60, 20)
	last := func() driver.Event { return (*events)[len(*events)-1] }
	v := tr.views[2]
	tr.setFocus(v)
	tr.key("a", "hello", driver.Modifiers{}, false)
	menu := []driver.MenuEntry{
		{ID: 1, Label: "Open", Shortcut: "mod+o"},
		{ID: 2, Label: "Disabled", Disabled: true},
		{Separator: true},
		{ID: 3, Label: "Share", Items: []driver.MenuEntry{{ID: 31, Label: "Mail"}, {ID: 32, Label: "Link", Checkable: true, Checked: true}}},
		{Role: driver.MenuAbout},
		{Role: driver.MenuSelectAll},
	}
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemPopupMenu, Count: 9, Point: cellPoint(4, 2), Payload: menu}}})
	g := tr.render(60, 20)
	ox, oy := find(t, g, "Open")
	find(t, g, "Ctrl+O")
	find(t, g, "Select All")
	if strings.Contains(screenText(g), "About") {
		t.Fatal("the terminal showed an About item it has no window for")
	}
	if oy != 3 || ox < 4 {
		t.Fatalf("menu not at the pointer:\n%s", screenText(g))
	}
	n := len(*events)
	tr.key("down", "", driver.Modifiers{}, false)
	tr.key("down", "", driver.Modifiers{}, false)
	tr.key("right", "", driver.Modifiers{}, false)
	g = tr.render(60, 20)
	mx, my := find(t, g, "Mail")
	if c := g.at(mx, my); !c.reverse {
		t.Fatalf("the submenu's first item is not focused:\n%s", screenText(g))
	}
	find(t, g, "✓")
	if len(*events) != n {
		t.Fatalf("the app heard menu keys: %+v", (*events)[n:])
	}
	tr.key("enter", "", driver.Modifiers{}, false)
	if ev := (*events)[len(*events)-2]; ev.Kind != driver.EventMenu || ev.Count != 31 {
		t.Fatalf("choosing reported %+v", ev)
	}
	if ev := last(); ev.Kind != driver.EventMenuClosed || ev.Count != 9 || tr.menu != nil {
		t.Fatalf("closing reported %+v", ev)
	}

	// A role's item acts on the focused field without telling the app.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemPopupMenu, Count: 10, Point: cellPoint(4, 2), Payload: menu}}})
	g = tr.render(60, 20)
	sx, sy := find(t, g, "Select All")
	tr.hover(cellPoint(sx, sy), driver.Modifiers{})
	tr.mouseDown(cellPoint(sx, sy), driver.Modifiers{})
	tr.mouseUp(cellPoint(sx, sy), driver.Modifiers{})
	if v.selection.Start != 0 || v.selection.End != 5 {
		t.Fatalf("Select All selected %+v", v.selection)
	}
	if ev := last(); ev.Kind != driver.EventMenuClosed || ev.Count != 10 {
		t.Fatalf("role item reported %+v", ev)
	}

	// Escape and a press outside close it with nothing chosen.
	for _, close := range []func(){
		func() { tr.key("escape", "", driver.Modifiers{}, false) },
		func() { tr.mouseDown(cellPoint(59, 19), driver.Modifiers{}) },
	} {
		tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemPopupMenu, Count: 11, Point: cellPoint(4, 2), Payload: menu}}})
		tr.render(60, 20)
		n := len(*events)
		close()
		if got := (*events)[n:]; len(got) != 1 || got[0].Kind != driver.EventMenuClosed || got[0].Count != 11 {
			t.Fatalf("closing reported %+v", got)
		}
	}
}

func TestCellPopupMenuKeepsOnScreen(t *testing.T) {
	tr, _ := fixture()
	tr.render(60, 20)
	menu := []driver.MenuEntry{{ID: 1, Label: "First"}, {ID: 2, Label: "Second"}}
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemPopupMenu, Count: 1, Point: cellPoint(58, 19), Payload: menu}}})
	g := tr.render(60, 20)
	x, y := find(t, g, "Second")
	if x+len("Second") > 60 || y >= 19 {
		t.Fatalf("menu off screen:\n%s", screenText(g))
	}
}

func TestNarrowTerminalAlertsMenusAndGridSurvive(t *testing.T) {
	// Alerts and sheets across every width from 1 to 22 columns and short heights
	// must fit completely inside the viewport and never panic.
	for _, sheet := range []bool{false, true} {
		for width := 1; width <= 22; width++ {
			for _, height := range []int{1, 2, 3, 5, 9} {
				tr, _ := fixture()
				tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{
					ID: 1, Title: "Confirm deletion", Message: "This cannot be undone.", Sheet: sheet, Cancelable: true,
					Actions: []driver.AlertAction{{Label: "Delete", Role: driver.AlertDestructive}, {Label: "Cancel", Role: driver.AlertCancel}},
				}}}})
				a := tr.alerts[0]
				l := a.layout(width, height)
				if l.box.x < 0 || l.box.y < 0 || l.box.x+l.box.w > width || l.box.y+l.box.h > height {
					t.Fatalf("sheet=%v %dx%d: box %+v overflows screen", sheet, width, height, l.box)
				}
				g := tr.render(width, height)
				if g.width != width || g.height != height {
					t.Fatalf("grid size = %dx%d, want %dx%d", g.width, g.height, width, height)
				}
				tr.mouseDown(cellPoint(0, 0), driver.Modifiers{})
				tr.mouseUp(cellPoint(0, 0), driver.Modifiers{})
			}
		}
	}

	// Popup menus with separators, checkmarks, submenus and shortcuts survive 1..15 columns.
	menu := []driver.MenuEntry{
		{ID: 1, Label: "Open", Shortcut: "mod+o"},
		{Separator: true},
		{ID: 2, Label: "Check", Checkable: true, Checked: true},
		{ID: 3, Label: "Sub", Items: []driver.MenuEntry{{ID: 31, Label: "Leaf"}}},
	}
	for width := 1; width <= 15; width++ {
		for _, height := range []int{1, 2, 3, 5} {
			tr, _ := fixture()
			tr.render(width, height)
			tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemPopupMenu, Count: 1, Point: cellPoint(0, 0), Payload: menu}}})
			if l := tr.menu.levels[0]; l.box.x < 0 || l.box.y < 0 || l.box.x+l.box.w > width || l.box.y+l.box.h > height {
				t.Fatalf("menu %dx%d: box %+v overflows screen", width, height, l.box)
			}
			_ = tr.render(width, height)
		}
	}

	// Wide hosted alternative label and focused input cursor in 1..4 column grids must not panic.
	tr, _ := contentTree(driver.KindWeb, driver.Size{Width: 160, Height: 48}, driver.MountItem{Kind: driver.ItemAccessibilityLabel, ID: 2, Value: "Wide Hosted View"})
	for width := 1; width <= 4; width++ {
		_ = tr.render(width, 2)
	}
	tr2, _ := fixture()
	v := tr2.views[2]
	tr2.setFocus(v)
	tr2.pasteText(v, "abcdefghij")
	g := tr2.render(1, 1)
	if g.cursorX >= g.width || g.cursorY >= g.height {
		t.Fatalf("cursor (%d, %d) escaped 1x1 grid", g.cursorX, g.cursorY)
	}
	// Wide glyphs rendered into a 1x1 grid must not panic.
	wideText := (textEngine{}).Prepare(&driver.AttributedText{Text: "界界"}).Layout(driver.Size{Width: 32})
	tr2.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 5, View: driver.KindText},
		{Kind: driver.ItemInsert, ID: 5, Parent: 1},
		{Kind: driver.ItemFrame, ID: 5, Frame: driver.Bounds{Size: driver.Size{Width: 32, Height: 16}}},
		{Kind: driver.ItemText, ID: 5, Text: &driver.TextContent{Layout: wideText}},
	}})
	_ = tr2.render(1, 1)
}

// The second click of a double click that opened a cancelable alert lands outside it and leaves it open; a press elsewhere closes it.
func TestDoubleClickKeepsTheAlertItOpened(t *testing.T) {
	tr, events := fixture()
	press := func(x, y int) {
		tr.mouseDown(cellPoint(x, y), driver.Modifiers{})
		tr.mouseUp(cellPoint(x, y), driver.Modifiers{})
	}
	tr.render(60, 20)
	press(1, 1)
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{
		ID: 4, Title: "Share", Cancelable: true, Actions: []driver.AlertAction{{Label: "Copy"}},
	}}}})
	tr.render(60, 20)
	n := len(*events)
	press(1, 1)
	if len(tr.alerts) != 1 || len(*events) != n {
		t.Fatalf("the second click closed the alert: %+v", (*events)[n:])
	}
	press(1, 18)
	if len(tr.alerts) != 0 {
		t.Fatal("a press outside elsewhere left the alert open")
	}
}
