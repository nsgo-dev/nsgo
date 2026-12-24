//go:build linux && !android

package linux

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// resetWindow opens a 400 by 200 window to mount items in.
func resetWindow(t *testing.T) (w *window, mount func(...driver.MountItem), shoot func() *image.RGBA) {
	t.Helper()
	title := "nsgo-reset-" + t.Name()
	w = startTestWindow(t, func(cx *core.Scope) core.Node {
		cx.SetTitle(title + "|ready")
		return core.View{Style: core.Style{Width: core.Pt(400), Height: core.Pt(200), Background: core.RGB(0xffffff)}}
	}, Options{Title: title, Width: 400, Height: 200})
	waitForTitle(t, w, title+"|ready")
	mount = func(items ...driver.MountItem) {
		t.Helper()
		w.onLoop(t, func() { w.apply(&driver.MountBatch{Root: w.root, Items: items}) })
	}
	shoot = func() *image.RGBA {
		t.Helper()
		// Long enough for the frames that draw what changed.
		time.Sleep(200 * time.Millisecond)
		var img *image.RGBA
		var err error
		w.onLoop(t, func() { img, err = w.capturePixels(0) })
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	return w, mount, shoot
}

func resetItems(w *window, id driver.NodeID, kind driver.ViewKind, set driver.MountItem) []driver.MountItem {
	style := driver.DefaultViewStyle
	style.Background = driver.RGB(0x4060ff)
	set.ID = id
	return []driver.MountItem{{Kind: driver.ItemCreate, ID: id, View: kind}, {Kind: driver.ItemViewStyle, ID: id, ViewStyle: &style}, set,
		{Kind: driver.ItemFrame, ID: id, Frame: driver.Bounds{Origin: driver.Point{X: 20, Y: 20}, Size: driver.Size{Width: 200, Height: 100}}},
		{Kind: driver.ItemInsert, ID: id, Parent: w.root}}
}

// TestChangedConfigurationsDrawLikeFresh checks that a view whose configuration changes draws what a view made with it does: a scroll view's edge effects, set and taken off, and a field that takes one line and loses its letter spacing at once.
func TestChangedConfigurationsDrawLikeFresh(t *testing.T) {
	plain := driver.ScrollConfig{}
	edged := plain
	for i := range edged.Edges {
		edged.Edges[i] = driver.ScrollEdge{Effect: driver.EdgeEffectHard, Extent: 20, Tint: driver.RGB(0xffffff), Line: driver.RGB(0xff)}
	}
	style := driver.TextStyle{Font: driver.Font{Size: 14}, Color: driver.RGB(0)}
	line := driver.InputConfig{Style: style, Content: driver.Bounds{Size: driver.Size{Width: 200, Height: 100}}}
	spaced := line
	spaced.Multiline = true
	spaced.Style.LetterSpacing = 6
	scroll := func(c driver.ScrollConfig) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemScrollConfig, Payload: &c}
	}
	input := func(c driver.InputConfig) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemInput, Payload: &c}
	}
	w, mount, shoot := resetWindow(t)
	for i, c := range []struct {
		name     string
		kind     driver.ViewKind
		from, to driver.MountItem
	}{
		{"edges set", driver.KindScroll, scroll(plain), scroll(edged)},
		{"edges removed", driver.KindScroll, scroll(edged), scroll(plain)},
		{"one line without letter spacing", driver.KindInput, input(spaced), input(line)},
	} {
		id := driver.NodeID(1000 + i)
		show := func(set driver.MountItem) {
			mount(resetItems(w, id, c.kind, set)...)
			if c.kind == driver.KindInput {
				mount(driver.MountItem{Kind: driver.ItemInputValue, ID: id, Value: "Typed", Count: 1})
			}
		}
		gone := driver.MountItem{Kind: driver.ItemDelete, ID: id}
		show(c.to)
		fresh := shoot()
		mount(gone)
		show(c.from)
		before := shoot()
		if bytes.Equal(before.Pix, fresh.Pix) {
			t.Fatalf("%s: both configurations draw alike", c.name)
		}
		set := c.to
		set.ID = id
		mount(set)
		if got := shoot(); !bytes.Equal(got.Pix, fresh.Pix) {
			t.Errorf("%s: the changed view does not draw like a fresh one", c.name)
		}
		mount(gone)
	}
}

// TestChangedRoleReachesAssistiveTechnology checks that a view whose accessible role changes shows the new one, keeps its children and the keyboard focus, and stays what other views name.
func TestChangedRoleReachesAssistiveTechnology(t *testing.T) {
	w, mount, _ := resetWindow(t)
	var getRole, getOverflow func(uintptr) int32
	purego.RegisterLibFunc(&getOverflow, gtkLib, "gtk_widget_get_overflow")
	purego.RegisterLibFunc(&getRole, gtkLib, "gtk_accessible_get_accessible_role")
	const id, child = 1000, 1001
	props := func(p driver.ViewProps) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemViewProps, ID: id, ViewProps: &p}
	}
	press := driver.MountItem{Kind: driver.ItemEvents, ID: id, Events: 1 << driver.EventPress}
	mount(append(resetItems(w, id, driver.KindView, props(driver.ViewProps{Role: driver.RoleButton, Label: "Play", Focusable: true})), press,
		driver.MountItem{Kind: driver.ItemCreate, ID: child, View: driver.KindView}, driver.MountItem{Kind: driver.ItemInsert, ID: child, Parent: id})...)
	clip := driver.DefaultViewStyle
	clip.Clip = true
	mount(driver.MountItem{Kind: driver.ItemViewStyle, ID: id, ViewStyle: &clip}, driver.MountItem{Kind: driver.ItemFocus, ID: id})
	check := func(what, nick string) {
		t.Helper()
		w.onLoop(t, func() {
			v := w.view(id)
			if got, want := getRole(v.widget), enumValue("role", nick); got != want {
				t.Errorf("%s, GTK's role is %d, want %s's %d", what, got, nick, want)
			}
			if gtkWidgetGetParent(w.view(child).widget) != v.widget {
				t.Errorf("%s, the view lost its child", what)
			}
			if getOverflow(v.widget) != gtkOverflowHidden {
				t.Errorf("%s, GTK's pick reaches children outside the clipping view", what)
			}
			if w.controlFocus != v || gtkWindowGetFocus(w.toplevel()) != v.widget {
				t.Errorf("%s, the view lost the keyboard focus", what)
			}
		})
	}
	check("at first", "button")
	mount(props(driver.ViewProps{Role: driver.RoleCheckbox, Label: "Play", Focusable: true}))
	check("as a checkbox", "checkbox")
	mount(props(driver.ViewProps{Label: "Play", Focusable: true}))
	check("with no role of its own", "button")
}
