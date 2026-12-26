//go:build linux && !android

package linux

import (
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// TestModalHidesWhatItCoversFromATSPI walks the tree a screen reader walks as a modal, and a sheet the page opens over it, open and close.
func TestModalHidesWhatItCoversFromATSPI(t *testing.T) {
	if want := os.Getenv("NSGO_TEST_ACCESS_WANT"); want != "" {
		probeAccessibleNames(t, strings.Split(want, ","))
		return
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
	const title = "modal-access"
	button := func(label string) core.Node {
		return core.View{Role: core.RoleButton, Label: label, OnPress: func(core.PressEvent) {}, Style: core.Style{Width: core.Pt(80), Height: core.Pt(30)}}
	}
	var show func(state string)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		shown := core.NewSignal(cx, "closed")
		show = func(state string) { cx.Post(func() { shown.Set(state) }) }
		cx.Effect(func() { cx.SetTitle(title + "|" + shown.Get()) })
		return core.View{Children: []core.Node{
			core.View{Children: []core.Node{button("nsgo under")}},
			core.Show{When: func() bool { return shown.Get() != "closed" }, Then: func(*core.Scope) core.Node { return core.Modal{Children: []core.Node{button("nsgo inside")}} }},
			base.Sheet{Open: func() bool { return shown.Get() == "sheet" }, Children: []core.Node{button("nsgo sheet")}},
		}}
	}, Options{Title: title, Width: 200, Height: 200})
	waitForTitle(t, w, title+"|closed")
	for _, step := range []struct {
		state, want string
	}{{"closed", "nsgo under"}, {"dialog", "nsgo inside"}, {"sheet", "nsgo inside,nsgo sheet"}, {"dialog", "nsgo inside"}, {"closed", "nsgo under"}} {
		show(step.state)
		waitForTitle(t, w, title+"|"+step.state)
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=15s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_ACCESS_WANT="+step.want)
		runAccessibilityProcess(t, cmd)
	}
}

// probeAccessibleNames waits for the names starting with "nsgo " in the bus's accessibility trees to be want.
func probeAccessibleNames(t *testing.T, want []string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lib, err := purego.Dlopen("libatspi.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("needs libatspi: ", err)
	}
	var init func() int32
	var desktop func(int32) uintptr
	var name func(uintptr, *uintptr) uintptr
	var count func(uintptr, *uintptr) int32
	var child func(uintptr, int32, *uintptr) uintptr
	var clear func(uintptr)
	purego.RegisterLibFunc(&init, lib, "atspi_init")
	purego.RegisterLibFunc(&desktop, lib, "atspi_get_desktop")
	purego.RegisterLibFunc(&name, lib, "atspi_accessible_get_name")
	purego.RegisterLibFunc(&count, lib, "atspi_accessible_get_child_count")
	purego.RegisterLibFunc(&child, lib, "atspi_accessible_get_child_at_index")
	purego.RegisterLibFunc(&clear, lib, "atspi_accessible_clear_cache")
	if init() != 0 {
		t.Fatal("AT-SPI could not connect to the private bus")
	}
	var got []string
	var walk func(uintptr, int)
	walk = func(node uintptr, depth int) {
		if node == 0 || depth > 10 {
			return
		}
		clear(node)
		s := name(node, nil)
		if n := goString(s); strings.HasPrefix(n, "nsgo ") {
			got = append(got, n)
		}
		gFree(s)
		for i, n := int32(0), count(node, nil); i < n; i++ {
			c := child(node, i, nil)
			walk(c, depth+1)
			if c != 0 {
				gObjectUnref(c)
			}
		}
	}
	for deadline := time.Now().Add(8 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		got = nil
		root := desktop(0)
		walk(root, 0)
		if root != 0 {
			gObjectUnref(root)
		}
		if slices.Equal(got, want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("AT-SPI's tree holds %q, want %q", got, want)
		}
	}
}
