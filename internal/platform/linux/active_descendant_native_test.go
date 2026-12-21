//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const activeDescendantSearchLabel = "NSGo active-descendant search"

// TestActiveDescendantAndControlsReachATSPI verifies that GTK4 exposes
// GTK_ACCESSIBLE_RELATION_CONTROLS (AT-SPI CONTROLLER_FOR) and
// GTK_ACCESSIBLE_RELATION_ACTIVE_DESCENDANT on a focused combobox input
// without disturbing keyboard focus, and resets both cleanly when the popup
// closes.
func TestActiveDescendantAndControlsReachATSPI(t *testing.T) {
	if want, ok := os.LookupEnv("NSGO_TEST_ACTIVE_WANT"); ok {
		probeActiveDescendantATSPI(t, want)
		return
	}
	if os.Getenv("NSGO_TEST_ACCESS_PROCESS") != t.Name() {
		bus, err := exec.LookPath("dbus-run-session")
		if err != nil {
			t.Skip("needs dbus-run-session")
		}
		cmd := exec.Command(bus, "--", os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=45s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_ACCESS_PROCESS="+t.Name(), "GTK_A11Y=atspi")
		runAccessibilityProcess(t, cmd)
		return
	}
	listRef := new(core.Ref)
	statusRef := new(core.Ref)
	opt0Ref := new(core.Ref)
	opt1Ref := new(core.Ref)
	var setPhase func(open bool, idx int)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, false)
		idx := core.NewSignal(cx, 0)
		setPhase = func(isOpen bool, activeIdx int) {
			cx.Post(func() {
				open.Set(isOpen)
				idx.Set(activeIdx)
			})
		}
		cx.Effect(func() {
			cx.SetTitle(fmt.Sprintf("active-a11y|%v|%d", open.Get(), idx.Get()))
		})
		return core.View{
			Style: core.Style{Width: core.Pt(260), Height: core.Pt(180)},
			Children: []core.Node{
				core.Input{
					TestID:    "search",
					Label:     activeDescendantSearchLabel,
					Role:      core.RoleCombobox,
					AutoFocus: true,
					Expanded:  open.Get,
					Controls:  []*core.Ref{listRef, statusRef},
					Style:     core.Style{Width: core.Pt(240), Height: core.Pt(32)},
					ActiveDescendantFunc: func() *core.Ref {
						if !open.Get() {
							return nil
						}
						if idx.Get() == 1 {
							return opt1Ref
						}
						return opt0Ref
					},
				},
				core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
					return core.View{Children: []core.Node{
						core.View{
							Ref:   listRef,
							Role:  core.RoleListbox,
							Label: "Suggestions",
							Children: []core.Node{
								core.View{Ref: opt0Ref, Role: core.RoleOption, Label: "Alpha", Style: core.Style{Height: core.Pt(24)}},
								core.View{Ref: opt1Ref, Role: core.RoleOption, Label: "Alpine", Style: core.Style{Height: core.Pt(24)}},
							},
						},
						// Use RoleRegion rather than RoleStatus so GTK 4.14 (which marked
						// GTK_ACCESSIBLE_ROLE_STATUS as NAME_PROHIBITED until GNOME GTK #7702)
						// exposes the controlled target's AT-SPI name consistently.
						core.View{Ref: statusRef, Role: core.RoleRegion, Label: "Results summary", Style: core.Style{Height: core.Pt(20)}},
					}}
				}},
			},
		}
	}, Options{Title: "active-a11y", Width: 280, Height: 200})

	waitForTitle(t, w, "active-a11y|false|0")
	runProbe := func(want string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=15s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_ACTIVE_WANT="+want)
		runAccessibilityProcess(t, cmd)
	}

	// Closed: no controller-for relations.
	runProbe("closed")

	// Open with opt0 active.
	setPhase(true, 0)
	waitForTitle(t, w, "active-a11y|true|0")
	runProbe("open")

	// Switch to opt1 without losing keyboard focus on the input.
	setPhase(true, 1)
	waitForTitle(t, w, "active-a11y|true|1")
	w.onLoop(t, func() {
		if w.focus == nil || w.focus.viewProps().TestID != "search" {
			t.Fatalf("focus moved away from search input: %+v", w.focus)
		}
	})
	runProbe("open")

	// Close popup: controller-for and active-descendant clear cleanly.
	setPhase(false, 0)
	waitForTitle(t, w, "active-a11y|false|0")
	runProbe("closed")
}

func probeActiveDescendantATSPI(t *testing.T, want string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lib, err := purego.Dlopen("libatspi.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("needs libatspi: ", err)
	}
	bindSym(&ffi.Sym.AtspiInit, lib, "atspi_init")
	bindSym(&ffi.Sym.AtspiGetDesktop, lib, "atspi_get_desktop")
	bindSym(&ffi.Sym.AtspiAccessibleGetName, lib, "atspi_accessible_get_name")
	bindSym(&ffi.Sym.AtspiAccessibleGetChildCount, lib, "atspi_accessible_get_child_count")
	bindSym(&ffi.Sym.AtspiAccessibleGetChildAtIndex, lib, "atspi_accessible_get_child_at_index")
	bindSym(&ffi.Sym.AtspiAccessibleGetRelationSet, lib, "atspi_accessible_get_relation_set")
	bindSym(&ffi.Sym.AtspiRelationGetRelationType, lib, "atspi_relation_get_relation_type")
	bindSym(&ffi.Sym.AtspiRelationGetNTargets, lib, "atspi_relation_get_n_targets")
	bindSym(&ffi.Sym.AtspiRelationGetTarget, lib, "atspi_relation_get_target")
	bindSym(&ffi.Sym.AtspiAccessibleClearCache, lib, "atspi_accessible_clear_cache")
	bindSym(&ffi.Sym.GObjectRef, gobjectLib, "g_object_ref")
	bindSym(&ffi.Sym.GArrayUnref, glibLib, "g_array_unref")
	if ffi.AtspiInit() != 0 {
		t.Fatal("AT-SPI could not connect to the private bus")
	}
	readName := func(node uintptr) string {
		if node == 0 {
			return ""
		}
		s := ffi.AtspiAccessibleGetName(node, nil)
		got := goString(s)
		gFree(s)
		return got
	}
	var find func(uintptr, int) uintptr
	find = func(node uintptr, depth int) uintptr {
		if node == 0 || depth > 12 {
			return 0
		}
		ffi.AtspiAccessibleClearCache(node)
		if readName(node) == activeDescendantSearchLabel {
			ffi.GObjectRef(node)
			return node
		}
		for i, n := int32(0), ffi.AtspiAccessibleGetChildCount(node, nil); i < n; i++ {
			c := ffi.AtspiAccessibleGetChildAtIndex(node, i, nil)
			found := find(c, depth+1)
			if c != 0 {
				gObjectUnref(c)
			}
			if found != 0 {
				return found
			}
		}
		return 0
	}
	var node uintptr
	for deadline := time.Now().Add(10 * time.Second); node == 0; time.Sleep(20 * time.Millisecond) {
		root := ffi.AtspiGetDesktop(0)
		node = find(root, 0)
		if root != 0 {
			gObjectUnref(root)
		}
		if time.Now().After(deadline) {
			t.Fatal("search input did not appear on the AT-SPI bus")
		}
	}
	defer gObjectUnref(node)

	// AtspiRelationType: ATSPI_RELATION_CONTROLLER_FOR = 3.
	const relControllerFor = 3
	readControllers := func() []string {
		ffi.AtspiAccessibleClearCache(node)
		arr := atspiAccessibleGetRelationSet(node, nil)
		if arr == nil {
			return nil
		}
		defer gArrayUnref(arr)
		var out []string
		if arr.data == nil || arr.len == 0 {
			return nil
		}
		rels := unsafe.Slice(arr.data, arr.len)
		for _, rel := range rels {
			if rel != 0 && ffi.AtspiRelationGetRelationType(rel) == relControllerFor {
				for j, n := int32(0), ffi.AtspiRelationGetNTargets(rel); j < n; j++ {
					tgt := ffi.AtspiRelationGetTarget(rel, j)
					if tgt != 0 {
						ffi.AtspiAccessibleClearCache(tgt)
						out = append(out, readName(tgt))
						gObjectUnref(tgt)
					}
				}
			}
		}
		return out
	}

	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		got := readControllers()
		if want == "closed" && len(got) == 0 {
			return
		}
		if want == "open" && strings.Join(got, ",") == "Suggestions,Results summary" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("AT-SPI CONTROLLER_FOR = %v, want phase %q", got, want)
		}
	}
}

func atspiAccessibleGetRelationSet(a0 uintptr, a1 *uintptr) *gArrayHeader {
	return (*gArrayHeader)(ffi.AtspiAccessibleGetRelationSet(a0, a1))
}

func gArrayUnref(a0 *gArrayHeader) { ffi.GArrayUnref(unsafe.Pointer(a0)) }

// gArrayHeader is the head of a GArray.
type gArrayHeader struct {
	data *uintptr
	len  uint32
}
