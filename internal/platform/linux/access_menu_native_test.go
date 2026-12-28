//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/core"
)

// TestContextMenuReachesATSPI asks a view, as Orca does, for the context menu a view around it listens for, through the menu.popup action the view offers AT-SPI, and finds the action gone once none listens (#5752).
func TestContextMenuReachesATSPI(t *testing.T) {
	if want, ok := os.LookupEnv("NSGO_TEST_MENU_WANT"); ok {
		node, _, _, clear := findAccessTestNode(t)
		defer gObjectUnref(node)
		lib, err := purego.Dlopen("libatspi.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			t.Skip("needs libatspi: ", err)
		}
		var iface func(uintptr) uintptr
		var count func(uintptr, uintptr) int32
		var name func(uintptr, int32, uintptr) uintptr
		var do func(uintptr, int32, uintptr) int32
		purego.RegisterLibFunc(&iface, lib, "atspi_accessible_get_action_iface")
		purego.RegisterLibFunc(&count, lib, "atspi_action_get_n_actions")
		purego.RegisterLibFunc(&name, lib, "atspi_action_get_action_name")
		purego.RegisterLibFunc(&do, lib, "atspi_action_do_action")
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			clear(node)
			var names []string
			at := int32(-1)
			if actions := iface(node); actions != 0 {
				for i := range count(actions, 0) {
					s := name(actions, i, 0)
					names = append(names, goString(s))
					if goString(s) == "menu.popup" {
						at = i
					}
					gFree(s)
				}
				if want == "offered" && at >= 0 {
					if do(actions, at, 0) == 0 {
						t.Fatal("AT-SPI could not run menu.popup")
					}
					gObjectUnref(actions)
					return
				}
				gObjectUnref(actions)
			}
			if want == "gone" && at < 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("the view offers %q, want menu.popup %s", names, want)
			}
		}
	}
	if os.Getenv("NSGO_TEST_ACCESS_PROCESS") != t.Name() {
		bus, err := exec.LookPath("dbus-run-session")
		if err != nil {
			t.Skip("needs dbus-run-session")
		}
		cmd := exec.Command(bus, "--", os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=60s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_ACCESS_PROCESS="+t.Name(), "GTK_A11Y=atspi")
		runAccessibilityProcess(t, cmd)
		return
	}
	var state *core.Signal[string]
	var scope *core.Scope
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		scope = cx
		state = core.NewSignal(cx, "none")
		opened := core.NewSignal(cx, "")
		cx.Effect(func() { cx.SetTitle("access-menu|" + state.Get() + opened.Get()) })
		return core.Dynamic(func(cx *core.Scope) core.Node {
			v := core.View{}
			if state.Get() == "listening" {
				v.OnContextMenu = func(e core.ContextMenuEvent) {
					opened.Set(fmt.Sprintf("|%v,%v %v", e.PagePosition.X, e.PagePosition.Y, e.Keyboard))
				}
			}
			v.Children = []core.Node{core.View{Role: core.RoleGroup, Label: accessTestLabel, Style: core.Style{Width: core.Pt(100), Height: core.Pt(40)}}}
			return v
		})
	}, Options{Title: "access-menu", Width: 150, Height: 150})
	waitForTitle(t, w, "access-menu|none")
	for _, step := range []struct{ state, want, title string }{{"none", "gone", "none"}, {"listening", "offered", "listening|1,39 true"}, {"over", "gone", "over|1,39 true"}} {
		scope.Post(func() { state.Set(step.state) })
		if step.state != "listening" {
			waitForTitle(t, w, "access-menu|"+step.title)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_MENU_WANT="+step.want)
		runAccessibilityProcess(t, cmd)
		waitForTitle(t, w, "access-menu|"+step.title)
		offered := 0
		w.onLoop(t, func() {
			for _, v := range w.views {
				if v != nil && !v.deleted && v.menuAction {
					offered++
				}
			}
		})
		// The listening view only lays out: no screen reader stops on it.
		if want := map[bool]int{true: 1}[step.want == "offered"]; offered != want {
			t.Errorf("%s: %d views have the action, want %d", step.state, offered, want)
		}
	}
}
