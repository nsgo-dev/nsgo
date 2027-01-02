//go:build linux && !android

package linux

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/core"
)

// TestQuickLookWithSushi runs in a private Xvfb/D-Bus session with Sushi. Its PNGs have disjoint colors: reading the native window's pixels proves the requested file rendered, then changed, and the panel really closed.
func TestQuickLookWithSushi(t *testing.T) {
	if os.Getenv("NSGO_TEST_SUSHI") != "1" {
		t.Skip("needs Sushi in a private X11 and D-Bus session")
	}
	paths := []string{filepath.Join(t.TempDir(), "first #日本.png"), filepath.Join(t.TempDir(), "second.png")}
	for i, path := range paths {
		im := image.NewRGBA(image.Rect(0, 0, 96, 96))
		colors := [2]color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}}
		if i == 1 {
			colors = [2]color.RGBA{{G: 255, A: 255}, {R: 255, G: 255, A: 255}}
		}
		for y := range 96 {
			for x := range 96 {
				im.SetRGBA(x, y, colors[x/48])
			}
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, im)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	ready := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		ready <- cx
		return core.Text{Content: "NSGo file preview"}
	}, Options{Title: "NSGo preview test", Width: 240, Height: 120})
	cx := <-ready
	w.onLoop(t, func() {
		if !w.environment().CanQuickLook {
			t.Error("the running previewer is unavailable")
		}
	})
	show := func(index int) {
		t.Helper()
		asked := make(chan bool, 1)
		cx.Post(func() { asked <- cx.QuickLook(paths, index) })
		select {
		case ok := <-asked:
			if !ok {
				t.Fatal("core refused the regular preview files")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the engine did not request the preview")
		}
	}
	waitPixels := func(name string, second, closed bool) {
		t.Helper()
		for deadline := time.Now().Add(40 * time.Second); ; time.Sleep(25 * time.Millisecond) {
			im := captureSushi(t)
			var counts [4]int
			if im != nil {
				for y := range im.Bounds().Dy() {
					for x := range im.Bounds().Dx() {
						switch im.RGBAAt(x, y) {
						case color.RGBA{R: 255, A: 255}:
							counts[0]++
						case color.RGBA{B: 255, A: 255}:
							counts[1]++
						case color.RGBA{G: 255, A: 255}:
							counts[2]++
						case color.RGBA{R: 255, G: 255, A: 255}:
							counts[3]++
						}
					}
				}
			}
			ok := counts[0] >= 1000 && counts[1] >= 1000 && counts[2] < 1000
			if second {
				ok = counts[2] >= 1000 && counts[3] >= 1000 && counts[0] < 1000
			}
			if closed {
				ok = im == nil
			}
			if ok {
				t.Logf("%s native preview pixel counts [red blue green yellow]: %v", name, counts)
				if dir := os.Getenv("NSGO_PREVIEW_SCREENSHOTS"); dir != "" && im != nil {
					if err := os.MkdirAll(dir, 0700); err != nil {
						t.Fatal(err)
					}
					f, err := os.Create(filepath.Join(dir, name+".png"))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, im)
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s native preview pixel counts = %v, closed=%v", name, counts, im == nil)
			}
		}
	}
	show(1)
	waitPixels("selected", true, false)
	// Activate Sushi's own keyboard action. It emits SelectionEvent with the service's real wire type, which the backend must attribute.
	bindNotifications()
	v := gVariantTypeNew(cstr("v"))
	dict := gVariantTypeNew(cstr("{sv}"))
	reply, err := dbusTry(sessionBus(), previewName, previewPath+"/window/1", "org.gtk.Actions", "Activate",
		gVariantNewString(cstr("select-left")), gVariantNewArray(v, nil, 0), gVariantNewArray(dict, nil, 0))
	gVariantTypeFree(v)
	gVariantTypeFree(dict)
	gVariantUnrefNonZero(reply)
	if err != nil {
		t.Fatal(err)
	}
	waitPixels("previous", false, false)
	show(1)
	waitPixels("updated", true, false)
	gVariantUnrefNonZero(dbusCall(sessionBus(), previewName, previewPath, previewV2, "Close"))
	waitPixels("closed", false, true)
	show(0)
	waitPixels("reopened", false, false)
	w.onLoop(t, w.closeQuickLook)
	waitPixels("owner-released", false, true)
	show(0)
	waitPixels("before-takeover", false, false)
	// A different app may reuse this process-global service. An unparented ShowFile simulates its request without inventing a foreign window ID.
	previews.Lock()
	protocol := previews.active.protocol
	previews.Unlock()
	args := []uintptr{gVariantNewString(cstr(previewFileURI(paths[1]))),
		gVariantNewString(cstr("")), gVariantNewBoolean(0)}
	if protocol.signature == "ssbs" {
		args = append(args, gVariantNewString(cstr("")))
	}
	gVariantUnrefNonZero(dbusCall(sessionBus(), previewName, previewPath, previewV2, "ShowFile", args...))
	waitPixels("taken-over", true, false)
	w.onLoop(t, w.closeQuickLook)
	waitPixels("other-owner-preserved", true, false)
	gVariantUnrefNonZero(dbusCall(sessionBus(), previewName, previewPath, previewV2, "Close"))
	waitPixels("takeover-closed", false, true)
}

// xPreviewAttributes matches XWindowAttributes on NSGo's 64-bit Linux targets. Captures select Sushi's own visible window by WM_CLASS, never unrelated windows or the whole desktop.
type xPreviewAttributes struct {
	X, Y, Width, Height, Border, Depth          int32
	Visual, Root                                uintptr
	Class, BitGravity, WinGravity, BackingStore int32
	BackingPlanes, BackingPixel                 uintptr
	SaveUnder                                   int32
	Colormap                                    uintptr
	MapInstalled, MapState                      int32
	AllEvents, YourEvents, DoNotPropagate       int64
	OverrideRedirect                            int32
	Screen                                      uintptr
}

func captureSushi(t *testing.T) *image.RGBA {
	t.Helper()
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatal(err)
	}
	defer purego.Dlclose(lib)
	var open func(*byte) uintptr
	var close func(uintptr) int32
	var root func(uintptr) uintptr
	var tree func(uintptr, uintptr, *uintptr, *uintptr, *uintptr, *uint32) int32
	var attrs func(uintptr, uintptr, *xPreviewAttributes) int32
	var hint func(uintptr, uintptr, *[2]uintptr) int32
	var free func(uintptr) int32
	var grab, ungrab func(uintptr) int32
	var syncDisplay func(uintptr, int32) int32
	var getImage func(uintptr, uintptr, int32, int32, uint32, uint32, uintptr, int32) uintptr
	var pixel func(uintptr, int32, int32) uintptr
	var destroy func(uintptr) int32
	for name, fn := range map[string]any{"XOpenDisplay": &open, "XCloseDisplay": &close, "XDefaultRootWindow": &root,
		"XQueryTree": &tree, "XGetWindowAttributes": &attrs, "XGetClassHint": &hint, "XFree": &free,
		"XGrabServer": &grab, "XUngrabServer": &ungrab, "XSync": &syncDisplay,
		"XGetImage": &getImage, "XGetPixel": &pixel, "XDestroyImage": &destroy} {
		purego.RegisterLibFunc(fn, lib, name)
	}
	d := open(nil)
	if d == 0 {
		t.Fatal("the native preview capture has no X display")
	}
	defer close(d)
	// Hold other clients only while resolving and copying this window, preventing a close between XQueryTree and XGetImage.
	grab(d)
	grabbed := true
	defer func() {
		if grabbed {
			ungrab(d)
			syncDisplay(d, 0)
		}
	}()
	var returnedRoot, parent, children uintptr
	var count uint32
	if tree(d, root(d), &returnedRoot, &parent, &children, &count) == 0 {
		return nil
	}
	defer free(children)
	var native uintptr
	var width, height int32
	for _, window := range unsafe.Slice((*uintptr)(cPointer(children)), int(count)) {
		var h [2]uintptr
		if hint(d, window, &h) == 0 {
			continue
		}
		match := goString(h[0]) == previewName || goString(h[1]) == previewName
		free(h[0])
		free(h[1])
		if !match {
			continue
		}
		var a xPreviewAttributes
		if attrs(d, window, &a) == 0 || a.MapState != 2 || a.Width < 96 || a.Height < 96 {
			continue
		}
		if a.Depth != 24 && a.Depth != 32 {
			t.Fatalf("preview capture needs a true-color X display, depth=%d", a.Depth)
		}
		native = getImage(d, window, 0, 0, uint32(a.Width), uint32(a.Height), ^uintptr(0), 2)
		width, height = a.Width, a.Height
		break
	}
	ungrab(d)
	syncDisplay(d, 0)
	grabbed = false
	if native == 0 {
		return nil
	}
	defer destroy(native)
	im := image.NewRGBA(image.Rect(0, 0, int(width), int(height)))
	for y := int32(0); y < height; y++ {
		for x := int32(0); x < width; x++ {
			v := pixel(native, x, y)
			im.SetRGBA(int(x), int(y), color.RGBA{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255})
		}
	}
	return im
}

func waitPreviewShown(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		previews.Lock()
		ready := previews.active != nil && previews.active.shown && !previews.inFlight
		previews.Unlock()
		if ready {
			return
		}
	}
	t.Fatal("preview worker did not finish ShowFile")
}

// TestQuickLookWithDolphinPreviewer exercises the real D-Bus wire contract for KDE's org.kde.DolphinPreviewer
// on a private session bus: Introspect, ShowFile(ssbs), SelectionEvent(u), visibilityChanged(b), and Close().
func TestQuickLookWithDolphinPreviewer(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a GTK window")
	}
	if !onPrivateBus(t, "XDG_CURRENT_DESKTOP=KDE") {
		return
	}
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "first.txt"), filepath.Join(dir, "second.txt")}
	for _, p := range paths {
		if err := os.WriteFile(p, []byte("hello"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ready := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		ready <- cx
		return core.Text{Content: "Dolphin previewer"}
	}, Options{Title: "NSGo Dolphin preview test", Width: 240, Height: 120})
	cx := <-ready

	const xml = `<node>
		<interface name="org.kde.DolphinPreviewer">
			<method name="ShowFile">
				<arg name="uri" type="s" direction="in"/>
				<arg name="windowHandle" type="s" direction="in"/>
				<arg name="closeIfAlreadyShown" type="b" direction="in"/>
				<arg name="activationToken" type="s" direction="in"/>
			</method>
			<method name="Close"/>
			<property name="Visible" type="b" access="read"/>
			<signal name="visibilityChanged"><arg name="visible" type="b"/></signal>
			<signal name="SelectionEvent"><arg name="direction" type="u"/></signal>
		</interface>
	</node>`

	shown := make(chan [2]string, 4)
	closed := make(chan struct{}, 2)
	serve(t, w, dolphinPreviewName, xml, map[string]string{dolphinPreviewName: dolphinPreviewPath}, func(method string, params, invocation uintptr) {
		switch method {
		case "ShowFile":
			uri := variantString(params, 0)
			handle := variantString(params, 1)
			gDBusMethodInvocationReturnValue(invocation, 0)
			gDBusConnectionEmitSignal(sessionBus(), nil, cstr(dolphinPreviewPath), cstr(dolphinPreviewName),
				cstr("visibilityChanged"), portalVariant("(b)", "(true,)"), nil)
			shown <- [2]string{uri, handle}
		case "Close":
			gDBusMethodInvocationReturnValue(invocation, 0)
			gDBusConnectionEmitSignal(sessionBus(), nil, cstr(dolphinPreviewPath), cstr(dolphinPreviewName),
				cstr("visibilityChanged"), portalVariant("(b)", "(false,)"), nil)
			closed <- struct{}{}
		default:
			gDBusMethodInvocationReturnValue(invocation, 0)
		}
	})

	previewAvailableOnce = sync.Once{}
	w.onLoop(t, func() {
		if !w.canQuickLook() {
			t.Fatal("org.kde.DolphinPreviewer was not discovered by canQuickLook")
		}
		w.updateEnvironment()
	})
	asked := make(chan bool, 1)
	cx.Post(func() { asked <- cx.QuickLook(paths, 0) })
	select {
	case ok := <-asked:
		if !ok {
			t.Fatal("core refused QuickLook for DolphinPreviewer")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("engine did not request DolphinPreviewer preview")
	}

	select {
	case got := <-shown:
		if got[0] != previewFileURI(paths[0]) {
			t.Fatalf("ShowFile uri = %q, want %q", got[0], previewFileURI(paths[0]))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("DolphinPreviewer ShowFile was not called")
	}
	waitPreviewShown(t)

	// Emit SelectionEvent(GTK_DIR_RIGHT = 5) and verify the backend advances to paths[1].
	emit(t, w, dolphinPreviewPath, dolphinPreviewName, "SelectionEvent", "(u)", "(uint32 5,)")
	select {
	case got := <-shown:
		if got[0] != previewFileURI(paths[1]) {
			t.Fatalf("SelectionEvent ShowFile uri = %q, want %q", got[0], previewFileURI(paths[1]))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SelectionEvent did not trigger ShowFile for next file")
	}
	waitPreviewShown(t)

	// Closing the owner window must invoke Close() on org.kde.DolphinPreviewer.
	w.onLoop(t, w.closeQuickLook)
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("closeQuickLook did not invoke org.kde.DolphinPreviewer.Close")
	}
}

// TestQuickLookWithKiview exercises the real D-Bus wire contract for KDE's org.kde.kiview
// shipping setFileContext(ssass) + keyPressesForwarded(ii) API on a private session bus.
func TestQuickLookWithKiview(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a GTK window")
	}
	if !onPrivateBus(t, "XDG_CURRENT_DESKTOP=KDE") {
		return
	}
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "one.txt"), filepath.Join(dir, "two.txt")}
	for _, p := range paths {
		if err := os.WriteFile(p, []byte("hello"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ready := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		ready <- cx
		return core.Text{Content: "Kiview previewer"}
	}, Options{Title: "NSGo Kiview preview test", Width: 240, Height: 120})
	cx := <-ready

	const xml = `<node>
		<interface name="org.kde.kiview">
			<method name="setFileContext">
				<arg type="s" direction="out"/>
				<arg type="s" direction="in"/>
				<arg type="s" direction="in"/>
				<arg type="as" direction="in"/>
				<arg type="s" direction="in"/>
			</method>
			<signal name="keyPressesForwarded">
				<arg type="i"/>
				<arg type="i"/>
			</signal>
		</interface>
	</node>`

	type ctxCall struct {
		appKey, rootDir, selected string
		files                     []string
	}
	calls := make(chan ctxCall, 4)
	serve(t, w, kiviewPreviewName, xml, map[string]string{kiviewPreviewName: kiviewPreviewPath}, func(method string, params, invocation uintptr) {
		if method == "setFileContext" {
			appKey := variantString(params, 0)
			rootDir := variantString(params, 1)
			arr := gVariantGetChildValue(params, 2)
			files := make([]string, 0, gVariantNChildren(arr))
			for i := range gVariantNChildren(arr) {
				item := gVariantGetChildValue(arr, i)
				files = append(files, goString(gVariantGetString(item, 0)))
				gVariantUnref(item)
			}
			gVariantUnref(arr)
			selected := variantString(params, 3)
			empty := gVariantNewString(cstr(""))
			gDBusMethodInvocationReturnValue(invocation, gVariantNewTuple(&empty, 1))
			calls <- ctxCall{appKey: appKey, rootDir: rootDir, files: files, selected: selected}
			return
		}
		gDBusMethodInvocationReturnValue(invocation, 0)
	})

	previewAvailableOnce = sync.Once{}
	w.onLoop(t, func() {
		if !w.canQuickLook() {
			t.Fatal("org.kde.kiview was not discovered by canQuickLook")
		}
		w.updateEnvironment()
	})
	asked := make(chan bool, 1)
	cx.Post(func() { asked <- cx.QuickLook(paths, 0) })
	select {
	case ok := <-asked:
		if !ok {
			t.Fatal("core refused QuickLook for Kiview")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("engine did not request Kiview preview")
	}

	select {
	case got := <-calls:
		if got.appKey == "" || got.rootDir != dir || !slices.Equal(got.files, paths) || got.selected != paths[0] {
			t.Fatalf("setFileContext = %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("org.kde.kiview.setFileContext was not called")
	}
	waitPreviewShown(t)

	// Emit keyPressesForwarded(Qt::Key_Right, 0) and verify the backend advances to paths[1].
	emit(t, w, kiviewPreviewPath, kiviewPreviewName, "keyPressesForwarded", "(ii)", fmt.Sprintf("(int32 %d, int32 0)", qtKeyRight))
	select {
	case got := <-calls:
		if got.selected != paths[1] {
			t.Fatalf("keyPressesForwarded selected = %q, want %q", got.selected, paths[1])
		}
	case <-time.After(5 * time.Second):
		t.Fatal("keyPressesForwarded did not advance selection")
	}
}

// TestQuickLookWithLegacySushiV1 exercises a legacy org.gnome.NautilusPreviewer v1 service
// using ShowFile(sib) (int32 X11 window ID) and Close() on a private session bus.
func TestQuickLookWithLegacySushiV1(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a GTK window")
	}
	if !onPrivateBus(t, "XDG_CURRENT_DESKTOP=GNOME") {
		return
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	ready := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		ready <- cx
		return core.Text{Content: "Legacy Sushi v1"}
	}, Options{Title: "NSGo legacy v1 test", Width: 240, Height: 120})
	cx := <-ready

	const xml = `<node>
		<interface name="org.gnome.NautilusPreviewer">
			<method name="ShowFile">
				<arg type="s" direction="in" name="uri"/>
				<arg type="i" direction="in" name="xid"/>
				<arg type="b" direction="in" name="closeIfAlreadyShown"/>
			</method>
			<method name="Close"/>
		</interface>
	</node>`

	shown := make(chan string, 2)
	closed := make(chan struct{}, 2)
	serve(t, w, previewName, xml, map[string]string{previewName: previewPath}, func(method string, params, invocation uintptr) {
		switch method {
		case "ShowFile":
			uri := variantString(params, 0)
			gDBusMethodInvocationReturnValue(invocation, 0)
			shown <- uri
		case "Close":
			gDBusMethodInvocationReturnValue(invocation, 0)
			closed <- struct{}{}
		default:
			gDBusMethodInvocationReturnValue(invocation, 0)
		}
	})

	previewAvailableOnce = sync.Once{}
	w.onLoop(t, func() {
		if !w.canQuickLook() {
			t.Fatal("legacy org.gnome.NautilusPreviewer was not discovered")
		}
		w.updateEnvironment()
	})
	asked := make(chan bool, 1)
	cx.Post(func() { asked <- cx.QuickLook([]string{path}, 0) })
	select {
	case ok := <-asked:
		if !ok {
			t.Fatal("core refused QuickLook for legacy Sushi v1")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("engine did not request legacy Sushi v1 preview")
	}
	select {
	case got := <-shown:
		if got != previewFileURI(path) {
			t.Fatalf("legacy ShowFile uri = %q, want %q", got, previewFileURI(path))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("legacy org.gnome.NautilusPreviewer.ShowFile(sib) was not called")
	}
	waitPreviewShown(t)
	w.onLoop(t, w.closeQuickLook)
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("closeQuickLook did not invoke legacy org.gnome.NautilusPreviewer.Close")
	}
}
