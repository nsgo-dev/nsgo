//go:build darwin && !ios

package macos

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestNativeActiveDescendantAndControls(t *testing.T) {
	if os.Getenv("NSGO_TEST_ACTIVE_DESCENDANT_PROCESS") != t.Name() {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_ACTIVE_DESCENDANT_PROCESS="+t.Name())
		if out, err := cmd.CombinedOutput(); err != nil || !bytes.Contains(out, []byte("\nPASS\n")) {
			t.Fatalf("native active-descendant test (%v):\n%s", err, out)
		}
		return
	}
	onMain(func() {
		loadAppKit()
		announceName := apple.GoString(apple.Global(appKitPath, "NSAccessibilityAnnouncementRequestedNotification"))
		var announced []string
		prevAxPost := axPost
		axPost = func() func(element, name, info objc.ID) {
			return func(element, name, info objc.ID) {
				if apple.GoString(name) == announceName && info != 0 {
					if msg := ffi.GetIDOfID(info, sel("objectForKey:"), apple.Global(appKitPath, "NSAccessibilityAnnouncementKey")); msg != 0 {
						announced = append(announced, apple.GoString(msg))
					}
				}
			}
		}
		defer func() { axPost = prevAxPost }()

		s := &surface{views: make([]*view, 8)}
		makeView := func(id driver.NodeID, props driver.ViewProps) *view {
			v := &view{id: id, kind: driver.KindView, surface: s, native: ffi.GetID(objc.ID(classView), selNew)}
			s.views[id] = v
			views[v.native] = v
			v.setProps(&props)
			return v
		}
		freeView := func(v *view) {
			delete(views, v.native)
			s.views[v.id] = nil
			ffi.Send(v.native, selRelease)
		}

		listbox := makeView(1, driver.ViewProps{Role: driver.RoleListbox, Label: "Suggestions"})
		defer freeView(listbox)
		status := makeView(2, driver.ViewProps{Role: driver.RoleStatus, Label: "2 results"})
		defer freeView(status)
		opt0 := makeView(3, driver.ViewProps{Role: driver.RoleOption, Label: "Alpha"})
		defer freeView(opt0)
		opt1 := makeView(4, driver.ViewProps{Role: driver.RoleOption, Label: "Alpine"})
		defer freeView(opt1)

		// Standard View combobox trigger.
		trigger := makeView(5, driver.ViewProps{Role: driver.RoleCombobox, Label: "Fruit"})
		defer freeView(trigger)
		controls := []driver.NodeID{listbox.id, status.id}
		trigger.setProps(&driver.ViewProps{
			Role:             driver.RoleCombobox,
			Label:            "Fruit",
			ActiveDescendant: opt0.id,
			Controls:         &controls,
		})
		if got := ffi.GetIDOfID(trigger.native, sel("accessibilityAttributeValue:"), apple.NSString(axAttrActiveElement)); got != opt0.native {
			t.Fatalf("view AXActiveElement = %v, want %v", got, opt0.native)
		}
		linked := ffi.GetID(trigger.native, sel("accessibilityLinkedUIElements"))
		if ffi.GetInt(linked, sel("count")) != 2 ||
			ffi.GetIDOfInt(linked, sel("objectAtIndex:"), 0) != listbox.native ||
			ffi.GetIDOfInt(linked, sel("objectAtIndex:"), 1) != status.native {
			t.Fatalf("view accessibilityLinkedUIElements did not preserve [listbox status]")
		}
		if len(announced) != 1 || announced[0] != "Alpha" {
			t.Fatalf("view announcements = %v, want [Alpha]", announced)
		}
		trigger.setProps(&driver.ViewProps{Role: driver.RoleCombobox, Label: "Fruit"})
		if got := ffi.GetIDOfID(trigger.native, sel("accessibilityAttributeValue:"), apple.NSString(axAttrActiveElement)); got != 0 {
			t.Fatalf("cleared view AXActiveElement = %v, want 0", got)
		}
		if got := ffi.GetID(trigger.native, sel("accessibilityLinkedUIElements")); ffi.GetInt(got, sel("count")) != 0 {
			t.Fatalf("cleared view accessibilityLinkedUIElements count = %d, want 0", ffi.GetInt(got, sel("count")))
		}

		// Both single-line and multiline inputs.
		for _, multiline := range []bool{false, true} {
			announced = nil
			field := &view{id: 6, kind: driver.KindInput, surface: s, native: ffi.GetID(objc.ID(classInput), selNew), input: &input{}}
			s.views[6] = field
			views[field.native] = field
			field.setEditor(multiline, false)
			el := field.accessElement()

			field.setProps(&driver.ViewProps{
				Role:             driver.RoleCombobox,
				Label:            "Search",
				ActiveDescendant: opt0.id,
				Controls:         &controls,
			})
			if got := ffi.GetIDOfID(el, sel("accessibilityAttributeValue:"), apple.NSString(axAttrActiveElement)); got != opt0.native {
				t.Errorf("multiline %v: AXActiveElement = %v, want %v", multiline, got, opt0.native)
			}
			linked := ffi.GetID(el, sel("accessibilityLinkedUIElements"))
			if ffi.GetInt(linked, sel("count")) != 2 ||
				ffi.GetIDOfInt(linked, sel("objectAtIndex:"), 0) != listbox.native ||
				ffi.GetIDOfInt(linked, sel("objectAtIndex:"), 1) != status.native {
				t.Errorf("multiline %v: accessibilityLinkedUIElements mismatch", multiline)
			}
			if len(announced) != 1 || announced[0] != "Alpha" {
				t.Errorf("multiline %v: announcements = %v, want [Alpha]", multiline, announced)
			}

			// Move active descendant to opt1.
			field.setProps(&driver.ViewProps{
				Role:             driver.RoleCombobox,
				Label:            "Search",
				ActiveDescendant: opt1.id,
				Controls:         &controls,
			})
			if got := ffi.GetIDOfID(el, sel("accessibilityAttributeValue:"), apple.NSString(axAttrActiveElement)); got != opt1.native {
				t.Errorf("multiline %v: updated AXActiveElement = %v, want %v", multiline, got, opt1.native)
			}
			if len(announced) != 2 || announced[1] != "Alpine" {
				t.Errorf("multiline %v: announcements = %v, want [Alpha Alpine]", multiline, announced)
			}

			// Batch-level ItemAnnounce deduplication prevents double speaking.
			s.batchAnnounced = map[string]bool{"Alpha": true}
			field.setProps(&driver.ViewProps{
				Role:             driver.RoleCombobox,
				Label:            "Search",
				ActiveDescendant: opt0.id,
				Controls:         &controls,
			})
			s.batchAnnounced = nil
			if len(announced) != 2 {
				t.Errorf("multiline %v: duplicate announcement emitted: %v", multiline, announced)
			}

			// Clearing on popup close leaves zero stale refs and emits no announcement.
			field.setProps(&driver.ViewProps{Role: driver.RoleCombobox, Label: "Search"})
			if got := ffi.GetIDOfID(el, sel("accessibilityAttributeValue:"), apple.NSString(axAttrActiveElement)); got != 0 {
				t.Errorf("multiline %v: cleared AXActiveElement = %v, want 0", multiline, got)
			}
			if got := ffi.GetID(el, sel("accessibilityLinkedUIElements")); ffi.GetInt(got, sel("count")) != 0 {
				t.Errorf("multiline %v: cleared accessibilityLinkedUIElements count = %d, want 0", multiline, ffi.GetInt(got, sel("count")))
			}
			if len(announced) != 2 {
				t.Errorf("multiline %v: clearing emitted announcement: %v", multiline, announced)
			}

			delete(views, field.native)
			delete(views, field.input.field)
			delete(views, field.input.host)
			ffi.Send(field.native, selRelease)
			s.views[6] = nil
		}
	})
}
