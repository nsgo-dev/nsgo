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
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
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
	w.onLoop(t, func() { ok, minor = accessText.entryType != 0, int(ffi.GtkGetMinorVersion()) })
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
	bindSym(&ffi.Sym.AtspiInit, lib, "atspi_init")
	bindSym(&ffi.Sym.AtspiGetDesktop, lib, "atspi_get_desktop")
	bindSym(&ffi.Sym.AtspiAccessibleGetName, lib, "atspi_accessible_get_name")
	bindSym(&ffi.Sym.AtspiAccessibleGetChildCount, lib, "atspi_accessible_get_child_count")
	bindSym(&ffi.Sym.AtspiAccessibleGetChildAtIndex, lib, "atspi_accessible_get_child_at_index")
	bindSym(&ffi.Sym.AtspiAccessibleClearCache, lib, "atspi_accessible_clear_cache")
	bindSym(&ffi.Sym.GObjectRef, gobjectLib, "g_object_ref")
	bindSym(&ffi.Sym.AtspiAccessibleGetTextIface, lib, "atspi_accessible_get_text_iface")
	bindSym(&ffi.Sym.AtspiTextGetCharacterCount, lib, "atspi_text_get_character_count")
	bindSym(&ffi.Sym.AtspiTextGetText, lib, "atspi_text_get_text")
	bindSym(&ffi.Sym.AtspiTextGetCaretOffset, lib, "atspi_text_get_caret_offset")
	bindSym(&ffi.Sym.AtspiTextGetNSelections, lib, "atspi_text_get_n_selections")
	bindSym(&ffi.Sym.AtspiTextGetSelection, lib, "atspi_text_get_selection")
	bindSym(&ffi.Sym.AtspiTextGetStringAtOffset, lib, "atspi_text_get_string_at_offset")
	bindSym(&ffi.Sym.AtspiTextGetRangeExtents, lib, "atspi_text_get_range_extents")
	if ffi.AtspiInit() != 0 {
		t.Fatal("AT-SPI could not connect to the private bus")
	}
	// A field is the text under its labelled view.
	var find func(uintptr, int, string, bool) uintptr
	find = func(node uintptr, depth int, label string, under bool) uintptr {
		if node == 0 || depth > 14 {
			return 0
		}
		ffi.AtspiAccessibleClearCache(node)
		s := ffi.AtspiAccessibleGetName(node, nil)
		under = under || goString(s) == label
		gFree(s)
		if under {
			if it := ffi.AtspiAccessibleGetTextIface(node); it != 0 {
				gObjectUnref(it)
				ffi.GObjectRef(node)
				return node
			}
		}
		for i, n := int32(0), ffi.AtspiAccessibleGetChildCount(node, nil); i < n; i++ {
			c := ffi.AtspiAccessibleGetChildAtIndex(node, i, nil)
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
		root := ffi.AtspiGetDesktop(0)
		node = find(root, 0, documentTestLabel, false)
		if node != 0 && ffi.AtspiTextGetCharacterCount(node, nil) < 10 {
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
				s := ffi.AtspiAccessibleGetName(n, nil)
				out := fmt.Sprintf("%*s%q", depth*2, "", goString(s))
				gFree(s)
				if it := ffi.AtspiAccessibleGetTextIface(n); it != 0 {
					gObjectUnref(it)
					out += fmt.Sprintf(" text %d %q", ffi.AtspiTextGetCharacterCount(n, nil), str(ffi.AtspiTextGetText(n, 0, -1, nil)))
				}
				out += "\n"
				for i, c := int32(0), ffi.AtspiAccessibleGetChildCount(n, nil); i < c; i++ {
					ch := ffi.AtspiAccessibleGetChildAtIndex(n, i, nil)
					out += dump(ch, depth+1)
					if ch != 0 {
						gObjectUnref(ch)
					}
				}
				return out
			}
			root := ffi.AtspiGetDesktop(0)
			t.Fatalf("no text under the document's field on the AT-SPI bus showed the document:\n%s", dump(root, 0))
		}
	}
	defer gObjectUnref(node)
	root := ffi.AtspiGetDesktop(0)
	if plain := find(root, 0, plainTestLabel, false); plain == 0 {
		t.Error("the field with no document has no text on the AT-SPI bus")
	} else {
		if got := str(ffi.AtspiTextGetText(plain, 0, -1, nil)); got != plainTestText {
			t.Errorf("the field with no document reads %q, want %q", got, plainTestText)
		}
		if got := ffi.AtspiTextGetCharacterCount(plain, nil); got != int32(len(plainTestText)) {
			t.Errorf("the field with no document has %d characters, want %d", got, len(plainTestText))
		}
		gObjectUnref(plain)
	}
	gObjectUnref(root)
	if got := str(ffi.AtspiTextGetText(node, 0, -1, nil)); got != documentTestText {
		t.Errorf("AT-SPI text %q, want the document %q", got, documentTestText)
	}
	if got, want := ffi.AtspiTextGetCharacterCount(node, nil), int32(31); got != want {
		t.Errorf("AT-SPI has %d characters, want %d", got, want)
	}
	if r := atspiTextGetStringAtOffset(node, 22, 3, nil); r == nil {
		t.Error("no line at character 22")
	} else if got := str(r.content); got != "Second line" || r.start != 20 || r.end != 31 {
		t.Errorf("line at 22 = %q %d-%d, want \"Second line\" 20-31", got, r.start, r.end)
	}
	if r := atspiTextGetStringAtOffset(node, 1, 1, nil); r == nil {
		t.Error("no word at character 1")
	} else if got := str(r.content); got != "Coffee " {
		t.Errorf("word at 1 = %q, want \"Coffee \"", got)
	}
	switch step {
	case "select":
		if got := ffi.AtspiTextGetNSelections(node, nil); got != 1 {
			t.Fatalf("AT-SPI has %d selections, want 1", got)
		}
		r := ffi.AtspiTextGetSelection(node, 0, nil)
		if r == nil || r[0] != 0 || r[1] != 6 {
			t.Errorf("AT-SPI selection %v, want 0-6", r)
		}
		if r != nil {
			gFree(uintptr(unsafe.Pointer(r)))
		}
		if got := ffi.AtspiTextGetCaretOffset(node, nil); got != 6 {
			t.Errorf("AT-SPI caret %d, want 6", got)
		}
	case "caret":
		if got := ffi.AtspiTextGetNSelections(node, nil); got != 0 {
			t.Errorf("AT-SPI has %d selections, want none", got)
		}
		if got := ffi.AtspiTextGetCaretOffset(node, nil); got != 14 {
			t.Errorf("AT-SPI caret %d, want 14, before \"Alice\" past the emoji", got)
		}
	}
	if minor, _ := strconv.Atoi(os.Getenv("NSGO_TEST_GTK_MINOR")); minor < 16 {
		return // GtkAccessibleText measures ranges since GTK 4.16.
	}
	// "Coffee" shows in the text 10 points in; the 1-point field is at 0.
	word, all := ffi.AtspiTextGetRangeExtents(node, 0, 6, 1, nil), ffi.AtspiTextGetRangeExtents(node, 0, 19, 1, nil)
	if word == nil || all == nil {
		t.Fatal("AT-SPI gave no range extents")
	}
	if word[0] < 8 || word[2] < 20 || all[2] <= word[2] || word[1] < 35 {
		t.Errorf("range extents: \"Coffee\" %v, the first line %v (window x, y, width, height); want them on the text at 10, 40", *word, *all)
	}
	gFree(uintptr(unsafe.Pointer(word)))
	gFree(uintptr(unsafe.Pointer(all)))
}

func atspiTextGetStringAtOffset(a0 uintptr, a1 int32, a2 int32, a3 *uintptr) *atspiTextRange {
	return (*atspiTextRange)(ffi.AtspiTextGetStringAtOffset(a0, a1, a2, a3))
}
