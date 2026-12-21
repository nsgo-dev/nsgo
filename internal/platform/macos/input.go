//go:build darwin && !ios

package macos

import (
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// Text inputs follow NSH's: a borderless NSTextField (NSSecureTextField
// when masked) for a single line, or an NSTextView in an NSScrollView
// when multiline, at the content box inside the input's view, which
// draws the decoration. A text view has no placeholder, so a label under
// it shows one while the text is empty.
//
// AppKit edits a field with the window's shared field editor, whose
// delegate is the field: the field classes hear each change before it
// happens (maxLength, OnKeyPress), the selection, and the key binding
// commands (Return, Escape). The text view is its own delegate.
// field.State turns what they hear into NSH's events, and holds a value
// the app sets while an input method composes (the editor's marked
// text) until the composition ends.

// input is an input view's editor and what it tracks.
type input struct {
	fs         field.State
	field      objc.ID // the responder: an NSTextField or an NSTextView
	host       objc.ID // what is placed: the field, or the text view's scroll view
	label      objc.ID // a text view's placeholder
	lift       float64 // placeholder's lift to match the baselines of core.Text
	editorLift float64
	multiline  bool
	masked     bool
	focused    bool
	embedded   bool // in a host's view, whose app's accent is the host's
	// applying is a change made here, clipping an insertion cut to
	// maxLength, editing an edit allowed and not reported yet, focusing a
	// field taking the focus, caretAtEnd a programmatic focus placing the
	// caret at the end.
	applying, clipping, editing, focusing, caretAtEnd bool
	keyMods                                           uint // of the key a text view handles
	pendingSelection                                  *driver.TextRange
	// Multiline scrolling: applied counts ItemScrollTo commands applied; lastScroll* deduplicate bounds-change notifications.
	scrollApplied     uint32
	lastScroll        driver.Point
	lastScrollMax     driver.Points
	lastScrollApplied uint32
	scrollReported    bool
}

var (
	selCurrentEditor       = sel("currentEditor")
	selString              = sel("string")
	selSetStringText       = sel("setString:")
	selSelectedRange       = sel("selectedRange")
	selSetSelRange         = sel("setSelectedRange:")
	selHasMarkedText       = sel("hasMarkedText")
	selMarkedRange         = sel("markedRange")
	selShouldChange        = sel("textView:shouldChangeTextInRange:replacementString:")
	selDidChangeSel        = sel("textViewDidChangeSelection:")
	selFirstResponder      = sel("firstResponder")
	selLength              = sel("length")
	selUnmarkText          = sel("unmarkText")
	selInputContext        = sel("inputContext")
	selDiscardMarkedText   = sel("discardMarkedText")
	selFirstRectForRange   = sel("firstRectForCharacterRange:actualRange:")
	selDoCommand           = sel("textView:doCommandBySelector:")
	selControlCommand      = sel("control:textView:doCommandBySelector:")
	selInsertNewline       = sel("insertNewline:")
	selInsertNLIgnore      = sel("insertNewlineIgnoringFieldEditor:")
	selInsertLineBreak     = sel("insertLineBreak:")
	selCancelOperation     = sel("cancelOperation:")
	selInsertTab           = sel("insertTab:")
	selInsertBacktab       = sel("insertBacktab:")
	selInsertTabIgnore     = sel("insertTabIgnoringFieldEditor:")
	selDeleteBackward      = sel("deleteBackward:")
	selSetDefaultParagraph = sel("setDefaultParagraphStyle:")
	selSetTypingAttributes = sel("setTypingAttributes:")
	selTextStorage         = sel("textStorage")
	selAddAttribute        = sel("addAttribute:value:range:")

	classField, classSecureField, classTextView, classSecureEditor, classSecureFieldCell, classPlaceholderLabel objc.Class

	selResetCursorRects = sel("resetCursorRects")
	selInputDidScroll   = sel("nsgoInputDidScroll:")
)

// nsNotFound is NSNotFound: no range to replace or no marked range.
const nsNotFound = uint(1<<63 - 1)

var (
	boundsDidChangeNoteOnce sync.Once
	boundsDidChangeNoteVal  objc.ID
)

func boundsDidChangeNote() objc.ID {
	boundsDidChangeNoteOnce.Do(func() {
		boundsDidChangeNoteVal = func() objc.ID {
			return apple.Global("/System/Library/Frameworks/AppKit.framework/AppKit", "NSViewBoundsDidChangeNotification")
		}()
	})
	return boundsDidChangeNoteVal
}

// registerInput registers the field and text view classes.
func registerInput() {
	if classField != 0 {
		return
	}
	fieldMethods := []objc.MethodDef{
		{Cmd: sel("controlTextDidChange:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputOf(self).changed() }},
		// The field editor tells its field of marked text too, which the
		// field does not pass on as controlTextDidChange:.
		{Cmd: sel("textDidChange:"), Fn: func(self objc.ID, cmd objc.SEL, note objc.ID) {
			apple.SuperID(self, cmd, note)
			inputOf(self).changed()
		}},
		{Cmd: sel("textDidEndEditing:"), Fn: func(self objc.ID, cmd objc.SEL, note objc.ID) {
			// AppKit notifies the control delegate before it finishes ending the edit.
			apple.SuperID(self, cmd, note)
			if in := inputOf(self); in != nil {
				in.restyleField()
			}
		}},
		{Cmd: sel("controlTextDidEndEditing:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			in := inputOf(self)
			if in == nil {
				return
			}
			if !in.stillEditing() {
				in.focusChanged(false)
				return
			}
			// The field editor posts this from resignFirstResponder, still
			// the window's first responder: ask again once the focus moved.
			apple.OnMain(func() {
				if v := views[in.field]; v != nil && v.input == in && !in.stillEditing() {
					in.focusChanged(false)
				}
			})
		}},
		{Cmd: sel("becomeFirstResponder"), Fn: fieldFocused},
		{Cmd: selControlCommand, Fn: func(self objc.ID, _ objc.SEL, _, tv objc.ID, cmd objc.SEL) bool {
			return inputOf(self).command(tv, cmd)
		}},
		{Cmd: selShouldChange, Fn: fieldShouldChange},
		{Cmd: selDidChangeSel, Fn: fieldSelectionChanged},
		{Cmd: selResetCursorRects, Fn: func(objc.ID, objc.SEL) {}},
		{Cmd: sel("didAddSubview:"), Fn: inheritLayoutDirection},
	}
	registerPaste()
	fieldMethods = append(fieldMethods, contextMenuMethods(inputOf)...)
	delegate := []*objc.Protocol{ffi.GetProtocol("NSTextFieldDelegate")}
	classField = register("NsgoField", apple.Class("NSTextField"), delegate, fieldMethods)
	classSecureField = register("NsgoSecureField", apple.Class("NSSecureTextField"), delegate, fieldMethods)
	classPlaceholderLabel = register("NsgoPlaceholderLabel", apple.Class("NSTextField"), nil, []objc.MethodDef{
		{Cmd: sel("didAddSubview:"), Fn: inheritLayoutDirection},
	})
	classSecureEditor = register("NsgoSecureEditor", apple.Class("NSSecureTextView"), nil, slices.Concat(editorCursor(), pasteEditorMethods()))
	classSecureFieldCell = register("NsgoSecureFieldCell", apple.Class("NSSecureTextFieldCell"), nil, editorAccessMethods(true))
	classTextView = register("NsgoTextView", apple.Class("NSTextView"),
		[]*objc.Protocol{ffi.GetProtocol("NSTextViewDelegate")}, slices.Concat(editorCursor(), editorAccessMethods(false), []objc.MethodDef{
			{Cmd: sel("textDidChange:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputOf(self).changed() }},
			{Cmd: selShouldChange, Fn: func(self objc.ID, _ objc.SEL, tv objc.ID, r apple.NSRange, repl objc.ID) bool {
				return inputOf(self).shouldChange(tv, r, repl)
			}},
			{Cmd: selDidChangeSel, Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				inputOf(self).selectionMoved()
			}},
			{Cmd: selDoCommand, Fn: func(self objc.ID, _ objc.SEL, tv objc.ID, cmd objc.SEL) bool {
				return inputOf(self).command(tv, cmd)
			}},
			{Cmd: sel("textContainerOrigin"), Fn: func(self objc.ID, _ objc.SEL) apple.CGPoint {
				in := inputOf(self)
				if in == nil {
					return apple.CGPoint{}
				}
				p := in.fs.Config.Padding
				return apple.CGPoint{X: float64(p.Left), Y: float64(p.Top) - in.editorLift}
			}},
			{Cmd: sel("keyDown:"), Fn: func(self objc.ID, cmd objc.SEL, event objc.ID) {
				in := inputOf(self)
				if in != nil {
					if v := views[in.field]; v != nil {
						defer v.surface.measuring(false)()
					}
					in.keyMods = ffi.GetUint(event, sel("modifierFlags"))
				}
				apple.SuperID(self, cmd, event)
				if in != nil {
					in.keyMods = 0
				}
			}},
			{Cmd: sel("becomeFirstResponder"), Fn: func(self objc.ID, cmd objc.SEL) bool {
				ok := apple.SuperGetBool(self, cmd)
				if ok {
					inputOf(self).focusChanged(true)
				}
				return ok
			}},
			{Cmd: sel("resignFirstResponder"), Fn: func(self objc.ID, cmd objc.SEL) bool {
				in := inputOf(self)
				in.commitMarked(self)
				ok := apple.SuperGetBool(self, cmd)
				if ok {
					in.focusChanged(false)
				}
				return ok
			}},
			{Cmd: selUnmarkText, Fn: func(self objc.ID, cmd objc.SEL) {
				apple.Super(self, cmd)
				inputOf(self).compositionChanged()
			}},
			{Cmd: selFirstRectForRange, Fn: firstRectForCharacterRange},
			{Cmd: sel("acceptsFirstMouse:"), Fn: func(objc.ID, objc.SEL, objc.ID) bool { return true }},
			{Cmd: sel("paste:"), Fn: func(self objc.ID, cmd objc.SEL, sender objc.ID) {
				if pasteInto(self) {
					apple.SuperID(self, cmd, sender)
				}
			}},
			{Cmd: sel("pasteAsPlainText:"), Fn: func(self objc.ID, cmd objc.SEL, sender objc.ID) {
				if pasteInto(self) {
					apple.SuperID(self, cmd, sender)
				}
			}},
			{Cmd: sel("validateUserInterfaceItem:"), Fn: validatePaste},
			{Cmd: selInputDidScroll, Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { inputOf(self).didScroll() }},
		}, contextMenuMethods(inputOf)))
}

// editorCursor keeps a text view from setting the cursor, which is the
// surface's (updateCursor): AppKit sets the I-beam from the view's tracking
// area, its cursor rects and the moves a first responder hears, wherever
// the mouse is over it, overlays above it or not.
func editorCursor() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("addTrackingArea:"), Fn: func(objc.ID, objc.SEL, objc.ID) {}},
		{Cmd: selResetCursorRects, Fn: func(objc.ID, objc.SEL) {}},
		{Cmd: sel("mouseMoved:"), Fn: func(objc.ID, objc.SEL, objc.ID) {}},
		{Cmd: sel("cursorUpdate:"), Fn: cursorUpdate},
	}
}

// quietEditor does for the field editor what the field's class cannot:
// AppKit makes a secure field's, which becomes NSGo's as it comes, and the
// clip view around it with a cursor rect.
func (in *input) quietEditor() {
	e := ffi.GetID(in.field, selCurrentEditor)
	if e == 0 {
		return
	}
	if ffi.GetID(e, sel("class")) == objc.ID(apple.Class("NSSecureTextView")) {
		loadSetClass()
		ffi.ObjectSetClass(e, classSecureEditor)
		areas := ffi.GetID(e, sel("trackingAreas"))
		for i := ffi.GetInt(areas, sel("count")) - 1; i >= 0; i-- {
			ffi.SendID(e, sel("removeTrackingArea:"), ffi.GetIDOfInt(areas, sel("objectAtIndex:"), i))
		}
	}
	if clip := ffi.GetID(e, selSuperview); ffi.GetBoolOfSel(clip, sel("respondsToSelector:"), sel("setDocumentCursor:")) {
		ffi.SendID(clip, sel("setDocumentCursor:"), objc.ID(0))
	}
}

// inputOf returns the input of a field or text view, or nil.
func inputOf(editor objc.ID) *input {
	if v := views[editor]; v != nil {
		return v.input
	}
	return nil
}

// showsIBeam reports whether the cursor over hit, a view of the input, is
// the I-beam: its text selects, and hit is not the text view's scroll bar.
func (in *input) showsIBeam(hit objc.ID) bool {
	if in.multiline {
		return ffi.GetBool(in.field, sel("isSelectable")) &&
			!ffi.GetBoolOfClass(hit, sel("isKindOfClass:"), apple.Class("NSScroller"))
	}
	return ffi.GetBool(in.field, sel("isEnabled"))
}

// isEditor reports whether n is v's editor, which keeps its presses.
func (v *view) isEditor(n objc.ID) bool { return v.input != nil && v.input.field == n }

// newInput makes an input view's editor.
func (v *view) newInput() {
	v.input = &input{fs: field.State{ID: v.id, Dispatch: v.surface.engine.Dispatch}, embedded: v.surface.embedded}
	v.setEditor(false, false)
}

// setEditor replaces an input's editor, keeping its text.
func (v *view) setEditor(multiline, masked bool) {
	registerInput()
	in := v.input
	text := ""
	if in.field != 0 {
		text = in.text()
		in.stopObservingScroll()
		ffi.Send(in.host, selRemoveFromSuperview)
		delete(views, in.field)
		delete(views, in.host)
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
	// The editor goes under the children already there, such as a scroll bar's host, in the view that holds them (a clip holder once one is installed).
	children := v.children()
	var firstChild objc.ID
	subs := ffi.GetID(children, sel("subviews"))
	if ffi.GetInt(subs, sel("count")) > 0 {
		firstChild = ffi.GetIDOfInt(subs, sel("objectAtIndex:"), 0)
	}
	const below = -1
	addUnder := func(sub objc.ID) {
		if firstChild != 0 {
			ffi.SendIDIntID(children, selAddSubviewPositioned, sub, below, firstChild)
		} else {
			ffi.SendID(children, selAddSubview, sub)
		}
	}
	if multiline {
		scroll, tv := newMultilineEditor()
		label := ffi.GetIDOfID(objc.ID(classPlaceholderLabel), sel("labelWithString:"), apple.NSString(""))
		ffi.SendBool(label, selSetHidden, true)
		// The placeholder is the text view's AXPlaceholderValue, so its drawn label is no element; the label's cell answers for it, so both stand down (accessibilityHidden leaves it in the tree VoiceOver walks).
		ffi.SendBool(label, selSetAccessibilityElement, false)
		ffi.SendBool(ffi.GetID(label, sel("cell")), selSetAccessibilityElement, false)
		ffi.SendBool(ffi.GetID(label, sel("cell")), sel("setWraps:"), true)
		addUnder(label)
		in.field, in.host, in.label = tv, scroll, label
	} else {
		class := classField
		if masked {
			class = classSecureField
		}
		f := ffi.GetID(objc.ID(class), selNew)
		// A secure field keeps AppKit's secure field editor: its cell only takes the input's accessibility (editorAccessMethods).
		cellClass := classFieldCell
		if masked {
			cellClass = classSecureFieldCell
		}
		loadSetClass()
		ffi.ObjectSetClass(ffi.GetID(f, sel("cell")), cellClass)
		ffi.SendBool(f, sel("setBezeled:"), false)
		ffi.SendBool(f, sel("setBordered:"), false)
		ffi.SendBool(f, sel("setDrawsBackground:"), false)
		ffi.SendInt(f, sel("setFocusRingType:"), 1)
		ffi.SendBool(f, sel("setAllowsEditingTextAttributes:"), false)
		ffi.SendID(f, selSetDelegate, f)
		cell := ffi.GetID(f, sel("cell"))
		ffi.SendBool(cell, sel("setScrollable:"), true)
		ffi.SendBool(cell, sel("setWraps:"), false)
		// Not single-line mode: it replaces pasted line breaks in a second
		// edit, which shouldChange does at once.
		ffi.SendInt(cell, sel("setLineBreakMode:"), 2) // clipping
		in.field, in.host = f, f
	}
	in.multiline, in.masked = multiline, masked && !multiline
	addUnder(in.host)
	ffi.Send(in.host, selRelease)
	views[in.field], views[in.host] = v, v
	if v.surface != nil {
		v.surface.directTree(v.native)
	}
	if in.multiline {
		in.startObservingScroll()
	}
	if text != "" {
		in.replaceText(text)
	}
}

// newMultilineEditor returns a scroll view and its text view, which the
// scroll view keeps. The text view starts at the scroll view's content
// size: it follows the width as it changes, keeping the difference it
// starts with, and its container follows it.
func newMultilineEditor() (scroll, tv objc.ID) {
	scroll = ffi.GetID(objc.ID(apple.Class("NSScrollView")), selNew)
	ffi.SendInt(scroll, sel("setBorderType:"), 0)
	ffi.SendBool(scroll, sel("setDrawsBackground:"), false)
	ffi.SendBool(scroll, sel("setHasVerticalScroller:"), true)
	ffi.SendBool(scroll, sel("setAutohidesScrollers:"), true)
	tv = ffi.GetIDOfRect(ffi.GetID(objc.ID(classTextView), selAlloc), sel("initWithFrame:"), apple.CGRect{Size: ffi.GetSize(scroll, sel("contentSize"))})
	ffi.SendSize(tv, sel("setMinSize:"), apple.CGSize{Width: 0, Height: 0})
	ffi.SendSize(tv, sel("setMaxSize:"), apple.CGSize{Width: 1e7, Height: 1e7})
	ffi.SendBool(tv, sel("setVerticallyResizable:"), true)
	ffi.SendBool(tv, sel("setHorizontallyResizable:"), false)
	ffi.SendUint(tv, sel("setAutoresizingMask:"), uint(2)) // width sizable
	ffi.SendBool(tv, sel("setDrawsBackground:"), false)
	ffi.SendBool(tv, sel("setRichText:"), false)
	ffi.SendBool(tv, sel("setImportsGraphics:"), false)
	ffi.SendBool(tv, sel("setAllowsUndo:"), true)
	ffi.SendSize(tv, sel("setTextContainerInset:"), apple.CGSize{})
	container := ffi.GetID(tv, sel("textContainer"))
	ffi.SendFloat(container, sel("setLineFragmentPadding:"), 0.0)
	ffi.SendBool(container, sel("setWidthTracksTextView:"), true)
	ffi.SendID(tv, selSetDelegate, tv)
	ffi.SendID(scroll, sel("setDocumentView:"), tv)
	ffi.SendID(scroll, sel("setDocumentCursor:"), objc.ID(0))
	ffi.Send(tv, selRelease)
	return scroll, tv
}

// editor is the text view that edits now: the field editor while a
// field is edited, or the text view.
func (in *input) editor() objc.ID {
	if in.multiline {
		return in.field
	}
	return ffi.GetID(in.field, selCurrentEditor)
}

// stillEditing reports whether a field's editor still has the keyboard
// focus. AppKit tells a field reopened in a dialog that its editing ended
// as it lays the field out, while it goes on editing: no blur.
func (in *input) stillEditing() bool {
	e := in.editor()
	w := ffi.GetID(in.field, selWindow)
	return e != 0 && w != 0 && ffi.GetID(w, sel("firstResponder")) == e
}

func (in *input) text() string {
	if e := in.editor(); e != 0 {
		return apple.GoString(ffi.GetID(e, selString))
	}
	return apple.GoString(ffi.GetID(in.field, selStringValue))
}

// markedText is what an input method composes in the editor, if it does.
func (in *input) markedText() (string, bool) {
	e := in.editor()
	if e == 0 || !ffi.GetBool(e, selHasMarkedText) {
		return "", false
	}
	r := ffi.GetRange(e, selMarkedRange)
	s := ffi.GetID(e, selString)
	if r.Length == 0 || r.Location+r.Length > ffi.GetUint(s, selLength) {
		return "", false
	}
	return apple.GoString(ffi.GetIDOfRange(s, sel("substringWithRange:"), r)), true
}

func (in *input) setText(text string) {
	ns := apple.NSString(text)
	switch e := in.editor(); {
	case in.multiline:
		ffi.SendID(in.field, selSetStringText, ns)
	case e != 0:
		// The field takes the editor's text when editing ends; a new string loses the editor's font, color and language.
		ffi.SendID(e, selSetStringText, ns)
		ffi.SendID(e, selSetFont, ffi.GetID(in.field, sel("font")))
		ffi.SendID(e, selSetTextColor, ffi.GetID(in.field, sel("textColor")))
		if !in.masked {
			in.styleFieldEditor(e)
		}
	default:
		c := &in.fs.Config
		setFieldText(in.field, text, ffi.GetID(in.field, sel("font")), ffi.GetID(in.field, sel("textColor")), nsTextAlignment(c.Style.Align, c.Style.RTL), c.Style.Font.Language, c.Style.LetterSpacing, c.Style.RTL, in.masked)
	}
}

// selection is the editor's selection, if it has one: a field has one
// only while it is edited.
func (in *input) selection() (driver.TextRange, bool) {
	e := in.editor()
	if e == 0 {
		return driver.TextRange{}, false
	}
	r := ffi.GetRange(e, selSelectedRange)
	if r.Location == nsNotFound {
		return driver.TextRange{}, false
	}
	return driver.TextRange{Start: int(r.Location), End: int(r.Location + r.Length)}, true
}

// selectRange selects r, clamped to the text, if the editor is there.
func (in *input) selectRange(r driver.TextRange) bool {
	e := in.editor()
	if e == 0 {
		return false
	}
	n := int(ffi.GetUint(ffi.GetID(e, selString), selLength))
	start := min(max(r.Start, 0), n)
	end := min(max(r.End, start), n)
	ffi.SendRange(e, selSetSelRange, apple.NSRange{Location: uint(start), Length: uint(end - start)})
	return true
}

// replaceText sets the text without reporting it, keeping the caret
// where it was, at the end if it was there. The caret it leaves is the
// app's, not the user's: a selection the app sets with the text lands
// after it, and reporting this one would undo it.
func (in *input) replaceText(text string) {
	old := driver.UTF16Len(in.text())
	caret, ok := in.selection()
	in.applying = true
	in.setText(text)
	in.styleLines()
	if ok {
		n := driver.UTF16Len(text)
		at := min(caret.End, n)
		if caret.End >= old {
			at = n
		}
		in.selectRange(driver.TextRange{Start: at, End: at})
	}
	in.applying = false
	in.updatePlaceholder()
	if r, ok := in.selection(); ok {
		in.fs.SetSelection(r)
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
	in.setLineStyle(objc.ID(font), nsColor(c.Style.Color), c.Style.LineHeight, nsTextAlignment(c.Style.Align, c.Style.RTL), c.Style.Font.Language, c.Style.LetterSpacing, c.Style.RTL)
}

// restyleField applies deferred alignment and writing direction and gives a field's text its language and letter spacing again once editing ends, as the field takes the field editor's text without them.
func (in *input) restyleField() {
	c := &in.fs.Config
	if in.multiline || in.editor() != 0 {
		return
	}
	align := nsTextAlignment(c.Style.Align, c.Style.RTL)
	if ffi.GetInt(in.field, sel("alignment")) != align {
		ffi.SendInt(in.field, selSetAlignment, align)
	}
	writing := nsWritingDirection(c.Style.RTL)
	cell := ffi.GetID(in.field, sel("cell"))
	if ffi.GetInt(cell, sel("baseWritingDirection")) != writing {
		ffi.SendInt(cell, selSetWritingDirection, writing)
	}
	if in.masked || (c.Style.Font.Language == "" && c.Style.LetterSpacing == 0) {
		return
	}
	if cur := apple.GoString(ffi.GetID(in.field, selStringValue)); cur != "" {
		setFieldText(in.field, cur, ffi.GetID(in.field, sel("font")), ffi.GetID(in.field, sel("textColor")), align, c.Style.Font.Language, c.Style.LetterSpacing, c.Style.RTL, false)
	}
}

// styleFieldEditor applies the single-line field's font, color, language and letter spacing to its active field editor's typing attributes and text storage.
func (in *input) styleFieldEditor(e objc.ID) {
	c := &in.fs.Config
	font := apple.Font(c.Style.Font)
	defer apple.Release(font)
	styleFieldEditor(e, objc.ID(font), nsColor(c.Style.Color), nsTextAlignment(c.Style.Align, c.Style.RTL), c.Style.Font.Language, c.Style.LetterSpacing, c.Style.RTL)
}

func (in *input) updatePlaceholder() {
	if in.label != 0 {
		ffi.SendBool(in.label, selSetHidden, in.fs.Config.Placeholder == "" || in.text() != "")
	}
}

// changed reports the user's edit. A composition that starts or changes
// is reported before the text holding it, one that ends after the text it
// committed, as browsers order them.
func (in *input) changed() {
	if in == nil {
		return
	}
	in.updatePlaceholder()
	in.editing = false
	if in.applying {
		return
	}
	marked, composing := in.markedText()
	if composing {
		in.compose(true, marked)
	}
	in.fs.Edited(in.text())
	if !composing {
		in.compositionChanged()
	}
	in.selectionChanged()
	in.caretMoved()
}

// selectionMoved also reports edits made without textDidChange, such as marking text or dropping it by marking nothing.
func (in *input) selectionMoved() {
	if in == nil {
		return
	}
	if _, ok := in.markedText(); (ok || in.fs.Composing()) && !in.applying && in.text() != in.fs.Known() {
		in.changed()
		return
	}
	in.compositionChanged()
	in.selectionChanged()
	in.caretMoved()
}

// compositionChanged follows the editor's marked text, once its edits are
// reported.
func (in *input) compositionChanged() {
	if in == nil || in.applying || in.editing || in.fs.Known() != in.text() {
		return
	}
	marked, composing := in.markedText()
	in.compose(composing, marked)
}

func (in *input) compose(composing bool, marked string) {
	if value, apply := in.fs.Compose(composing, marked, nil, in.text()); apply {
		in.replaceText(value)
	}
}

// commitMarked commits any marked text the editor still composes, ends the input method's session so it does not linger or drop the text on focus loss, and reports the committed text before ending the composition.
func (in *input) commitMarked(e objc.ID) {
	if in == nil || e == 0 || !ffi.GetBool(e, selHasMarkedText) {
		return
	}
	r := ffi.GetRange(e, selMarkedRange)
	in.applying = true
	ffi.Send(e, selUnmarkText)
	if ic := ffi.GetID(e, selInputContext); ic != 0 {
		ffi.Send(ic, selDiscardMarkedText)
	}
	if r.Location != nsNotFound && r.Length > 0 {
		n := ffi.GetUint(ffi.GetID(e, selString), selLength)
		end := min(r.Location+r.Length, n)
		ffi.SendRange(e, selSetSelRange, apple.NSRange{Location: end})
	}
	in.applying = false
	in.updatePlaceholder()
	in.editing = false
	text := apple.GoString(ffi.GetID(e, selString))
	in.fs.Edited(text)
	in.compose(false, "")
}

// commitComposition is ItemCommitComposition: the marked text stays in the text, which the engine already knows, and the input method's session ends, so the end applies a value the app set during the composition.
func (in *input) commitComposition() {
	if in == nil {
		return
	}
	in.commitMarked(in.editor())
}

// commitMarked commits any composition in the surface's active editor.
func (s *surface) commitMarked() {
	if s == nil || s.window == 0 {
		return
	}
	fr := ffi.GetID(s.window, selFirstResponder)
	if fr == 0 || !ffi.GetBoolOfClass(fr, sel("isKindOfClass:"), apple.Class("NSTextView")) {
		return
	}
	pasteInput(fr).commitMarked(fr)
}

// firstRectForCharacterRange answers AppKit's candidate-window and caret geometry query. When the input is a point-wide sink (as code, rich text and terminal editors place at the caret), or when AppKit returns an empty rectangle because the range is clipped outside the view's visible box, return the input's own screen rectangle instead so macOS opens the candidate window beside the caret rather than at the screen's corner.
func firstRectForCharacterRange(self objc.ID, cmd objc.SEL, r apple.NSRange, actual unsafe.Pointer) apple.CGRect {
	rect := apple.SuperGetRectOfRangePtr(self, cmd, r, actual)
	in := pasteInput(self)
	if in == nil {
		return rect
	}
	w := ffi.GetID(self, selWindow)
	if w == 0 {
		return rect
	}
	if !isPointWide(in) && rect.Size.Height > 0 {
		return rect
	}
	if fallback, ok := fallbackCaretScreenRect(self, in, w); ok {
		return fallback
	}
	return rect
}

// isPointWide reports whether in is a caret-tracking input sink whose box is too narrow to lay out glyphs inside its clip view.
func isPointWide(in *input) bool {
	if in == nil || in.host == 0 {
		return false
	}
	return ffi.GetRect(in.host, selBounds).Size.Width <= 2
}

// fallbackCaretScreenRect returns the input's screen-coordinate caret box for firstRectForCharacterRange:actualRange: when AppKit's layout geometry cannot place a range (point-wide sinks or clipped ranges).
func fallbackCaretScreenRect(self objc.ID, in *input, w objc.ID) (apple.CGRect, bool) {
	var anchor objc.ID
	var local apple.CGRect
	if in.multiline {
		anchor = self
		local = ffi.GetRect(self, sel("visibleRect"))
		if local.Size.Height <= 0 && in.host != 0 {
			anchor = in.host
			local = ffi.GetRect(in.host, selBounds)
		}
		if local.Size.Height <= 0 {
			if v := views[in.field]; v != nil {
				anchor = v.native
				local = ffi.GetRect(anchor, selBounds)
			}
		}
		if local.Size.Height <= 0 {
			return apple.CGRect{}, false
		}
		if font := ffi.GetID(self, sel("font")); font != 0 {
			if lh := defaultLineHeight(self, font); lh > 0 && local.Size.Height > lh {
				if !ffi.GetBool(anchor, sel("isFlipped")) {
					local.Origin.Y += local.Size.Height - lh
				}
				local.Size.Height = lh
			}
		}
	} else {
		anchor = in.field
		local = ffi.GetRect(anchor, selBounds)
		if local.Size.Height <= 0 {
			if v := views[in.field]; v != nil {
				anchor = v.native
				local = ffi.GetRect(anchor, selBounds)
			}
		}
		if local.Size.Height <= 0 {
			return apple.CGRect{}, false
		}
	}
	winRect := ffi.GetRectOfRectID(anchor, sel("convertRect:toView:"), local, objc.ID(0))
	screen := ffi.GetRectOfRect(w, sel("convertRectToScreen:"), winRect)
	return screen, screen.Size.Height > 0
}

// textKit2 returns tv's TextKit 2 layout manager, or 0 for a text view on
// TextKit 1. A TextKit 2 text view asked for its layoutManager turns to
// TextKit 1 for good, its text then laid out under the line style
// setLineStyle gave it for TextKit 2: the text view's code asks this
// first, and its layoutManager only without one.
func textKit2(tv objc.ID) objc.ID {
	manager := sel("textLayoutManager")
	if !ffi.GetBoolOfSel(tv, sel("respondsToSelector:"), manager) {
		return 0
	}
	return ffi.GetID(tv, manager)
}

// defaultLineHeight is the height of a line of font in tv, which a caret
// takes where no text places it.
func defaultLineHeight(tv, font objc.ID) float64 {
	if textKit2(tv) != 0 {
		return ffi.GetFloat(font, sel("ascender")) - ffi.GetFloat(font, sel("descender")) + ffi.GetFloat(font, sel("leading"))
	}
	if lm := ffi.GetID(tv, sel("layoutManager")); lm != 0 {
		return ffi.GetFloatOfID(lm, sel("defaultLineHeightForFont:"), font)
	}
	return 0
}

// ensureTextLayout lays out all of tv's text.
func ensureTextLayout(tv objc.ID) {
	if tlm := textKit2(tv); tlm != 0 {
		ffi.SendID(tlm, sel("ensureLayoutForRange:"), ffi.GetID(tlm, sel("documentRange")))
		return
	}
	if lm, tc := ffi.GetID(tv, sel("layoutManager")), ffi.GetID(tv, sel("textContainer")); lm != 0 && tc != 0 {
		ffi.SendID(lm, sel("ensureLayoutForTextContainer:"), tc)
	}
}

// usedTextHeight is the height tv's text laid out so far takes in its
// container.
func usedTextHeight(tv objc.ID) float64 {
	if tlm := textKit2(tv); tlm != 0 {
		return ffi.GetRect(tlm, sel("usageBoundsForTextContainer")).Size.Height
	}
	if lm, tc := ffi.GetID(tv, sel("layoutManager")), ffi.GetID(tv, sel("textContainer")); lm != 0 && tc != 0 {
		return ffi.GetRectOfID(lm, sel("usedRectForTextContainer:"), tc).Size.Height
	}
	return 0
}

// selectionChanged reports the user's selection. During an edit, which
// moves the selection before its text changes, it waits: changed reports
// the selection after the text.
func (in *input) selectionChanged() {
	if in == nil || in.applying || in.focusing || in.editing || !in.fs.Events.Has(driver.EventSelectionChange) {
		return
	}
	e := in.editor()
	// A field's editor selects its text as editing ends: no change of the
	// user's.
	if e == 0 || ffi.GetID(ffi.GetID(e, selWindow), selFirstResponder) != e {
		return
	}
	if r, ok := in.selection(); ok {
		in.fs.Selected(r)
	}
}

func (in *input) focusChanged(focused bool) {
	if in == nil {
		return
	}
	if focused {
		in.styleEditor()
		if r := in.pendingSelection; r != nil {
			in.pendingSelection = nil
			prevApplying := in.applying
			in.applying = true
			in.selectRange(*r)
			in.applying = prevApplying
		} else if in.caretAtEnd && !in.multiline {
			in.caretAtEnd = false
			if e := in.editor(); e != 0 {
				n := ffi.GetUint(ffi.GetID(e, selString), selLength)
				prevApplying := in.applying
				in.applying = true
				ffi.SendRange(e, selSetSelRange, apple.NSRange{Location: n})
				in.applying = prevApplying
			}
		}
	} else {
		// Leaving the input commits any remaining text and ends its composition.
		in.commitMarked(in.editor())
		in.editing = false
		in.fs.Edited(in.text())
		in.compose(false, "")
	}
	if in.focused == focused {
		return
	}
	in.focused = focused
	v := views[in.field]
	if focused {
		// The scroll views around show the field, as on phones.
		v.reveal()
		v.dispatch(driver.EventFocus)
		in.selectionChanged()
		in.caretMoved()
	} else {
		v.dispatch(driver.EventBlur)
	}
}

// shouldChange answers whether the editor may replace r with repl: it
// reports the key, keeps line breaks out of a single line and cuts the
// insertion to maxLength, making the cut edit itself.
func (in *input) shouldChange(tv objc.ID, r apple.NSRange, repl objc.ID) bool {
	if in == nil || in.applying || in.clipping || repl == 0 {
		return true
	}
	in.editing = true
	kept, ok, whole := in.fs.Insert(apple.GoString(ffi.GetID(tv, selString)), int(r.Length), apple.GoString(repl))
	if whole {
		return true
	}
	in.editing = false
	if ok && kept != "" {
		ns := apple.NSString(kept)
		in.clipping = true
		if ffi.GetBoolOfRangeID(tv, sel("shouldChangeTextInRange:replacementString:"), r, ns) {
			ffi.SendRangeID(tv, sel("replaceCharactersInRange:withString:"), r, ns)
			ffi.Send(tv, sel("didChangeText"))
		}
		in.clipping = false
	}
	return false
}

// textCommandSelectors maps macOS NSResponder text-editing selectors to their
// canonical selector names for inputs that handle text commands themselves
// (InputConfig.ReportTextCommands, such as base/richeditor's hidden sink).
var (
	textCommandSelectorsOnce sync.Once
	textCommandSelectorsVal  map[objc.SEL]string
)

func textCommandSelectors() map[objc.SEL]string {
	textCommandSelectorsOnce.Do(func() {
		textCommandSelectorsVal = func() map[objc.SEL]string {
			names := []string{
				"moveForward:",
				"moveBackward:",
				"moveRight:",
				"moveLeft:",
				"moveForwardAndModifySelection:",
				"moveBackwardAndModifySelection:",
				"moveRightAndModifySelection:",
				"moveLeftAndModifySelection:",
				"moveUp:",
				"moveDown:",
				"moveUpAndModifySelection:",
				"moveDownAndModifySelection:",
				"moveWordForward:",
				"moveWordBackward:",
				"moveWordRight:",
				"moveWordLeft:",
				"moveWordForwardAndModifySelection:",
				"moveWordBackwardAndModifySelection:",
				"moveWordRightAndModifySelection:",
				"moveWordLeftAndModifySelection:",
				"moveToBeginningOfParagraph:",
				"moveToEndOfParagraph:",
				"moveToBeginningOfParagraphAndModifySelection:",
				"moveToEndOfParagraphAndModifySelection:",
				"moveToBeginningOfLine:",
				"moveToEndOfLine:",
				"moveToLeftEndOfLine:",
				"moveToRightEndOfLine:",
				"moveToBeginningOfLineAndModifySelection:",
				"moveToEndOfLineAndModifySelection:",
				"moveToLeftEndOfLineAndModifySelection:",
				"moveToRightEndOfLineAndModifySelection:",
				"moveToBeginningOfDocument:",
				"moveToEndOfDocument:",
				"moveToBeginningOfDocumentAndModifySelection:",
				"moveToEndOfDocumentAndModifySelection:",
				"pageUp:",
				"pageDown:",
				"scrollPageUp:",
				"scrollPageDown:",
				"pageUpAndModifySelection:",
				"pageDownAndModifySelection:",
				"deleteBackward:",
				"deleteBackwardByDecomposingPreviousCharacter:",
				"deleteForward:",
				"deleteWordBackward:",
				"deleteWordForward:",
				"deleteToBeginningOfLine:",
				"deleteToBeginningOfParagraph:",
				"deleteToEndOfLine:",
				"deleteToEndOfParagraph:",
				"yank:",
				"transpose:",
				"insertNewlineIgnoringFieldEditor:",
				"insertLineBreak:",
				"selectAll:",
				"centerSelectionInVisibleArea:",
			}
			m := make(map[objc.SEL]string, len(names))
			for _, name := range names {
				m[sel(name)] = name
			}
			return m
		}()
	})
	return textCommandSelectorsVal
}

// command handles the editor's key binding commands: Return, line
// breaks, Escape, Tab and Backspace. It returns whether it handled one.
func (in *input) command(tv objc.ID, cmd objc.SEL) bool {
	if in == nil {
		return false
	}
	const shift = 1 << 17
	if in.fs.Config.ReportTextCommands {
		hasMarked := ffi.GetBool(tv, selHasMarkedText)
		switch cmd {
		case selInsertNewline:
			if hasMarked {
				in.commitMarked(tv)
				return true
			}
			insert, blur := in.fs.Return(in.text(), in.keyMods&shift != 0)
			if insert {
				return false
			}
			if blur {
				in.unfocus()
			}
			return true
		case selInsertNLIgnore, selInsertLineBreak:
			if hasMarked {
				in.commitMarked(tv)
				return true
			}
		}
		if hasMarked {
			return false
		}
		if name := textCommandSelectors()[cmd]; name != "" {
			if in.fs.Dispatch != nil {
				in.fs.Dispatch(driver.Event{Kind: driver.EventTextCommand, ID: in.fs.ID, Text: name})
			}
			return true
		}
	}
	switch cmd {
	case selInsertNewline:
		if ffi.GetBool(tv, selHasMarkedText) {
			// A return that commits a composition only commits it.
			in.commitMarked(tv)
			return true
		}
		insert, blur := in.fs.Return(in.text(), in.keyMods&shift != 0)
		if insert {
			return false
		}
		if blur {
			in.unfocus()
		}
		return true
	case selInsertNLIgnore, selInsertLineBreak:
		// Option and Control with Return: a line break in a multiline
		// input whatever Return does; a single line holds none.
		if ffi.GetBool(tv, selHasMarkedText) {
			in.commitMarked(tv)
		} else if in.multiline {
			ffi.SendID(tv, selInsertNLIgnore, objc.ID(0))
		}
		return true
	case selCancelOperation:
		// Escape nothing took before the field goes back, as a window's Escape does, and leaves the field: one Escape closes the dialog the field is in. The field still has the focus as the engine routes the back.
		in.fs.Key("Escape")
		in.fs.Dispatch(driver.Event{Kind: driver.EventBack})
		in.unfocus()
		return true
	case selInsertTabIgnore:
		return !in.multiline
	case selInsertTab, selInsertBacktab:
		for n := in.host; n != 0; n = ffi.GetID(n, selSuperview) {
			if v := views[n]; v != nil {
				if v.surface != nil && v.surface.tabInFocusScope(v, cmd == selInsertBacktab) {
					return true
				}
				break
			}
		}
		// Tab moves the focus out of a text view too.
		if in.multiline {
			step := sel("selectNextKeyView:")
			if cmd == selInsertBacktab {
				step = sel("selectPreviousKeyView:")
			}
			ffi.SendID(ffi.GetID(tv, selWindow), step, objc.ID(0))
			return true
		}
	case selDeleteBackward:
		// Backspace in an empty input deletes nothing, so no change
		// reports it.
		if !in.fs.Config.Readonly && ffi.GetUint(ffi.GetID(tv, selString), selLength) == 0 {
			in.fs.Key("Backspace")
		}
	}
	return false
}

func (in *input) unfocus() {
	if !in.focused {
		return
	}
	if w := ffi.GetID(in.field, selWindow); w != 0 && (in.stillEditing() || ffi.GetID(w, selFirstResponder) == in.field) {
		ffi.SendID(w, selMakeFirstResponer, objc.ID(0))
	}
	if in.focused && !in.stillEditing() {
		in.focusChanged(false)
	}
}

// focus focuses the input with the caret at the end, where AppKit would
// select a field's whole text, unless a selection set before waits for
// the focus.
func (in *input) focus() {
	w := ffi.GetID(in.field, selWindow)
	if w == 0 || in.focused && in.stillEditing() {
		return
	}
	if in.focused {
		// AppKit ended editing without notifying controlTextDidEndEditing:;
		// clear the stale state so becomeFirstResponder reports EventFocus.
		in.focused = false
	}
	// Lay out the editor before making it first responder: a single-line
	// NSTextField focused at zero frame restarts editing and re-selects its
	// text when the subsequent layout pass sets its real frame.
	if v := views[in.field]; v != nil && v.native != 0 {
		ffi.Send(v.native, sel("layoutSubtreeIfNeeded"))
	}
	pending := in.pendingSelection != nil
	if !in.multiline && !pending {
		in.caretAtEnd = true
		defer func() { in.caretAtEnd = false }()
	}
	p := overlayPanelOfWindow(w)
	readonly := !in.multiline && in.fs.Config.Readonly && !in.fs.Config.Disabled
	if readonly {
		// AppKit refuses first responder to a non-editable field even when it
		// selects text. selectText: attaches the shared field editor, which
		// takes the focus when becomeFirstResponder cannot.
		in.focusing = true
		ffi.SendID(in.field, sel("selectText:"), objc.ID(0))
		e := in.editor()
		if e != 0 {
			if p != nil {
				p.s.makeFirstResponder(e)
			} else {
				ffi.SendID(w, selMakeFirstResponer, e)
			}
			if !pending && in.stillEditing() {
				// selectText: selects everything; place the caret before
				// focusing reports a transient whole-text selection.
				caretToEnd(e)
			}
		}
		in.focusing = false
		if e == 0 || !in.stillEditing() {
			return
		}
		in.quietEditor()
		in.focusChanged(true)
		return
	}
	if p != nil {
		// In an overlay's panel, which takes the keyboard while it edits.
		p.s.makeFirstResponder(in.field)
	} else {
		ffi.SendID(w, selMakeFirstResponer, in.field)
	}
	if e := in.editor(); e != 0 && !in.multiline && !pending {
		n := ffi.GetUint(ffi.GetID(e, selString), selLength)
		if r, ok := in.selection(); !ok || r.Start != int(n) || r.End != int(n) {
			prevApplying := in.applying
			in.applying = true
			ffi.SendRange(e, selSetSelRange, apple.NSRange{Location: n})
			in.applying = prevApplying
			in.fs.SetSelection(driver.TextRange{Start: int(n), End: int(n)})
		}
	}
}

// caretToEnd places a single-line field editor's caret after its text.
func caretToEnd(e objc.ID) {
	n := ffi.GetUint(ffi.GetID(e, selString), selLength)
	ffi.SendRange(e, selSetSelRange, apple.NSRange{Location: n})
}

// setSelection is ItemSelection: applied now if the editor is there, else
// when the field takes the focus.
func (in *input) setSelection(r driver.TextRange) {
	in.fs.SetSelection(r)
	in.applying = true
	done := in.selectRange(r)
	in.applying = false
	if !done {
		in.pendingSelection = &r
	}
}

// insertText is ItemInsertText: replaces the current selection (or inserts at
// a collapsed caret) with text as a single native edit obeying single-line,
// MaxLength, Readonly and Disabled rules.
func (in *input) insertText(text string) {
	if in == nil || in.fs.Config.Readonly || in.fs.Config.Disabled {
		return
	}
	if e := in.editor(); e != 0 {
		if ffi.GetBool(e, selHasMarkedText) {
			in.commitMarked(e)
		}
		current := apple.GoString(ffi.GetID(e, selString))
		curLen := int(ffi.GetUint(ffi.GetID(e, selString), selLength))
		r := ffi.GetRange(e, selSelectedRange)
		selRange := driver.TextRange{Start: curLen, End: curLen}
		if r.Location != nsNotFound {
			selRange = driver.TextRange{Start: int(r.Location), End: int(r.Location + r.Length)}
		}
		edit, ok := driver.ApplyInsert(current, selRange, text, in.fs.Config)
		if !ok {
			return
		}
		nsRange := apple.NSRange{Location: uint(edit.Start), Length: uint(edit.End - edit.Start)}
		ns := apple.NSString(edit.Text)
		// Break undo coalescing before and after so one Cmd+Z restores the exact
		// prior text rather than merging with earlier or later typing.
		ffi.Send(e, sel("breakUndoCoalescing"))
		in.applying = true
		in.clipping = true
		done := false
		if ffi.GetBoolOfRangeID(e, sel("shouldChangeTextInRange:replacementString:"), nsRange, ns) {
			ffi.SendRangeID(e, sel("replaceCharactersInRange:withString:"), nsRange, ns)
			ffi.SendRange(e, selSetSelRange, apple.NSRange{Location: uint(edit.Caret)})
			ffi.Send(e, sel("didChangeText"))
			done = true
		}
		in.clipping = false
		in.applying = false
		if done {
			ffi.Send(e, sel("breakUndoCoalescing"))
			in.changed()
			if !in.focused {
				in.fs.SetSelection(driver.TextRange{Start: edit.Caret, End: edit.Caret})
			}
		}
		return
	}
	// Unfocused single-line NSTextField has no active field editor.
	current := in.text()
	selRange := in.fs.Selection()
	if in.pendingSelection != nil {
		selRange = *in.pendingSelection
	}
	edit, ok := driver.ApplyInsert(current, selRange, text, in.fs.Config)
	if !ok {
		return
	}
	in.applying = true
	in.setText(edit.Value)
	in.applying = false
	in.updatePlaceholder()
	caret := driver.TextRange{Start: edit.Caret, End: edit.Caret}
	in.pendingSelection = &caret
	in.fs.SetSelection(caret)
	in.fs.Edited(edit.Value)
}

// value is ItemInputValue.
func (in *input) value(text string, count uint32) {
	if in.fs.Value(text, count) && in.text() != text {
		in.replaceText(text)
	}
}

// styleEditor sets the caret and selection colors and corrections of the
// view that edits now: the window's field editor is shared, so a field
// sets them as it takes the focus.
func (in *input) styleEditor() {
	e := in.editor()
	if e == 0 {
		return
	}
	c := &in.fs.Config
	caret := nsColor(c.Style.Color)
	if c.Caret() != 0 {
		caret = nsColor(c.Caret())
	}
	if c.HideCaret {
		caret = ffi.GetID(objc.ID(apple.Class("NSColor")), sel("clearColor"))
	}
	ffi.SendID(e, sel("setInsertionPointColor:"), caret)
	highlight := ffi.GetID(objc.ID(apple.Class("NSColor")), sel("selectedTextBackgroundColor"))
	if h := c.Highlight(); h != 0 {
		highlight = nsColor(h)
	}
	if key := textAttrs().background; key != 0 {
		attrs := ffi.GetIDOfIDID(objc.ID(apple.Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), highlight, key)
		ffi.SendID(e, sel("setSelectedTextAttributes:"), attrs)
	}
	ffi.SendBool(e, sel("setContinuousSpellCheckingEnabled:"), !c.NoAutoCorrect)
	ffi.SendBool(e, sel("setAutomaticSpellingCorrectionEnabled:"), !c.NoAutoCorrect)
	if !in.multiline && !in.masked {
		in.styleFieldEditor(e)
	}
	in.followAccent(e)
}

// appAccent is the accent the app was last given.
var appAccent driver.Color

// followAccent gives the app the theme's accent, which input methods draw
// their candidates and marked text in. Info.plist's NSAccentColorName
// does the same but names one color for the app's life, so this takes
// AppKit's private setter and a system without it keeps its own accent;
// either way an accent the user chose in System Settings wins, as only
// Multicolor leaves it to the app. An input method reads the accent as
// its context activates, so the context activates again, unless it is
// composing: the next focus or theme change applies the color then.
func (in *input) followAccent(editor objc.ID) {
	accent := in.fs.Config.AccentColor
	if _, composing := in.markedText(); in.embedded || composing || accent == 0 || accent == appAccent {
		return
	}
	app, set := ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication")), sel("_setAccentColor:")
	if !ffi.GetBoolOfSel(app, sel("respondsToSelector:"), set) {
		return
	}
	ffi.SendID(app, set, nsColor(accent))
	appAccent = accent
	context := ffi.GetID(editor, selInputContext)
	ffi.Send(context, sel("deactivate"))
	ffi.Send(context, sel("activate"))
}

// AppKit's text alignments, which Apple silicon numbers as iOS does.
const nsAlignLeft = 0

var nsAlignRight, nsAlignCenter = func() (int, int) {
	if runtime.GOARCH == "arm64" {
		return 2, 1
	}
	return 1, 2
}()

func nsAlign(a driver.TextAlign) int {
	switch a {
	case driver.TextAlignCenter:
		return nsAlignCenter
	case driver.TextAlignEnd:
		return nsAlignRight
	}
	return nsAlignLeft
}

func nsTextAlignment(a driver.TextAlign, rtl bool) int {
	switch a {
	case driver.TextAlignCenter:
		return nsAlignCenter
	case driver.TextAlignEnd:
		if rtl {
			return nsAlignLeft
		}
		return nsAlignRight
	default:
		if rtl {
			return nsAlignRight
		}
		return nsAlignLeft
	}
}

// configure is ItemInput.
func (v *view) configure(c *driver.InputConfig) {
	in := v.input
	if c.Multiline != in.multiline || !c.Multiline && c.Masked != in.masked {
		focused := in.focused
		if focused {
			in.unfocus()
		}
		v.setEditor(c.Multiline, c.Masked)
		in.fs.Config = *c
		if focused && !c.Disabled {
			in.focus()
		}
	}
	if c.Disabled || c.Readonly {
		// Commit any active composition before the editor stops taking edits.
		in.commitMarked(in.editor())
	}
	if c.Disabled && in.focused {
		in.unfocus()
	}
	in.fs.Config = *c
	font := apple.Font(c.Style.Font)
	align := nsTextAlignment(c.Style.Align, c.Style.RTL)
	writing := nsWritingDirection(c.Style.RTL)
	lang := c.Style.Font.Language
	ffi.SendID(in.field, selSetFont, objc.ID(font))
	ffi.SendID(in.field, selSetTextColor, nsColor(c.Style.Color))
	ffi.SendBool(in.field, selSetEditable, !c.Readonly && !c.Disabled)
	if in.multiline {
		ffi.SendInt(in.field, selSetAlignment, align)
		ffi.SendBool(in.host, sel("setHasVerticalScroller:"), !c.HideIndicator)
		ffi.SendBool(in.field, sel("setSelectable:"), !c.Disabled)
		// The inset's halves sum each axis's padding; textContainerOrigin
		// puts the text after the top and left padding.
		p := c.Padding
		ffi.SendSize(in.field, sel("setTextContainerInset:"), apple.CGSize{Width: float64(p.Left+p.Right) / 2, Height: float64(p.Top+p.Bottom) / 2})
		ffi.SendID(in.label, selSetFont, objc.ID(font))
		ffi.SendID(in.label, selSetTextColor, nsColor(placeholderColor(c)))
		ffi.SendInt(in.label, selSetAlignment, align)
		ffi.SendInt(ffi.GetID(in.label, sel("cell")), selSetWritingDirection, writing)
		setPlaceholderLabel(in.label, c.Placeholder, objc.ID(font), placeholderColor(c), align, c.Style.LineHeight, lang, c.Style.LetterSpacing, c.Style.RTL)
		in.setLineStyle(objc.ID(font), nsColor(c.Style.Color), c.Style.LineHeight, align, lang, c.Style.LetterSpacing, c.Style.RTL)
	} else {
		// NSControl/NSCell's setAlignment: and setBaseWritingDirection: abort
		// an active field editor when they change, silently dropping first
		// responder without controlTextDidEndEditing:. Update the field editor
		// below while editing and apply them to the field/cell in restyleField
		// once editing ends.
		editing := ffi.GetID(in.field, selCurrentEditor) != 0
		if !editing {
			ffi.SendInt(in.field, selSetAlignment, align)
		}
		ffi.SendBool(in.field, selSetEnabled, !c.Disabled)
		// A read-only field still selects and copies: turning editing off turns selecting off with it, and the field editor of a field being edited keeps what it had.
		ffi.SendBool(in.field, sel("setSelectable:"), !c.Disabled)
		if !editing {
			ffi.SendInt(ffi.GetID(in.field, sel("cell")), selSetWritingDirection, writing)
		}
		setPlaceholder(in.field, c.Placeholder, objc.ID(font), placeholderColor(c), align, lang, c.Style.LetterSpacing, c.Style.RTL)
		if e := ffi.GetID(in.field, selCurrentEditor); e != 0 {
			ffi.SendBool(e, selSetEditable, !c.Readonly && !c.Disabled)
			ffi.SendID(e, selSetFont, objc.ID(font))
			ffi.SendID(e, selSetTextColor, nsColor(c.Style.Color))
			ffi.SendInt(e, selSetAlignment, align)
			para := newParagraph(0, align, lang, c.Style.RTL)
			ffi.SendID(e, selSetDefaultParagraph, para)
			ffi.Send(para, selRelease)
			if !in.masked {
				styleFieldEditor(e, objc.ID(font), nsColor(c.Style.Color), align, lang, c.Style.LetterSpacing, c.Style.RTL)
			}
		} else if !in.masked {
			if cur := apple.GoString(ffi.GetID(in.field, selStringValue)); cur != "" {
				setFieldText(in.field, cur, objc.ID(font), nsColor(c.Style.Color), align, lang, c.Style.LetterSpacing, c.Style.RTL, false)
			}
		}
		setContentType(in.field, c.AutoComplete, in.masked)
	}
	apple.Release(font)
	if in.focused {
		in.styleEditor()
	}
	in.updatePlaceholder()
	if v.surface != nil {
		v.surface.directTree(v.native)
	}
	v.inset = c.Content
	ffi.SendBool(v.native, selSetNeedsLayout, true)
}

// placeholderColor is the config's, else the text color at half strength,
// so the placeholder follows the app's colors as the text does.
func placeholderColor(c *driver.InputConfig) driver.Color {
	if c.PlaceholderColor != 0 {
		return c.PlaceholderColor
	}
	return c.Style.Color.Faded(0.5)
}

// nsLineBreakStrategyHangulWordPriority is NSLineBreakStrategyHangulWordPriority (macOS 11+).
const nsLineBreakStrategyHangulWordPriority uint = 1 << 1

// textAttrs are AppKit's attribute names, read on first use.
var (
	textAttrsOnce sync.Once
	textAttrsVal  struct{ font, color, background, paragraph, language objc.ID }
)

func textAttrs() struct{ font, color, background, paragraph, language objc.ID } {
	textAttrsOnce.Do(func() {
		textAttrsVal = func() (a struct{ font, color, background, paragraph, language objc.ID }) {
			const appKit = "/System/Library/Frameworks/AppKit.framework/AppKit"
			a.font = apple.Global(appKit, "NSFontAttributeName")
			a.color = apple.Global(appKit, "NSForegroundColorAttributeName")
			a.background = apple.Global(appKit, "NSBackgroundColorAttributeName")
			a.paragraph = apple.Global(appKit, "NSParagraphStyleAttributeName")
			a.language = apple.LanguageAttr()
			return a
		}()
	})
	return textAttrsVal
}

// newParagraph returns a paragraph style aligned as align whose lines are lineHeight tall when that is set, as a core.Text's are (apple/text.go). Korean paragraphs break lines between words as CSS's word-break: keep-all does. The caller releases it.
func newParagraph(lineHeight driver.Points, align int, language string, rtl bool) objc.ID {
	para := ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSMutableParagraphStyle")), selAlloc), sel("init"))
	ffi.SendInt(para, selSetAlignment, align)
	ffi.SendInt(para, selSetWritingDirection, nsWritingDirection(rtl))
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

// applyStorageAttrs gives a text view's text its language and letter spacing.
func applyStorageAttrs(tv objc.ID, language string, kern driver.Points) {
	if tv == 0 {
		return
	}
	n := ffi.GetUint(ffi.GetID(tv, selString), selLength)
	if n == 0 {
		return
	}
	storage := ffi.GetID(tv, selTextStorage)
	apple.KernStorage(storage, n, kern)
	if a := textAttrs(); a.language != 0 {
		if language != "" {
			ffi.SendIDIDRange(storage, selAddAttribute, a.language, apple.NSString(driver.KeepAllLanguage(language)), apple.NSRange{Length: n})
		} else {
			ffi.SendIDRange(storage, sel("removeAttribute:range:"), a.language, apple.NSRange{Length: n})
		}
	}
}

// styleFieldEditor gives a single-line field editor its text's font, color, language and letter spacing.
func styleFieldEditor(tv, font, color objc.ID, align int, language string, kern driver.Points, rtl bool) {
	a := textAttrs()
	if tv == 0 || font == 0 || color == 0 || a.font == 0 || a.color == 0 {
		return
	}
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), color, a.color)
	if a.paragraph != 0 {
		para := newParagraph(0, align, language, rtl)
		ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
		if n := ffi.GetUint(ffi.GetID(tv, selString), selLength); n > 0 {
			ffi.SendIDIDRange(ffi.GetID(tv, selTextStorage), selAddAttribute, a.paragraph, para, apple.NSRange{Length: n})
		}
		ffi.Send(para, selRelease)
	}
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	ffi.SendID(tv, selSetTypingAttributes, attrs)
	applyStorageAttrs(tv, language, kern)
}

// setFieldText sets an unfocused single-line field's string, carrying its language attribute when set so non-system fonts still pick the language's glyph forms, and its letter spacing.
func setFieldText(f objc.ID, text string, font, color objc.ID, align int, language string, kern driver.Points, rtl, masked bool) {
	a := textAttrs()
	if masked || (language == "" && kern == 0) || font == 0 || color == 0 || a.font == 0 || a.color == 0 || a.language == 0 {
		ffi.SendID(f, selSetString, apple.NSString(text))
		return
	}
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), color, a.color)
	if a.paragraph != 0 {
		para := newParagraph(0, align, language, rtl)
		ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
		ffi.Send(para, selRelease)
	}
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	str := ffi.GetIDOfIDID(ffi.GetID(objc.ID(apple.Class("NSAttributedString")), selAlloc), sel("initWithString:attributes:"), apple.NSString(text), attrs)
	ffi.SendID(f, sel("setAttributedStringValue:"), str)
	ffi.Send(str, selRelease)
}

// setLineStyle gives the text view's current and future text the input's alignment, line height, language and letter spacing.
func (in *input) setLineStyle(font, color objc.ID, lineHeight driver.Points, align int, language string, kern driver.Points, rtl bool) {
	tv := in.field
	a := textAttrs()
	if tv == 0 || font == 0 || color == 0 || a.font == 0 || a.color == 0 || a.paragraph == 0 {
		return
	}
	in.lift, in.editorLift = 0, 0
	height := lineHeight
	if lineHeight > 0 {
		natural := ffi.GetFloat(font, sel("ascender")) - ffi.GetFloat(font, sel("descender"))
		in.lift = (float64(lineHeight) - natural) / 2
		in.editorLift = in.lift
		// TextKit 2 uses the line box for editing geometry. Put surplus
		// height below that box and move the origin to keep the baselines.
		if in.lift > 0 && textKit2(tv) != 0 {
			height = driver.Points(natural)
			in.editorLift = -in.lift
		}
	}
	para := newParagraph(height, align, language, rtl)
	if height < lineHeight {
		ffi.SendFloat(para, sel("setLineSpacing:"), float64(lineHeight-height))
	}
	ffi.SendID(tv, selSetDefaultParagraph, para)
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), color, a.color)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	ffi.SendID(tv, selSetTypingAttributes, attrs)
	if n := ffi.GetUint(ffi.GetID(tv, selString), selLength); n > 0 {
		ffi.SendIDIDRange(ffi.GetID(tv, selTextStorage), selAddAttribute, a.paragraph, para, apple.NSRange{Length: n})
	}
	applyStorageAttrs(tv, language, kern)
	ffi.Send(para, selRelease)
	ffi.Send(tv, sel("invalidateTextContainerOrigin"))
}

// setPlaceholder gives a field its placeholder in its font, color, alignment, language and letter spacing: an attributed placeholder keeps to the start otherwise.
func setPlaceholder(f objc.ID, text string, font objc.ID, color driver.Color, align int, language string, kern driver.Points, rtl bool) {
	a := textAttrs()
	if a.font == 0 || a.color == 0 {
		ffi.SendID(f, selSetPlaceholder, apple.NSString(text))
		return
	}
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), nsColor(color), a.color)
	if a.paragraph != 0 {
		para := newParagraph(0, align, language, rtl)
		ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
		ffi.Send(para, selRelease)
	}
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	str := ffi.GetIDOfIDID(ffi.GetID(objc.ID(apple.Class("NSAttributedString")), selAlloc), sel("initWithString:attributes:"), apple.NSString(text), attrs)
	ffi.SendID(f, sel("setPlaceholderAttributedString:"), str)
	ffi.Send(str, selRelease)
}

// setPlaceholderLabel sets a text view's placeholder label, its lines as tall as the text view's, in its language and letter spacing.
func setPlaceholderLabel(label objc.ID, text string, font objc.ID, color driver.Color, align int, lineHeight driver.Points, language string, kern driver.Points, rtl bool) {
	a := textAttrs()
	if (lineHeight <= 0 && language == "" && kern == 0) || a.font == 0 || a.color == 0 || a.paragraph == 0 {
		ffi.SendID(label, selSetString, apple.NSString(text))
		return
	}
	para := newParagraph(lineHeight, align, language, rtl)
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
	ffi.SendIDID(attrs, sel("setObject:forKey:"), font, a.font)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), nsColor(color), a.color)
	ffi.SendIDID(attrs, sel("setObject:forKey:"), para, a.paragraph)
	setLanguageAttr(attrs, language)
	apple.SetKern(attrs, kern)
	str := ffi.GetIDOfIDID(ffi.GetID(objc.ID(apple.Class("NSAttributedString")), selAlloc), sel("initWithString:attributes:"), apple.NSString(text), attrs)
	ffi.SendID(label, sel("setAttributedStringValue:"), str)
	ffi.Send(str, selRelease)
	ffi.Send(para, selRelease)
}

// setContentType gives a field the content type AppKit's autofill knows
// (macOS 11): accounts, passwords and one-time codes. A field without one
// has AutoFill guess on each focus, and the first guess after AutoFill
// starts flashes an empty panel over the field. So a plain field with no
// autocomplete, or with autocomplete off, gets a type AutoFill does not
// know, which it leaves alone; a masked one is a password AutoFill may
// guess.
func setContentType(f objc.ID, a driver.AutoComplete, masked bool) {
	if !ffi.GetBoolOfSel(f, sel("respondsToSelector:"), sel("setContentType:")) {
		return
	}
	name := ""
	switch a {
	case driver.AutoCompleteUsername, driver.AutoCompleteEmail:
		name = "NSTextContentTypeUsername"
	case driver.AutoCompletePassword, driver.AutoCompleteNewPassword:
		name = "NSTextContentTypePassword"
	case driver.AutoCompleteOneTimeCode:
		name = "NSTextContentTypeOneTimeCode"
	}
	var t objc.ID
	switch {
	case name != "":
		t = apple.Global("/System/Library/Frameworks/AppKit.framework/AppKit", name)
	case a == driver.AutoCompleteOff, a == driver.AutoCompleteDefault && !masked:
		t = apple.NSString("none")
	}
	ffi.SendID(f, sel("setContentType:"), t)
}

// inputLayout places the editor: a field's line centered in the content
// box, a text view's scroll view filling the padding box, so its scroller
// runs along the edges and the text scrolls under the padding.
func inputLayout(self objc.ID, cmd objc.SEL) {
	apple.Super(self, cmd)
	v := views[self]
	// AppKit can lay out a retained native view after unmount.
	if v == nil || v.input == nil {
		return
	}
	in, box := v.input, v.inset
	x, w := float64(box.Origin.X), float64(box.Size.Width)
	if in.multiline {
		p := in.fs.Config.Padding
		ffi.SendRect(in.host, selSetFrame, apple.Rect(x-float64(p.Left), float64(box.Origin.Y-p.Top), w+float64(p.Left+p.Right), float64(box.Size.Height+p.Top+p.Bottom)))
		h := ffi.GetSize(in.label, selIntrinsicContentSize).Height
		ffi.SendRect(in.label, selSetFrame, apple.Rect(x, float64(box.Origin.Y)-in.lift, w, max(h, float64(box.Size.Height)+in.lift)))
		if v.surface != nil {
			v.surface.directTree(v.native)
		}
		return
	}
	h := ffi.GetSize(in.field, selIntrinsicContentSize).Height
	y := float64(box.Origin.Y) + (float64(box.Size.Height)-h)/2
	want := apple.Rect(x, y, w, h)
	if ffi.GetRect(in.field, selFrame) != want {
		// Resizing an active single-line NSTextField can make AppKit restart
		// its field editor and re-select all text; keep the active selection
		// without reporting AppKit's transient select-all or disturbing an
		// active IME composition.
		var saved driver.TextRange
		preserve := in.stillEditing()
		if preserve {
			if e := in.editor(); e != 0 && ffi.GetBool(e, selHasMarkedText) {
				preserve = false
			} else {
				saved, preserve = in.selection()
			}
		}
		if preserve {
			prevApplying := in.applying
			in.applying = true
			ffi.SendRect(in.field, selSetFrame, want)
			if in.stillEditing() {
				if e := in.editor(); e == 0 || !ffi.GetBool(e, selHasMarkedText) {
					if cur, ok := in.selection(); ok && cur != saved {
						in.selectRange(saved)
					}
				}
			}
			in.applying = prevApplying
		} else {
			ffi.SendRect(in.field, selSetFrame, want)
		}
	}
	if v.surface != nil {
		v.surface.directTree(v.native)
	}
}

// fieldFocused hears a field take the focus. AppKit selects its whole
// text as it does: a step the focus reports, if it stays.
func fieldFocused(self objc.ID, cmd objc.SEL) bool {
	in := inputOf(self)
	if in != nil {
		in.focusing = true
	}
	ok := apple.SuperGetBool(self, cmd)
	if in != nil {
		in.focusing = false
		if ok {
			in.quietEditor()
			in.focusChanged(true)
		}
	}
	return ok
}

// fieldShouldChange asks NSTextField, then the input, whether the field
// editor may change its text.
func fieldShouldChange(self objc.ID, cmd objc.SEL, tv objc.ID, r apple.NSRange, repl objc.ID) bool {
	ok := true
	if superResponds(self, cmd) {
		ok = apple.SuperGetBoolOfIDRangeID(self, cmd, tv, r, repl)
	}
	return ok && inputOf(self).shouldChange(tv, r, repl)
}

func fieldSelectionChanged(self objc.ID, cmd objc.SEL, note objc.ID) {
	if superResponds(self, cmd) {
		apple.SuperID(self, cmd, note)
	}
	inputOf(self).selectionMoved()
}

// superResponds reports whether AppKit's class of the field implements
// cmd.
func superResponds(self objc.ID, cmd objc.SEL) bool {
	super := apple.Class("NSTextField")
	if ffi.ClassOf(self) == classSecureField {
		super = apple.Class("NSSecureTextField")
	}
	return ffi.GetBoolOfSel(objc.ID(super), sel("instancesRespondToSelector:"), cmd)
}

func (in *input) startObservingScroll() {
	if !in.multiline || in.host == 0 || in.field == 0 {
		return
	}
	clip := ffi.GetID(in.host, sel("contentView"))
	if clip == 0 {
		return
	}
	ffi.SendBool(clip, sel("setPostsBoundsChangedNotifications:"), true)
	center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
	ffi.SendIDSelIDID(center, sel("addObserver:selector:name:object:"), in.field, selInputDidScroll, boundsDidChangeNote(), clip)
}

func (in *input) stopObservingScroll() {
	if !in.multiline || in.field == 0 {
		return
	}
	center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
	ffi.SendID(center, sel("removeObserver:"), in.field)
}

func (in *input) scrollMetrics() (offset driver.Point, maxY driver.Points) {
	if !in.multiline || in.host == 0 || in.field == 0 {
		return driver.Point{}, 0
	}
	clip := ffi.GetID(in.host, sel("contentView"))
	if clip == 0 {
		return driver.Point{}, 0
	}
	clipBounds := ffi.GetRect(clip, selBounds)
	offset = driver.Point{
		X: driver.Points(max(clipBounds.Origin.X, 0)),
		Y: driver.Points(max(clipBounds.Origin.Y, 0)),
	}
	if in.text() == "" {
		return offset, 0
	}
	docFrame := ffi.GetRect(in.field, selFrame)
	docH := docFrame.Size.Height
	inset := ffi.GetSize(in.field, sel("textContainerInset"))
	docH = max(docH, usedTextHeight(in.field)+2*inset.Height)
	maxY = driver.Points(max(docH-clipBounds.Size.Height, 0))
	return offset, maxY
}

func (in *input) didScroll() {
	if in == nil || !in.multiline {
		return
	}
	in.reportScroll(false)
}

func (in *input) reportScroll(force bool) {
	if in == nil || !in.multiline || in.host == 0 || in.field == 0 {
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
	if in == nil || !in.multiline || in.host == 0 || in.field == 0 {
		return
	}
	in.scrollApplied++
	ffi.Send(v.native, sel("layoutSubtreeIfNeeded"))
	ensureTextLayout(in.field)
	_, maxY := in.scrollMetrics()
	clip := ffi.GetID(in.host, sel("contentView"))
	if clip == 0 {
		return
	}
	clipBounds := ffi.GetRect(clip, selBounds)
	docFrame := ffi.GetRect(in.field, selFrame)
	if needH := clipBounds.Size.Height + float64(maxY); docFrame.Size.Height < needH {
		ffi.SendSize(in.field, sel("setFrameSize:"), apple.CGSize{Width: docFrame.Size.Width, Height: needH})
	}
	y := min(max(float64(p.Y), 0), float64(maxY))
	animated = animated && clipBounds.Origin.Y != y
	if animated {
		animateClipScroll(clip, y)
	} else {
		ffi.SendPoint(clip, sel("scrollToPoint:"), apple.CGPoint{X: 0, Y: y})
	}
	ffi.SendID(in.host, sel("reflectScrolledClipView:"), clip)
	// An animated scroll's bounds change reports the offset as AppKit eases the
	// content there; one that moves nothing has no change to wait for.
	if !animated && in.lastScrollApplied != in.scrollApplied {
		in.reportScroll(true)
	}
}

// animateClipScroll moves clip's bounds origin to y over scrollbar.Animation,
// as the app's scroll views take, where scrollToPoint: moves it at once.
// AppKit eases the content there and reports the bounds change as it goes.
func animateClipScroll(clip objc.ID, y float64) {
	context := objc.ID(apple.Class("NSAnimationContext"))
	ffi.Send(context, sel("beginGrouping"))
	if ctx := ffi.GetID(context, sel("currentContext")); ctx != 0 {
		ffi.SendFloat(ctx, sel("setDuration:"), scrollbar.Animation.Seconds())
	}
	ffi.SendPoint(ffi.GetID(clip, sel("animator")), sel("setBoundsOrigin:"), apple.CGPoint{X: 0, Y: y})
	ffi.Send(context, sel("endGrouping"))
}
