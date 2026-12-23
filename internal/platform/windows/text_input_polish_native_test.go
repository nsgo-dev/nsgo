//go:build windows

package windows

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func readCharFormatAt(re *richEditHost, flags uintptr) (face string, charSet byte, lcid uint32) {
	var cf charFormat2W
	cf.cbSize = uint32(unsafe.Sizeof(cf))
	re.sendMessage(emGetCharFormat, flags, uintptr(unsafe.Pointer(&cf)))
	n := len(cf.faceName)
	for i, u := range cf.faceName {
		if u == 0 {
			n = i
			break
		}
	}
	return string(utf16.Decode(cf.faceName[:n])), cf.charSet, cf.lcid
}

func readCharFormatPos(re *richEditHost, pos int) (face string, charSet byte, lcid uint32) {
	s, e := re.getSel()
	re.setSel(pos, pos+1)
	face, charSet, lcid = readCharFormatAt(re, scfSelection)
	re.setSel(s, e)
	return face, charSet, lcid
}

func TestShortcutYieldsWhileComposingAndEscapeCancels(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !richEditAvailable() {
		t.Skip("msftedit.dll windowless RichEdit unavailable on this architecture")
	}

	const title = "nsgo-ime-shortcut-yield"
	escaped := make(chan struct{}, 4)
	hwnd := startApp(t, title, func(cx *core.Scope) core.Node {
		val := core.NewSignal(cx, "")
		cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, func() {
			select {
			case escaped <- struct{}{}:
			default:
			}
		})
		return core.View{
			Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(120), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.Input{
					TestID: "field", Value: val.Get, OnChange: val.Set, AutoFocus: true,
					Style: core.Style{Width: driver.Pt(260), Height: driver.Pt(32), FontSize: 14},
				},
			},
		}
	}, 300, 120)

	// Wait for the input to take focus and keymap to mount.
	deadline := time.Now().Add(5 * time.Second)
	ready := false
	for time.Now().Before(deadline) && !ready {
		onMain(t, hwnd, func(w *window) {
			if w.focusedField() != nil && len(w.keys) > 0 {
				ready = true
			}
		})
		if !ready {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if !ready {
		t.Fatal("input focus or keymap did not mount in time")
	}

	onMain(t, hwnd, func(w *window) {
		in := w.focusedField()
		if in == nil || in.re == nil {
			t.Fatal("focused RichEdit field missing")
		}

		// 1. Active TSF composition (even before wmTSFComposition runs): shortcut yields.
		in.re.tsfCurrent = &tsfComposition{text: "ni", cursor: 2}
		if !in.isComposing() {
			t.Fatal("expected in.isComposing() true while tsfCurrent is active")
		}
		if w.shortcut(vkEscape, 0) {
			t.Fatal("shortcut(Escape) must yield while TSF composition is active")
		}

		// 2. Escape handled by fieldKey cancels composition while keeping focus.
		if !w.fieldKey(vkEscape) {
			t.Fatal("fieldKey(Escape) must consume Escape to cancel active composition")
		}
		if in.isComposing() {
			t.Fatal("composition remained active after Escape")
		}
		if w.focusedField() != in {
			t.Fatal("Escape cancelling composition must keep focus on the input")
		}

		// 3. Active IMM32 composition: shortcut yields, turning Masked cancels composition.
		in.re.composing = true
		in.model.composition = &imeText{text: "zhong", cursor: 5}
		if w.shortcut(vkEscape, 0) {
			t.Fatal("shortcut(Escape) must yield while IMM32 composition is active")
		}
		cfg := in.config
		cfg.Masked = true
		in.configure(&cfg)
		if in.isComposing() || in.model.composition != nil {
			t.Fatal("turning composing field Masked must cancel composition")
		}
		cfg.Masked = false
		in.configure(&cfg)

		// 4. Once composition ends, Escape fires the app shortcut normally.
		if !w.shortcut(vkEscape, 0) {
			t.Fatal("shortcut(Escape) must fire after composition ends")
		}

		// 5. Removing a focused composing field clears focus and composition cleanly.
		in.re.composing = true
		in.model.composition = &imeText{text: "drop", cursor: 4}
		in.v.deleted = true
		if got := w.focusedField(); got != nil {
			t.Fatalf("focusedField() on deleted view = %v, want nil", got)
		}
		if w.focus != nil || in.focused || in.model.composition != nil {
			t.Fatalf("deleted focused field retained stale focus/composition state")
		}
	})

	select {
	case <-escaped:
	case <-time.After(3 * time.Second):
		t.Fatal("Escape shortcut event was not delivered after composition ended")
	}
}

func TestTypedChineseBindsFontInRichEdit(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !richEditAvailable() {
		t.Skip("msftedit.dll windowless RichEdit unavailable on this architecture")
	}

	const title = "nsgo-richedit-chinese-bind"
	hwnd := startApp(t, title, func(cx *core.Scope) core.Node {
		val := core.NewSignal(cx, "")
		return core.View{
			Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(100), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.Input{
					TestID: "field", Value: val.Get, OnChange: val.Set, AutoFocus: true,
					Style: core.Style{Width: driver.Pt(260), Height: driver.Pt(32), FontSize: 14},
				},
			},
		}
	}, 300, 100)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var ok bool
		onMain(t, hwnd, func(w *window) { ok = w.focusedField() != nil && w.focusedField().re != nil })
		if ok {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	onMain(t, hwnd, func(w *window) {
		in := w.focusedField()
		if in == nil || in.re == nil {
			t.Fatal("focused RichEdit field missing")
		}
		for _, u := range utf16.Encode([]rune("a诊断")) {
			w.fieldChar(u)
		}
		in.re.setSel(3, 3)
		in.re.replaceSel("信", true)

		if got := in.re.getText(); got != "a诊断信" {
			t.Fatalf("RichEdit text = %q, want %q", got, "a诊断信")
		}
		latinFace, latinCS, _ := readCharFormatPos(in.re, 0)
		typedFace, typedCS, _ := readCharFormatPos(in.re, 1)
		pastedFace, pastedCS, _ := readCharFormatPos(in.re, 3)
		t.Logf("latin=(%q, cs=%d) typed=(%q, cs=%d) pasted=(%q, cs=%d)", latinFace, latinCS, typedFace, typedCS, pastedFace, pastedCS)
		if typedFace != pastedFace || typedCS != pastedCS {
			t.Errorf("typed Chinese format (%q, cs=%d) != pasted Chinese format (%q, cs=%d)", typedFace, typedCS, pastedFace, pastedCS)
		}
		if typedFace == latinFace && typedCS == latinCS {
			t.Errorf("typed Chinese stayed in the ANSI Latin run (%q, cs=%d)", latinFace, latinCS)
		}
	})
}

func TestTypedLatinKeepsCJKUIFaceUnderCJKLocale(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !richEditAvailable() {
		t.Skip("msftedit.dll windowless RichEdit unavailable on this architecture")
	}

	const title = "nsgo-richedit-cjk-locale-face"
	hwnd := startApp(t, title, func(cx *core.Scope) core.Node {
		val := core.NewSignal(cx, "")
		return core.View{
			Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(100), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.Input{
					TestID: "field", Value: val.Get, OnChange: val.Set, AutoFocus: true,
					Style: core.Style{
						Width: driver.Pt(280), Height: driver.Pt(32),
						FontFamily: "Microsoft YaHei UI",
						FontSize:   14,
						Language:   "zh-CN",
					},
				},
			},
		}
	}, 320, 100)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var ok bool
		onMain(t, hwnd, func(w *window) { ok = w.focusedField() != nil && w.focusedField().re != nil })
		if ok {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	onMain(t, hwnd, func(w *window) {
		in := w.focusedField()
		if in == nil || in.re == nil {
			t.Fatal("focused RichEdit field missing")
		}
		re := in.re

		defFace, defCS, defLCID := readCharFormatAt(re, scfDefault)
		if defFace != "Microsoft YaHei UI" {
			t.Skipf("Microsoft YaHei UI unavailable (got %q)", defFace)
		}
		if defCS != ansiCharSet {
			t.Fatalf("SCF_DEFAULT charset = %d, want ANSI_CHARSET (%d)", defCS, ansiCharSet)
		}
		if defLCID != 0x0804 {
			t.Fatalf("SCF_DEFAULT lcid = %#x, want 0x0804 (zh-CN)", defLCID)
		}

		typeStr := func(s string) {
			for _, u := range utf16.Encode([]rune(s)) {
				w.fieldChar(u)
			}
		}

		// 1. Consecutive ASCII keystrokes into an empty field.
		typeStr("ab")
		if got := re.getText(); got != "ab" {
			t.Fatalf("text = %q, want ab", got)
		}
		for i := range 2 {
			face, _, lcid := readCharFormatPos(re, i)
			if face != "Microsoft YaHei UI" {
				t.Errorf("char %d switched face to %q, want Microsoft YaHei UI", i, face)
			}
			if lcid != 0x0804 {
				t.Errorf("char %d lcid = %#x, want 0x0804", i, lcid)
			}
		}

		// 2. Programmatic value followed by typing at the end.
		in.setText("Deep Dive")
		re.setSel(9, 9)
		typeStr("!")
		if got := re.getText(); got != "Deep Dive!" {
			t.Fatalf("text = %q, want Deep Dive!", got)
		}
		for i := range len("Deep Dive!") {
			face, _, lcid := readCharFormatPos(re, i)
			if face != "Microsoft YaHei UI" {
				t.Errorf("post-value char %d switched face to %q", i, face)
			}
			if lcid != 0x0804 {
				t.Errorf("post-value char %d lcid = %#x, want 0x0804", i, lcid)
			}
		}

		// 3. Clearing back to empty and retyping ASCII.
		in.setText("")
		typeStr("Gateway")
		if got := re.getText(); got != "Gateway" {
			t.Fatalf("text = %q, want Gateway", got)
		}
		for i := range len("Gateway") {
			face, _, lcid := readCharFormatPos(re, i)
			if face != "Microsoft YaHei UI" {
				t.Errorf("after-clear char %d switched face to %q", i, face)
			}
			if lcid != 0x0804 {
				t.Errorf("after-clear char %d lcid = %#x, want 0x0804", i, lcid)
			}
		}

		// 4. Switching locale to "ja" (0x0411) updates existing runs and keeps face for subsequent ASCII and CJK.
		cfg := in.config
		cfg.Style.Font.Language = "ja"
		in.configure(&cfg)
		_, defCSJa, defLCIDJa := readCharFormatAt(re, scfDefault)
		if defCSJa != ansiCharSet || defLCIDJa != 0x0411 {
			t.Fatalf("ja SCF_DEFAULT = (cs=%d, lcid=%#x), want (ANSI_CHARSET, 0x0411)", defCSJa, defLCIDJa)
		}
		re.setSel(len("Gateway"), len("Gateway"))
		typeStr("x你好abc")
		if got := re.getText(); got != "Gatewayx你好abc" {
			t.Fatalf("text = %q, want Gatewayx你好abc", got)
		}
		// ASCII chars 0..7 and 10..12 must stay in Microsoft YaHei UI; all chars get 0x0411.
		for _, i := range []int{0, 7, 10, 11, 12} {
			face, _, lcid := readCharFormatPos(re, i)
			if face != "Microsoft YaHei UI" {
				t.Errorf("ja ASCII char %d switched face to %q", i, face)
			}
			if lcid != 0x0411 {
				t.Errorf("ja ASCII char %d lcid = %#x, want 0x0411", i, lcid)
			}
		}
		for _, i := range []int{8, 9} {
			_, _, lcid := readCharFormatPos(re, i)
			if lcid != 0x0411 {
				t.Errorf("ja CJK char %d lcid = %#x, want 0x0411", i, lcid)
			}
		}
	})
}

func TestRichEditCOMOutlivesEditorThread(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("64-bit RichEdit only")
	}
	const aloneEnv = "NSGO_COM_LIFETIME_ALONE"
	if os.Getenv(aloneEnv) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRichEditCOMOutlivesEditorThread$", "-test.v")
		cmd.Env = append(os.Environ(), aloneEnv+"=1")
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "--- PASS: TestRichEditCOMOutlivesEditorThread") {
			t.Fatalf("isolated subprocess failed: err=%v\n%s", err, out)
		}
		return
	}

	// Run on a dedicated OS thread that exits without calling UnlockOSThread
	// (so Go terminates that OS thread after it returns).
	loaded := make(chan bool, 1)
	go func() {
		const coinitApartmentThreaded = 2
		runtime.LockOSThread()
		// Initialize and uninitialize STA on this short-lived thread, while
		// loading msftedit.dll via richEditAvailable().
		hr, _, _ := coInitializeEx.Call(0, coinitApartmentThreaded)
		ok := richEditAvailable()
		if !failed(hr) {
			coUninitialize.Call()
		}
		loaded <- ok
	}()
	if !<-loaded {
		t.Skip("msftedit.dll unavailable")
	}

	// Probe on a fresh OS thread that never called CoInitializeEx: COM's
	// implicit MTA must still be active thanks to CoIncrementMTAUsage.
	const (
		aptTypeMTA          int32 = 1
		aptQualifierImplMTA int32 = 1
	)
	type probeResult struct {
		hr        uintptr
		apartment int32
		qualifier int32
	}
	probed := make(chan probeResult, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		var apt, qual int32
		hr, _, _ := coGetApartmentType.Call(uintptr(unsafe.Pointer(&apt)), uintptr(unsafe.Pointer(&qual)))
		probed <- probeResult{hr: hr, apartment: apt, qualifier: qual}
	}()
	res := <-probed
	if failed(res.hr) || res.apartment != aptTypeMTA || res.qualifier != aptQualifierImplMTA {
		t.Fatalf("CoGetApartmentType on fresh thread = (hr=%#x, apt=%d, qual=%d), want (S_OK, APTTYPE_MTA=%d, APTTYPEQUALIFIER_IMPLICIT_MTA=%d)",
			uint32(res.hr), res.apartment, res.qualifier, aptTypeMTA, aptQualifierImplMTA)
	}
}
