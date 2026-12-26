package tui

import (
	"slices"
	"strings"

	"github.com/clipperhouse/displaywidth"
	"github.com/clipperhouse/uax29/v2/graphemes"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// What other platforms' systems draw, the terminal draws in cells over the
// app: alerts and context menus. While one shows it takes every key and
// press, and nothing behind it is hit.

// rect is a box of cells.
type rect struct{ x, y, w, h int }

func (r rect) contains(x, y int) bool { return x >= r.x && y >= r.y && x < r.x+r.w && y < r.y+r.h }

// alert is a system alert shown in cells: order is its buttons' indexes
// in the order they show, focus the one of order with the keyboard.
type alert struct {
	cfg     driver.AlertConfig
	order   []int
	focus   int
	pressed int
	// dismissal is that the one button is the terminal's own, answered
	// as a dismissal (-1).
	dismissal bool
	// streak marks the presses it opened on.
	streak uint64
}

func newAlert(cfg driver.AlertConfig, locale string) *alert {
	a := &alert{cfg: cfg, pressed: -1}
	if len(cfg.Actions) == 0 {
		// The core supplies a dismissal; one sent bare still gets one.
		a.cfg.Actions = []driver.AlertAction{{Label: driver.AlertDismissLabel(locale), Role: driver.AlertCancel}}
		a.cfg.Cancelable, a.dismissal = true, true
	}
	var cancel []int
	for i, act := range a.cfg.Actions {
		if act.Role == driver.AlertCancel {
			cancel = append(cancel, i)
		} else {
			a.order = append(a.order, i)
		}
	}
	// An alert puts its cancel button first, a sheet last.
	if cfg.Sheet {
		a.order = append(a.order, cancel...)
	} else {
		a.order = append(cancel, a.order...)
	}
	a.focus = slices.Index(a.order, a.defaultAction())
	return a
}

// defaultAction is the button Enter chooses first: the first that is
// neither cancel nor destructive, else the first.
func (a *alert) defaultAction() int {
	for i, act := range a.cfg.Actions {
		if act.Role == driver.AlertDefault {
			return i
		}
	}
	return 0
}

func (a *alert) cancel() (int, bool) {
	for i, act := range a.cfg.Actions {
		if act.Role == driver.AlertCancel {
			return i, true
		}
	}
	return -1, a.cfg.Cancelable
}

// alertLayout places the alert in a screen of width by height cells: its
// box, the message's lines and each button of order.
type alertLayout struct {
	box     rect
	lines   []string
	buttons []rect
}

func buttonLabel(s string) string { return "< " + safeLine(s) + " >" }

// safeLine is s on one line, safe to print.
func safeLine(s string) string {
	return safeText(strings.NewReplacer("\r\n", " ", "\n", " ", "\t", " ").Replace(s))
}

func cellWidthOf(s string) int { return displaywidth.String(s) }

// wrap breaks s into lines of at most width cells, at spaces where it can.
func wrap(s string, width int) []string {
	width = max(width, 1)
	var lines []string
	for para := range strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		para = safeText(strings.ReplaceAll(para, "\t", " "))
		line, w := "", 0
		for word := range strings.SplitSeq(para, " ") {
			ww := cellWidthOf(word)
			if w > 0 && w+1+ww > width {
				lines = append(lines, line)
				line, w = "", 0
			}
			if w > 0 {
				line += " "
				w++
			}
			for ww > width-w && ww > 0 {
				// A word longer than the line breaks between graphemes.
				it := graphemes.FromString(word)
				cut := 0
				for it.Next() {
					gw := cellWidthOf(it.Value())
					if w+gw > width && (w > 0 || cut > 0) {
						break
					}
					line += it.Value()
					w += gw
					cut = it.End()
				}
				lines = append(lines, line)
				line, w = "", 0
				word = word[cut:]
				ww = cellWidthOf(word)
				if cut == 0 {
					break
				}
			}
			line += word
			w += ww
		}
		lines = append(lines, line)
	}
	return lines
}

func (a *alert) layout(width, height int) alertLayout {
	var l alertLayout
	width, height = max(width, 1), max(height, 1)
	innerMax := min(62, width-4)
	if width < 16 {
		innerMax = max(width-2, 0)
	}
	row := 0
	for _, i := range a.order {
		w := cellWidthOf(buttonLabel(a.cfg.Actions[i].Label))
		if a.cfg.Sheet {
			row = max(row, w+2)
		} else {
			row += w + 2
		}
	}
	want := max(cellWidthOf(safeLine(a.cfg.Title))+4, row)
	for _, line := range wrap(a.cfg.Message, max(innerMax-2, 1)) {
		want = max(want, cellWidthOf(line)+2)
	}
	inner := min(max(want, 12), innerMax)
	if a.cfg.Message != "" && inner > 2 {
		l.lines = wrap(a.cfg.Message, inner-2)
	}
	buttonRows := 1
	if a.cfg.Sheet {
		buttonRows = len(a.order)
	}
	h := 2 + len(l.lines) + 1 + buttonRows
	boxW := min(inner+2, width)
	boxH := min(h, height)
	l.box = rect{x: max((width-boxW)/2, 0), y: max((height-boxH)/2, 0), w: boxW, h: boxH}
	// Keep message lines above the buttons inside a short terminal.
	maxLines := max(l.box.h-2-1-buttonRows, 0)
	if len(l.lines) > maxLines {
		l.lines = l.lines[:maxLines]
	}
	minY := l.box.y + 1
	maxY := l.box.y + l.box.h - 2
	y := max(l.box.y+l.box.h-1-buttonRows, minY)
	rightLimit := l.box.x + l.box.w - 1
	if a.cfg.Sheet {
		for k, i := range a.order {
			by := y + k
			if by > maxY || rightLimit <= l.box.x+1 {
				l.buttons = append(l.buttons, rect{})
				continue
			}
			bx := min(l.box.x+2, rightLimit)
			w := min(cellWidthOf(buttonLabel(a.cfg.Actions[i].Label)), max(rightLimit-bx, 0))
			l.buttons = append(l.buttons, rect{bx, by, w, 1})
		}
		return l
	}
	x := l.box.x + l.box.w - 2
	l.buttons = make([]rect, len(a.order))
	for k := len(a.order) - 1; k >= 0; k-- {
		if y > maxY || rightLimit <= l.box.x+1 {
			l.buttons[k] = rect{}
			continue
		}
		w := cellWidthOf(buttonLabel(a.cfg.Actions[a.order[k]].Label))
		x -= w
		bx := max(x, l.box.x+1)
		bw := min(w, max(rightLimit-bx, 0))
		l.buttons[k] = rect{bx, y, bw, 1}
		x -= 2
	}
	return l
}

// Colors of what the terminal draws itself: its theme's, but red for a
// destructive button.
const destructiveColor driver.Color = 0xe5484dff

// frameBox clears r and draws its rounded line with title in the top one.
func frameBox(g *grid, r rect, title string) {
	if r.w <= 0 || r.h <= 0 {
		return
	}
	for y := r.y; y < r.y+r.h; y++ {
		for x := r.x; x < r.x+r.w; x++ {
			if c := g.at(x, y); c != nil {
				g.put(x, y, " ", 1, driver.TextStyle{})
				c = g.at(x, y)
				c.bg, c.reverse, c.dim = 0, false, false
			}
		}
	}
	if r.w < 2 || r.h < 2 {
		return
	}
	line := driver.TextStyle{}
	for x := r.x + 1; x < r.x+r.w-1; x++ {
		g.put(x, r.y, "─", 1, line)
		g.put(x, r.y+r.h-1, "─", 1, line)
	}
	for y := r.y + 1; y < r.y+r.h-1; y++ {
		g.put(r.x, y, "│", 1, line)
		g.put(r.x+r.w-1, y, "│", 1, line)
	}
	g.put(r.x, r.y, "╭", 1, line)
	g.put(r.x+r.w-1, r.y, "╮", 1, line)
	g.put(r.x, r.y+r.h-1, "╰", 1, line)
	g.put(r.x+r.w-1, r.y+r.h-1, "╯", 1, line)
	for y := r.y; y < r.y+r.h; y++ {
		for x := r.x; x < r.x+r.w; x++ {
			if c := g.at(x, y); c != nil && c.text != " " {
				c.dim = true
			}
		}
	}
	if title = safeLine(title); title != "" && r.w > 4 {
		g.text(r.x+2, r.y, " "+title+" ", r.x+r.w-2, driver.TextStyle{Font: driver.Font{Weight: driver.FontWeightBold}}, cellAttrs{})
	}
}

// cellAttrs are what the terminal itself marks cells with.
type cellAttrs struct{ reverse, dim bool }

// text prints s from x on row y, up to column end, and returns where it
// stopped.
func (g *grid) text(x, y int, s string, end int, style driver.TextStyle, attrs cellAttrs) int {
	it := graphemes.FromString(s)
	for it.Next() {
		w := max(cellWidthOf(it.Value()), 1)
		if x+w > end {
			break
		}
		g.put(x, y, it.Value(), w, style)
		for k := range w {
			if c := g.at(x+k, y); c != nil {
				c.reverse, c.dim = attrs.reverse, attrs.dim
			}
		}
		x += w
	}
	return x
}

func (t *tree) drawAlert(g *grid) {
	a := t.alerts[0]
	l := a.layout(g.width, g.height)
	frameBox(g, l.box, a.cfg.Title)
	for k, line := range l.lines {
		g.text(l.box.x+2, l.box.y+1+k, line, l.box.x+l.box.w-1, driver.TextStyle{}, cellAttrs{})
	}
	for k, i := range a.order {
		b := l.buttons[k]
		if b.w <= 0 || b.h <= 0 {
			continue
		}
		act := a.cfg.Actions[i]
		style := driver.TextStyle{}
		if i == a.defaultAction() {
			style.Font.Weight = driver.FontWeightBold
		}
		if act.Role == driver.AlertDestructive {
			style.Color = destructiveColor
		}
		g.text(b.x, b.y, buttonLabel(act.Label), l.box.x+l.box.w-1, style, cellAttrs{reverse: k == a.focus})
	}
	g.cursorX, g.cursorY = -1, -1
}

// answerAlert answers the alert shown first with the button at index, or
// -1, and shows the next.
func (t *tree) answerAlert(index int) {
	if len(t.alerts) == 0 {
		return
	}
	a := t.alerts[0]
	t.alerts = t.alerts[1:]
	if a.dismissal {
		index = -1
	}
	t.emit(driver.Event{Kind: driver.EventAlert, Count: a.cfg.ID, Index: index})
}

func (t *tree) alertKey(name string, mods driver.Modifiers) {
	a := t.alerts[0]
	n := len(a.order)
	switch {
	case name == "tab" && mods.Shift, name == "left", name == "up":
		a.focus = (a.focus + n - 1) % n
	case name == "tab", name == "right", name == "down":
		a.focus = (a.focus + 1) % n
	case name == "enter" || name == "space":
		t.answerAlert(a.order[a.focus])
	case name == "escape" || name == "g" && mods.Control:
		if i, ok := a.cancel(); ok {
			t.answerAlert(i)
		}
	}
}

func (t *tree) alertPress(x, y int, down bool) {
	a := t.alerts[0]
	l := a.layout(t.width, t.height)
	at := -1
	for k, b := range l.buttons {
		if b.contains(x, y) {
			at = k
		}
	}
	if down {
		a.pressed = at
		if at >= 0 {
			a.focus = at
		} else if !l.box.contains(x, y) && a.cfg.Cancelable && !t.streak.Carried(a.streak) {
			if i, ok := a.cancel(); ok {
				t.answerAlert(i)
			}
		}
		return
	}
	if at >= 0 && at == a.pressed {
		t.answerAlert(a.order[at])
	}
	a.pressed = -1
}

// popup is a context menu shown in cells, with the submenus open from it.
type popup struct {
	count  uint32
	levels []*menuLevel
}

type menuLevel struct {
	items []driver.MenuEntry
	focus int
	box   rect
	// marks is whether a column at the rows' right end holds checks and
	// submenus' arrows.
	marks    bool
	shortcut int
}

func choosable(e driver.MenuEntry) bool { return !e.Separator && !e.Disabled }

// shortcutLabel spells a shortcut as terminals' menus do: Ctrl+Shift+N.
func shortcutLabel(s string) string {
	if s == "" {
		return ""
	}
	mods, key := driver.SplitKeyStroke(driver.NormalizeKey(s))
	var parts []string
	for _, m := range mods {
		switch m {
		case "mod", "ctrl":
			parts = append(parts, "Ctrl")
		case "alt":
			parts = append(parts, "Alt")
		case "shift":
			parts = append(parts, "Shift")
		case "meta":
			parts = append(parts, "Meta")
		}
	}
	if key == "printscreen" {
		key = "PrtSc"
	} else if key != "" {
		key = strings.ToUpper(key[:1]) + key[1:]
	}
	return strings.Join(append(parts, key), "+")
}

// newLevel sizes a menu of items whose box starts at x, y when it has
// room, in a screen of width by height cells; beside is the width of the
// box it opens from, which it leaves for the other side when it has no
// room on the right.
func newLevel(items []driver.MenuEntry, x, y, width, height, beside int) *menuLevel {
	l := &menuLevel{items: items, focus: -1}
	label := 0
	for _, e := range items {
		label = max(label, cellWidthOf(safeLine(e.Label)))
		l.shortcut = max(l.shortcut, cellWidthOf(shortcutLabel(e.Shortcut)))
		l.marks = l.marks || e.Checkable || e.Checked || len(e.Items) > 0
	}
	inner := 1 + label + 1
	if l.shortcut > 0 {
		inner += 2 + l.shortcut + 1
	}
	if l.marks {
		inner += 2
	}
	w, h := min(inner+2, max(width, 1)), min(len(items)+2, max(height, 1))
	if x+w > width {
		x = max(x-w-beside, 0)
		if x+w > width {
			x = max(width-w, 0)
		}
	}
	if y+h > height {
		y = max(height-h, 0)
	}
	l.box = rect{x, y, w, h}
	return l
}

// terminalEntries is items as the terminal shows them: role items take
// their role's label and shortcut, those of a window or app the terminal
// has none of are left out, and so are the separators and submenus they
// leave empty.
func terminalEntries(items []driver.MenuEntry) []driver.MenuEntry {
	var out []driver.MenuEntry
	for _, e := range items {
		switch e.Role {
		case driver.MenuAbout, driver.MenuHide, driver.MenuHideOthers, driver.MenuShowAll, driver.MenuMinimize,
			driver.MenuZoom, driver.MenuToggleFullScreen, driver.MenuStartSpeaking, driver.MenuStopSpeaking,
			driver.MenuBringAllToFront, driver.MenuServices, driver.MenuUndo, driver.MenuRedo:
			continue
		}
		if e.Label == "" {
			e.Label = e.Role.Label()
		}
		if e.Shortcut == "" {
			e.Shortcut = e.Role.Shortcut(false)
		}
		if len(e.Items) > 0 || e.Role.HoldsMenu() {
			if e.Items = terminalEntries(e.Items); len(e.Items) == 0 {
				continue
			}
		}
		if e.Separator && (len(out) == 0 || out[len(out)-1].Separator) {
			continue
		}
		out = append(out, e)
	}
	for len(out) > 0 && out[len(out)-1].Separator {
		out = out[:len(out)-1]
	}
	return out
}

func (t *tree) openPopup(count uint32, items []driver.MenuEntry, at driver.Point) {
	t.closePopup()
	if items = terminalEntries(items); len(items) == 0 {
		t.emit(driver.Event{Kind: driver.EventMenuClosed, Count: count})
		return
	}
	x, y := int(at.X/cellWidth), int(at.Y/cellHeight)
	l := newLevel(items, x, y, t.width, t.height, 0)
	if l.box.y < y && y-l.box.h >= 0 {
		// No room below: above the pointer.
		l.box.y = y - l.box.h
	}
	t.menu = &popup{count: count, levels: []*menuLevel{l}}
}

// closePopup closes the menu shown, answering its request.
func (t *tree) closePopup() {
	if t.menu == nil {
		return
	}
	count := t.menu.count
	t.menu = nil
	t.emit(driver.Event{Kind: driver.EventMenuClosed, Count: count})
}

// chooseMenu carries out a role's item, which the app is not told of, and
// reports any other's.
func (t *tree) chooseMenu(e driver.MenuEntry) {
	if e.Role == driver.MenuRoleNone {
		t.emit(driver.Event{Kind: driver.EventMenu, Count: e.ID})
	}
	defer t.closePopup()
	v := t.focus
	field := v != nil && v.kind == driver.KindInput && enabled(v)
	switch e.Role {
	case driver.MenuQuit, driver.MenuClose:
		if t.quit != nil {
			defer t.quit()
		}
	case driver.MenuCopy, driver.MenuCut, driver.MenuPaste, driver.MenuSelectAll, driver.MenuPasteAndMatchStyle:
		if field {
			key := map[driver.MenuRole]string{driver.MenuCopy: "c", driver.MenuCut: "x", driver.MenuPaste: "v", driver.MenuSelectAll: "a", driver.MenuPasteAndMatchStyle: "v"}[e.Role]
			t.editKey(v, key, "", driver.Modifiers{Control: true})
		}
	case driver.MenuDelete:
		if field {
			t.replace(v, "")
		}
	}
}

// openSubmenu opens the focused item's submenu beside its row.
func (t *tree) openSubmenu(level int, focusFirst bool) {
	m := t.menu
	m.levels = m.levels[:level+1]
	l := m.levels[level]
	if l.focus < 0 || len(l.items[l.focus].Items) == 0 || !choosable(l.items[l.focus]) {
		return
	}
	sub := newLevel(l.items[l.focus].Items, l.box.x+l.box.w, l.box.y+1+l.focus-1, t.width, t.height, l.box.w)
	if focusFirst {
		sub.move(1)
	}
	m.levels = append(m.levels, sub)
}

// move moves the focus by step through the items that can be chosen.
func (l *menuLevel) move(step int) {
	n := len(l.items)
	for k, at := 0, l.focus; k < n; k++ {
		if at < 0 && step < 0 {
			at = n
		}
		at = ((at+step)%n + n) % n
		if choosable(l.items[at]) {
			l.focus = at
			return
		}
	}
}

func (t *tree) menuKey(name, text string, mods driver.Modifiers) {
	m := t.menu
	level := len(m.levels) - 1
	l := m.levels[level]
	switch {
	case name == "up", name == "tab" && mods.Shift, name == "p" && mods.Control:
		l.move(-1)
	case name == "down", name == "tab", name == "n" && mods.Control:
		l.move(1)
	case name == "home":
		l.focus = -1
		l.move(1)
	case name == "end":
		l.focus = -1
		l.move(-1)
	case name == "right":
		t.openSubmenu(level, true)
	case name == "left":
		if level > 0 {
			m.levels = m.levels[:level]
		}
	case name == "enter" || name == "space":
		if l.focus < 0 {
			return
		}
		if e := l.items[l.focus]; len(e.Items) > 0 {
			t.openSubmenu(level, true)
		} else if choosable(e) {
			t.chooseMenu(e)
		}
	case name == "escape" || name == "g" && mods.Control:
		if level > 0 {
			m.levels = m.levels[:level]
		} else {
			t.closePopup()
		}
	case text != "" && !mods.Control && !mods.Alt && !mods.Platform:
		// The next item the letter starts.
		for k := 1; k <= len(l.items); k++ {
			at := (max(l.focus, -1) + k + len(l.items)) % len(l.items)
			if e := l.items[at]; choosable(e) && strings.HasPrefix(strings.ToLower(e.Label), strings.ToLower(text)) {
				l.focus = at
				return
			}
		}
	}
}

// menuAt finds the level and item under cell x, y.
func (t *tree) menuAt(x, y int) (level, item int) {
	for i, l := range slices.Backward(t.menu.levels) {
		if l.box.contains(x, y) {
			row := y - l.box.y - 1
			if row < 0 || row >= len(l.items) {
				return i, -1
			}
			return i, row
		}
	}
	return -1, -1
}

func (t *tree) menuPointer(x, y int, press bool) {
	level, item := t.menuAt(x, y)
	if level < 0 {
		if press {
			t.closePopup()
		}
		return
	}
	l := t.menu.levels[level]
	if item < 0 || !choosable(l.items[item]) {
		return
	}
	if l.focus != item || len(t.menu.levels) <= level+1 {
		l.focus = item
		t.menu.levels = t.menu.levels[:level+1]
		t.openSubmenu(level, false)
	}
	if press && len(l.items[item].Items) == 0 {
		t.chooseMenu(l.items[item])
	}
}

func (t *tree) drawMenu(g *grid) {
	for _, l := range t.menu.levels {
		frameBox(g, l.box, "")
		end := l.box.x + l.box.w - 1
		for i, e := range l.items {
			y := l.box.y + 1 + i
			if y >= l.box.y+l.box.h-1 {
				break
			}
			if e.Separator {
				for x := l.box.x + 1; x < end; x++ {
					g.put(x, y, "─", 1, driver.TextStyle{})
					if c := g.at(x, y); c != nil {
						c.dim = true
					}
				}
				g.put(l.box.x, y, "├", 1, driver.TextStyle{})
				g.put(end, y, "┤", 1, driver.TextStyle{})
				if c := g.at(l.box.x, y); c != nil {
					c.dim = true
				}
				if c := g.at(end, y); c != nil {
					c.dim = true
				}
				continue
			}
			attrs := cellAttrs{reverse: i == l.focus, dim: e.Disabled}
			for x := l.box.x + 1; x < end; x++ {
				g.text(x, y, " ", end, driver.TextStyle{}, attrs)
			}
			g.text(l.box.x+2, y, safeLine(e.Label), end, driver.TextStyle{}, attrs)
			right := end - 1
			if l.marks {
				mark := ""
				switch {
				case len(e.Items) > 0:
					mark = "›"
				case e.Checked:
					mark = "✓"
				}
				if mark != "" && right-1 > l.box.x {
					g.text(right-1, y, mark, end, driver.TextStyle{}, attrs)
				}
				right -= 2
			}
			if s := shortcutLabel(e.Shortcut); s != "" && len(e.Items) == 0 {
				if sx := right - cellWidthOf(s); sx > l.box.x {
					g.text(sx, y, s, end, driver.TextStyle{}, cellAttrs{reverse: attrs.reverse, dim: true})
				}
			}
		}
	}
	g.cursorX, g.cursorY = -1, -1
}

// overlay reports whether what the terminal draws itself takes the input.
func (t *tree) overlay() bool { return len(t.alerts) > 0 || t.menu != nil }

func (t *tree) overlayKey(name, text string, mods driver.Modifiers) {
	if len(t.alerts) > 0 {
		t.alertKey(name, mods)
	} else if t.menu != nil {
		t.menuKey(name, text, mods)
	}
}

func cellOf(p driver.Point) (int, int) { return int(p.X / cellWidth), int(p.Y / cellHeight) }

func (t *tree) overlayPointer(p driver.Point, down, up bool) {
	x, y := cellOf(p)
	if len(t.alerts) > 0 {
		if down || up {
			t.alertPress(x, y, down)
		}
	} else if t.menu != nil {
		t.menuPointer(x, y, down)
	}
}

func (t *tree) drawOverlays(g *grid) {
	if t.menu != nil {
		t.drawMenu(g)
	}
	if len(t.alerts) > 0 {
		t.drawAlert(g)
	}
}
