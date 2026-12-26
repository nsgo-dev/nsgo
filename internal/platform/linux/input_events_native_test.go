//go:build linux && !android

package linux

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/ui"
)

// A single-line field cuts to MaxLength, reports the keys typed, puts pasted lines on one, and reports the text before the selection in it, as a multiline field and the other platforms do.
func TestSingleLineInputRulesAndEventOrder(t *testing.T) {
	runTextSteps(t, "input-single", func(l *eventLog, cx *core.Scope) []core.Node {
		in := loggedInput(l, "a", core.Input{MaxLength: 3})
		in.OnSelectionChange = nil
		lines := loggedInput(l, "b", core.Input{})
		lines.OnSelectionChange, lines.OnPaste, lines.OnFocus, lines.OnBlur = nil, nil, nil, nil
		order := loggedInput(l, "c", core.Input{})
		order.OnKeyPress = nil
		return []core.Node{in, lines, order}
	},
		textStep{"click", clicks(50, 15, 1), "a:focus"},
		textStep{"typing past MaxLength", types("abcd"), `a:key("a") a:change("a") a:key("b") a:change("ab") a:key("c") a:change("abc")`},
		textStep{"click b", clicks(50, 45, 1), "-"},
		textStep{"pasting lines", clipboardThenPaste("one\r\ntwo"), `b:key("one two") b:change("one two")`},
		textStep{"click c", clicks(50, 75, 1), "-"},
		textStep{"the order of text and selection", types("z"), `c:change("z") c:sel(1-1)`},
	)
}

// Backspace is reported in an empty field, which fields of tags take their last tag away by.
func TestBackspaceInAnEmptyInputIsReported(t *testing.T) {
	runTextSteps(t, "input-backspace", func(l *eventLog, cx *core.Scope) []core.Node {
		return []core.Node{loggedInput(l, "a", core.Input{}), loggedInput(l, "m", core.Input{Multiline: true, Style: core.Style{Height: driver.Pt(60)}})}
	},
		textStep{"click", clicks(50, 15, 1), "-"},
		textStep{"Backspace in a line", presses(xkBack), `a:key("Backspace")`},
		textStep{"click m", clicks(50, 50, 1), "-"},
		textStep{"Backspace in lines", presses(xkBack), `m:key("Backspace")`},
	)
}

// TestTagInputRemovesTheLastTag holds ui.TagInput to its Backspace.
func TestTagInputRemovesTheLastTag(t *testing.T) {
	runTextSteps(t, "input-tags", func(l *eventLog, cx *core.Scope) []core.Node {
		tags := core.NewSignalFunc(cx, []string{"one", "two"}, slices.Equal[[]string])
		return []core.Node{ui.TagInput{Tags: tags.Get, OnChange: func(s []string) { l.add("%v", s); tags.Set(s) }}}
	},
		textStep{"focus and type", func(_ *window, x *xtest) { x.click(200, 18, 1); x.typeText("a"); x.press(xkBack) }, ""},
		textStep{"Backspace", presses(xkBack), "[one]"},
	)
}

// Typing or pasting over a selection is one edit: one change, with no empty text on the way.
func TestReplacingASelectionIsOneChange(t *testing.T) {
	runTextSteps(t, "input-replace", func(l *eventLog, cx *core.Scope) []core.Node {
		in := loggedInput(l, "m", core.Input{Multiline: true, DefaultValue: "ab", Style: core.Style{Height: driver.Pt(60)}})
		in.OnSelectionChange, in.OnPaste = nil, nil
		return []core.Node{in}
	},
		textStep{"click", clicks(50, 15, 1), "-"},
		textStep{"select all", presses('a', xkControl), ""},
		textStep{"typing over it", types("z"), `m:key("z") m:change("z")`},
		textStep{"select all again", presses('a', xkControl), ""},
		textStep{"deleting it", presses(xkBack), `m:key("Backspace") m:change("")`},
		textStep{"two letters", types("yx"), `m:key("y") m:change("y") m:key("x") m:change("yx")`},
		textStep{"deleting one", presses(xkBack), `m:key("Backspace") m:change("y")`},
	)
}

// Every paste is reported, one that comes while another is read too, and a read-only field's is not.
func TestPastesAreReportedOnce(t *testing.T) {
	runTextSteps(t, "input-paste", func(l *eventLog, cx *core.Scope) []core.Node {
		nodes := []core.Node{
			loggedInput(l, "r", core.Input{Readonly: true, DefaultValue: "read"}),
			loggedInput(l, "p", core.Input{PasteBehavior: core.PasteReport}),
		}
		for i, n := range nodes {
			in := n.(core.Input)
			in.OnSelectionChange, in.OnFocus, in.OnBlur = nil, nil, nil
			nodes[i] = in
		}
		return nodes
	},
		textStep{"select r", clicks(15, 15, 2), ""},
		textStep{"paste into a read-only field", clipboardThenPaste("X"), ""},
		textStep{"two pastes in a row", func(w *window, x *xtest) {
			x.click(50, 45, 1)
			w.onLoop(x.t, func() {
				text := gtkEditableGetDelegate(w.focus.entry)
				gSignalEmitByName(text, cstr("paste-clipboard"))
				gSignalEmitByName(text, cstr("paste-clipboard"))
			})
		}, `p:paste("X") p:paste("X")`},
	)
}

// Return in a read-only field submits as it does in an editable one, and is no key; where it would break a line it does nothing.
func TestReturnSubmitsAReadonlyField(t *testing.T) {
	runTextSteps(t, "input-return", func(l *eventLog, cx *core.Scope) []core.Node {
		nodes := []core.Node{
			loggedInput(l, "one", core.Input{Readonly: true, DefaultValue: "read"}),
			loggedInput(l, "stays", core.Input{Readonly: true, DefaultValue: "read", SubmitBehavior: core.SubmitBehaviorSubmit}),
			loggedInput(l, "lines", core.Input{Readonly: true, DefaultValue: "read", Multiline: true}),
			loggedInput(l, "chat", core.Input{Readonly: true, DefaultValue: "read", Multiline: true, SubmitBehavior: core.SubmitBehaviorSubmit}),
		}
		for i, n := range nodes {
			in := n.(core.Input)
			in.OnSelectionChange, in.OnFocus = nil, nil
			nodes[i] = in
		}
		return nodes
	},
		textStep{"click one", clicks(50, 15, 1), ""},
		textStep{"typing in one", types("x"), ""},
		textStep{"Return in one", presses(xkRet), `one:submit("read") one:blur`},
		textStep{"click stays", clicks(50, 45, 1), ""},
		textStep{"Return in stays", presses(xkRet), `stays:submit("read")`},
		textStep{"click lines", clicks(50, 75, 1), "stays:blur"},
		textStep{"Return in lines", presses(xkRet), ""},
		textStep{"Shift+Return in lines", presses(xkRet, xkShift), ""},
		textStep{"click chat", clicks(50, 105, 1), "lines:blur"},
		textStep{"Shift+Return in chat", presses(xkRet, xkShift), ""},
		textStep{"Return in chat", presses(xkRet), `chat:submit("read")`},
	)
}

// Right-to-left lines and placeholders start at the right, and a wrapped placeholder's lines align as its text's do.
func TestInputAlignmentFollowsDirection(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	const row = 50
	const wrapped = "placeholder that wraps over two whole lines"
	rtl := core.Style{LayoutDirection: core.DirectionRTL}
	inputs := []core.Input{
		{Multiline: true, DefaultValue: "שלום", Style: rtl},
		{Multiline: true, DefaultValue: "text", Style: rtl},
		{Multiline: true, Placeholder: "hint", Style: rtl},
		{DefaultValue: "text", Style: rtl},
		{Placeholder: "hint", Style: rtl},
		{Multiline: true, DefaultValue: wrapped, Style: core.Style{TextAlign: core.TextAlignEnd}},
		{Multiline: true, Placeholder: wrapped, Style: core.Style{TextAlign: core.TextAlignEnd}},
	}
	names := []string{"Hebrew lines", "Latin lines", "a hint over lines", "one line", "a hint in one line", "wrapped text", "a wrapped hint"}
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		cx.SetTitle("input-align")
		var nodes []core.Node
		for _, in := range inputs {
			in.Style.Width, in.Style.Height, in.Style.FontSize = driver.Pt(260), driver.Pt(row), 16
			nodes = append(nodes, in)
		}
		return core.View{Style: core.Style{Background: driver.RGB(0xffffff)}, Children: nodes}
	}, Options{Title: "input-align", Width: 260, Height: 350})
	waitForTitle(t, w, "input-align")
	time.Sleep(300 * time.Millisecond)
	p := w.surfacePixels(t)
	scale := p.width / 260
	for i, name := range names {
		// The last line's ink reaches the right edge.
		last, right := 0, 0
		for y := i * row * scale; y < (i+1)*row*scale; y++ {
			for x := range p.width {
				if b := p.at(x, y); b[1] < 0xd0 {
					if y > last+2*scale {
						right = 0
					}
					last, right = y, max(right, x)
				}
			}
		}
		if name == "one line" && gtkGetMinorVersion() < 18 {
			continue // GtkText took the direction from the letters until 4.18
		}
		if right < p.width*9/10 {
			t.Errorf("%s: the last line ends at %d of %d", name, right, p.width)
		}
	}
}

// A field that hears pastes offers Paste for the files and images on the clipboard, which it takes, as on macOS and Windows.
func TestInputMenuOffersPasteOfWhatItTakes(t *testing.T) {
	var ref core.Ref
	var scope *core.Scope
	runTextSteps(t, "input-paste-menu", func(l *eventLog, cx *core.Scope) []core.Node {
		scope = cx
		return []core.Node{core.Input{Ref: &ref, Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(30), FontSize: 16},
			OnPaste: func(p core.PasteEvent) {
				l.add("paste(html %q, %d files, text %q)", p.HTML, len(p.URIs)+len(p.Files), p.Text)
			},
			OnContextMenu: func(core.ContextMenuEvent) { l.add("offers paste %v", ref.EditActions()&core.EditPaste != 0) }}}
	},
		textStep{"copy HTML alone", func(w *window, x *xtest) {
			w.onLoop(x.t, func() {
				w.setClipboardItem(driver.ClipboardItem{Representations: []driver.ClipboardRepresentation{{Type: "text/html", Data: []byte("<b>x</b>")}}})
			})
		}, ""},
		textStep{"Ctrl+V", func(_ *window, x *xtest) { x.click(20, 15, 1); x.press('v', xkControl) }, `paste(html "<b>x</b>", 0 files, text "")`},
		textStep{"a secondary click", func(_ *window, x *xtest) { x.down(3); x.up(3) }, "offers paste true"},
		textStep{"Ref.Paste", func(_ *window, x *xtest) { scope.Post(ref.Paste); time.Sleep(100 * time.Millisecond) }, `paste(html "<b>x</b>", 0 files, text "")`},
	)
}

// Text from another app comes in with "\n" line breaks, however it ends its lines.
func TestPastedLinesEndWithLineFeeds(t *testing.T) {
	runTextSteps(t, "input-lines", func(l *eventLog, cx *core.Scope) []core.Node {
		in := loggedInput(l, "m", core.Input{Multiline: true, Style: core.Style{Height: driver.Pt(80)}})
		in.OnSelectionChange, in.OnKeyPress, in.OnPaste = nil, nil, nil
		return []core.Node{in}
	},
		textStep{"click", clicks(20, 15, 1), "m:focus"},
		textStep{"paste", clipboardThenPaste("x\r\ny\rz"), `m:change("x\ny\nz")`},
	)
}

// An input that takes the focus, by a click or Ref.Focus, clears the text selection.
func TestFocusingAnInputClearsTheTextSelection(t *testing.T) {
	var ref core.Ref
	var scope *core.Scope
	runTextSteps(t, "input-area", func(l *eventLog, cx *core.Scope) []core.Node {
		scope = cx
		in := loggedInput(l, "a", core.Input{Ref: &ref})
		in.OnSelectionChange = nil
		return []core.Node{in, core.View{Selectable: true, OnTextSelection: func(s core.TextSelection) { l.add("area(%q)", s.Text) },
			Children: []core.Node{core.Text{Content: "hello world", Style: core.Style{FontSize: 16, Height: driver.Pt(30)}}}}}
	},
		textStep{"double click the text", clicks(15, 42, 2), `area("hello")`},
		textStep{"Ref.Focus", func(*window, *xtest) { scope.Post(func() { ref.Focus() }) }, `area("") a:focus`},
		textStep{"past the double click time", func(*window, *xtest) { time.Sleep(600 * time.Millisecond) }, ""},
		textStep{"double click the text", clicks(15, 42, 2), `a:blur area("hello")`},
		textStep{"click a", clicks(50, 15, 1), `area("") a:focus`},
	)
}

func TestOppositeParagraphs(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	for _, c := range []struct {
		text string
		rtl  bool
		want [][2]int
	}{
		{"one\ntwo", false, nil},
		{"one\nשלום\n12\nתו", false, [][2]int{{4, 9}, {9, 12}, {12, 14}}},
		{"שלום\n\none", true, [][2]int{{6, 9}}},
		{"12\none", true, [][2]int{{0, 3}, {3, 6}}},
		{"12", true, nil},
	} {
		if got := oppositeParagraphs(c.text, c.rtl); !slices.Equal(got, c.want) {
			t.Errorf("%q, rtl %v: %v, want %v", c.text, c.rtl, got, c.want)
		}
	}
}

// A field disabled while it has the focus reports one blur, and takes the focus again once it is enabled.
func TestADisabledFieldTakesTheFocusAgain(t *testing.T) {
	runTextSteps(t, "input-disabled", func(l *eventLog, cx *core.Scope) []core.Node {
		disabled := core.NewSignal(cx, false)
		var nodes []core.Node
		for i, name := range []string{"a", "lines"} {
			in := loggedInput(l, name, core.Input{Multiline: i == 1, Disabled: disabled.Get, OnChange: func(string) { disabled.Set(true) }})
			in.OnKeyPress, in.OnSelectionChange = nil, nil
			nodes = append(nodes, in)
		}
		enable := loggedInput(l, "enable", core.Input{OnChange: func(string) { disabled.Set(false) }})
		enable.OnKeyPress, enable.OnSelectionChange, enable.OnFocus, enable.OnBlur = nil, nil, nil, nil
		return append(nodes, enable)
	},
		textStep{"click a", clicks(50, 15, 1), "a:focus"},
		textStep{"disabling a", types("x"), "a:blur"},
		textStep{"click enable", clicks(50, 75, 1), ""},
		textStep{"enabling a", types("x"), ""},
		textStep{"click a again", clicks(50, 15, 1), "a:focus"},
		textStep{"click lines", clicks(50, 45, 1), "a:blur lines:focus"},
		textStep{"disabling lines", types("x"), "lines:blur"},
		textStep{"click enable again", clicks(50, 75, 1), ""},
		textStep{"enabling lines", types("x"), ""},
		textStep{"click lines again", clicks(50, 45, 1), "lines:focus"},
	)
}
