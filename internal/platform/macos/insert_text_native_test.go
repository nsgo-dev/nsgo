//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestInputInsertTextAndNativeUndo runs a live AppKit window with controlled
// and uncontrolled single-line NSTextFields and a controlled multiline
// NSTextView, verifying Ref.InsertText on intercepted pastes, collapsed caret
// emoji insertion, single-line/MaxLength/Readonly rules, and single-step
// native undo through the Edit menu.
func TestInputInsertTextAndNativeUndo(t *testing.T) {
	if os.Getenv("NSGO_TEST_INSERT_TEXT_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_INSERT_TEXT_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	const title = "nsgo-insert-text"
	var (
		mu           sync.Mutex
		acceptPaste  = true
		changes      = map[string][]string{}
		pastes       = map[string][]string{}
		selections   = map[string][]core.TextRange{}
		caretMoves   = map[string]int{}
		keyPresses   = map[string][]string{}
		compositions = map[string][]core.Composition{}
		ctrlRef      core.Ref
		unctrlRef    core.Ref
		multiRef     core.Ref
		maxRef       core.Ref
		roRef        core.Ref
		rootScope    *core.Scope
	)
	recordChange := func(id, s string) {
		mu.Lock()
		changes[id] = append(changes[id], s)
		mu.Unlock()
	}
	recordPaste := func(id, s string) bool {
		mu.Lock()
		defer mu.Unlock()
		pastes[id] = append(pastes[id], s)
		return acceptPaste
	}
	recordSel := func(id string, r core.TextRange) {
		mu.Lock()
		selections[id] = append(selections[id], r)
		mu.Unlock()
	}
	recordCaret := func(id string) {
		mu.Lock()
		caretMoves[id]++
		mu.Unlock()
	}
	recordKey := func(id, k string) {
		mu.Lock()
		keyPresses[id] = append(keyPresses[id], k)
		mu.Unlock()
	}
	recordComp := func(id string, c core.Composition) {
		mu.Lock()
		compositions[id] = append(compositions[id], c)
		mu.Unlock()
	}
	clearRecords := func(id string) {
		mu.Lock()
		changes[id] = nil
		pastes[id] = nil
		selections[id] = nil
		caretMoves[id] = 0
		keyPresses[id] = nil
		compositions[id] = nil
		mu.Unlock()
	}

	done := make(chan error, 1)
	go func() {
		var live *surface
		main := func(fn func()) {
			barrier := make(chan struct{})
			apple.OnMain(func() {
				defer close(barrier)
				fn()
			})
			<-barrier
		}
		waitTitle := func(want string) error {
			deadline := time.Now().Add(5 * time.Second)
			last := ""
			for time.Now().Before(deadline) {
				main(func() {
					for s := range surfaces {
						if s.window != 0 && strings.HasPrefix(apple.GoString(s.window.Send(sel("title"))), title) {
							live = s
						}
					}
					if live != nil {
						last = apple.GoString(live.window.Send(sel("title")))
					}
				})
				if last == want {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("window did not reach %q: shows %q", want, last)
		}
		postEngine := func(fn func()) {
			barrier := make(chan struct{})
			rootScope.Post(func() {
				fn()
				close(barrier)
			})
			<-barrier
		}
		waitCond := func(desc string, fn func() bool) error {
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				if fn() {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("timed out waiting for %s", desc)
		}
		findInput := func(testID string) *input {
			var found *input
			main(func() {
				if live == nil {
					return
				}
				for _, v := range live.views {
					if v != nil && v.input != nil && v.viewProps().TestID == testID {
						found = v.input
						return
					}
				}
			})
			return found
		}
		readNative := func(testID string) (text string, selRange driver.TextRange, hasSel bool) {
			in := findInput(testID)
			main(func() {
				if in == nil {
					return
				}
				text = in.text()
				selRange, hasSel = in.selection()
			})
			return text, selRange, hasSel
		}
		setPasteboard := func(s string) {
			main(func() {
				pb := generalPasteboard()
				pb.Send(sel("clearContents"))
				pb.Send(sel("setString:forType:"), apple.NSString(s), apple.NSString(pasteboardText))
			})
		}
		choose := func(role driver.MenuRole) (err error) {
			main(func() {
				edit := nsApp().Send(sel("mainMenu")).Send(selItemAtIndex, 0).Send(sel("submenu"))
				for i := range objc.Send[int](edit, sel("numberOfItems")) {
					if it := edit.Send(selItemAtIndex, i); live.roleFallback[uint32(objc.Send[int](it, sel("tag")))] == role {
						edit.Send(sel("performActionForItemAtIndex:"), i)
						return
					}
				}
				err = fmt.Errorf("Edit menu has no %s item", role.Label())
			})
			return err
		}
		quit := func() {
			main(func() {
				if live == nil {
					finish()
					return
				}
				for _, b := range live.keys {
					if b.Key == "mod+q" {
						live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: b.ID})
						return
					}
				}
			})
		}

		check := func() error {
			if err := waitTitle(title + "|ready"); err != nil {
				return err
			}

			// 1. Controlled single-line NSTextField: replace selected "world" via
			// intercepted paste, verify caret/events, then single-step native undo.
			postEngine(func() {
				ctrlRef.Focus()
				ctrlRef.SetSelection(6, 11)
			})
			if err := waitTitle(title + "|ctrl"); err != nil {
				return err
			}
			if err := waitCond("ctrl initial selection", func() bool {
				_, r, ok := readNative("ctrl")
				return ok && r == (driver.TextRange{Start: 6, End: 11})
			}); err != nil {
				return err
			}
			clearRecords("ctrl")
			setPasteboard("  Ada  ")
			if err := choose(driver.MenuPaste); err != nil {
				return err
			}
			if err := waitCond("ctrl replaced text", func() bool {
				txt, r, ok := readNative("ctrl")
				return txt == "Hello Ada" && ok && r == (driver.TextRange{Start: 9, End: 9})
			}); err != nil {
				txt, r, _ := readNative("ctrl")
				return fmt.Errorf("%w (text=%q sel=%+v)", err, txt, r)
			}
			// Give any stray event a chance to arrive.
			time.Sleep(50 * time.Millisecond)
			mu.Lock()
			gotCtrlChanges := slices.Clone(changes["ctrl"])
			gotCtrlPastes := slices.Clone(pastes["ctrl"])
			gotCtrlSels := slices.Clone(selections["ctrl"])
			gotCtrlCarets := caretMoves["ctrl"]
			gotCtrlKeys := slices.Clone(keyPresses["ctrl"])
			gotCtrlComps := slices.Clone(compositions["ctrl"])
			mu.Unlock()
			if !slices.Equal(gotCtrlChanges, []string{"Hello Ada"}) {
				return fmt.Errorf("ctrl changes = %q, want [Hello Ada]", gotCtrlChanges)
			}
			if !slices.Equal(gotCtrlPastes, []string{"  Ada  "}) {
				return fmt.Errorf("ctrl pastes = %q, want [  Ada  ]", gotCtrlPastes)
			}
			if !slices.Equal(gotCtrlSels, []core.TextRange{{Start: 9, End: 9}}) {
				return fmt.Errorf("ctrl selections = %+v, want [{9 9}]", gotCtrlSels)
			}
			if gotCtrlCarets != 1 {
				return fmt.Errorf("ctrl caret moves = %d, want 1", gotCtrlCarets)
			}
			if len(gotCtrlKeys) != 0 {
				return fmt.Errorf("ctrl key presses = %q, want empty", gotCtrlKeys)
			}
			if len(gotCtrlComps) != 0 {
				return fmt.Errorf("ctrl compositions = %+v, want empty", gotCtrlComps)
			}
			// One native undo restores "Hello world".
			if err := choose(driver.MenuUndo); err != nil {
				return err
			}
			if err := waitCond("ctrl native undo", func() bool {
				txt, _, _ := readNative("ctrl")
				return txt == "Hello world"
			}); err != nil {
				txt, _, _ := readNative("ctrl")
				return fmt.Errorf("%w (text=%q)", err, txt)
			}

			// 2. Uncontrolled single-line NSTextField: declined paste, accepted paste,
			// native undo, collapsed caret emoji insert + undo, single-line normalization.
			postEngine(func() {
				unctrlRef.Focus()
				unctrlRef.SetSelection(6, 11)
			})
			if err := waitTitle(title + "|unctrl"); err != nil {
				return err
			}
			if err := waitCond("unctrl initial selection", func() bool {
				_, r, ok := readNative("unctrl")
				return ok && r == (driver.TextRange{Start: 6, End: 11})
			}); err != nil {
				return err
			}
			clearRecords("unctrl")
			mu.Lock()
			acceptPaste = false
			mu.Unlock()
			setPasteboard("  ignored  ")
			if err := choose(driver.MenuPaste); err != nil {
				return err
			}
			if err := waitCond("unctrl declined paste reported", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(pastes["unctrl"]) == 1
			}); err != nil {
				return err
			}
			time.Sleep(50 * time.Millisecond)
			txt, r, ok := readNative("unctrl")
			mu.Lock()
			declinedChanges := slices.Clone(changes["unctrl"])
			mu.Unlock()
			if txt != "Hello world" || !ok || r != (driver.TextRange{Start: 6, End: 11}) || len(declinedChanges) != 0 {
				return fmt.Errorf("declined paste mutated state: text=%q sel=%+v changes=%q", txt, r, declinedChanges)
			}

			clearRecords("unctrl")
			mu.Lock()
			acceptPaste = true
			mu.Unlock()
			setPasteboard("  Ada  ")
			if err := choose(driver.MenuPaste); err != nil {
				return err
			}
			if err := waitCond("unctrl replaced text", func() bool {
				txt, r, ok := readNative("unctrl")
				return txt == "Hello Ada" && ok && r == (driver.TextRange{Start: 9, End: 9})
			}); err != nil {
				txt, r, _ := readNative("unctrl")
				return fmt.Errorf("%w (text=%q sel=%+v)", err, txt, r)
			}
			time.Sleep(50 * time.Millisecond)
			mu.Lock()
			gotUnctrlChanges := slices.Clone(changes["unctrl"])
			gotUnctrlPastes := slices.Clone(pastes["unctrl"])
			mu.Unlock()
			if !slices.Equal(gotUnctrlChanges, []string{"Hello Ada"}) {
				return fmt.Errorf("unctrl changes = %q, want [Hello Ada]", gotUnctrlChanges)
			}
			if !slices.Equal(gotUnctrlPastes, []string{"  Ada  "}) {
				return fmt.Errorf("unctrl pastes = %q, want [  Ada  ]", gotUnctrlPastes)
			}
			if err := choose(driver.MenuUndo); err != nil {
				return err
			}
			if err := waitCond("unctrl native undo", func() bool {
				txt, _, _ := readNative("unctrl")
				return txt == "Hello world"
			}); err != nil {
				txt, _, _ := readNative("unctrl")
				return fmt.Errorf("%w (text=%q)", err, txt)
			}

			// Collapsed caret insertion with emoji and single-line normalization.
			postEngine(func() {
				unctrlRef.SetSelection(5, 5)
				unctrlRef.InsertText(" 👋\n🎉")
			})
			wantEmoji := "Hello 👋 🎉 world"
			wantEmojiCaret := 5 + driver.UTF16Len(" 👋 🎉")
			if err := waitCond("unctrl emoji insert", func() bool {
				txt, r, ok := readNative("unctrl")
				return txt == wantEmoji && ok && r == (driver.TextRange{Start: wantEmojiCaret, End: wantEmojiCaret})
			}); err != nil {
				txt, r, _ := readNative("unctrl")
				return fmt.Errorf("%w (text=%q sel=%+v)", err, txt, r)
			}
			if err := choose(driver.MenuUndo); err != nil {
				return err
			}
			if err := waitCond("unctrl emoji undo", func() bool {
				txt, _, _ := readNative("unctrl")
				return txt == "Hello world"
			}); err != nil {
				txt, _, _ := readNative("unctrl")
				return fmt.Errorf("%w (text=%q)", err, txt)
			}

			// 3. Controlled multiline NSTextView: preserves newline and supports
			// single-step native undo.
			postEngine(func() {
				multiRef.Focus()
				multiRef.SetSelection(6, 11)
			})
			if err := waitTitle(title + "|multi"); err != nil {
				return err
			}
			if err := waitCond("multi initial selection", func() bool {
				_, r, ok := readNative("multi")
				return ok && r == (driver.TextRange{Start: 6, End: 11})
			}); err != nil {
				return err
			}
			clearRecords("multi")
			setPasteboard("  Ada\nLovelace  ")
			if err := choose(driver.MenuPaste); err != nil {
				return err
			}
			wantMulti := "Hello Ada\nLovelace"
			wantMultiCaret := driver.UTF16Len(wantMulti)
			if err := waitCond("multi replaced text", func() bool {
				txt, r, ok := readNative("multi")
				return txt == wantMulti && ok && r == (driver.TextRange{Start: wantMultiCaret, End: wantMultiCaret})
			}); err != nil {
				txt, r, _ := readNative("multi")
				return fmt.Errorf("%w (text=%q sel=%+v)", err, txt, r)
			}
			time.Sleep(50 * time.Millisecond)
			mu.Lock()
			gotMultiChanges := slices.Clone(changes["multi"])
			gotMultiPastes := slices.Clone(pastes["multi"])
			gotMultiCarets := caretMoves["multi"]
			gotMultiKeys := slices.Clone(keyPresses["multi"])
			gotMultiComps := slices.Clone(compositions["multi"])
			mu.Unlock()
			if !slices.Equal(gotMultiChanges, []string{wantMulti}) {
				return fmt.Errorf("multi changes = %q, want [%q]", gotMultiChanges, wantMulti)
			}
			if !slices.Equal(gotMultiPastes, []string{"  Ada\nLovelace  "}) {
				return fmt.Errorf("multi pastes = %q", gotMultiPastes)
			}
			if gotMultiCarets != 1 {
				return fmt.Errorf("multi caret moves = %d, want 1", gotMultiCarets)
			}
			if len(gotMultiKeys) != 0 {
				return fmt.Errorf("multi key presses = %q, want empty", gotMultiKeys)
			}
			if len(gotMultiComps) != 0 {
				return fmt.Errorf("multi compositions = %+v, want empty", gotMultiComps)
			}
			if err := choose(driver.MenuUndo); err != nil {
				return err
			}
			if err := waitCond("multi native undo", func() bool {
				txt, _, _ := readNative("multi")
				return txt == "Hello world"
			}); err != nil {
				txt, _, _ := readNative("multi")
				return fmt.Errorf("%w (text=%q)", err, txt)
			}

			// 4. MaxLength and Readonly rules on live AppKit fields.
			postEngine(func() {
				maxRef.Focus()
				maxRef.SetSelection(2, 5)
				maxRef.InsertText("12345")
			})
			if err := waitCond("maxlength clamped insert", func() bool {
				txt, r, ok := readNative("max")
				return txt == "ab123f" && ok && r == (driver.TextRange{Start: 5, End: 5})
			}); err != nil {
				txt, r, _ := readNative("max")
				return fmt.Errorf("%w (text=%q sel=%+v)", err, txt, r)
			}
			clearRecords("ro")
			postEngine(func() {
				roRef.Focus()
				roRef.SetSelection(0, 4)
				roRef.InsertText("nope")
			})
			time.Sleep(60 * time.Millisecond)
			txt, _, _ = readNative("ro")
			mu.Lock()
			roChanges := slices.Clone(changes["ro"])
			mu.Unlock()
			if txt != "keep" || len(roChanges) != 0 {
				return fmt.Errorf("readonly field mutated: text=%q changes=%q", txt, roChanges)
			}

			return nil
		}

		err := check()
		quit()
		done <- err
	}()

	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) {
			rootScope = cx
			cx.SetMainView(func(cx *core.Scope) core.Node {
				focused := core.NewSignal(cx, "ready")
				ctrlVal := core.NewSignal(cx, "Hello world")
				multiVal := core.NewSignal(cx, "Hello world")
				cx.Effect(func() { cx.SetTitle(title + "|" + focused.Get()) })
				cx.SetApplicationMenu([]core.MenuItem{{Label: "Edit", Items: []core.MenuItem{
					{Role: core.MenuUndo, OnSelect: func() {}},
					{Role: core.MenuPaste, OnSelect: func() {}},
				}}})
				cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
				return core.View{Style: core.Style{Width: core.Pt(320), Height: core.Pt(260)}, Children: []core.Node{
					core.Input{
						TestID:        "ctrl",
						Ref:           &ctrlRef,
						Value:         ctrlVal.Get,
						PasteBehavior: core.PasteReport,
						OnChange: func(s string) {
							ctrlVal.Set(s)
							recordChange("ctrl", s)
						},
						OnSelectionChange:   func(r core.TextRange) { recordSel("ctrl", r) },
						OnCaretMove:         func(core.CaretEvent) { recordCaret("ctrl") },
						OnKeyPress:          func(k string) { recordKey("ctrl", k) },
						OnCompositionChange: func(c core.Composition) { recordComp("ctrl", c) },
						OnPaste: func(p core.PasteEvent) {
							if recordPaste("ctrl", p.Text) {
								ctrlRef.InsertText(strings.TrimSpace(p.Text))
							}
						},
						OnFocus: func() { focused.Set("ctrl") },
						Style:   core.Style{Height: core.Pt(30)},
					},
					core.Input{
						TestID:        "unctrl",
						Ref:           &unctrlRef,
						DefaultValue:  "Hello world",
						PasteBehavior: core.PasteReport,
						OnChange:      func(s string) { recordChange("unctrl", s) },
						OnSelectionChange: func(r core.TextRange) {
							recordSel("unctrl", r)
						},
						OnPaste: func(p core.PasteEvent) {
							if recordPaste("unctrl", p.Text) {
								unctrlRef.InsertText(strings.TrimSpace(p.Text))
							}
						},
						OnFocus: func() { focused.Set("unctrl") },
						Style:   core.Style{Height: core.Pt(30)},
					},
					core.Input{
						TestID:        "multi",
						Ref:           &multiRef,
						Multiline:     true,
						Value:         multiVal.Get,
						PasteBehavior: core.PasteReport,
						OnChange: func(s string) {
							multiVal.Set(s)
							recordChange("multi", s)
						},
						OnSelectionChange:   func(r core.TextRange) { recordSel("multi", r) },
						OnCaretMove:         func(core.CaretEvent) { recordCaret("multi") },
						OnKeyPress:          func(k string) { recordKey("multi", k) },
						OnCompositionChange: func(c core.Composition) { recordComp("multi", c) },
						OnPaste: func(p core.PasteEvent) {
							if recordPaste("multi", p.Text) {
								multiRef.InsertText(strings.TrimSpace(p.Text))
							}
						},
						OnFocus: func() { focused.Set("multi") },
						Style:   core.Style{Height: core.Pt(60)},
					},
					core.Input{
						TestID:       "max",
						Ref:          &maxRef,
						DefaultValue: "abcdef",
						MaxLength:    6,
						OnChange:     func(s string) { recordChange("max", s) },
						Style:        core.Style{Height: core.Pt(30)},
					},
					core.Input{
						TestID:       "ro",
						Ref:          &roRef,
						DefaultValue: "keep",
						Readonly:     true,
						OnChange:     func(s string) { recordChange("ro", s) },
						Style:        core.Style{Height: core.Pt(30)},
					},
				}}
			})
		}), Options{Title: title, Width: 320, Height: 260})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// TestInputInsertTextSingleEventSet verifies that input.insertText emits one
// EventChangeText, one EventSelectionChange, and one EventCaretMove (with zero
// EventKeyPress, EventPaste, or EventCompositionChange) on both single-line
// NSTextField and multiline NSTextView, while preserving single-step AppKit undo.
func TestInputInsertTextSingleEventSet(t *testing.T) {
	for _, tc := range []struct {
		name      string
		multiline bool
		insert    string
		wantText  string
		wantCaret int
	}{
		{name: "single-line", multiline: false, insert: "Ada\nLovelace", wantText: "Hello Ada Lovelace", wantCaret: 18},
		{name: "multiline", multiline: true, insert: "Ada\nLovelace", wantText: "Hello Ada\nLovelace", wantCaret: 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			onMain(func() {
				loadAppKit()
				window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
					apple.Rect(0, 0, 400, 200), uint(0), uint(2), false)
				window.Send(sel("setReleasedWhenClosed:"), false)
				defer window.Send(selRelease)
				root := window.Send(sel("contentView"))

				s := &surface{window: window, native: root, views: make([]*view, 2), animator: driver.NewAnimator(func(driver.Event) {})}
				v := s.create(driver.KindInput, 1)
				s.views[v.id] = v
				defer func() {
					window.Send(selMakeFirstResponer, objc.ID(0))
					s.delete(v, false)
				}()

				root.Send(selAddSubview, v.native)
				v.native.Send(selSetFrame, apple.Rect(0, 0, 320, 120))
				cfg := driver.InputConfig{
					Multiline: tc.multiline,
					Style:     driver.TextStyle{Font: driver.Font{Size: 14, Weight: 400}, Color: driver.RGB(0)},
					Content:   driver.Bounds{Size: driver.Size{Width: 320, Height: 120}},
				}
				v.configure(&cfg)
				v.native.Send(sel("layoutSubtreeIfNeeded"))

				var events []driver.Event
				v.input.fs.Events = driver.EventMask(^uint64(0))
				v.input.fs.Dispatch = func(ev driver.Event) { events = append(events, ev) }

				v.input.value("Hello world", 0)
				v.input.focus()
				v.input.setSelection(driver.TextRange{Start: 6, End: 11})
				events = nil

				v.input.insertText(tc.insert)

				if got := v.input.text(); got != tc.wantText {
					t.Fatalf("text = %q, want %q", got, tc.wantText)
				}
				if selRange, ok := v.input.selection(); !ok || selRange != (driver.TextRange{Start: tc.wantCaret, End: tc.wantCaret}) {
					t.Fatalf("selection = %+v (ok=%v), want {%d %d}", selRange, ok, tc.wantCaret, tc.wantCaret)
				}

				counts := map[driver.EventKind]int{}
				for _, ev := range events {
					counts[ev.Kind]++
					if ev.Kind == driver.EventChangeText && ev.Text != tc.wantText {
						t.Fatalf("EventChangeText = %q, want %q", ev.Text, tc.wantText)
					}
					if ev.Kind == driver.EventSelectionChange && (ev.Index != tc.wantCaret || ev.Count != uint32(tc.wantCaret)) {
						t.Fatalf("EventSelectionChange = %d..%d, want %d..%d", ev.Index, ev.Count, tc.wantCaret, tc.wantCaret)
					}
				}
				if counts[driver.EventChangeText] != 1 {
					t.Fatalf("EventChangeText count = %d, want 1; events = %+v", counts[driver.EventChangeText], events)
				}
				if counts[driver.EventSelectionChange] != 1 {
					t.Fatalf("EventSelectionChange count = %d, want 1; events = %+v", counts[driver.EventSelectionChange], events)
				}
				if counts[driver.EventCaretMove] != 1 {
					t.Fatalf("EventCaretMove count = %d, want 1; events = %+v", counts[driver.EventCaretMove], events)
				}
				for _, unwanted := range []driver.EventKind{driver.EventKeyPress, driver.EventPaste, driver.EventCompositionChange} {
					if counts[unwanted] != 0 {
						t.Fatalf("%v count = %d, want 0; events = %+v", unwanted, counts[unwanted], events)
					}
				}

				e := v.input.editor()
				if e == 0 {
					t.Fatal("focused input has no active editor")
				}
				um := e.Send(sel("undoManager"))
				if um == 0 || !objc.Send[bool](um, sel("canUndo")) {
					t.Fatal("editor undoManager cannot undo insertText edit")
				}
				um.Send(sel("undo"))
				if got := v.input.text(); got != "Hello world" {
					t.Fatalf("text after undo = %q, want %q", got, "Hello world")
				}
			})
		})
	}
}

// TestInputValueKeepsUndo types in a focused text view, has the app change the text, as a list that goes on after a line break does, types on, and undoes it all step by step.
func TestInputValueKeepsUndo(t *testing.T) {
	onMain(func() {
		loadAppKit()
		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 400, 200), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		defer window.Send(selRelease)
		root := window.Send(sel("contentView"))
		s := &surface{window: window, native: root, views: make([]*view, 2), animator: driver.NewAnimator(func(driver.Event) {})}
		v := s.create(driver.KindInput, 1)
		s.views[v.id] = v
		defer func() {
			window.Send(selMakeFirstResponer, objc.ID(0))
			s.delete(v, false)
		}()
		root.Send(selAddSubview, v.native)
		v.native.Send(selSetFrame, apple.Rect(0, 0, 320, 120))
		v.configure(&driver.InputConfig{Multiline: true, Style: driver.TextStyle{Font: driver.Font{Size: 14, Weight: 400}, Color: driver.RGB(0)},
			Content: driver.Bounds{Size: driver.Size{Width: 320, Height: 120}}})
		v.input.fs.Dispatch = func(driver.Event) {}
		v.input.focus()
		e := v.input.editor()
		if e == 0 {
			t.Fatal("the focused input has no editor")
		}
		undo := e.Send(sel("undoManager"))
		// Each step ends its own group, as an event does.
		undo.Send(sel("setGroupsByEvent:"), false)
		step := func(edit func()) {
			undo.Send(sel("beginUndoGrouping"))
			edit()
			undo.Send(sel("endUndoGrouping"))
		}
		insert := func(text string) {
			step(func() {
				e.Send(sel("insertText:replacementRange:"), apple.NSString(text), objc.Send[apple.NSRange](e, selSelectedRange))
			})
		}
		insert("- one\n")
		step(func() { v.input.value("- one\n- ", v.input.fs.Count) })
		insert("two")
		want := []string{"- one\n- two", "- one\n- ", "- one\n", ""}
		for i, text := range want {
			if i > 0 {
				undo.Send(sel("undo"))
			}
			if got := v.input.text(); got != text {
				t.Fatalf("after %d undos the text is %q, want %q", i, got, text)
			}
		}
	})
}
