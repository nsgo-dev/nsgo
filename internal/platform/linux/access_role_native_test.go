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

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestReactiveImageRoleIconAndShader verifies that icons, shaders, raw images,
// and plain views dynamically update their GTK accessible role when labels are
// added or cleared after mount, while explicit Role overrides, keyboard focus,
// press actions, LabelledBy relations, sibling z-order, layout bounds, child
// widgets, and visual rendering stay intact.
func TestReactiveImageRoleIconAndShader(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}

	squareSVG := core.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect width="24" height="24" fill="currentColor"/></svg>`))
	splitShader := core.MustCompileShader(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	if pos.x < rectSize().x/2 {
		return vec4(0, 1, 0, 1)
	}
	return vec4(0, 0, 1, 1)
}
`)
	redShader := core.MustCompileShader(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	return vec4(1, 0, 0, 1)
}
`)

	const title = "nsgo-reactive-image-roles"
	var setPhase func(phase, iconA, iconB, iconPress, shaderA, shaderB, plain, btn string)
	var iconARef core.Ref
	pressed := make(chan struct{}, 4)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		phase := core.NewSignal(cx, "initial")
		iconA := core.NewSignal(cx, "")
		iconB := core.NewSignal(cx, "Initial icon")
		iconPress := core.NewSignal(cx, "Action icon")
		shaderA := core.NewSignal(cx, "")
		shaderB := core.NewSignal(cx, "Initial shader")
		plain := core.NewSignal(cx, "")
		btn := core.NewSignal(cx, "Save")
		setPhase = func(p, ia, ib, ip, sa, sb, pl, b string) {
			cx.Post(func() {
				iconA.Set(ia)
				iconB.Set(ib)
				iconPress.Set(ip)
				shaderA.Set(sa)
				shaderB.Set(sb)
				plain.Set(pl)
				btn.Set(b)
				phase.Set(p)
			})
		}
		cx.Effect(func() { cx.SetTitle(title + "|" + phase.Get()) })
		return core.View{
			TestID: "container",
			Style:  core.Style{Width: core.Pt(400), Height: core.Pt(120), Background: core.RGB(0xffffff), Direction: core.Row},
			Children: []core.Node{
				core.View{TestID: "before", Style: core.Style{Width: core.Pt(20), Height: core.Pt(60), Background: core.RGB(0xeeeeee)}},
				core.Icon{
					Ref:       &iconARef,
					TestID:    "icon-a",
					SVG:       squareSVG,
					LabelFunc: iconA.Get,
					Style:     core.Style{Width: core.Pt(40), Height: core.Pt(60), Color: core.RGB(0x00ff00)},
				},
				core.Icon{
					TestID:    "icon-b",
					SVG:       squareSVG,
					LabelFunc: iconB.Get,
					Style:     core.Style{Width: core.Pt(40), Height: core.Pt(60), Color: core.RGB(0x0000ff)},
				},
				core.Icon{
					TestID:    "icon-press",
					SVG:       squareSVG,
					LabelFunc: iconPress.Get,
					OnPress:   func(core.PressEvent) { pressed <- struct{}{} },
					Style:     core.Style{Width: core.Pt(40), Height: core.Pt(60), Color: core.RGB(0x008800)},
				},
				core.Shader{
					TestID:    "shader-a",
					Program:   splitShader,
					LabelFunc: shaderA.Get,
					Style:     core.Style{Width: core.Pt(80), Height: core.Pt(60)},
					Children: []core.Node{
						core.View{TestID: "shader-a-child", Style: core.Style{Width: core.Pt(10), Height: core.Pt(10)}},
					},
				},
				core.Shader{
					TestID:    "shader-b",
					Program:   redShader,
					LabelFunc: shaderB.Get,
					Style:     core.Style{Width: core.Pt(60), Height: core.Pt(60)},
				},
				core.View{
					TestID:    "plain-view",
					LabelFunc: plain.Get,
					Style:     core.Style{Width: core.Pt(40), Height: core.Pt(60)},
				},
				core.View{
					TestID:    "button-view",
					Role:      core.RoleButton,
					LabelFunc: btn.Get,
					Style:     core.Style{Width: core.Pt(40), Height: core.Pt(60)},
				},
				core.View{
					TestID:     "after",
					LabelledBy: []*core.Ref{&iconARef},
					Style:      core.Style{Width: core.Pt(40), Height: core.Pt(60), Background: core.RGB(0xdddddd)},
				},
			},
		}
	}, Options{Title: title, Width: 400, Height: 120})
	waitForTitle(t, w, title+"|initial")

	var getRole func(uintptr) int32
	purego.RegisterLibFunc(&getRole, gtkLib, "gtk_accessible_get_accessible_role")

	findByTestID := func(id string) *view {
		for _, v := range w.views {
			if v != nil && !v.deleted && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}

	// Focus the pressable icon-press so we verify keyboard focus survives img <-> button transitions.
	w.onLoop(t, func() {
		ip := findByTestID("icon-press")
		if ip == nil {
			t.Fatal("icon-press not found")
		}
		w.focusView(ip)
		if w.controlFocus != ip || gtkWindowGetFocus(w.toplevel()) != ip.widget {
			t.Fatal("icon-press did not receive initial keyboard focus")
		}
	})

	wantOrder := []string{"before", "icon-a", "icon-b", "icon-press", "shader-a", "shader-b", "plain-view", "button-view", "after"}
	var initialButtonWidget uintptr

	checkVisuals := func(phase string) {
		t.Helper()
		waitPixels(t, w, phase+": icons and shaders stay rendered", func(p pixels) bool {
			// icon-a occupies x=[20..60), y=[0..60): solid green (BGRA: B<16, G>240, R<16)
			ia := p.at(40, 30)
			// icon-b occupies x=[60..100), y=[0..60): solid blue (BGRA: B>240, G<16, R<16)
			ib := p.at(80, 30)
			// shader-a occupies x=[140..220), y=[0..60): green left half [140..180), blue right half [180..220)
			saLeft := p.at(160, 30)
			saRight := p.at(200, 30)
			// shader-b occupies x=[220..280), y=[0..60): solid red (BGRA: B<16, G<16, R>240)
			sb := p.at(250, 30)
			return ia[1] > 0xf0 && ia[2] < 0x10 &&
				ib[0] > 0xf0 && ib[1] < 0x10 &&
				saLeft[1] > 0xf0 && saLeft[2] < 0x10 &&
				saRight[0] > 0xf0 && saRight[1] < 0x10 &&
				sb[2] > 0xf0 && sb[0] < 0x10
		})
	}

	checkState := func(phase string, wantRoles map[string]string, wantLabels map[string]string) {
		t.Helper()
		w.onLoop(t, func() {
			container := findByTestID("container")
			if container == nil {
				t.Fatalf("%s: container not found", phase)
			}
			for id, wantNick := range wantRoles {
				v := findByTestID(id)
				if v == nil {
					t.Fatalf("%s: view %q not found", phase, id)
				}
				gotRole := getRole(v.widget)
				wantRole := enumValue("role", wantNick)
				if gotRole != wantRole {
					t.Errorf("%s: %s role = %d, want %s (%d)", phase, id, gotRole, wantNick, wantRole)
				}
				if gotLabel := v.access.label; gotLabel != wantLabels[id] {
					t.Errorf("%s: %s access label = %q, want %q", phase, id, gotLabel, wantLabels[id])
				}
				if v.frame.Size.Width <= 0 || v.frame.Size.Height <= 0 {
					t.Errorf("%s: %s lost layout bounds: %+v", phase, id, v.frame)
				}
			}
			// Verify explicit-role button kept its original widget across label changes.
			btnView := findByTestID("button-view")
			if initialButtonWidget == 0 {
				initialButtonWidget = btnView.widget
			} else if btnView.widget != initialButtonWidget {
				t.Errorf("%s: explicit-role button remade its widget unexpectedly", phase)
			}
			// Verify pressable icon-press kept keyboard focus and press action across role transitions.
			ip := findByTestID("icon-press")
			if w.controlFocus != ip || gtkWindowGetFocus(w.toplevel()) != ip.widget {
				t.Errorf("%s: pressable icon-press lost keyboard focus across role transition", phase)
			}
			if !ip.pressAction {
				t.Errorf("%s: pressable icon-press lost view.press action", phase)
			}
			// Verify shader-a preserved its child view widget and GL area.
			shaderA := findByTestID("shader-a")
			shaderChild := findByTestID("shader-a-child")
			if shaderA.shader == nil || shaderA.shader.area == 0 {
				t.Errorf("%s: shader-a lost its GtkGLArea", phase)
			} else if gtkWidgetGetParent(shaderA.shader.area) != shaderA.widget {
				t.Errorf("%s: shader-a GtkGLArea parent mismatch", phase)
			}
			if gtkWidgetGetParent(shaderChild.widget) != shaderA.widget {
				t.Errorf("%s: shader-a lost its child view widget", phase)
			}
			// Verify exact GTK sibling order in container.
			var gotOrder []string
			for c := gtkWidgetGetFirstChild(container.widget); c != 0; c = gtkWidgetGetNextSibling(c) {
				if r, ok := lookupWidget(c); ok && r.v != nil {
					gotOrder = append(gotOrder, r.v.viewProps().TestID)
				}
			}
			if strings.Join(gotOrder, ",") != strings.Join(wantOrder, ",") {
				t.Errorf("%s: GTK sibling order = %v, want %v", phase, gotOrder, wantOrder)
			}
		})
		checkVisuals(phase)
		// Verify real GTK allocated bounds match v.frame after layout settles.
		w.onLoop(t, func() {
			container := findByTestID("container")
			for id := range wantRoles {
				v := findByTestID(id)
				var rect grapheneRect
				if gtkWidgetComputeBounds(v.widget, container.widget, &rect) == 0 {
					t.Errorf("%s: %s has no computed GTK bounds", phase, id)
					continue
				}
				if int(rect.w) != int(v.frame.Size.Width) || int(rect.h) != int(v.frame.Size.Height) {
					t.Errorf("%s: %s GTK bounds size = %gx%g, want %gx%g", phase, id, rect.w, rect.h, v.frame.Size.Width, v.frame.Size.Height)
				}
			}
		})
	}

	// Phase 1: initial mount.
	checkState("initial",
		map[string]string{
			"icon-a":      "generic",
			"icon-b":      "img",
			"icon-press":  "img",
			"shader-a":    "generic",
			"shader-b":    "img",
			"plain-view":  "generic",
			"button-view": "button",
		},
		map[string]string{
			"icon-a":      "",
			"icon-b":      "Initial icon",
			"icon-press":  "Action icon",
			"shader-a":    "",
			"shader-b":    "Initial shader",
			"plain-view":  "",
			"button-view": "Save",
		},
	)

	// Phase 2: add labels to initially unlabeled icon/shader/plain-view, clear labels on labeled icons/shader/button.
	setPhase("toggled", "Added icon", "", "", "Added shader", "", "Added view", "")
	waitForTitle(t, w, title+"|toggled")
	checkState("toggled",
		map[string]string{
			"icon-a":      "img",
			"icon-b":      "generic",
			"icon-press":  "button",
			"shader-a":    "img",
			"shader-b":    "generic",
			"plain-view":  "group",
			"button-view": "button",
		},
		map[string]string{
			"icon-a":      "Added icon",
			"icon-b":      "",
			"icon-press":  "",
			"shader-a":    "Added shader",
			"shader-b":    "",
			"plain-view":  "Added view",
			"button-view": "",
		},
	)

	// Trigger the remade pressable icon's AT-SPI press action and confirm OnPress fires.
	w.onLoop(t, func() {
		ip := findByTestID("icon-press")
		accessPressCallback(0, 0, ip.widget)
	})
	select {
	case <-pressed:
	case <-time.After(3 * time.Second):
		t.Fatal("pressable icon did not deliver OnPress after role transition")
	}

	// Phase 3: clear added labels and restore cleared labels.
	setPhase("restored", "", "Restored icon", "Restored action", "", "Restored shader", "", "Save again")
	waitForTitle(t, w, title+"|restored")
	checkState("restored",
		map[string]string{
			"icon-a":      "generic",
			"icon-b":      "img",
			"icon-press":  "img",
			"shader-a":    "generic",
			"shader-b":    "img",
			"plain-view":  "generic",
			"button-view": "button",
		},
		map[string]string{
			"icon-a":      "",
			"icon-b":      "Restored icon",
			"icon-press":  "Restored action",
			"shader-a":    "",
			"shader-b":    "Restored shader",
			"plain-view":  "",
			"button-view": "Save again",
		},
	)

	// Phase 4: driver-level KindImage with RoleNone updated via ItemAccessibilityLabel only.
	const rawImgID = driver.NodeID(9901)
	w.onLoop(t, func() {
		w.apply(&driver.MountBatch{
			Root: w.root,
			Items: []driver.MountItem{
				{Kind: driver.ItemCreate, ID: rawImgID, View: driver.KindImage},
				{Kind: driver.ItemViewProps, ID: rawImgID, ViewProps: &driver.ViewProps{TestID: "raw-img"}},
				{Kind: driver.ItemFrame, ID: rawImgID, Frame: driver.Bounds{Origin: driver.Point{X: 0, Y: 70}, Size: driver.Size{Width: 40, Height: 40}}},
				{Kind: driver.ItemInsert, ID: rawImgID, Parent: w.root},
			},
		})
		v := w.view(rawImgID)
		if got, want := getRole(v.widget), enumValue("role", "generic"); got != want {
			t.Errorf("raw KindImage initial role = %d, want generic (%d)", got, want)
		}
		w.apply(&driver.MountBatch{
			Root:  w.root,
			Items: []driver.MountItem{{Kind: driver.ItemAccessibilityLabel, ID: rawImgID, Value: "Photo"}},
		})
		if got, want := getRole(v.widget), enumValue("role", "img"); got != want {
			t.Errorf("raw KindImage after ItemAccessibilityLabel role = %d, want img (%d)", got, want)
		}
		w.apply(&driver.MountBatch{
			Root:  w.root,
			Items: []driver.MountItem{{Kind: driver.ItemAccessibilityLabel, ID: rawImgID, Value: ""}},
		})
		if got, want := getRole(v.widget), enumValue("role", "generic"); got != want {
			t.Errorf("raw KindImage after clearing ItemAccessibilityLabel role = %d, want generic (%d)", got, want)
		}
	})
}

const (
	reactiveIconATSPI   = "NSGo reactive icon AT-SPI"
	reactiveShaderATSPI = "NSGo reactive shader AT-SPI"
)

// TestReactiveImageRoleReachesATSPI verifies over a private AT-SPI bus that an
// icon and a shader gain the AT-SPI "image" role and name when labelled after
// mount and stop appearing as labelled images when cleared.
func TestReactiveImageRoleReachesATSPI(t *testing.T) {
	if want, ok := os.LookupEnv("NSGO_TEST_REACTIVE_IMG_WANT"); ok {
		probeReactiveImagesATSPI(t, want == "present")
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

	svg := core.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect width="24" height="24" fill="currentColor"/></svg>`))
	prog := core.MustCompileShader(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	return vec4(0, 0.5, 1, 1)
}
`)
	var setLabelled func(bool)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		labelled := core.NewSignal(cx, false)
		setLabelled = func(on bool) { cx.Post(func() { labelled.Set(on) }) }
		cx.Effect(func() { cx.SetTitle(fmt.Sprintf("reactive-img-atspi|%v", labelled.Get())) })
		return core.View{
			Style: core.Style{Width: core.Pt(180), Height: core.Pt(100)},
			Children: []core.Node{
				core.Icon{
					SVG: svg,
					LabelFunc: func() string {
						if labelled.Get() {
							return reactiveIconATSPI
						}
						return ""
					},
					Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)},
				},
				core.Shader{
					Program: prog,
					LabelFunc: func() string {
						if labelled.Get() {
							return reactiveShaderATSPI
						}
						return ""
					},
					Style: core.Style{Width: core.Pt(60), Height: core.Pt(40)},
				},
			},
		}
	}, Options{Title: "reactive-img-atspi", Width: 200, Height: 120})
	waitForTitle(t, w, "reactive-img-atspi|false")

	probe := func(want string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=15s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_REACTIVE_IMG_WANT="+want)
		runAccessibilityProcess(t, cmd)
	}

	probe("absent")
	setLabelled(true)
	waitForTitle(t, w, "reactive-img-atspi|true")
	probe("present")
	setLabelled(false)
	waitForTitle(t, w, "reactive-img-atspi|false")
	probe("absent")
	setLabelled(true)
	waitForTitle(t, w, "reactive-img-atspi|true")
	probe("present")
}

func probeReactiveImagesATSPI(t *testing.T, wantPresent bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lib, err := purego.Dlopen("libatspi.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("needs libatspi: ", err)
	}
	var (
		init     func() int32
		desktop  func(int32) uintptr
		name     func(uintptr, *uintptr) uintptr
		roleName func(uintptr, *uintptr) uintptr
		count    func(uintptr, *uintptr) int32
		child    func(uintptr, int32, *uintptr) uintptr
		clear    func(uintptr)
	)
	purego.RegisterLibFunc(&init, lib, "atspi_init")
	purego.RegisterLibFunc(&desktop, lib, "atspi_get_desktop")
	purego.RegisterLibFunc(&name, lib, "atspi_accessible_get_name")
	purego.RegisterLibFunc(&roleName, lib, "atspi_accessible_get_role_name")
	purego.RegisterLibFunc(&count, lib, "atspi_accessible_get_child_count")
	purego.RegisterLibFunc(&child, lib, "atspi_accessible_get_child_at_index")
	purego.RegisterLibFunc(&clear, lib, "atspi_accessible_clear_cache")
	if init() != 0 {
		t.Fatal("AT-SPI could not connect to the private bus")
	}
	readStr := func(fn func(uintptr, *uintptr) uintptr, node uintptr) string {
		raw := fn(node, nil)
		s := goString(raw)
		gFree(raw)
		return s
	}
	var scan func(uintptr, int, map[string]string)
	scan = func(node uintptr, depth int, found map[string]string) {
		if node == 0 || depth > 12 {
			return
		}
		clear(node)
		n := readStr(name, node)
		if n == reactiveIconATSPI || n == reactiveShaderATSPI {
			found[n] = readStr(roleName, node)
		}
		for i, cnt := int32(0), count(node, nil); i < cnt; i++ {
			c := child(node, i, nil)
			scan(c, depth+1, found)
			if c != 0 {
				gObjectUnref(c)
			}
		}
	}

	for deadline := time.Now().Add(8 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		found := map[string]string{}
		root := desktop(0)
		scan(root, 0, found)
		if root != 0 {
			gObjectUnref(root)
		}
		if wantPresent {
			if found[reactiveIconATSPI] == "image" && found[reactiveShaderATSPI] == "image" {
				return
			}
		} else {
			if len(found) == 0 {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("AT-SPI reactive images = %v, wantPresent=%v", found, wantPresent)
		}
	}
}
