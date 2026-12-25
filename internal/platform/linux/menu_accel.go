//go:build linux && !android

package linux

import (
	"sync"

	"github.com/ebitengine/purego"
)

var (
	menuAccelOnce    sync.Once
	menuAccelBound   bool
	gtkWidgetCSSName func(uintptr) uintptr
	gtkLabelSetLabel func(uintptr, *byte)
	gtkLabelGetLabel func(uintptr) uintptr
	gObjClassFind    func(uintptr, *byte) uintptr
	cbAccelLabel     uintptr
	cbAccelDestroy   uintptr
	accelLabelsMu    sync.Mutex
	accelDesired     = map[uintptr]string{}
	accelUpdating    = map[uintptr]bool{}
)

func bindMenuAccel() bool {
	menuAccelOnce.Do(func() {
		if gtkLib == 0 || gobjectLib == 0 {
			return
		}
		purego.RegisterLibFunc(&gtkWidgetCSSName, gtkLib, "gtk_widget_get_css_name")
		purego.RegisterLibFunc(&gtkLabelSetLabel, gtkLib, "gtk_label_set_label")
		purego.RegisterLibFunc(&gtkLabelGetLabel, gtkLib, "gtk_label_get_label")
		purego.RegisterLibFunc(&gObjClassFind, gobjectLib, "g_object_class_find_property")
		cbAccelLabel = newCallback(menuAccelLabelChanged)
		cbAccelDestroy = newCallback(menuAccelLabelDestroyed)
		menuAccelBound = true
	})
	return menuAccelBound
}

// widgetHasProperty reports whether GObject instance widget declares property name.
func widgetHasProperty(widget uintptr, name string) bool {
	if widget == 0 || gObjClassFind == nil {
		return false
	}
	// GTypeInstance's first word is GTypeClass*.
	class := *(*uintptr)(cPointer(widget))
	if class == 0 {
		return false
	}
	return gObjClassFind(class, cstr(name)) != 0
}

// relabelMenuShortcuts walks a GtkPopoverMenuBar or GtkPopoverMenu widget tree
// and replaces GTK's default accelerator label (which puts Shift first, e.g.
// "Shift+Ctrl+D") with NSGo's canonical order ("Ctrl+Shift+D"). A model button
// may re-run gtk_accelerator_get_label when rooted, so each relabeled
// accelerator label also hooks notify::label to keep the canonical text.
func relabelMenuShortcuts(root uintptr, labels map[string]string) {
	if root == 0 || len(labels) == 0 || !bindMenuAccel() {
		return
	}
	walkRelabelMenuShortcuts(root, labels)
}

func walkRelabelMenuShortcuts(widget uintptr, labels map[string]string) {
	if widget == 0 {
		return
	}
	if widgetHasProperty(widget, "accel") {
		if accel := settingString(widget, "accel"); accel != "" {
			if want, ok := labels[accel]; ok {
				if lbl := findAcceleratorLabel(widget); lbl != 0 {
					applyMenuAccelLabel(lbl, want)
				}
			}
		}
	}
	for child := gtkWidgetGetFirstChild(widget); child != 0; child = gtkWidgetGetNextSibling(child) {
		walkRelabelMenuShortcuts(child, labels)
	}
}

func findAcceleratorLabel(button uintptr) uintptr {
	for child := gtkWidgetGetFirstChild(button); child != 0; child = gtkWidgetGetNextSibling(child) {
		if goString(gtkWidgetCSSName(child)) == "accelerator" && gTypeIsA(child, gtkLabelGetType()) != 0 {
			return child
		}
		if sub := findAcceleratorLabel(child); sub != 0 {
			return sub
		}
	}
	return 0
}

func applyMenuAccelLabel(label uintptr, want string) {
	accelLabelsMu.Lock()
	accelDesired[label] = want
	accelLabelsMu.Unlock()
	if gObjectGetData(label, cstr("nsgo-accel-label")) == 0 {
		gObjectSetData(label, cstr("nsgo-accel-label"), 1)
		gSignalConnect(label, "notify::label", cbAccelLabel, 0)
		gSignalConnect(label, "destroy", cbAccelDestroy, 0)
	}
	if goString(gtkLabelGetLabel(label)) != want {
		accelLabelsMu.Lock()
		accelUpdating[label] = true
		accelLabelsMu.Unlock()
		gtkLabelSetLabel(label, cstr(want))
		accelLabelsMu.Lock()
		delete(accelUpdating, label)
		accelLabelsMu.Unlock()
	}
}

func menuAccelLabelChanged(label, pspec, data uintptr) {
	accelLabelsMu.Lock()
	if accelUpdating[label] {
		accelLabelsMu.Unlock()
		return
	}
	want, ok := accelDesired[label]
	accelLabelsMu.Unlock()
	if !ok || want == "" || goString(gtkLabelGetLabel(label)) == want {
		return
	}
	accelLabelsMu.Lock()
	accelUpdating[label] = true
	accelLabelsMu.Unlock()
	gtkLabelSetLabel(label, cstr(want))
	accelLabelsMu.Lock()
	delete(accelUpdating, label)
	accelLabelsMu.Unlock()
}

func menuAccelLabelDestroyed(label, data uintptr) {
	accelLabelsMu.Lock()
	delete(accelDesired, label)
	delete(accelUpdating, label)
	accelLabelsMu.Unlock()
}
