//go:build linux && !android

package linux

import (
	"bytes"
	"image"
	"image/png"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestNativeClipboardItems(t *testing.T) {
	scopes := make(chan *core.Scope, 1)
	app := func(c *core.Scope) core.Node {
		scopes <- c
		return core.View{Style: core.Style{Background: driver.RGB(0xffffff)}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-clipboard-items", Width: 240, Height: 160})
	cx := <-scopes

	var envOK bool
	w.onLoop(t, func() { envOK = w.env.ClipboardItems })
	if !envOK {
		t.Fatal("w.env.ClipboardItems = false, want true")
	}

	readCount := func() int64 {
		t.Helper()
		ch := make(chan int64, 1)
		cx.Post(func() { cx.ClipboardChangeCount(func(n int64) { ch <- n }) })
		select {
		case n := <-ch:
			return n
		case <-time.After(5 * time.Second):
			t.Fatal("timed out reading ClipboardChangeCount")
			return -1
		}
	}
	readFormats := func() []string {
		t.Helper()
		ch := make(chan []string, 1)
		cx.Post(func() { cx.ClipboardFormats(func(f []string) { ch <- f }) })
		select {
		case f := <-ch:
			return f
		case <-time.After(5 * time.Second):
			t.Fatal("timed out reading ClipboardFormats")
			return nil
		}
	}
	readItems := func() ([]core.ClipboardItem, error) {
		t.Helper()
		type res struct {
			items []core.ClipboardItem
			err   error
		}
		ch := make(chan res, 1)
		cx.Post(func() { cx.ReadClipboardItems(func(items []core.ClipboardItem, err error) { ch <- res{items, err} }) })
		select {
		case r := <-ch:
			return r.items, r.err
		case <-time.After(5 * time.Second):
			t.Fatal("timed out reading ReadClipboardItems")
			return nil, nil
		}
	}
	writeItems := func(items []core.ClipboardItem) error {
		t.Helper()
		ch := make(chan error, 1)
		cx.Post(func() { cx.WriteClipboardItems(items, func(err error) { ch <- err }) })
		select {
		case err := <-ch:
			return err
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for WriteClipboardItems")
			return nil
		}
	}
	readText := func() string {
		t.Helper()
		ch := make(chan string, 1)
		cx.Post(func() { cx.ReadClipboard(func(s string) { ch <- s }) })
		select {
		case s := <-ch:
			return s
		case <-time.After(5 * time.Second):
			t.Fatal("timed out reading ReadClipboard")
			return ""
		}
	}

	var pngBuf bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i := range img.Pix {
		img.Pix[i] = byte(i * 17)
	}
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	binaryData := []byte{0x00, 0x01, 0xff, 0xfe, 0x80, 0x7f, 0x42}
	// Exceeds Linux's 64 KiB pipe buffer to confirm local GDK content streams never deadlock.
	largeData := bytes.Repeat([]byte{0xab, 0x00, 0xcd, 0xef}, 75<<10)

	reps := []core.ClipboardRepresentation{
		{Type: "text/plain", Data: []byte("bold ✓")},
		{Type: "text/html", Data: []byte("<b>bold ✓</b>")},
		{Type: "image/png", Data: pngBuf.Bytes()},
		{Type: "application/x-nsgo-binary", Data: binaryData},
		{Type: "application/x-nsgo-marker"},
		{Type: "application/x-nsgo-large", Data: largeData},
	}

	before := readCount()
	if err := writeItems([]core.ClipboardItem{{Representations: reps}}); err != nil {
		t.Fatalf("WriteClipboardItems: %v", err)
	}
	seeded := readCount()
	if before < 0 || seeded <= before {
		t.Errorf("change count did not advance: before=%d seeded=%d", before, seeded)
	}

	formats := readFormats()
	for _, want := range []string{"text/plain;charset=utf-8", "text/plain", "text/html", "image/png", "application/x-nsgo-binary", "application/x-nsgo-marker", "application/x-nsgo-large"} {
		if !slices.Contains(formats, want) {
			t.Errorf("ClipboardFormats = %v, missing %q", formats, want)
		}
	}

	saved, err := readItems()
	if err != nil || len(saved) != 1 {
		t.Fatalf("ReadClipboardItems = %d items, %v", len(saved), err)
	}
	repMap := func(item core.ClipboardItem) map[string][]byte {
		m := make(map[string][]byte, len(item.Representations))
		for _, r := range item.Representations {
			m[r.Type] = r.Data
		}
		return m
	}
	gotMap := repMap(saved[0])
	for _, want := range reps {
		got, ok := gotMap[want.Type]
		if !ok || !bytes.Equal(got, want.Data) {
			t.Errorf("snapshot %q: ok=%v len=%d want len=%d", want.Type, ok, len(got), len(want.Data))
		}
	}
	if got, ok := gotMap["text/plain;charset=utf-8"]; !ok || string(got) != "bold ✓" {
		t.Errorf("snapshot text/plain;charset=utf-8 = %q (ok=%v)", got, ok)
	}
	if got := readText(); got != "bold ✓" {
		t.Errorf("ReadClipboard = %q, want %q", got, "bold ✓")
	}

	// Overwrite with plain text, then restore the snapshot.
	cx.Post(func() { cx.SetClipboard("temporary") })
	if got := readText(); got != "temporary" {
		t.Fatalf("temporary text = %q", got)
	}
	overwritten := readCount()
	if err := writeItems(saved); err != nil {
		t.Fatalf("restore snapshot: %v", err)
	}
	restored := readCount()
	if overwritten <= seeded || restored <= overwritten {
		t.Errorf("change counts = %d, %d, %d, %d", before, seeded, overwritten, restored)
	}
	after, err := readItems()
	if err != nil || len(after) != 1 {
		t.Fatalf("ReadClipboardItems after restore = %d items, %v", len(after), err)
	}
	afterMap := repMap(after[0])
	for k, want := range gotMap {
		if got, ok := afterMap[k]; !ok || !bytes.Equal(got, want) {
			t.Errorf("restored %q mismatch: ok=%v len=%d want len=%d", k, ok, len(got), len(want))
		}
	}

	// Clearing the clipboard yields empty formats and empty items without error.
	if err := writeItems(nil); err != nil {
		t.Fatalf("WriteClipboardItems(nil): %v", err)
	}
	if f := readFormats(); len(f) != 0 {
		t.Errorf("ClipboardFormats after clear = %v, want empty", f)
	}
	if items, err := readItems(); err != nil || len(items) != 0 {
		t.Errorf("ReadClipboardItems after clear = %#v, %v", items, err)
	}
}

type x11ClipboardTarget struct {
	mime   string
	data   []byte
	refuse bool
	hold   chan struct{} // when non-nil, blocks response until closed after signaling held
	held   chan struct{}
}

// ownClipboardTargets takes the X11 CLIPBOARD selection as a separate X11 client
// offering multiple MIME targets, with optional refused or stalled targets.
func ownClipboardTargets(t *testing.T, specs []x11ClipboardTarget) {
	t.Helper()
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("needs libX11")
	}
	var (
		open      func(*byte) uintptr
		closeDpy  func(uintptr) int32
		root      func(uintptr) uintptr
		window    func(dpy, parent uintptr, x, y int32, w, h, border uint32, borderColor, background uint) uintptr
		intern    func(dpy uintptr, name *byte, onlyIfExists int32) uintptr
		setOwner  func(dpy, selection, owner uintptr, time uint) int32
		change    func(dpy, w, property, kind uintptr, format, mode int32, data unsafe.Pointer, n int32) int32
		send      func(dpy, w uintptr, propagate int32, mask int, event *[24]uintptr) int32
		pending   func(uintptr) int32
		nextEvent func(uintptr, *[24]uintptr) int32
		flush     func(uintptr) int32
	)
	for name, fn := range map[string]any{
		"XOpenDisplay": &open, "XCloseDisplay": &closeDpy, "XDefaultRootWindow": &root,
		"XCreateSimpleWindow": &window, "XInternAtom": &intern, "XSetSelectionOwner": &setOwner,
		"XChangeProperty": &change, "XSendEvent": &send, "XPending": &pending,
		"XNextEvent": &nextEvent, "XFlush": &flush,
	} {
		purego.RegisterLibFunc(fn, x11, name)
	}
	dpy := open(nil)
	if dpy == 0 {
		t.Skip("needs an X display")
	}
	clipboard := intern(dpy, cstr("CLIPBOARD"), 0)
	targetsAtom := intern(dpy, cstr("TARGETS"), 0)
	offered := make([]uintptr, 0, len(specs)+1)
	offered = append(offered, targetsAtom)
	byAtom := make(map[uintptr]x11ClipboardTarget, len(specs))
	for _, spec := range specs {
		atom := intern(dpy, cstr(spec.mime), 0)
		offered = append(offered, atom)
		byAtom[atom] = spec
	}
	win := window(dpy, root(dpy), 0, 0, 1, 1, 0, 0, 0)
	setOwner(dpy, clipboard, win, 0)
	flush(dpy)
	stop, stopped := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { close(stop); <-stopped })
	go func() {
		defer close(stopped)
		defer closeDpy(dpy)
		for {
			select {
			case <-stop:
				return
			case <-time.After(2 * time.Millisecond):
			}
			for pending(dpy) > 0 {
				var ev [24]uintptr
				nextEvent(dpy, &ev)
				if int32(ev[0]) != 30 { // SelectionRequest
					continue
				}
				requestor, selAtom, wanted, property, ts := ev[5], ev[6], ev[7], ev[8], ev[9]
				replyProp := property
				if wanted == targetsAtom {
					change(dpy, requestor, property, 4, 32, 0, unsafe.Pointer(&offered[0]), int32(len(offered)))
				} else if spec, ok := byAtom[wanted]; ok {
					if spec.hold != nil {
						select {
						case spec.held <- struct{}{}:
						default:
						}
						select {
						case <-spec.hold:
						case <-stop:
							return
						}
					}
					if spec.refuse {
						replyProp = 0
					} else {
						var ptr unsafe.Pointer
						if len(spec.data) > 0 {
							ptr = unsafe.Pointer(&spec.data[0])
						}
						change(dpy, requestor, property, wanted, 8, 0, ptr, int32(len(spec.data)))
					}
				} else {
					replyProp = 0
				}
				answer := [24]uintptr{31, 0, 0, dpy, requestor, selAtom, wanted, replyProp, ts} // SelectionNotify
				send(dpy, requestor, 0, 0, &answer)
				flush(dpy)
			}
		}
	}()
}

func TestNativeClipboardItemsRemoteAndOwnershipChange(t *testing.T) {
	scopes := make(chan *core.Scope, 1)
	app := func(c *core.Scope) core.Node {
		scopes <- c
		return core.View{Style: core.Style{Background: driver.RGB(0xffffff)}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-clipboard-remote", Width: 240, Height: 160})
	cx := <-scopes

	waitMIME := func(mime string) {
		t.Helper()
		waitFrameCondition(t, "GDK sees "+mime, func() (known bool) {
			w.onLoop(t, func() {
				known = gdkContentFormatsContainMimeType(gdkClipboardGetFormats(displayClipboard()), cstr(mime)) != 0
			})
			return known
		})
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	binPayload := []byte{0x00, 0xfe, 0xff, 0x10, 0x20}

	// 1. Remote owner offers multiple MIME types including binary, PNG, and a refused target.
	ownClipboardTargets(t, []x11ClipboardTarget{
		{mime: "text/plain;charset=utf-8", data: []byte("remote text")},
		{mime: "text/html", data: []byte("<i>remote</i>")},
		{mime: "image/png", data: pngBuf.Bytes()},
		{mime: "application/x-nsgo-remote-bin", data: binPayload},
		{mime: "application/x-nsgo-refused", refuse: true},
	})
	waitMIME("application/x-nsgo-remote-bin")

	type readRes struct {
		items []core.ClipboardItem
		err   error
	}
	resCh := make(chan readRes, 1)
	cx.Post(func() {
		cx.ReadClipboardItems(func(items []core.ClipboardItem, err error) {
			resCh <- readRes{items, err}
		})
	})
	var got readRes
	select {
	case got = <-resCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out reading remote multi-target clipboard")
	}
	if got.err != nil || len(got.items) != 1 {
		t.Fatalf("remote ReadClipboardItems = %d items, %v", len(got.items), got.err)
	}
	byType := map[string][]byte{}
	for _, rep := range got.items[0].Representations {
		byType[rep.Type] = rep.Data
	}
	if string(byType["text/plain;charset=utf-8"]) != "remote text" {
		t.Errorf("text/plain;charset=utf-8 = %q", byType["text/plain;charset=utf-8"])
	}
	if string(byType["text/html"]) != "<i>remote</i>" {
		t.Errorf("text/html = %q", byType["text/html"])
	}
	if !bytes.Equal(byType["image/png"], pngBuf.Bytes()) {
		t.Errorf("image/png len = %d, want %d", len(byType["image/png"]), pngBuf.Len())
	}
	if !bytes.Equal(byType["application/x-nsgo-remote-bin"], binPayload) {
		t.Errorf("binary = %x, want %x", byType["application/x-nsgo-remote-bin"], binPayload)
	}
	if _, ok := byType["application/x-nsgo-refused"]; ok {
		t.Error("refused target should have been skipped")
	}

	// 2. Ownership change while a remote target read is in flight aborts cleanly without hanging.
	held := make(chan struct{}, 1)
	hold := make(chan struct{})
	defer close(hold)
	ownClipboardTargets(t, []x11ClipboardTarget{
		{mime: "application/x-nsgo-hold", data: []byte("late"), hold: hold, held: held},
		{mime: "text/plain;charset=utf-8", data: []byte("stale")},
	})
	waitMIME("application/x-nsgo-hold")

	inflightCh := make(chan readRes, 1)
	cx.Post(func() {
		cx.ReadClipboardItems(func(items []core.ClipboardItem, err error) {
			inflightCh <- readRes{items, err}
		})
	})
	select {
	case <-held:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for in-flight SelectionRequest")
	}

	// Overwrite ownership while the remote read is blocked; snapshot must abort immediately.
	cx.Post(func() { cx.SetClipboard("after-ownership-change") })
	select {
	case r := <-inflightCh:
		if r.err == nil {
			t.Errorf("expected ownership-change error for interrupted read, got items=%#v", r.items)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight ReadClipboardItems hung after ownership change")
	}

	// Confirm the GTK loop and clipboard remain healthy after the aborted read.
	afterCh := make(chan readRes, 1)
	cx.Post(func() {
		cx.ReadClipboardItems(func(items []core.ClipboardItem, err error) {
			afterCh <- readRes{items, err}
		})
	})
	select {
	case r := <-afterCh:
		if r.err != nil || len(r.items) != 1 {
			t.Fatalf("post-abort ReadClipboardItems = %d items, %v", len(r.items), r.err)
		}
		found := false
		for _, rep := range r.items[0].Representations {
			if (rep.Type == "text/plain;charset=utf-8" || rep.Type == "text/plain") && string(rep.Data) == "after-ownership-change" {
				found = true
			}
		}
		if !found {
			t.Errorf("post-abort snapshot missing replacement text: %#v", r.items[0].Representations)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out reading clipboard after ownership change")
	}
}

// TestNativeSensitiveClipboard verifies x-kde-passwordManagerHint=secret on
// sensitive writes and that expiry clears only while the clipboard still holds
// the app's write.
func TestNativeSensitiveClipboard(t *testing.T) {
	scopes := make(chan *core.Scope, 1)
	app := func(c *core.Scope) core.Node {
		scopes <- c
		return core.View{Style: core.Style{Background: driver.RGB(0xffffff)}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-clipboard-sensitive", Width: 240, Height: 160})
	cx := <-scopes

	readItems := func() ([]core.ClipboardItem, error) {
		t.Helper()
		type res struct {
			items []core.ClipboardItem
			err   error
		}
		ch := make(chan res, 1)
		cx.Post(func() { cx.ReadClipboardItems(func(items []core.ClipboardItem, err error) { ch <- res{items, err} }) })
		select {
		case r := <-ch:
			return r.items, r.err
		case <-time.After(5 * time.Second):
			t.Fatal("timed out reading clipboard items")
			return nil, nil
		}
	}

	// Sensitive write carries x-kde-passwordManagerHint=secret and expires cleanly.
	cx.Post(func() {
		cx.SetClipboard("s3cret", core.ClipboardOptions{Sensitive: true, Expire: 120 * time.Millisecond})
	})
	waitFrameCondition(t, "sensitive clipboard write reaches GDK", func() (ok bool) {
		w.onLoop(t, func() {
			ok = gdkContentFormatsContainMimeType(gdkClipboardGetFormats(displayClipboard()), cstr("x-kde-passwordManagerHint")) != 0
		})
		return ok
	})
	items, err := readItems()
	if err != nil || len(items) != 1 {
		t.Fatalf("sensitive snapshot = %d items, %v", len(items), err)
	}
	byType := map[string]string{}
	for _, rep := range items[0].Representations {
		byType[rep.Type] = string(rep.Data)
	}
	if byType["x-kde-passwordManagerHint"] != "secret" {
		t.Errorf("x-kde-passwordManagerHint = %q, want %q", byType["x-kde-passwordManagerHint"], "secret")
	}
	if byType["text/plain;charset=utf-8"] != "s3cret" {
		t.Errorf("sensitive text = %q, want %q", byType["text/plain;charset=utf-8"], "s3cret")
	}

	// Wait for the expiry timer to clear the clipboard.
	waitFrameCondition(t, "expired secret cleared", func() (empty bool) {
		w.onLoop(t, func() {
			empty = len(clipboardFormats(displayClipboard())) == 0
		})
		return empty
	})

	// clearClipboard leaves a later copy intact.
	w.onLoop(t, func() {
		w.writeClipboardText("s3cret-2", "", true, false)
		w.setClipboard("the user's copy")
		w.clearClipboard("s3cret-2")
	})
	textCh := make(chan string, 1)
	cx.Post(func() { cx.ReadClipboard(func(s string) { textCh <- s }) })
	select {
	case got := <-textCh:
		if got != "the user's copy" {
			t.Errorf("expiry cleared a later copy: got %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out reading clipboard text")
	}

	// Non-sensitive write with HTML carries text/html and no password-manager hint.
	cx.Post(func() { cx.SetClipboard("plain", core.ClipboardOptions{HTML: "<b>plain</b>"}) })
	waitFrameCondition(t, "HTML write reaches GDK", func() (ok bool) {
		w.onLoop(t, func() {
			ok = gdkContentFormatsContainMimeType(gdkClipboardGetFormats(displayClipboard()), cstr("text/html")) != 0
		})
		return ok
	})
	items, err = readItems()
	if err != nil || len(items) != 1 {
		t.Fatalf("HTML snapshot = %d items, %v", len(items), err)
	}
	byType = map[string]string{}
	for _, rep := range items[0].Representations {
		byType[rep.Type] = string(rep.Data)
	}
	if byType["text/html"] != "<b>plain</b>" {
		t.Errorf("text/html = %q, want %q", byType["text/html"], "<b>plain</b>")
	}
	if _, ok := byType["x-kde-passwordManagerHint"]; ok {
		t.Error("non-sensitive write should not carry x-kde-passwordManagerHint")
	}
}
