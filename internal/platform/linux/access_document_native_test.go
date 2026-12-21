//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	documentTestLabel = "NSGo document field regression"
	documentTestText  = "Coffee with 😀 Alice\nSecond line"
	plainTestLabel    = "NSGo plain field regression"
	plainTestText     = "plain field text"
)

// TestCustomEditorDocumentReachesATSPI reads a custom editor's document through AT-SPI's Text interface, as Orca does: its whole text rather than the field's few characters, its caret and selection in characters, its lines and words, and a range's box where its text shows. A field with no document still reads its own text.
func TestCustomEditorDocumentReachesATSPI(t *testing.T) {
	if step := os.Getenv("NSGO_TEST_DOCUMENT_STEP"); step != "" {
		probeDocumentATSPI(t, step)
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
	var setSelection func(core.TextRange)
	var setText func(string)
	text := new(core.Ref)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		sel := core.NewSignal(cx, core.TextRange{Start: 0, End: 6})
		content := core.NewSignal(cx, documentTestText)
		setSelection = func(r core.TextRange) { cx.Post(func() { sel.Set(r) }) }
		setText = func(s string) { cx.Post(func() { content.Set(s) }) }
		cx.Effect(func() {
			r := sel.Get()
			cx.SetTitle(fmt.Sprintf("document|%d|%d|%d", r.Start, r.End, len(content.Get())))
		})
		// The 😀 is two UTF-16 units and one character: "Alice" is units 15 to 20 and characters 14 to 19.
		document := func() core.AccessibilityDocument {
			return core.AccessibilityDocument{Text: content.Get(), Selection: sel.Get(),
				Runs: []core.AccessibilityRun{{Start: 0, End: 20, Ref: text, From: 0, To: 20}}}
		}
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(120)}, Children: []core.Node{
			core.Text{Ref: text, Content: "Coffee with 😀 Alice", Style: core.Style{Position: core.Absolute, Left: core.Pt(10), Top: core.Pt(40)}},
			core.Input{Label: documentTestLabel, Value: func() string { return "Alice" }, AccessibilityDocument: document,
				Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(1), Height: core.Pt(16)}},
			core.Input{Label: plainTestLabel, Value: func() string { return plainTestText },
				Style: core.Style{Position: core.Absolute, Left: core.Pt(10), Top: core.Pt(80), Width: core.Pt(200), Height: core.Pt(24)}},
		}}
	}, Options{Title: "document", Width: 320, Height: 140})
	waitForTitle(t, w, fmt.Sprintf("document|0|6|%d", len(documentTestText)))
	ok := false
	minor := 0
	w.onLoop(t, func() { ok, minor = accessText.entryType != 0, int(gtkGetMinorVersion()) })
	if !ok {
		t.Skip("GTK has no GtkAccessibleText")
	}
	for _, step := range []struct {
		sel  core.TextRange
		want string
	}{{core.TextRange{Start: 0, End: 6}, "select"}, {core.TextRange{Start: 15, End: 15}, "caret"}} {
		setSelection(step.sel)
		waitForTitle(t, w, fmt.Sprintf("document|%d|%d|%d", step.sel.Start, step.sel.End, len(documentTestText)))
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_DOCUMENT_STEP="+step.want, fmt.Sprintf("NSGO_TEST_GTK_MINOR=%d", minor))
		runAccessibilityProcess(t, cmd)
	}
	// What the field tells AT-SPI as its document changes: its caret and selection, and a changed text as one removal, read from the old text, and one insertion.
	var told []string
	w.onLoop(t, func() {
		caret, selected, contents := accessText.updateCaret, accessText.updateSelected, accessText.updateContents
		t.Cleanup(func() {
			accessText.updateCaret, accessText.updateSelected, accessText.updateContents = caret, selected, contents
		})
		accessText.updateCaret = func(e uintptr) { told = append(told, "caret"); caret(e) }
		accessText.updateSelected = func(e uintptr) { told = append(told, "selection"); selected(e) }
		accessText.updateContents = func(e uintptr, change int32, start, end uint32) {
			d, _ := accessDocument(e)
			told = append(told, fmt.Sprintf("%d %d-%d %q", change, start, end, charsSlice(d.Text, int(start), int(end))))
			contents(e, change, start, end)
		}
	})
	setSelection(core.TextRange{Start: 0, End: 6})
	waitForTitle(t, w, fmt.Sprintf("document|0|6|%d", len(documentTestText)))
	edited := strings.Replace(documentTestText, "Alice", "Bob", 1)
	setText(edited)
	waitForTitle(t, w, fmt.Sprintf("document|0|6|%d", len(edited)))
	var got string
	w.onLoop(t, func() { got = strings.Join(told, ", ") })
	if want := `caret, selection, 1 14-19 "Alice", 0 14-17 "Bob", caret`; got != want {
		t.Errorf("the field told AT-SPI %s, want %s", got, want)
	}
}

// atspiTextRange is AtspiTextRange.
type atspiTextRange struct {
	start, end int32
	content    uintptr
}

func probeDocumentATSPI(t *testing.T, step string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lib, err := purego.Dlopen("libatspi.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("needs libatspi: ", err)
	}
	var (
		init       func() int32
		desktop    func(int32) uintptr
		name       func(uintptr, *uintptr) uintptr
		count      func(uintptr, *uintptr) int32
		child      func(uintptr, int32, *uintptr) uintptr
		clear      func(uintptr)
		retain     func(uintptr) uintptr
		textIface  func(uintptr) uintptr
		charCount  func(uintptr, *uintptr) int32
		getText    func(uintptr, int32, int32, *uintptr) uintptr
		caret      func(uintptr, *uintptr) int32
		nSelection func(uintptr, *uintptr) int32
		selection  func(uintptr, int32, *uintptr) *[2]int32
		stringAt   func(uintptr, int32, int32, *uintptr) *atspiTextRange
		extents    func(uintptr, int32, int32, int32, *uintptr) *[4]int32
	)
	purego.RegisterLibFunc(&init, lib, "atspi_init")
	purego.RegisterLibFunc(&desktop, lib, "atspi_get_desktop")
	purego.RegisterLibFunc(&name, lib, "atspi_accessible_get_name")
	purego.RegisterLibFunc(&count, lib, "atspi_accessible_get_child_count")
	purego.RegisterLibFunc(&child, lib, "atspi_accessible_get_child_at_index")
	purego.RegisterLibFunc(&clear, lib, "atspi_accessible_clear_cache")
	purego.RegisterLibFunc(&retain, gobjectLib, "g_object_ref")
	purego.RegisterLibFunc(&textIface, lib, "atspi_accessible_get_text_iface")
	purego.RegisterLibFunc(&charCount, lib, "atspi_text_get_character_count")
	purego.RegisterLibFunc(&getText, lib, "atspi_text_get_text")
	purego.RegisterLibFunc(&caret, lib, "atspi_text_get_caret_offset")
	purego.RegisterLibFunc(&nSelection, lib, "atspi_text_get_n_selections")
	purego.RegisterLibFunc(&selection, lib, "atspi_text_get_selection")
	purego.RegisterLibFunc(&stringAt, lib, "atspi_text_get_string_at_offset")
	purego.RegisterLibFunc(&extents, lib, "atspi_text_get_range_extents")
	if init() != 0 {
		t.Fatal("AT-SPI could not connect to the private bus")
	}
	// A field is the text under its labelled view.
	var find func(uintptr, int, string, bool) uintptr
	find = func(node uintptr, depth int, label string, under bool) uintptr {
		if node == 0 || depth > 14 {
			return 0
		}
		clear(node)
		s := name(node, nil)
		under = under || goString(s) == label
		gFree(s)
		if under {
			if it := textIface(node); it != 0 {
				gObjectUnref(it)
				retain(node)
				return node
			}
		}
		for i, n := int32(0), count(node, nil); i < n; i++ {
			c := child(node, i, nil)
			found := find(c, depth+1, label, under)
			if c != 0 {
				gObjectUnref(c)
			}
			if found != 0 {
				return found
			}
		}
		return 0
	}
	str := func(p uintptr) string {
		s := goString(p)
		gFree(p)
		return s
	}
	var node uintptr
	for deadline := time.Now().Add(10 * time.Second); node == 0; time.Sleep(20 * time.Millisecond) {
		root := desktop(0)
		node = find(root, 0, documentTestLabel, false)
		if node != 0 && charCount(node, nil) < 10 {
			gObjectUnref(node)
			node = 0
		}
		if root != 0 {
			gObjectUnref(root)
		}
		if time.Now().After(deadline) {
			var dump func(uintptr, int) string
			dump = func(n uintptr, depth int) string {
				if n == 0 || depth > 14 {
					return ""
				}
				s := name(n, nil)
				out := fmt.Sprintf("%*s%q", depth*2, "", goString(s))
				gFree(s)
				if it := textIface(n); it != 0 {
					gObjectUnref(it)
					out += fmt.Sprintf(" text %d %q", charCount(n, nil), str(getText(n, 0, -1, nil)))
				}
				out += "\n"
				for i, c := int32(0), count(n, nil); i < c; i++ {
					ch := child(n, i, nil)
					out += dump(ch, depth+1)
					if ch != 0 {
						gObjectUnref(ch)
					}
				}
				return out
			}
			root := desktop(0)
			t.Fatalf("no text under the document's field on the AT-SPI bus showed the document:\n%s", dump(root, 0))
		}
	}
	defer gObjectUnref(node)
	root := desktop(0)
	if plain := find(root, 0, plainTestLabel, false); plain == 0 {
		t.Error("the field with no document has no text on the AT-SPI bus")
	} else {
		if got := str(getText(plain, 0, -1, nil)); got != plainTestText {
			t.Errorf("the field with no document reads %q, want %q", got, plainTestText)
		}
		if got := charCount(plain, nil); got != int32(len(plainTestText)) {
			t.Errorf("the field with no document has %d characters, want %d", got, len(plainTestText))
		}
		gObjectUnref(plain)
	}
	gObjectUnref(root)
	if got := str(getText(node, 0, -1, nil)); got != documentTestText {
		t.Errorf("AT-SPI text %q, want the document %q", got, documentTestText)
	}
	if got, want := charCount(node, nil), int32(31); got != want {
		t.Errorf("AT-SPI has %d characters, want %d", got, want)
	}
	if r := stringAt(node, 22, 3, nil); r == nil {
		t.Error("no line at character 22")
	} else if got := str(r.content); got != "Second line" || r.start != 20 || r.end != 31 {
		t.Errorf("line at 22 = %q %d-%d, want \"Second line\" 20-31", got, r.start, r.end)
	}
	if r := stringAt(node, 1, 1, nil); r == nil {
		t.Error("no word at character 1")
	} else if got := str(r.content); got != "Coffee " {
		t.Errorf("word at 1 = %q, want \"Coffee \"", got)
	}
	switch step {
	case "select":
		if got := nSelection(node, nil); got != 1 {
			t.Fatalf("AT-SPI has %d selections, want 1", got)
		}
		r := selection(node, 0, nil)
		if r == nil || r[0] != 0 || r[1] != 6 {
			t.Errorf("AT-SPI selection %v, want 0-6", r)
		}
		if r != nil {
			gFree(uintptr(unsafe.Pointer(r)))
		}
		if got := caret(node, nil); got != 6 {
			t.Errorf("AT-SPI caret %d, want 6", got)
		}
	case "caret":
		if got := nSelection(node, nil); got != 0 {
			t.Errorf("AT-SPI has %d selections, want none", got)
		}
		if got := caret(node, nil); got != 14 {
			t.Errorf("AT-SPI caret %d, want 14, before \"Alice\" past the emoji", got)
		}
	}
	if minor, _ := strconv.Atoi(os.Getenv("NSGO_TEST_GTK_MINOR")); minor < 16 {
		return // GtkAccessibleText measures ranges since GTK 4.16.
	}
	// "Coffee" shows in the text 10 points in; the 1-point field is at 0.
	word, all := extents(node, 0, 6, 1, nil), extents(node, 0, 19, 1, nil)
	if word == nil || all == nil {
		t.Fatal("AT-SPI gave no range extents")
	}
	if word[0] < 8 || word[2] < 20 || all[2] <= word[2] || word[1] < 35 {
		t.Errorf("range extents: \"Coffee\" %v, the first line %v (window x, y, width, height); want them on the text at 10, 40", *word, *all)
	}
	gFree(uintptr(unsafe.Pointer(word)))
	gFree(uintptr(unsafe.Pointer(all)))
}
