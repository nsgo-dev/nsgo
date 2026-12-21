//go:build ios

package ios

import (
	"slices"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
)

// Text inputs follow NSH's: a UITextField for one line, or a UITextView
// when multiline, at the content box inside the input's view, which
// draws the decoration and is the editor's delegate. A text view has no
// placeholder, so a label under it shows one while the text is empty.
// The delegate answers the editor's questions natively (maxLength, what
// Return does) and field.State turns what it hears into NSH's events,
// holding a value the app sets while an input method composes (the
// editor's marked text) until the composition ends.

type input struct {
	fs    field.State
	field objc.ID // the UITextField or UITextView
	label objc.ID // a text view's placeholder
	// lift is how far a text view's lines, and its placeholder's, are drawn above where UIKit puts them: UIKit sets a line's extra height above its glyphs, where core.Text centers the font in the line.
	lift       float64
	bar        objc.ID // the InputAccessoryView's view
	multiline  bool
	focused    bool
	configured bool
	// applying is a change made here, clipping an insertion cut to
	// maxLength, lineBreak a line break typed with a modifier.
	applying, clipping, lineBreak bool
	// hardwareReturn keeps a physical Return's unhandled UIKit edit from being matched again as an unmodified software-keyboard action.
	hardwareReturn bool
	// caretDrag is a floating cursor reported as EventCaretDrag, begun at
	// caretFrom and last at caretAt.
	caretDrag          bool
	caretFrom, caretAt apple.CGPoint
	// Multiline scrolling: scrollApplied counts ItemScrollTo commands applied; lastScroll* deduplicate scrollViewDidScroll: notifications.
	scrollApplied     uint32
	lastScroll        driver.Point
	lastScrollMax     driver.Points
	lastScrollApplied uint32
	scrollReported    bool
	// editMenu is the touch edit menu ItemEditMenu opened on this input: offered actions (0 when closed), its generation, its target rect in the editor, and the UIEditMenuInteraction (iOS 16+).
	editMenu        driver.EditAction
	editMenuGen     uint
	editMenuRect    apple.CGRect
	editInteraction objc.ID
	// mirror is the hidden text view VoiceOver reads a custom editor's document through, holding mirrored (documentMirror).
	mirror   objc.ID
	mirrored string
}

var classField, classTextView objc.Class

// inputMethods are the delegate methods of an input's view.
func inputMethods() []objc.MethodDef {
	return append([]objc.MethodDef{
		{Cmd: sel("layoutSubviews"), Fn: inputLayout},
		{Cmd: selChanged, Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).changed() }},
		{Cmd: sel("textFieldShouldReturn:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) bool {
			in := inputAt(self)
			if in == nil {
				return false
			}
			in.returnPressed()
			return false
		}},
		{Cmd: sel("textFieldDidBeginEditing:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).focusChanged(true) }},
		{Cmd: sel("textViewDidBeginEditing:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).focusChanged(true) }},
		{Cmd: sel("textFieldDidEndEditing:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).focusChanged(false) }},
		{Cmd: sel("textViewDidEndEditing:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).focusChanged(false) }},
		{Cmd: sel("textFieldDidChangeSelection:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).selectionMoved() }},
		{Cmd: sel("textViewDidChangeSelection:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).selectionMoved() }},
		{Cmd: sel("textViewDidChange:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).changed() }},
		{Cmd: sel("textField:shouldChangeCharactersInRange:replacementString:"), Fn: inputShouldChange},
		{Cmd: sel("textView:shouldChangeTextInRange:replacementText:"), Fn: inputShouldChange},
		{Cmd: sel("scrollViewDidScroll:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputAt(self).didScroll() }},
	}, editMenuMethods()...)
}

// registerInput registers the editor classes.
func registerInput() {
	caretRect := objc.MethodDef{Cmd: sel("caretRectForPosition:"), Fn: func(self objc.ID, cmd objc.SEL, pos objc.ID) apple.CGRect {
		if in := inputOf(self); in != nil && (in.fs.Config.HideCaret || in.fs.Config.Readonly) {
			return apple.CGRect{}
		}
		return apple.SuperGetRectOfID(self, cmd, pos)
	}}
	deleteBackward := objc.MethodDef{Cmd: sel("deleteBackward"), Fn: func(self objc.ID, cmd objc.SEL) {
		in := inputOf(self)
		empty := false
		if in != nil {
			r, ok := in.selection()
			empty = in.text() == "" || ok && r == (driver.TextRange{})
		}
		apple.Super(self, cmd)
		// Deleting at the start of the field changes nothing, so no
		// delegate call reports it.
		if empty {
			in.fs.Key("Backspace")
		}
	}}
	editorPress := objc.MethodDef{Cmd: sel("pressesBegan:withEvent:"), Fn: func(self objc.ID, cmd objc.SEL, presses, event objc.ID) {
		in := inputOf(self)
		if in != nil {
			if v := views[self]; v != nil && v.surface != nil && !iosInputAllowed(v.surface.window, event) {
				return
			}
			if in.fs.Config.ReportTextCommands && !in.fs.Config.Disabled {
				consumed := false
				apple.ForEach(presses, func(p objc.ID) {
					if key := ffi.GetID(p, sel("key")); key != 0 {
						chars := apple.GoString(ffi.GetID(key, sel("charactersIgnoringModifiers")))
						code := ffi.GetInt(key, sel("keyCode"))
						flags := ffi.GetUint(key, sel("modifierFlags"))
						if in.dispatchTextCommand(chars, code, flags, true) {
							consumed = true
						}
					}
				})
				if consumed {
					return
				}
			}
		}
		hardwareReturn := false
		apple.ForEach(presses, func(p objc.ID) {
			if key := ffi.GetID(p, sel("key")); key != 0 {
				code := ffi.GetInt(key, sel("keyCode"))
				hardwareReturn = hardwareReturn || code == 40 || code == 88 // Return, keypad Enter
			}
		})
		if in == nil || !hardwareReturn {
			apple.SuperIDID(self, cmd, presses, event)
			return
		}
		in.hardwareReturn = true
		defer func() { in.hardwareReturn = false }()
		if _, composing := in.markedText(); composing {
			apple.SuperIDID(self, cmd, presses, event)
			return
		}
		// UITextField/UITextView can consume a physical Return before it reaches the controller: offer its actual modifiers first.
		pressesBegan(self, cmd, presses, event)
	}}
	returnEnd := objc.MethodDef{Cmd: sel("pressesEnded:withEvent:"), Fn: pressesEnded}
	returnCancel := objc.MethodDef{Cmd: sel("pressesCancelled:withEvent:"), Fn: pressesEnded}
	editorKeys := objc.MethodDef{Cmd: sel("keyCommands"), Fn: editorKeyCommands}
	floating := floatingCursorMethods()
	textCmdAction := objc.MethodDef{Cmd: sel("nsgoTextCommand:"), Fn: invokeEditorTextCommand}
	classField = register("NsgoField", apple.Class("UITextField"), nil,
		slices.Concat([]objc.MethodDef{caretRect, deleteBackward, editorPress, returnEnd, returnCancel, editorKeys, textCmdAction}, pasteMethods(), editorAccess(), documentAccess(), floating))
	classTextView = register("NsgoTextView", apple.Class("UITextView"), nil, append(slices.Concat(pasteMethods(), editorAccess(), documentAccess(), floating), caretRect, deleteBackward, editorPress, returnEnd, returnCancel, editorKeys, textCmdAction,
		objc.MethodDef{Cmd: sel("nsgoInsertLineBreak:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if in := inputOf(self); in != nil {
				in.lineBreak = true
				ffi.SendID(self, sel("insertText:"), apple.NSString("\n"))
				in.lineBreak = false
			}
		}},
	))
}

// textCommandUIKeyCommands builds the cached UIKeyCommands that intercept
// standard Apple/Cocoa Emacs Control chords ahead of UIKit's text input system
// on editors with InputConfig.ReportTextCommands. Created without a title so
// they do not appear in the iPadOS Command-hold shortcut HUD.
var (
	textCommandUIKeyCommandsOnce sync.Once
	textCommandUIKeyCommandsVal  objc.ID
)

func textCommandUIKeyCommands() objc.ID {
	textCommandUIKeyCommandsOnce.Do(func() {
		textCommandUIKeyCommandsVal = func() objc.ID {
			arr := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
			for _, spec := range iosTextCommandSpecs {
				c := ffi.GetIDOfIDUintSel(objc.ID(apple.Class("UIKeyCommand")), sel("keyCommandWithInput:modifierFlags:action:"), apple.NSString(spec.input), spec.flags, sel("nsgoTextCommand:"))
				ffi.SendBool(c, sel("setWantsPriorityOverSystemBehavior:"), true)
				ffi.SendBool(c, sel("setAllowsAutomaticLocalization:"), false)
				ffi.SendBool(c, sel("setAllowsAutomaticMirroring:"), false)
				ffi.SendID(arr, sel("addObject:"), c)
			}
			return ffi.GetID(arr, sel("copy"))
		}()
	})
	return textCommandUIKeyCommandsVal
}

func editorKeyCommands(self objc.ID, cmd objc.SEL) objc.ID {
	inherited := apple.SuperGetID(self, cmd)
	in := inputOf(self)
	if in == nil {
		return inherited
	}
	needTextCmds := !onTV() && in.fs.Config.ReportTextCommands && !in.fs.Config.Disabled
	needLineBreak := in.multiline && in.fs.Config.Submit() != driver.SubmitBehaviorNewline
	if !needTextCmds && !needLineBreak {
		return inherited
	}
	commands := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	if needTextCmds {
		ffi.SendID(commands, sel("addObjectsFromArray:"), textCommandUIKeyCommands())
	}
	if needLineBreak {
		// Shift and Option with Return break the line of a text view whose
		// Return submits, as chat apps do on hardware keyboards.
		for _, mods := range []int{1 << 17, 1 << 19} { // Shift, Option
			c := ffi.GetIDOfIDIntSel(objc.ID(apple.Class("UIKeyCommand")), sel("keyCommandWithInput:modifierFlags:action:"), apple.NSString("\r"), mods, sel("nsgoInsertLineBreak:"))
			ffi.SendBool(c, sel("setWantsPriorityOverSystemBehavior:"), true)
			ffi.SendID(commands, sel("addObject:"), c)
		}
	}
	if inherited != 0 {
		ffi.SendID(commands, sel("addObjectsFromArray:"), inherited)
	}
	return commands
}

func invokeEditorTextCommand(self objc.ID, _ objc.SEL, sender objc.ID) {
	in := inputOf(self)
	if in == nil || sender == 0 || !ffi.GetBoolOfClass(sender, sel("isKindOfClass:"), apple.Class("UIKeyCommand")) {
		return
	}
	chars := apple.GoString(ffi.GetID(sender, sel("input")))
	flags := ffi.GetUint(sender, sel("modifierFlags"))
	in.dispatchTextCommand(chars, 0, flags, true)
}

// floatingCursorMethods report the floating cursor of a held space bar,
// or of two fingers on an iPad's keyboard, as EventCaretDrag on an input
// with ReportCaretDrag, leaving the field's selection; a drag that begins
// while an input method composes moves it as UIKit does.
func floatingCursorMethods() []objc.MethodDef {
	drag := func(in *input, phase driver.GesturePhase, p apple.CGPoint) {
		in.caretAt = p
		at := driver.Point{X: driver.Points(p.X - in.caretFrom.X), Y: driver.Points(p.Y - in.caretFrom.Y)}
		in.fs.Dispatch(driver.Event{Kind: driver.EventCaretDrag, ID: in.fs.ID, Phase: phase, Point: at})
	}
	return []objc.MethodDef{
		{Cmd: sel("beginFloatingCursorAtPoint:"), Fn: func(self objc.ID, cmd objc.SEL, p apple.CGPoint) {
			in := inputOf(self)
			if in == nil || !in.fs.Config.ReportCaretDrag {
				apple.SuperPoint(self, cmd, p)
				return
			}
			if _, composing := in.markedText(); composing {
				apple.SuperPoint(self, cmd, p)
				return
			}
			in.caretDrag, in.caretFrom = true, p
			drag(in, driver.GestureBegan, p)
		}},
		{Cmd: sel("updateFloatingCursorAtPoint:"), Fn: func(self objc.ID, cmd objc.SEL, p apple.CGPoint) {
			if in := inputOf(self); in != nil && in.caretDrag {
				drag(in, driver.GestureChanged, p)
				return
			}
			apple.SuperPoint(self, cmd, p)
		}},
		{Cmd: sel("endFloatingCursor"), Fn: func(self objc.ID, cmd objc.SEL) {
			if in := inputOf(self); in != nil && in.caretDrag {
				in.caretDrag = false
				drag(in, driver.GestureEnded, in.caretAt)
				return
			}
			apple.Super(self, cmd)
		}},
	}
}

func (in *input) canPerformTextCommand(sender objc.ID) bool {
	if in == nil || !in.fs.Config.ReportTextCommands || in.fs.Config.Disabled {
		return false
	}
	if _, composing := in.markedText(); composing {
		return false
	}
	if sender != 0 && ffi.GetBoolOfClass(sender, sel("isKindOfClass:"), apple.Class("UIKeyCommand")) {
		var keys []driver.KeyBinding
		if v := views[in.field]; v != nil && v.surface != nil {
			keys = v.surface.keys
		}
		chars := apple.GoString(ffi.GetID(sender, sel("input")))
		flags := ffi.GetUint(sender, sel("modifierFlags"))
		return len(resolveIOSTextCommands(in.fs.Config, false, keys, chars, 0, flags)) > 0
	}
	return true
}

func (in *input) dispatchTextCommand(chars string, hidKeyCode int, flags uint, matchKeymap bool) bool {
	if in == nil || in.fs.Dispatch == nil {
		return false
	}
	_, composing := in.markedText()
	cmds := resolveIOSTextCommands(in.fs.Config, composing, nil, chars, hidKeyCode, flags)
	if len(cmds) == 0 {
		return false
	}
	if v := views[in.field]; v != nil && v.surface != nil && v.surface.engine != nil {
		s := v.surface
		if !apple.Modifiers(flags).HoldsShortcut(false) {
			s.engine.InputModality(driver.ModalityKeyboard)
		}
		if matchKeymap && s.dispatchKeyChord(apple.KeyNames(normalizeTextCommandKey(chars, hidKeyCode), flags)) {
			return true
		}
	}
	for _, cmd := range cmds {
		in.fs.Dispatch(driver.Event{Kind: driver.EventTextCommand, ID: in.fs.ID, Text: cmd})
	}
	return true
}

// inputOf returns the input an editor belongs to; inputAt the one of an
// input's view.
func inputOf(editor objc.ID) *input {
	if v := views[editor]; v != nil {
		return v.input
	}
	return nil
}

func inputAt(native objc.ID) *input { return inputOf(native) }

func (v *view) newInput() {
	v.native = ffi.GetID(objc.ID(classInput), selNew)
	v.input = &input{fs: field.State{ID: v.id, Dispatch: v.surface.engine.Dispatch}}
	v.setEditor(false)
}

// setEditor replaces an input's editor, keeping its text.
func (v *view) setEditor(multiline bool) {
	in := v.input
	text := ""
	if in.field != 0 {
		in.closeEditMenu()
		in.editInteraction = 0
		text = in.text()
		ffi.Send(in.field, selRemoveFromSuperview)
		delete(views, in.field)
		if in.label != 0 {
			ffi.Send(in.label, selRemoveFromSuperview)
			in.label = 0
		}
	}
	in.scrollApplied = 0
	in.lastScroll = driver.Point{}
	in.lastScrollMax = 0
	in.lastScrollApplied = 0
	in.scrollReported = false
	if multiline {
		tv := ffi.GetID(objc.ID(classTextView), selNew)
		ffi.SendID(tv, sel("setBackgroundColor:"), ffi.GetID(objc.ID(apple.Class("UIColor")), sel("clearColor")))
		sendEdgeInsets(tv, sel("setTextContainerInset:"), edgeInsets{})
		ffi.SendFloat(ffi.GetID(tv, sel("textContainer")), sel("setLineFragmentPadding:"), 0.0)
		ffi.SendID(tv, selSetDeleg, v.native)
		label := ffi.GetID(objc.ID(apple.Class("UILabel")), selNew)
		ffi.SendInt(label, sel("setNumberOfLines:"), 0)
		ffi.SendBool(label, selSetHidden, true)
		// The placeholder is exposed on the text view itself (editorAccess), so its drawn label is not a separate VoiceOver stop.
		ffi.SendBool(label, selSetIsAccessibilityElement, false)
		ffi.SendBool(label, selSetAccessibilityElementsHidden, true)
		in.field, in.label = tv, label
	} else {
		f := ffi.GetID(objc.ID(classField), selNew)
		ffi.SendID(f, selSetDeleg, v.native)
		const editingChanged = 1 << 17
		ffi.SendIDSelUint(f, sel("addTarget:action:forControlEvents:"), v.native, selChanged, uint(editingChanged))
		in.field = f
	}
	in.multiline = multiline
	// Place the editor (and placeholder behind it) underneath any overlay children such as a Scrollbar host.
	ffi.SendIDInt(v.children(), sel("insertSubview:atIndex:"), in.field, 0)
	ffi.Send(in.field, selRelease)
	if in.label != 0 {
		ffi.SendIDInt(v.children(), sel("insertSubview:atIndex:"), in.label, 0)
		ffi.Send(in.label, selRelease)
	}
	views[in.field] = v
	if v.surface != nil {
		v.surface.directTree(v.native)
	}
	if in.bar != 0 {
		ffi.SendID(in.field, sel("setInputAccessoryView:"), in.bar)
	}
	if text != "" {
		in.replaceText(text)
	}
}

func (in *input) text() string { return apple.GoString(ffi.GetID(in.field, selText)) }

// markedText is what an input method composes in the editor, if it does.
func (in *input) markedText() (string, bool) {
	r := ffi.GetID(in.field, sel("markedTextRange"))
	if r == 0 {
		return "", false
	}
	t := apple.GoString(ffi.GetIDOfID(in.field, sel("textInRange:"), r))
	return t, t != ""
}

// selection is the editor's selection in UTF-16 units.
func (in *input) selection() (driver.TextRange, bool) {
	f := in.field
	r := ffi.GetID(f, sel("selectedTextRange"))
	if r == 0 {
		return driver.TextRange{}, false
	}
	begin := ffi.GetID(f, sel("beginningOfDocument"))
	offset := func(p objc.ID) int {
		return max(ffi.GetIntOfIDID(f, sel("offsetFromPosition:toPosition:"), begin, p), 0)
	}
	return driver.TextRange{Start: offset(ffi.GetID(r, sel("start"))), End: offset(ffi.GetID(r, sel("end")))}, true
}

// selectRange selects r, clamped to the text.
func (in *input) selectRange(r driver.TextRange) {
	f := in.field
	begin := ffi.GetID(f, sel("beginningOfDocument"))
	n := ffi.GetIntOfIDID(f, sel("offsetFromPosition:toPosition:"), begin, ffi.GetID(f, sel("endOfDocument")))
	start := min(max(r.Start, 0), n)
	end := min(max(r.End, start), n)
	from := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, start)
	to := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, end)
	if from == 0 || to == 0 {
		return
	}
	ffi.SendID(f, sel("setSelectedTextRange:"), ffi.GetIDOfIDID(f, sel("textRangeFromPosition:toPosition:"), from, to))
}

// replaceText sets the text without reporting it, keeping the caret where it was, at the end if it was there. A focused editor replaces only what changed, through UITextInput, and tells the keyboard (programmatic).
func (in *input) replaceText(text string) {
	current := in.text()
	old := driver.UTF16Len(current)
	caret, ok := in.selection()
	in.applying = true
	if in.focused {
		in.programmatic(true, func() {
			if !in.replaceRange(current, text) {
				ffi.SendID(in.field, selSetText, apple.NSString(text))
			}
			if ok {
				n := driver.UTF16Len(text)
				at := min(caret.End, n)
				if caret.End >= old {
					at = n
				}
				in.selectRange(driver.TextRange{Start: at, End: at})
			}
		})
	} else {
		ffi.SendID(in.field, selSetText, apple.NSString(text))
	}
	in.styleLines()
	in.applying = false
	in.updatePlaceholder()
}

func uiTextAlignment(a driver.TextAlign, rtl bool) int {
	switch a {
	case driver.TextAlignCenter:
		return uiAlignCenter
	case driver.TextAlignEnd:
		if rtl {
			return uiAlignLeft
		}
		return uiAlignRight
	default:
		if rtl {
			return uiAlignRight
		}
		return uiAlignLeft
	}
}

// styleLines styles a text view's lines after its text is replaced.
func (in *input) styleLines() {
	if !in.multiline {
		return
	}
	c := &in.fs.Config
	font := apple.Font(c.Style.Font)
	defer apple.Release(font)
	styleLines(in.field, objc.ID(font), uiColor(c.Style.Color), c.Style.LineHeight, uiTextAlignment(c.Style.Align, c.Style.RTL), c.Style.Font.Language, c.Style.LetterSpacing, c.Style.RTL)
}

// replaceRange replaces the part of current that differs from text, as the keyboard's own edits do, reporting whether the editor took it.
func (in *input) replaceRange(current, text string) bool {
	start, end, insert := field.Replaced(current, text)
	f := in.field
	begin := ffi.GetID(f, sel("beginningOfDocument"))
	from := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, start)
	to := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, end)
	if from == 0 || to == 0 {
		return false
	}
	r := ffi.GetIDOfIDID(f, sel("textRangeFromPosition:toPosition:"), from, to)
	if r == 0 {
		return false
	}
	ffi.SendIDID(f, sel("replaceRange:withText:"), r, apple.NSString(insert))
	return in.text() == text
}

// programmatic makes change, NSGo's change to a focused editor's text (when text) and selection, between the input delegate's will and did calls, as UITextInput asks of changes from outside the text input system, so the keyboard rereads the text around the caret and drops what it offered for the old text. A keyboard that counts the characters of the word it is completing may still delete that many on its next key: on an iPhone, Qwen's English mode turned "@re" accepted as "README.md" into "README.c" with a following "c", as it does after a tap that moves the caret in Apple's own text fields, and only hiding and showing the keyboard resets it.
func (in *input) programmatic(text bool, change func()) {
	d := ffi.GetID(in.field, sel("inputDelegate"))
	if d != 0 {
		if text {
			ffi.SendID(d, sel("textWillChange:"), in.field)
		}
		ffi.SendID(d, sel("selectionWillChange:"), in.field)
	}
	change()
	if d != 0 {
		ffi.SendID(d, sel("selectionDidChange:"), in.field)
		if text {
			ffi.SendID(d, sel("textDidChange:"), in.field)
		}
	}
}

func (in *input) updatePlaceholder() {
	if in.label != 0 {
		ffi.SendBool(in.label, selSetHidden, in.fs.Config.Placeholder == "" || in.text() != "")
	}
}

// changed reports the user's edit, a composition starting or changing
// before the text holding it and one ending after the text it committed.
func (in *input) changed() {
	if in == nil {
		return
	}
	in.updatePlaceholder()
	if in.applying {
		return
	}
	marked, composing := in.markedText()
	if composing {
		in.compose(true, marked)
	}
	in.fs.Edited(in.text())
	if !composing {
		in.compose(false, "")
	}
	in.selectionMoved()
}

func (in *input) compose(composing bool, marked string) {
	if value, apply := in.fs.Compose(composing, marked, nil, in.text()); apply {
		in.replaceText(value)
	}
}

// selectionMoved reports the user's selection, and a composition the
// input method ended by unmarking, which leaves the text as it was.
func (in *input) selectionMoved() {
	if in == nil || in.applying || !in.focused {
		return
	}
	// UIKit moves the caret of an edit (textFieldDidChangeSelection:, textViewDidChangeSelection:) before it reports the edit's text (EditingChanged, textViewDidChange:). Reported in that order, the selection would be in text the engine does not know yet, and an editor that maps it onto its document, as the rich editor's sink does, would place it in the wrong text. The edit goes first: changed reports the selection after it.
	if in.text() != in.fs.Known() {
		return
	}
	marked, composing := in.markedText()
	in.compose(composing, marked)
	if r, ok := in.selection(); ok && in.fs.Events.Has(driver.EventSelectionChange) {
		in.fs.Selected(r)
	}
	in.caretMoved()
}

func (in *input) focusChanged(focused bool) {
	if in == nil || in.focused == focused {
		return
	}
	in.focused = focused
	v := views[in.field]
	if focused {
		v.surface.nativeFocusCame(v)
		v.dispatch(driver.EventFocus)
		in.selectionMoved()
		v.surface.keepFocusedClear()
	} else {
		in.closeEditMenu()
		in.compose(false, "")
		v.dispatch(driver.EventBlur)
	}
	v.surface.refreshKeyCommands()
}

// takeSoftwareReturn offers one complete software-keyboard action to the surface's current keymap, without changing input modality or starting a hardware repeat timer. Native editing and composition keep their keys.
func (in *input) takeSoftwareReturn() bool {
	if in.hardwareReturn || in.applying || in.clipping || in.lineBreak || in.fs.Config.Readonly {
		return false
	}
	v := views[in.field]
	if v == nil || v.surface.engine == nil {
		return false
	}
	id, ok := v.surface.keyMatcher.Match([]string{"enter"}, driver.KeyUseText, false, time.Now())
	if ok && id != 0 {
		v.surface.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: id})
	}
	return ok
}

// returnPressed is UITextFieldDelegate's Return action. A Return that commits marked text belongs to the input method, before shortcuts too.
func (in *input) returnPressed() {
	if in.fs.Config.Readonly {
		return
	}
	if _, composing := in.markedText(); composing {
		return
	}
	if in.takeSoftwareReturn() {
		return
	}
	if _, blur := in.fs.Return(in.text(), false); blur {
		ffi.Send(in.field, selResign)
	}
}

// shouldChange answers whether the editor may replace r with repl: Return
// in a text view does what SubmitBehavior says, and an insertion is cut
// to maxLength, the cut edit made here.
func (in *input) shouldChange(r apple.NSRange, repl string) bool {
	if in.applying || in.clipping {
		return true
	}
	if in.fs.Config.Readonly {
		return false
	}
	if in.multiline && repl == "\n" && !in.lineBreak {
		if _, composing := in.markedText(); !composing {
			if in.takeSoftwareReturn() {
				return false
			}
			insert, blur := in.fs.Return(in.text(), false)
			if !insert {
				if blur {
					ffi.Send(in.field, selResign)
				}
				return false
			}
		}
	}
	kept, ok, whole := in.fs.Insert(in.text(), int(r.Length), repl)
	if whole {
		return true
	}
	if ok && kept != "" {
		f := in.field
		begin := ffi.GetID(f, sel("beginningOfDocument"))
		from := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, int(r.Location))
		to := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, int(r.Location+r.Length))
		if from != 0 && to != 0 {
			in.clipping = true
			ffi.SendIDID(f, sel("replaceRange:withText:"), ffi.GetIDOfIDID(f, sel("textRangeFromPosition:toPosition:"), from, to), apple.NSString(kept))
			in.clipping = false
			in.changed()
		}
	}
	return false
}

func inputShouldChange(self objc.ID, _ objc.SEL, _ objc.ID, r apple.NSRange, repl objc.ID) bool {
	in := inputAt(self)
	return in == nil || in.shouldChange(r, apple.GoString(repl))
}

// value is ItemInputValue.
func (in *input) value(text string, count uint32) {
	if in.fs.Value(text, count) && in.text() != text {
		in.replaceText(text)
	}
}

// setSelection is ItemSelection.
func (in *input) setSelection(r driver.TextRange) {
	in.fs.SetSelection(r)
	in.applying = true
	if in.focused {
		in.programmatic(false, func() { in.selectRange(r) })
	} else {
		in.selectRange(r)
	}
	in.applying = false
}

// commitComposition is ItemCommitComposition, and what an insert does first: the marked text stays as text (UITextInput's unmarkText), which the engine already knows, and the composition's end applies a value the app set during it.
func (in *input) commitComposition() {
	if in == nil || in.field == 0 || ffi.GetID(in.field, sel("markedTextRange")) == 0 {
		return
	}
	in.applying = true
	ffi.Send(in.field, sel("unmarkText"))
	in.applying = false
	in.updatePlaceholder()
	in.fs.Edited(in.text())
	in.compose(false, "")
}

// insertText is ItemInsertText: replaces the current selection (or inserts at
// a collapsed caret) with text as a single native UITextInput edit obeying
// single-line, MaxLength, Readonly and Disabled rules.
func (in *input) insertText(text string) {
	if in == nil || in.field == 0 || in.fs.Config.Readonly || in.fs.Config.Disabled {
		return
	}
	f := in.field
	in.commitComposition()
	current := in.text()
	selRange, ok := in.selection()
	if !ok {
		selRange = in.fs.Selection()
	}
	edit, ok := driver.ApplyInsert(current, selRange, text, in.fs.Config)
	if !ok {
		return
	}
	begin := ffi.GetID(f, sel("beginningOfDocument"))
	var r objc.ID
	if begin != 0 {
		from := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, edit.Start)
		to := ffi.GetIDOfIDInt(f, sel("positionFromPosition:offset:"), begin, edit.End)
		if from != 0 && to != 0 {
			r = ffi.GetIDOfIDID(f, sel("textRangeFromPosition:toPosition:"), from, to)
		}
	}
	caret := driver.TextRange{Start: edit.Caret, End: edit.Caret}
	if r != 0 {
		in.applying = true
		ffi.SendIDID(f, sel("replaceRange:withText:"), r, apple.NSString(edit.Text))
		if curSel, ok := in.selection(); !ok || curSel != caret {
			in.selectRange(caret)
		}
		in.applying = false
		in.changed()
		if !in.focused {
			in.fs.SetSelection(caret)
		}
		return
	}
	// Unfocused UITextField without a text range yet: update text and tracked selection directly.
	in.applying = true
	ffi.SendID(f, selSetText, apple.NSString(edit.Value))
	in.styleLines()
	in.selectRange(caret)
	in.applying = false
	in.updatePlaceholder()
	in.fs.SetSelection(caret)
	in.fs.Edited(edit.Value)
}

// setBar makes bar the view above the editor's keyboard.
func (in *input) setBar(bar objc.ID) {
	in.bar = bar
	ffi.SendID(in.field, sel("setInputAccessoryView:"), bar)
	if ffi.GetBool(in.field, sel("isFirstResponder")) {
		ffi.Send(in.field, sel("reloadInputViews"))
	}
}

// UIKit's text alignments.
const uiAlignLeft, uiAlignCenter, uiAlignRight = 0, 1, 2

// UIKeyboardType of each core keyboard type.
var keyboards = map[driver.KeyboardType]int{
	driver.KeyboardDefault: 0, driver.KeyboardURL: 3, driver.KeyboardNumber: 4,
	driver.KeyboardPhone: 5, driver.KeyboardEmail: 7, driver.KeyboardDecimal: 8,
}

// UIReturnKeyType of each return key.
var returnKeys = map[driver.ReturnKeyType]int{
	driver.ReturnKeyDefault: 0, driver.ReturnKeyGo: 1, driver.ReturnKeySearch: 6, driver.ReturnKeySend: 7,
	driver.ReturnKeyDone: 9, driver.ReturnKeyNext: 4,
}

// UITextAutocapitalizationType of each capitalization.
var capitalizations = map[driver.AutoCapitalize]int{
	driver.AutoCapitalizeNone: 0, driver.AutoCapitalizeWords: 1, driver.AutoCapitalizeSentences: 2,
	driver.AutoCapitalizeCharacters: 3,
}

// contentTypes are UIKit's UITextContentType constants.
var contentTypes = map[driver.AutoComplete]string{
	driver.AutoCompleteUsername: "UITextContentTypeUsername", driver.AutoCompletePassword: "UITextContentTypePassword",
	driver.AutoCompleteNewPassword: "UITextContentTypeNewPassword", driver.AutoCompleteOneTimeCode: "UITextContentTypeOneTimeCode",
	driver.AutoCompleteEmail: "UITextContentTypeEmailAddress", driver.AutoCompleteTel: "UITextContentTypeTelephoneNumber",
	driver.AutoCompleteName: "UITextContentTypeName", driver.AutoCompleteGivenName: "UITextContentTypeGivenName",
	driver.AutoCompleteFamilyName: "UITextContentTypeFamilyName", driver.AutoCompleteMiddleName: "UITextContentTypeMiddleName",
	driver.AutoCompleteNickname: "UITextContentTypeNickname", driver.AutoCompleteOrganization: "UITextContentTypeOrganizationName",
	driver.AutoCompleteStreetAddress: "UITextContentTypeFullStreetAddress", driver.AutoCompleteAddressLine1: "UITextContentTypeStreetAddressLine1",
	driver.AutoCompleteAddressLine2: "UITextContentTypeStreetAddressLine2", driver.AutoCompleteCity: "UITextContentTypeAddressCity",
	driver.AutoCompleteRegion: "UITextContentTypeAddressState", driver.AutoCompletePostalCode: "UITextContentTypePostalCode",
	driver.AutoCompleteCountry: "UITextContentTypeCountryName", driver.AutoCompleteCreditCardNumber: "UITextContentTypeCreditCardNumber",
	driver.AutoCompleteCreditCardExpiration:   "UITextContentTypeCreditCardExpiration",
	driver.AutoCompleteCreditCardSecurityCode: "UITextContentTypeCreditCardSecurityCode",
	driver.AutoCompleteCreditCardName:         "UITextContentTypeCreditCardName", driver.AutoCompleteURL: "UITextContentTypeURL",
	driver.AutoCompleteBirthdate: "UITextContentTypeBirthdate",
}

func uiColor(c driver.Color) objc.ID {
	r, g, b, a := c.Components()
	return ffi.GetIDOfFloatFloatFloatFloat(objc.ID(apple.Class("UIColor")), sel("colorWithRed:green:blue:alpha:"), r, g, b, a)
}

// nsLineBreakStrategyHangulWordPriority is NSLineBreakStrategyHangulWordPriority (iOS 14+).
const nsLineBreakStrategyHangulWordPriority uint = 1 << 1

// textAttrs are UIKit's attributed-string keys, read once because the
// constants are process-wide. UIKit exports these Foundation constants from
// its umbrella framework on iOS.
var (
	textAttrsOnce sync.Once
	textAttrsVal  struct{ font, color, paragraph, language objc.ID }
)

func textAttrs() struct{ font, color, paragraph, language objc.ID } {
	textAttrsOnce.Do(func() {
		textAttrsVal = func() (a struct{ font, color, paragraph, language objc.ID }) {
			a.font = apple.Global(uikitPath, "NSFontAttributeName")
			a.color = apple.Global(uikitPath, "NSForegroundColorAttributeName")
			a.paragraph = apple.Global(uikitPath, "NSParagraphStyleAttributeName")
			a.language = apple.LanguageAttr()
			return a
		}()
	})
	return textAttrsVal
}

// newParagraph returns a paragraph style aligned as align whose lines are lineHeight tall when that is set, as a core.Text's are (apple/text.go). Korean paragraphs break lines between words as CSS's word-break: keep-all does. The caller releases it.
func newParagraph(lineHeight driver.Points, align int, language string, rtl bool) objc.ID {
	para := ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSMutableParagraphStyle")), selAlloc), sel("init"))
	ffi.SendInt(para, sel("setAlignment:"), align)
	ffi.SendInt(para, sel("setBaseWritingDirection:"), uiWritingDirection(rtl))
	if lineHeight > 0 {
		ffi.SendFloat(para, sel("setMinimumLineHeight:"), float64(lineHeight))
		ffi.SendFloat(para, sel("setMaximumLineHeight:"), float64(lineHeight))
	}
	if driver.KeepAllWords(language) {
		ffi.SendUint(para, sel("setLineBreakStrategy:"), nsLineBreakStrategyHangulWordPriority)
	}
	return para
}

func setLanguageAttr(attrs objc.ID, language string) {
	if a := textAttrs(); language != "" && a.language != 0 {
		ffi.SendIDID(attrs, sel("setObject:forKey:"), apple.NSString(driver.KeepAllLanguage(language)), a.language)
	}
}

// styleLines gives a text view's text, and what is typed or pasted into it later, the input's alignment, line height, language and letter spacing. UIKit lays a text view's lines at its font's own height otherwise, and a new text drops the paragraph style the old one had, so this goes over the whole text each time.
func styleLines(tv, font, color objc.ID, lineHeight driver.Points, align int, language string, kern driver.Points, rtl bool) {
	a := textAttrs()
	if tv == 0 || font == 0 || color == 0 || a.font == 0 || a.color == 0 || a.paragraph == 0 {
		return
	}
	para := newParagraph(lineHeight, align, language, rtl)
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), color, a.color)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	ffi.SendID(tv, sel("setTypingAttributes:"), attrs)
	if n := ffi.GetUint(ffi.GetID(tv, selText), sel("length")); n > 0 {
		storage := ffi.GetID(tv, sel("textStorage"))
		ffi.SendIDIDRange(storage, sel("addAttribute:value:range:"), a.paragraph, para, apple.NSRange{Length: n})
		apple.KernStorage(storage, n, kern)
		if a.language != 0 {
			if language != "" {
				ffi.SendIDIDRange(storage, sel("addAttribute:value:range:"), a.language, apple.NSString(driver.KeepAllLanguage(language)), apple.NSRange{Length: n})
			} else {
				ffi.SendIDRange(storage, sel("removeAttribute:range:"), a.language, apple.NSRange{Length: n})
			}
		}
	}
	ffi.Send(para, selRelease)
}

// setFieldAttributes sets a UITextField's defaultTextAttributes so both existing and typed text carry the field's font, color, language and letter spacing. Its paragraph clips the line as macOS's field cell does (macos/input.go): a paragraph style breaks by word by default, and a UITextField draws a value too long for it on as many lines as that makes while it is not being edited, cut off by its height.
func setFieldAttributes(f, font, color objc.ID, align int, language string, kern driver.Points, rtl bool) {
	a := textAttrs()
	if f == 0 || font == 0 || color == 0 || a.font == 0 || a.color == 0 {
		return
	}
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), color, a.color)
	if a.paragraph != 0 {
		para := newParagraph(0, align, language, rtl)
		// The value ends in an ellipsis at the field's edge while it is not being edited, as UITextField's own does: clipping only keeps it on one line, and UIKit draws a clipped line on past the field's text rect, under its padding and beyond its edge.
		ffi.SendInt(para, sel("setLineBreakMode:"), nsLineBreakByTruncatingTail)
		ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
		ffi.Send(para, selRelease)
	}
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	ffi.SendID(f, sel("setDefaultTextAttributes:"), attrs)
}

// setPlaceholderLabel sets a text view's placeholder label, its lines as tall as the text view's, in its language and letter spacing.
func setPlaceholderLabel(label objc.ID, text string, font objc.ID, color driver.Color, lineHeight driver.Points, align int, language string, kern driver.Points, rtl bool) {
	a := textAttrs()
	if (lineHeight <= 0 && language == "" && kern == 0) || a.font == 0 || a.color == 0 || a.paragraph == 0 {
		ffi.SendID(label, selSetText, apple.NSString(text))
		return
	}
	para := newParagraph(lineHeight, align, language, rtl)
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), uiColor(color), a.color)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	str := ffi.GetIDOfIDID(ffi.GetID(objc.ID(apple.Class("NSAttributedString")), selAlloc), sel("initWithString:attributes:"), apple.NSString(text), attrs)
	ffi.SendID(label, sel("setAttributedText:"), str)
	ffi.Send(str, selRelease)
	ffi.Send(para, selRelease)
}

// setPlaceholder gives a field its placeholder in its font, color, language, letter spacing, alignment and direction.
func setPlaceholder(f objc.ID, text string, font objc.ID, color driver.Color, language string, kern driver.Points, align int, rtl bool) {
	a := textAttrs()
	if a.font == 0 || a.color == 0 {
		ffi.SendID(f, sel("setPlaceholder:"), apple.NSString(text))
		return
	}
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), uiColor(color), a.color)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	if a.paragraph != 0 {
		para := newParagraph(0, align, language, rtl)
		ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
		ffi.Send(para, selRelease)
	}
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	str := ffi.GetIDOfIDID(ffi.GetID(objc.ID(apple.Class("NSAttributedString")), selAlloc), sel("initWithString:attributes:"), apple.NSString(text), attrs)
	ffi.SendID(f, sel("setAttributedPlaceholder:"), str)
	ffi.Send(str, selRelease)
}

// configure is ItemInput.
func (v *view) configure(c *driver.InputConfig) {
	in := v.input
	if inputConfigContentOnly(in.configured, in.fs.Config, *c) {
		in.fs.Config = *c
		v.inset = c.Content
		ffi.Send(v.native, selSetNeedsLayout)
		return
	}
	if c.Multiline != in.multiline {
		focused := in.focused
		if focused {
			ffi.Send(in.field, selResign)
		}
		v.setEditor(c.Multiline)
		if focused {
			ffi.Send(in.field, selBecomeFirst)
		}
	}
	in.fs.Config = *c
	in.configured = true
	f := in.field
	font := apple.Font(c.Style.Font)
	ffi.SendID(f, selSetFont, objc.ID(font))
	ffi.SendID(f, selSetTextColor, uiColor(c.Style.Color))
	align := uiTextAlignment(c.Style.Align, c.Style.RTL)
	lang := c.Style.Font.Language
	ffi.SendInt(f, selSetTextAlignment, align)
	placeholder := c.Style.Color.Faded(0.5)
	if c.PlaceholderColor != 0 {
		placeholder = c.PlaceholderColor
	}
	if in.multiline {
		ffi.SendBool(f, sel("setShowsVerticalScrollIndicator:"), !c.HideIndicator)
		ffi.SendBool(f, sel("setShowsHorizontalScrollIndicator:"), false)
		ffi.SendID(in.label, selSetFont, objc.ID(font))
		ffi.SendID(in.label, selSetTextColor, uiColor(placeholder))
		ffi.SendInt(in.label, selSetTextAlignment, align)
		setPlaceholderLabel(in.label, c.Placeholder, objc.ID(font), placeholder, c.Style.LineHeight, align, lang, c.Style.LetterSpacing, c.Style.RTL)
		styleLines(f, objc.ID(font), uiColor(c.Style.Color), c.Style.LineHeight, align, lang, c.Style.LetterSpacing, c.Style.RTL)
		ffi.SendBool(f, sel("setEditable:"), !c.Readonly && !c.Disabled)
		ffi.SendBool(f, sel("setSelectable:"), !c.Disabled)
		in.lift = 0
		if c.Style.LineHeight > 0 {
			natural := ffi.GetFloat(objc.ID(font), sel("ascender")) - ffi.GetFloat(objc.ID(font), sel("descender"))
			in.lift = (float64(c.Style.LineHeight) - natural) / 2
		}
		// The lift comes off the top padding and goes below the text, so the text scrolls as far; UIKit takes no negative inset, so inputLayout raises the text view by what the top padding lacks.
		p := c.Padding
		sendEdgeInsets(f, sel("setTextContainerInset:"), edgeInsets{Top: max(float64(p.Top)-in.lift, 0), Left: float64(p.Left),
			Bottom: max(float64(p.Bottom)+in.lift, 0), Right: float64(p.Right)})
	} else {
		setFieldAttributes(f, objc.ID(font), uiColor(c.Style.Color), align, lang, c.Style.LetterSpacing, c.Style.RTL)
		ffi.SendInt(f, selSetTextAlignment, align)
		setPlaceholder(f, c.Placeholder, objc.ID(font), placeholder, lang, c.Style.LetterSpacing, align, c.Style.RTL)
		ffi.SendBool(f, selSetEnabled, !c.Disabled)
		// A read-only field still takes the focus, so the user can select and copy its text, but with no keyboard: an empty view is its input view, and shouldChange refuses every edit.
		if c.Readonly != (ffi.GetID(f, sel("inputView")) != 0) {
			var none objc.ID
			if c.Readonly {
				none = ffi.GetID(objc.ID(apple.Class("UIView")), selNew)
			}
			ffi.SendID(f, sel("setInputView:"), none)
			if none != 0 {
				ffi.Send(none, selRelease)
			}
			if ffi.GetBool(f, sel("isFirstResponder")) {
				ffi.Send(f, sel("reloadInputViews"))
			}
		}
	}
	apple.Release(font)
	ffi.SendBool(f, selSetSecure, c.Masked && !c.Multiline)
	ffi.SendInt(f, selSetKeyboardType, keyboards[c.KeyboardType])
	ffi.SendInt(f, sel("setReturnKeyType:"), returnKeys[c.ReturnKey])
	ffi.SendInt(f, sel("setAutocapitalizationType:"), capitalizations[c.AutoCapitalize])
	correction := 0 // default
	if c.NoAutoCorrect {
		correction = 1
	}
	ffi.SendInt(f, sel("setAutocorrectionType:"), correction)
	ffi.SendInt(f, sel("setKeyboardAppearance:"), int(c.KeyboardAppearance))
	var contentType objc.ID
	if name := contentTypes[c.AutoComplete]; name != "" {
		contentType = apple.Global(uikitPath, name)
	} else if c.AutoComplete == driver.AutoCompleteOff {
		contentType = apple.NSString("")
	}
	ffi.SendID(f, sel("setTextContentType:"), contentType)
	if tint := inputTintColor(*c); tint != 0 {
		ffi.SendID(f, sel("setTintColor:"), uiColor(tint))
	} else {
		ffi.SendID(f, sel("setTintColor:"), objc.ID(0))
	}
	in.updatePlaceholder()
	v.inset = c.Content
	ffi.Send(v.native, selSetNeedsLayout)
}

func inputLayout(self objc.ID, cmd objc.SEL) {
	apple.Super(self, cmd)
	v := views[self]
	// UIKit can lay out a view an outgoing transition still holds after the engine has unmounted it.
	if v == nil || v.input == nil {
		return
	}
	in, box := v.input, v.inset
	frame := apple.Rect(float64(box.Origin.X), float64(box.Origin.Y), float64(box.Size.Width), float64(box.Size.Height))
	if in.multiline {
		// The text view fills the padding box, its text inset by the
		// padding, so its indicator runs along the edges and the text
		// scrolls under the padding.
		p := in.fs.Config.Padding
		up := max(in.lift-float64(p.Top), 0)
		ffi.SendRect(in.field, selSetFrame, apple.Rect(float64(box.Origin.X-p.Left), float64(box.Origin.Y-p.Top)-up,
			float64(box.Size.Width+p.Left+p.Right), float64(box.Size.Height+p.Top+p.Bottom)+up))
	} else {
		ffi.SendRect(in.field, selSetFrame, frame)
	}
	if in.label != 0 {
		fit := ffi.GetSizeOfSize(in.label, sel("sizeThatFits:"), apple.CGSize{Width: frame.Size.Width, Height: 1e7})
		frame.Size.Height = min(fit.Height, frame.Size.Height+in.lift)
		frame.Origin.Y -= in.lift
		ffi.SendRect(in.label, selSetFrame, frame)
	}
}

func (in *input) scrollMetrics() (offset driver.Point, maxY driver.Points) {
	if !in.multiline || in.field == 0 {
		return driver.Point{}, 0
	}
	start, end := scrollLimits(in.field)
	off := ffi.GetPoint(in.field, sel("contentOffset"))
	offset = driver.Point{
		X: driver.Points(off.X - start.X),
		Y: driver.Points(off.Y - start.Y),
	}
	if in.text() == "" {
		return offset, 0
	}
	maxY = driver.Points(max(end.Y-start.Y, 0))
	return offset, maxY
}

func (in *input) didScroll() {
	if in == nil || !in.multiline {
		return
	}
	in.reportScroll(false)
}

func (in *input) reportScroll(force bool) {
	if in == nil || !in.multiline || in.field == 0 {
		return
	}
	v := views[in.field]
	if v == nil || v.surface == nil {
		return
	}
	offset, maxY := in.scrollMetrics()
	if !force && in.scrollReported && offset == in.lastScroll && maxY == in.lastScrollMax && in.scrollApplied == in.lastScrollApplied {
		return
	}
	in.scrollReported = true
	in.lastScroll = offset
	in.lastScrollMax = maxY
	in.lastScrollApplied = in.scrollApplied
	frame := ffi.GetRect(v.native, selBounds).Size
	v.report(driver.Event{
		Kind:  driver.EventScroll,
		Point: offset,
		Size:  driver.Size{Width: driver.Points(frame.Width), Height: driver.Points(frame.Height) + maxY},
		Count: in.scrollApplied,
	})
}

func (v *view) scrollInputTo(p driver.Point, animated bool) {
	in := v.input
	if in == nil || !in.multiline || in.field == 0 {
		return
	}
	in.scrollApplied++
	ffi.Send(v.native, sel("layoutIfNeeded"))
	ffi.Send(in.field, sel("layoutIfNeeded"))
	start, end := scrollLimits(in.field)
	cur := ffi.GetPoint(in.field, sel("contentOffset"))
	to := apple.CGPoint{
		X: min(max(start.X+float64(p.X), start.X), end.X),
		Y: min(max(start.Y+float64(p.Y), start.Y), end.Y),
	}
	ffi.SendPointBool(in.field, sel("setContentOffset:animated:"), to, animated)
	if (!animated || cur == to) && in.lastScrollApplied != in.scrollApplied {
		in.reportScroll(true)
	}
}

// nsLineBreakByTruncatingTail is NSLineBreakByTruncatingTail.
const nsLineBreakByTruncatingTail = 4
