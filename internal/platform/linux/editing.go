//go:build linux && !android

package linux

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// Text inputs are GTK's own: a GtkEntry for one line, or a GtkTextView in
// a GtkScrolledWindow when multiline, hosted in the input's widget at its
// content box; the view draws the box. A text view has no placeholder, so
// a label under it shows one while the text is empty. The editors' signals
// answer maxLength (insert-text, cut and inserted again) and Return
// natively, and field.State turns them into NSH's events, holding a value
// the app sets while an input method preedits until the preedit ends.
// GTK counts characters, which the backend converts to UTF-16 units.
//
// Each editor's CSS is a display provider scoped to the editor's name,
// since a widget's own provider never reaches the nodes inside it: the
// selection, the placeholder, the caret.

// GtkTextIter, opaque and on the stack in C; generously sized.
type textIter [32]uintptr

var (
	cbEntryInsert, cbEntryDelete, cbEntrySelection, cbPreedit                               uintptr
	cbBufferChanged, cbBufferInsert, cbBufferDelete, cbBufferMark, cbAreaKey, cbInputScroll uintptr
	editorProviders                                                                         atomic.Int64
)

func bindEditing() {
	bindEditorFont()
	for _, f := range []struct {
		fn   *uintptr
		name string
	}{
		{&ffi.Sym.GtkTextViewNew, "gtk_text_view_new"},
		{&ffi.Sym.GtkTextViewGetBuffer, "gtk_text_view_get_buffer"},
		{&ffi.Sym.GtkTextViewSetWrapMode, "gtk_text_view_set_wrap_mode"},
		{&ffi.Sym.GtkTextViewSetEditable, "gtk_text_view_set_editable"},
		{&ffi.Sym.GtkTextViewSetCursorVisible, "gtk_text_view_set_cursor_visible"},
		{&ffi.Sym.GtkTextViewSetJustification, "gtk_text_view_set_justification"},
		{&ffi.Sym.GtkTextViewSetAcceptsTab, "gtk_text_view_set_accepts_tab"},
		{&ffi.Sym.GtkTextViewSetInputPurpose, "gtk_text_view_set_input_purpose"},
		{&ffi.Sym.GtkTextViewSetInputHints, "gtk_text_view_set_input_hints"},
		{&ffi.Sym.GtkTextViewSetTopMargin, "gtk_text_view_set_top_margin"},
		{&ffi.Sym.GtkTextViewSetBottomMargin, "gtk_text_view_set_bottom_margin"},
		{&ffi.Sym.GtkTextViewSetLeftMargin, "gtk_text_view_set_left_margin"},
		{&ffi.Sym.GtkTextViewSetRightMargin, "gtk_text_view_set_right_margin"},
		{&ffi.Sym.GtkTextViewResetImContext, "gtk_text_view_reset_im_context"},
		{&ffi.Sym.GtkWidgetObserveControllers, "gtk_widget_observe_controllers"},
		{&ffi.Sym.GtkEventControllerKeyGetType, "gtk_event_controller_key_get_type"},
		{&ffi.Sym.GtkEventControllerKeyGetImContext, "gtk_event_controller_key_get_im_context"},
		{&ffi.Sym.GtkImContextReset, "gtk_im_context_reset"},
		{&ffi.Sym.GtkTextBufferSetText, "gtk_text_buffer_set_text"},
		{&ffi.Sym.GtkTextBufferGetText, "gtk_text_buffer_get_text"},
		{&ffi.Sym.GtkTextBufferGetBounds, "gtk_text_buffer_get_bounds"},
		{&ffi.Sym.GtkTextBufferGetSelectionBounds, "gtk_text_buffer_get_selection_bounds"},
		{&ffi.Sym.GtkTextBufferGetIterAtOffset, "gtk_text_buffer_get_iter_at_offset"},
		{&ffi.Sym.GtkTextBufferSelectRange, "gtk_text_buffer_select_range"},
		{&ffi.Sym.GtkTextBufferInsert, "gtk_text_buffer_insert"},
		{&ffi.Sym.GtkTextBufferInsertAtCursor, "gtk_text_buffer_insert_at_cursor"},
		{&ffi.Sym.GtkTextBufferDelete, "gtk_text_buffer_delete"},
		{&ffi.Sym.GtkTextBufferDeleteSelection, "gtk_text_buffer_delete_selection"},
		{&ffi.Sym.GtkTextBufferBeginUserAction, "gtk_text_buffer_begin_user_action"},
		{&ffi.Sym.GtkTextBufferEndUserAction, "gtk_text_buffer_end_user_action"},
		{&ffi.Sym.GtkTextBufferGetCanUndo, "gtk_text_buffer_get_can_undo"},
		{&ffi.Sym.GtkTextBufferUndo, "gtk_text_buffer_undo"},
		{&ffi.Sym.GtkTextBufferGetTagTable, "gtk_text_buffer_get_tag_table"},
		{&ffi.Sym.GtkTextBufferApplyTag, "gtk_text_buffer_apply_tag"},
		{&ffi.Sym.GtkTextBufferRemoveTag, "gtk_text_buffer_remove_tag"},
		{&ffi.Sym.GtkTextTagNew, "gtk_text_tag_new"},
		{&ffi.Sym.GtkTextTagTableAdd, "gtk_text_tag_table_add"},
		{&ffi.Sym.GtkTextIterGetOffset, "gtk_text_iter_get_offset"},
		{&ffi.Sym.GtkScrolledWindowNew, "gtk_scrolled_window_new"},
		{&ffi.Sym.GtkScrolledWindowSetChild, "gtk_scrolled_window_set_child"},
		{&ffi.Sym.GtkScrolledWindowSetPolicy, "gtk_scrolled_window_set_policy"},
		{&ffi.Sym.GtkScrolledWindowGetVadjustment, "gtk_scrolled_window_get_vadjustment"},
		{&ffi.Sym.GtkAdjustmentGetValue, "gtk_adjustment_get_value"},
		{&ffi.Sym.GtkAdjustmentSetValue, "gtk_adjustment_set_value"},
		{&ffi.Sym.GtkAdjustmentGetLower, "gtk_adjustment_get_lower"},
		{&ffi.Sym.GtkAdjustmentGetUpper, "gtk_adjustment_get_upper"},
		{&ffi.Sym.GtkAdjustmentGetPageSize, "gtk_adjustment_get_page_size"},
		{&ffi.Sym.GtkEditableGetSelectionBounds, "gtk_editable_get_selection_bounds"},
		{&ffi.Sym.GtkEditableInsertText, "gtk_editable_insert_text"},
		{&ffi.Sym.GtkEditableSetPosition, "gtk_editable_set_position"},
		{&ffi.Sym.GtkEditableGetDelegate, "gtk_editable_get_delegate"},
		{&ffi.Sym.GtkEntrySetInputPurpose, "gtk_entry_set_input_purpose"},
		{&ffi.Sym.GtkEntrySetInputHints, "gtk_entry_set_input_hints"},
		{&ffi.Sym.GtkEntrySetAttributes, "gtk_entry_set_attributes"},
		{&ffi.Sym.GtkWidgetSetName, "gtk_widget_set_name"},
		{&ffi.Sym.GtkLabelSetText, "gtk_label_set_text"},
		{&ffi.Sym.GtkLabelSetAttributes, "gtk_label_set_attributes"},
		{&ffi.Sym.GtkLabelSetXalign, "gtk_label_set_xalign"},
		{&ffi.Sym.GtkLabelSetYalign, "gtk_label_set_yalign"},
		{&ffi.Sym.GtkStyleContextAddProviderForDisplay, "gtk_style_context_add_provider_for_display"},
		{&ffi.Sym.GtkStyleContextRemoveProviderForDisplay, "gtk_style_context_remove_provider_for_display"},
	} {
		bindSym(f.fn, gtkLib, f.name)
	}
	bindSym(&ffi.Sym.GSignalStopEmissionByName, gobjectLib, "g_signal_stop_emission_by_name")
	bindSym(&ffi.Sym.GObjectSet, gobjectLib, "g_object_set")
}

func init() {
	cbEntryInsert = ffi.EntryInsertCallback(entryInsertCallback)
	cbEntryDelete = ffi.EntryDeleteCallback(entryDeleteCallback)
	cbEntrySelection = ffi.EntrySelectionCallback(entrySelectionCallback)
	cbPreedit = ffi.PreeditCallback(preeditCallback)
	cbBufferChanged = ffi.BufferChangedCallback(bufferChangedCallback)
	cbBufferInsert = ffi.BufferInsertCallback(bufferInsertCallback)
	cbBufferDelete = ffi.BufferDeleteCallback(bufferDeleteCallback)
	cbBufferMark = ffi.BufferMarkCallback(bufferMarkCallback)
	cbAreaKey = ffi.AreaKeyCallback(areaKeyCallback)
	cbInputScroll = ffi.InputScrollCallback(inputScrollCallback)
}

// cssColor is c in CSS.
func cssColor(c driver.Color) string {
	r, g, b, a := c.Components()
	return fmt.Sprintf("rgba(%d,%d,%d,%.3f)", int(r*255), int(g*255), int(b*255), a)
}

// editorNames numbers editors across the process. Each editor's CSS is the display's, so it reaches every window, and node ids start again in each window: named by its id, an editor took the CSS of another window's editor with the same id, one still open or one closed with its provider left, such as a family its own CSS leaves to GTK's default.
var editorNames atomic.Uint64

// editorName is the widget name v's CSS selects.
func editorName(v *view) string { return fmt.Sprintf("nsgo-input-%d", v.editorNum) }

// entryStyle is the CSS an editor takes: no look of GTK's own, the view
// draws its box, and the input's text style, caret, selection and
// placeholder colors. A text view's placeholder label takes the text style too.
func entryStyle(v *view) string {
	in := v.inputConfig()
	f := in.Style.Font
	name := "#" + editorName(v)
	all := name + ", " + name + " *, " + name + "-hint"
	var b strings.Builder
	fmt.Fprintf(&b, "%s { padding: 0; margin: 0; min-width: 0; min-height: 0; border: none; border-radius: 0; box-shadow: none; background: none; background-color: transparent; outline: none; }\n", all)
	caret := in.Style.Color
	if in.Caret() != 0 {
		caret = in.Caret()
	}
	caretCSS := cssColor(caret)
	if in.HideCaret {
		caretCSS = "transparent"
	}
	fmt.Fprintf(&b, "%s { color: %s; caret-color: %s; }\n", all, cssColor(in.Style.Color), caretCSS)
	// The caret's blink taken over from GTK (caret.go): the class hides the caret it draws.
	off := name + "." + caretOffClass
	fmt.Fprintf(&b, "%s, %s > text, %s * { caret-color: transparent; -gtk-secondary-caret-color: transparent; }\n", off, off, off)
	if f.Family != "" {
		fmt.Fprintf(&b, "%s { font-family: %s; }\n", all, gtkFamilies(f.Family))
	}
	// GTK scales CSS points by gtk-xft-dpi over 72, where pixels stay as they are; the size is already in logical pixels and carries the user's text size.
	if f.Size > 0 {
		fmt.Fprintf(&b, "%s { font-size: %.3fpx; }\n", all, float64(f.Size))
	}
	if f.Weight > 0 {
		fmt.Fprintf(&b, "%s { font-weight: %d; }\n", all, int(f.Weight))
	}
	if f.Italic {
		fmt.Fprintf(&b, "%s { font-style: italic; }\n", all)
	}
	if s := in.Style.LetterSpacing; s != 0 {
		fmt.Fprintf(&b, "%s { letter-spacing: %.3fpx; }\n", all, float64(s))
	}
	// A text view's lines, as a text's (text.go): Pango centers the font in each. A field's one line stays centered in its box.
	if in.Multiline && in.Style.LineHeight > 0 {
		fmt.Fprintf(&b, "%s { line-height: %.3fpx; }\n", all, float64(in.Style.LineHeight))
	}
	if features := driver.FontCSSFeatureSettings(f); features != "" {
		fmt.Fprintf(&b, "%s { font-feature-settings: %s; }\n", all, features)
	}
	if variations := driver.FontCSSVariationSettings(f); variations != "" {
		fmt.Fprintf(&b, "%s { font-variation-settings: %s; }\n", all, variations)
	}
	if c := in.Highlight(); c != 0 {
		fmt.Fprintf(&b, "%s selection { background-color: %s; color: %s; }\n", name, cssColor(c), cssColor(in.Style.Color))
	}
	placeholder := in.Style.Color.Faded(0.5)
	if in.PlaceholderColor != 0 {
		placeholder = in.PlaceholderColor
	}
	fmt.Fprintf(&b, "%s placeholder, #%s-hint { color: %s; opacity: 1; }\n", name, editorName(v), cssColor(placeholder))
	return b.String()
}

// editorBounds returns the box v's editor fills: the padding box for a
// multiline text view so its scroll bar runs along the edges and its text
// scrolls under the padding, or the content box for a single-line entry.
func editorBounds(in *driver.InputConfig) driver.Bounds {
	b := in.Content
	if !in.Multiline {
		return b
	}
	p := in.Padding
	return driver.Bounds{
		Origin: driver.Point{X: b.Origin.X - p.Left, Y: b.Origin.Y - p.Top},
		Size:   driver.Size{Width: b.Size.Width + p.Left + p.Right, Height: b.Size.Height + p.Top + p.Bottom},
	}
}

// configure applies an input's look and behavior to its editor, making
// it on the first configuration and again when it becomes or stops being
// multiline.
func (w *window) configure(v *view, in *driver.InputConfig) {
	if v.kind == driver.KindInput && v.entry != 0 && w.focus == v && !v.inputConfig().Readonly && !v.inputConfig().Disabled &&
		(in.Disabled || in.Readonly || in.Multiline != (v.textView != 0)) {
		// Commit any active preedit while the old config still allows edits,
		// before turning disabled/read-only or rebuilding the editor.
		if v.textView != 0 && v.preedit.Active() {
			v.preedit.BeginForceFinish()
			ffi.GtkTextViewResetImContext(v.textView)
		}
		w.finishPreedit(v)
	}
	v.input = in
	v.fs.Config = *in
	if v.kind != driver.KindInput {
		return
	}
	if v.entry != 0 && in.Multiline != (v.textView != 0) {
		text := w.editorText(v)
		focused := w.focus == v
		w.dropEditor(v)
		w.makeEditor(v, in.Multiline)
		w.setText(v, text)
		if focused {
			w.focusEntry(v)
		}
	} else if v.entry == 0 {
		w.makeEditor(v, in.Multiline)
	}
	w.queueAllocate(v.widget)
	editable := boolInt(!in.Readonly && !in.Disabled)
	purpose, hints := inputPurpose(in)
	dir := gtkTextDir(in.Style.RTL)
	if v.textView != 0 {
		// GTK_POLICY_AUTOMATIC = 1, GTK_POLICY_NEVER = 2, GTK_POLICY_EXTERNAL = 3. EXTERNAL hides GTK's scrollbar while keeping scrolling enabled.
		vpolicy := int32(1)
		if in.HideIndicator {
			vpolicy = 3
		}
		ffi.GtkScrolledWindowSetPolicy(v.entry, 2, vpolicy)
		tv := v.textView
		directTree(v.entry, dir)
		ffi.GtkWidgetSetDirection(v.hint, dir)
		ffi.GtkTextViewSetEditable(tv, editable)
		ffi.GtkTextViewSetCursorVisible(tv, boolInt(!in.HideCaret && !in.Readonly))
		ffi.GtkTextViewSetInputPurpose(tv, purpose)
		ffi.GtkTextViewSetInputHints(tv, hints)
		p := in.Padding
		ffi.GtkTextViewSetTopMargin(tv, int32(math.Round(float64(p.Top))))
		ffi.GtkTextViewSetBottomMargin(tv, int32(math.Round(float64(p.Bottom))))
		ffi.GtkTextViewSetLeftMargin(tv, int32(math.Round(float64(p.Left))))
		ffi.GtkTextViewSetRightMargin(tv, int32(math.Round(float64(p.Right))))
		justify, x := int32(0), float32(0)
		if in.Style.RTL {
			justify, x = 1, 1
		}
		switch in.Style.Align {
		case driver.TextAlignCenter:
			justify, x = 2, 0.5
		case driver.TextAlignEnd:
			if in.Style.RTL {
				justify, x = 0, 0
			} else {
				justify, x = 1, 1
			}
		}
		ffi.GtkTextViewSetJustification(tv, justify)
		ffi.GtkLabelSetText(v.hint, cstr(in.Placeholder))
		ffi.GtkLabelSetXalign(v.hint, x)
		setWidgetLanguage(v.hint, in.Style.Font.Language, in.Placeholder, true)
		text := w.editorText(v)
		w.applyBufferStyle(v, text)
		w.updateEditorPlaceholder(v)
		v.showHint(text)
	} else {
		directTree(v.entry, dir)
		ffi.GtkEntrySetPlaceholderText(v.entry, cstr(in.Placeholder))
		ffi.GtkEntrySetVisibility(v.entry, boolInt(!in.Masked))
		ffi.GtkEditableSetEditable(v.entry, editable)
		ffi.GtkEntrySetInputPurpose(v.entry, purpose)
		ffi.GtkEntrySetInputHints(v.entry, hints)
		setWidgetLanguage(v.entry, in.Style.Font.Language, "", false)
		switch in.Style.Align {
		case driver.TextAlignCenter:
			ffi.GtkEntrySetAlignment(v.entry, 0.5)
		case driver.TextAlignEnd:
			ffi.GtkEntrySetAlignment(v.entry, 1)
		default:
			ffi.GtkEntrySetAlignment(v.entry, 0)
		}
	}
	ffi.GtkWidgetSetSensitive(v.entry, boolInt(!in.Disabled))
	// GTK takes the focus from an editor it makes insensitive without its focus controller's leave, so the blur is reported here, after the composition finished above.
	if in.Disabled && w.focus == v {
		w.focus = nil
		w.keyMatcher.Reset()
		w.stopCaretBlink()
		if v.events.Has(driver.EventBlur) {
			w.engine.Dispatch(driver.Event{Kind: driver.EventBlur, ID: v.id})
		}
	}
	w.styleEntry(v)
}

// GTK's input purposes and hints.
const (
	purposeFreeForm, purposeDigits, purposeNumber, purposePhone = 0, 2, 3, 4
	purposeURL, purposeEmail, purposeName, purposePassword      = 5, 6, 7, 8
	purposePIN                                                  = 9

	hintSpellcheck, hintNoSpellcheck           = 1 << 0, 1 << 1
	hintUppercaseChars, hintUppercaseWords     = 1 << 4, 1 << 5
	hintUppercaseSentences, hintWordCompletion = 1 << 6, 1 << 2
)

// inputPurpose is what an input holds and how it is typed, for GTK's
// input methods and on-screen keyboards.
func inputPurpose(in *driver.InputConfig) (purpose, hints int32) {
	switch in.AutoComplete {
	case driver.AutoCompleteEmail:
		purpose = purposeEmail
	case driver.AutoCompleteTel:
		purpose = purposePhone
	case driver.AutoCompleteURL:
		purpose = purposeURL
	case driver.AutoCompleteName, driver.AutoCompleteGivenName, driver.AutoCompleteFamilyName, driver.AutoCompleteMiddleName:
		purpose = purposeName
	case driver.AutoCompletePassword, driver.AutoCompleteNewPassword:
		purpose = purposePassword
	case driver.AutoCompleteOneTimeCode:
		// GTK's PIN is digits only, so a code of letters too is free form.
		purpose = purposeFreeForm
		if in.KeyboardType == driver.KeyboardNumber {
			purpose = purposePIN
		}
	default:
		purpose = map[driver.KeyboardType]int32{driver.KeyboardEmail: purposeEmail, driver.KeyboardNumber: purposeDigits,
			driver.KeyboardDecimal: purposeNumber, driver.KeyboardPhone: purposePhone, driver.KeyboardURL: purposeURL}[in.KeyboardType]
	}
	if in.Masked && !in.Multiline {
		purpose = purposePassword
	}
	hints = hintSpellcheck | hintWordCompletion
	if in.NoAutoCorrect {
		hints = hintNoSpellcheck
	}
	switch in.AutoCapitalize {
	case driver.AutoCapitalizeSentences:
		hints |= hintUppercaseSentences
	case driver.AutoCapitalizeWords:
		hints |= hintUppercaseWords
	case driver.AutoCapitalizeCharacters:
		hints |= hintUppercaseChars
	}
	return purpose, hints
}

// makeEditor makes v's editor and connects its signals.
func (w *window) makeEditor(v *view, multiline bool) {
	if v.editorNum == 0 {
		v.editorNum = editorNames.Add(1)
	}
	v.fs.ID, v.fs.Dispatch = v.id, func(ev driver.Event) {
		if !w.closing.Load() && !v.deleted {
			w.engine.Dispatch(ev)
		}
	}
	v.inputScrollApplied = 0
	v.lastInputScroll = driver.Point{}
	v.lastInputScrollMax = 0
	v.lastInputApplied = 0
	v.inputScrollReported = false
	firstView := firstChildView(v.widget)
	if multiline {
		// The placeholder is exposed on the text view itself (GTK_ACCESSIBLE_PROPERTY_PLACEHOLDER), so its drawn label stays out of AT-SPI.
		v.hint = newAccessibleWidget(ffi.GtkLabelGetType(), enumValue("role", placeholderLabelRole))
		ffi.GObjectRefSink(v.hint)
		ffi.GtkWidgetSetFocusable(v.hint, 0)
		ffi.GtkWidgetSetCanTarget(v.hint, 0)
		ffi.GtkLabelSetWrap(v.hint, 1)
		// At the top of the content box, where the text view's first line is: a label centers its lines in its box.
		ffi.GtkLabelSetYalign(v.hint, 0)
		ffi.GtkWidgetSetName(v.hint, cstr(editorName(v)+"-hint"))
		ffi.GtkWidgetInsertBefore(v.hint, v.widget, firstView)
		v.entry = ffi.GtkScrolledWindowNew()
		ffi.GObjectRefSink(v.entry)
		ffi.GtkScrolledWindowSetPolicy(v.entry, 2, 1) // never across, as needed down
		v.textView = ffi.GtkTextViewNew()
		ffi.GtkTextViewSetWrapMode(v.textView, 3) // words, then characters
		ffi.GtkTextViewSetAcceptsTab(v.textView, 0)
		ffi.GtkScrolledWindowSetChild(v.entry, v.textView)
		v.buffer = ffi.GtkTextViewGetBuffer(v.textView)
		w.entries[v.textView] = v
		w.entries[v.buffer] = v
		gSignalConnect(v.buffer, "changed", cbBufferChanged, w.handle)
		gSignalConnect(v.buffer, "insert-text", cbBufferInsert, w.handle)
		gSignalConnect(v.buffer, "delete-range", cbBufferDelete, w.handle)
		gSignalConnect(v.buffer, "mark-set", cbBufferMark, w.handle)
		gSignalConnect(v.textView, "preedit-changed", cbPreedit, w.handle)
		gSignalConnect(v.textView, "paste-clipboard", cbPasteClipboard, w.handle)
		// Added after GtkTextView's own focus controller so GTK's focus-out
		// tells the GtkIMContext to leave before our leave callback runs.
		focus := ffi.GtkEventControllerFocusNew()
		gSignalConnect(focus, "enter", cbEntryFocusEnter, w.handle)
		gSignalConnect(focus, "leave", cbEntryFocusLeave, w.handle)
		ffi.GtkWidgetAddController(v.textView, focus)
		w.entries[focus] = v
		v.vadj = ffi.GtkScrolledWindowGetVadjustment(v.entry)
		if v.vadj != 0 {
			w.entries[v.vadj] = v
			gSignalConnect(v.vadj, "value-changed", cbInputScroll, w.handle)
			gSignalConnect(v.vadj, "changed", cbInputScroll, w.handle)
		}
		keys := ffi.GtkEventControllerKeyNew()
		ffi.GtkEventControllerSetPropagationPhase(keys, propagationPhaseCapture)
		gSignalConnect(keys, "key-pressed", cbAreaKey, w.handle)
		ffi.GtkWidgetAddController(v.textView, keys)
		w.entries[keys] = v
		ffi.GtkWidgetSetName(v.textView, cstr(editorName(v)))
	} else {
		v.entry = newEntry()
		ffi.GObjectRefSink(v.entry)
		gSignalConnect(v.entry, "changed", cbEntryChanged, w.handle)
		gSignalConnect(v.entry, "activate", cbEntryActivate, w.handle)
		gSignalConnect(v.entry, "insert-text", cbEntryInsert, w.handle)
		gSignalConnect(v.entry, "delete-text", cbEntryDelete, w.handle)
		gSignalConnect(v.entry, "notify::cursor-position", cbEntrySelection, w.handle)
		gSignalConnect(v.entry, "notify::selection-bound", cbEntrySelection, w.handle)
		// The entry's text widget, not the entry, takes the focus. Adding our
		// focus controller after GtkText's own ensures GTK's focus-out runs
		// gtk_im_context_focus_out before our leave callback commits or blurs.
		if text := ffi.GtkEditableGetDelegate(v.entry); text != 0 {
			focus := ffi.GtkEventControllerFocusNew()
			gSignalConnect(focus, "enter", cbEntryFocusEnter, w.handle)
			gSignalConnect(focus, "leave", cbEntryFocusLeave, w.handle)
			ffi.GtkWidgetAddController(text, focus)
			w.entries[focus] = v
			gSignalConnect(text, "preedit-changed", cbPreedit, w.handle)
			gSignalConnect(text, "paste-clipboard", cbPasteClipboard, w.handle)
			w.entries[text] = v
			trackAccessText(v, v.entry, text)
		}
		ffi.GtkWidgetSetName(v.entry, cstr(editorName(v)))
	}
	// Hosted in the input's widget underneath any overlay children such as a Scrollbar host.
	ffi.GtkWidgetInsertBefore(v.entry, v.widget, firstView)
	w.entries[v.entry] = v
	v.editorFocusable = w.inputFocusWidget(v) != 0
	if v.viewProps().ActiveDescendant != 0 || v.viewProps().Controls != nil {
		w.updateActiveAndControlsRelations(v)
	}
	if v.provider == 0 {
		v.provider = ffi.GtkCssProviderNew()
		ffi.GtkStyleContextAddProviderForDisplay(ffi.GdkDisplayGetDefault(), v.provider, 800)
		editorProviders.Add(1)
	}
}

// dropEditor unparents and releases v's editor.
func (w *window) dropEditor(v *view) {
	w.clearEditorRelations(v)
	untrackAccessText(v)
	if w.focus == v {
		w.focus = nil
	}
	if w.caret.v == v {
		w.stopCaretBlink()
	}
	v.preedit.Reset()
	for k, e := range w.entries {
		if e == v {
			delete(w.entries, k)
		}
	}
	for _, p := range []*uintptr{&v.entry, &v.hint} {
		if *p != 0 {
			w.unparentWidget(*p)
			gObjectUnref(*p)
			*p = 0
		}
	}
	v.textView, v.buffer, v.vadj = 0, 0, 0
	v.editorFocusable = false
	v.langTag, v.keepAllTag = 0, 0
	v.riseTags = nil
	v.editorPlaceholder.reset()
}

// setWidgetLanguage sets or clears a PangoAttrList carrying language (and, for Korean multiline placeholder labels, keep-all word breaks) on a GtkLabel or GtkEntry.
func setWidgetLanguage(widget uintptr, language, text string, label bool) {
	if language == "" {
		if label {
			ffi.GtkLabelSetAttributes(widget, 0)
		} else {
			ffi.GtkEntrySetAttributes(widget, 0)
		}
		return
	}
	list := ffi.PangoAttrListNew()
	if attr := ffi.PangoAttrLanguageNew(ffi.PangoLanguageFromString(cstr(language))); attr != 0 {
		setAttributeRange(attr, 0, ^uint32(0))
		ffi.PangoAttrListInsert(list, attr)
	}
	if label && driver.KeepAllWords(language) && text != "" {
		for _, r := range driver.KeepAllWordRanges(text) {
			if attr := ffi.PangoAttrAllowBreaksNew(0); attr != 0 {
				setAttributeRange(attr, uint32(r[0]), uint32(r[1]))
				ffi.PangoAttrListInsert(list, attr)
			}
		}
	}
	if label {
		ffi.GtkLabelSetAttributes(widget, list)
	} else {
		ffi.GtkEntrySetAttributes(widget, list)
	}
	ffi.PangoAttrListUnref(list)
}

// applyBufferStyle updates language, word breaks and baselines after edits and reflow.
func (w *window) applyBufferStyle(v *view, text string) {
	lang := v.inputConfig().Style.Font.Language
	var start, end textIter
	gtkTextBufferGetBounds(v.buffer, &start, &end)
	w.alignBuffer(v, text, &start, &end)
	if lang != "" {
		if v.langTag == 0 {
			tag := ffi.GtkTextTagNew(nil)
			ffi.GtkTextTagTableAdd(ffi.GtkTextBufferGetTagTable(v.buffer), tag)
			gObjectUnref(tag)
			v.langTag = tag
		}
		ffi.GObjectSetString(v.langTag, cstr("language"), cstr(lang), 0)
		gtkTextBufferApplyTag(v.buffer, v.langTag, &start, &end)
	} else if v.langTag != 0 {
		ffi.GObjectSetInt(v.langTag, cstr("language-set"), 0, 0)
		gtkTextBufferRemoveTag(v.buffer, v.langTag, &start, &end)
	}
	if v.keepAllTag != 0 {
		gtkTextBufferRemoveTag(v.buffer, v.keepAllTag, &start, &end)
	}
	if driver.KeepAllWords(lang) {
		ranges := keepAllRuneRanges(text)
		if len(ranges) > 0 {
			if v.keepAllTag == 0 {
				tag := ffi.GtkTextTagNew(nil)
				ffi.GObjectSetInt(tag, cstr("allow-breaks"), 0, 0)
				ffi.GtkTextTagTableAdd(ffi.GtkTextBufferGetTagTable(v.buffer), tag)
				gObjectUnref(tag)
				v.keepAllTag = tag
			}
			var a, b textIter
			for _, r := range ranges {
				gtkTextBufferGetIterAtOffset(v.buffer, &a, int32(r[0]))
				gtkTextBufferGetIterAtOffset(v.buffer, &b, int32(r[1]))
				gtkTextBufferApplyTag(v.buffer, v.keepAllTag, &a, &b)
			}
		}
	}
}

// releaseEditor lets a deleted input's editor and CSS go.
func (w *window) releaseEditor(v *view) {
	if v.provider != 0 {
		ffi.GtkStyleContextRemoveProviderForDisplay(ffi.GdkDisplayGetDefault(), v.provider)
		gObjectUnref(v.provider)
		editorProviders.Add(-1)
		v.provider = 0
	}
	if v.entry != 0 {
		w.dropEditor(v)
		w.keyframeChanged(v)
	}
}

// styleEntry reloads the editor's CSS from its input configuration.
func (w *window) styleEntry(v *view) {
	if v.provider != 0 {
		ffi.GtkCssProviderLoadFromString(v.provider, cstr(entryStyle(v)))
	}
}

// editorText is the text v's editor holds.
func (w *window) editorText(v *view) string {
	if v.buffer != 0 {
		var start, end textIter
		gtkTextBufferGetBounds(v.buffer, &start, &end)
		p := gtkTextBufferGetText(v.buffer, &start, &end, 0)
		s := goString(p)
		gFree(p)
		return s
	}
	if v.entry != 0 {
		return goString(ffi.GtkEditableGetText(v.entry))
	}
	return ""
}

// setText sets the editor's text, reporting nothing, keeping the caret
// where it was, or at the end if it was there.
func (w *window) setText(v *view, text string) {
	old := w.editorText(v)
	if old == text {
		return
	}
	oldLen := utf8.RuneCountInString(old)
	_, oldEnd := w.selection(v)
	v.setting = true
	if v.buffer != 0 {
		ffi.GtkTextBufferSetText(v.buffer, cstr(text), -1)
	} else {
		ffi.GtkEditableSetText(v.entry, cstr(text))
	}
	newLen := utf8.RuneCountInString(text)
	at := min(oldEnd, newLen)
	if oldEnd >= oldLen {
		at = newLen
	}
	if v.buffer != 0 {
		var it textIter
		gtkTextBufferGetIterAtOffset(v.buffer, &it, int32(at))
		gtkTextBufferSelectRange(v.buffer, &it, &it)
		runtime.KeepAlive(&it)
	} else {
		ffi.GtkEditableSelectRegion(v.entry, int32(at), int32(at))
	}
	v.setting = false
	u := unitsOf(text, at)
	v.fs.SetSelection(driver.TextRange{Start: u, End: u})
	w.updateHint(v)
}

// updateHint shows a text view's placeholder while its text and IME preedit are empty.
func (w *window) updateHint(v *view) {
	if v.hint != 0 {
		v.showHint(w.editorText(v))
	}
}

func (v *view) showHint(text string) {
	ffi.GtkWidgetSetVisible(v.hint, boolInt(shouldShowHint(v.inputConfig().Placeholder, text, v.preedit.Active())))
}

// setValue sets an input's text unless the user edited it after edit
// number count; during a preedit it waits for its end.
func (w *window) setValue(v *view, value string, count uint32) {
	if v.entry != 0 && v.fs.Value(value, count) {
		w.setText(v, value)
	}
}

// selection is the editor's selection in characters.
func (w *window) selection(v *view) (start, end int) {
	if v.buffer != 0 {
		var s, e textIter
		gtkTextBufferGetSelectionBound(v.buffer, &s, &e)
		so, eo := int(ffi.GtkTextIterGetOffset(uintptr(unsafe.Pointer(&s)))), int(ffi.GtkTextIterGetOffset(uintptr(unsafe.Pointer(&e))))
		runtime.KeepAlive(&s)
		runtime.KeepAlive(&e)
		return so, eo
	}
	var s, e int32
	ffi.GtkEditableGetSelectionBounds(v.entry, &s, &e)
	return int(min(s, e)), int(max(s, e))
}

// unitsOf converts n characters of text to UTF-16 units, and charsOf
// back.
func unitsOf(text string, n int) int {
	i := 0
	for b := range text {
		if i == n {
			return driver.UTF16Units(text, b)
		}
		i++
	}
	return driver.UTF16Len(text)
}

func charsOf(text string, units int) int {
	return utf8.RuneCountInString(text[:driver.UTF16Offset(text, units)])
}

// selectRange is ItemSelection.
func (w *window) selectRange(v *view, r driver.TextRange) {
	if v.entry == 0 {
		return
	}
	text := w.editorText(v)
	start, end := charsOf(text, max(r.Start, 0)), charsOf(text, max(r.End, r.Start))
	v.setting = true
	if v.buffer != 0 {
		var s, e textIter
		gtkTextBufferGetIterAtOffset(v.buffer, &s, int32(end))
		gtkTextBufferGetIterAtOffset(v.buffer, &e, int32(start))
		gtkTextBufferSelectRange(v.buffer, &s, &e)
	} else {
		ffi.GtkEditableSelectRegion(v.entry, int32(start), int32(end))
	}
	v.setting = false
	v.fs.SetSelection(driver.TextRange{Start: unitsOf(text, start), End: unitsOf(text, end)})
}

// commitComposition is ItemCommitComposition: GTK resets the editor's input method, as it does when the focus leaves, and what it composed is committed as on a blur. A value the app set during the composition replaces what was composed instead, as GTK keeps the preedit out of the text: what an input method commits on the reset anyway, as IBus engines in commit mode, Hangul and GtkIMContextSimple's tentative match do, is not the user's edit.
func (w *window) commitComposition(v *view) {
	if v.entry == 0 || !v.preedit.Active() {
		return
	}
	value, ok := v.fs.Replace(func() {
		// What the reset brings back, a commit or the preedit's end, belongs to a composition that is over.
		v.preedit.Reset()
		resetInputMethod(v)
		v.preedit.Reset()
	})
	if !ok {
		v.preedit.BeginForceFinish()
		resetInputMethod(v)
		w.finishPreedit(v)
		return
	}
	w.setText(v, value)
	w.updateHint(v)
}

// resetInputMethod resets the input method context of v's editor (its entry's text, or its text view), which GTK keeps private and hands to the editor's key controller. gtk_text_view_reset_im_context resets only after a key the input method took, not a composition that came without one.
func resetInputMethod(v *view) {
	widget := v.textView
	if widget == 0 {
		widget = ffi.GtkEditableGetDelegate(v.entry)
	}
	if widget == 0 {
		return
	}
	controllers := ffi.GtkWidgetObserveControllers(widget)
	if controllers == 0 {
		return
	}
	defer gObjectUnref(controllers)
	key := ffi.GtkEventControllerKeyGetType()
	for i := range ffi.GListModelGetNItems(controllers) {
		c := ffi.GListModelGetItem(controllers, i)
		if c == 0 {
			continue
		}
		var im uintptr
		if ffi.GTypeCheckInstanceIsA(c, key) != 0 {
			im = ffi.GtkEventControllerKeyGetImContext(c)
		}
		gObjectUnref(c)
		if im != 0 {
			ffi.GtkImContextReset(im)
			return
		}
	}
}

// insertText is ItemInsertText: replaces the current selection (or inserts at
// a collapsed caret) with text as a native edit obeying single-line,
// MaxLength, Readonly and Disabled rules, preserving GTK undo history and
// reporting one EventChangeText without firing EventKeyPress or EventPaste.
func (w *window) insertText(v *view, text string) {
	if v.entry == 0 || v.inputConfig().Readonly || v.inputConfig().Disabled {
		return
	}
	if v.preedit.Active() {
		if v.textView != 0 {
			v.preedit.BeginForceFinish()
			ffi.GtkTextViewResetImContext(v.textView)
		}
		w.finishPreedit(v)
	}
	current := w.editorText(v)
	sChar, eChar := w.selection(v)
	sel := driver.TextRange{Start: unitsOf(current, sChar), End: unitsOf(current, eChar)}
	edit, ok := driver.ApplyInsert(current, sel, text, *v.inputConfig())
	if !ok {
		return
	}
	startChar := charsOf(current, edit.Start)
	endChar := charsOf(current, edit.End)
	caretChar := startChar + utf8.RuneCountInString(edit.Text)
	v.setting = true
	if v.buffer != 0 {
		ffi.GtkTextBufferBeginUserAction(v.buffer)
		var s, e textIter
		gtkTextBufferGetIterAtOffset(v.buffer, &s, int32(startChar))
		if startChar != endChar {
			gtkTextBufferGetIterAtOffset(v.buffer, &e, int32(endChar))
			gtkTextBufferDelete(v.buffer, &s, &e)
		}
		if edit.Text != "" {
			ffi.GtkTextBufferInsert(v.buffer, uintptr(unsafe.Pointer(&s)), cstr(edit.Text), int32(len(edit.Text)))
		}
		gtkTextBufferSelectRange(v.buffer, &s, &s)
		runtime.KeepAlive(&s)
		runtime.KeepAlive(&e)
		ffi.GtkTextBufferEndUserAction(v.buffer)
	} else {
		ffi.GtkEditableSelectRegion(v.entry, int32(startChar), int32(endChar))
		if delegate := ffi.GtkEditableGetDelegate(v.entry); delegate != 0 {
			if startChar != endChar {
				ffi.GSignalEmitByName(delegate, cstr("backspace"))
			}
			if edit.Text != "" {
				ffi.GSignalEmitByNameString(delegate, cstr("insert-at-cursor"), cstr(edit.Text))
			}
		} else {
			if startChar != endChar {
				ffi.GtkEditableDeleteSelection(v.entry)
			}
			if edit.Text != "" {
				pos := int32(startChar)
				ffi.GtkEditableInsertText(v.entry, cstr(edit.Text), int32(len(edit.Text)), &pos)
			}
		}
		if sNow, eNow := w.selection(v); sNow != caretChar || eNow != caretChar {
			ffi.GtkEditableSelectRegion(v.entry, int32(caretChar), int32(caretChar))
		}
	}
	v.setting = false
	after := w.editorText(v)
	if v.buffer != 0 {
		w.applyBufferStyle(v, after)
		v.showHint(after)
	}
	if v.fs.Edited(after) {
		v.preedit.Edited()
	}
	w.blinkCaret(v)
	if v.fs.Events.Has(driver.EventSelectionChange) {
		w.reportSelection(v)
	} else {
		sNow, eNow := w.selection(v)
		v.fs.SetSelection(driver.TextRange{Start: unitsOf(after, sNow), End: unitsOf(after, eNow)})
		w.caretMoved(v)
	}
}

// reportSelection reports the user's selection in UTF-16 units.
func (w *window) reportSelection(v *view) {
	if !v.setting {
		w.caretMoved(v)
	}
	if v.setting || v.entry == 0 || !v.fs.Events.Has(driver.EventSelectionChange) {
		return
	}
	text := w.editorText(v)
	s, e := w.selection(v)
	v.fs.Selected(driver.TextRange{Start: unitsOf(text, s), End: unitsOf(text, e)})
}

// edited reports the user's edit.
func (w *window) edited(v *view) {
	text := w.editorText(v)
	if v.buffer != 0 {
		w.applyBufferStyle(v, text)
		v.showHint(text)
	}
	if v.setting {
		return
	}
	if v.fs.Edited(text) {
		v.preedit.Edited()
	}
	w.blinkCaret(v)
	w.reportSelection(v)
}

// focusedEntry returns the input with keyboard focus, or nil.
func (w *window) focusedEntry() *view { return w.focus }

// focusEntry moves keyboard focus to v's editor without selecting a
// single-line field's text, or away from the focused one when v is nil.
func (w *window) focusEntry(v *view) {
	w.setControlFocus(nil)
	if v != nil && v.entry != 0 {
		w.setEditorFocusable(v, true)
		if v.textView != 0 {
			ffi.GtkWidgetGrabFocus(v.textView)
		} else {
			ffi.GtkEntryGrabFocusWithoutSelecting(v.entry)
		}
		return
	}
	if top := w.toplevel(); top != 0 {
		ffi.GtkWindowSetFocus(top, 0)
	}
}

// editorOf returns the live input an editor's signal came from.
func editorOf(widget, data uintptr) (*window, *view) {
	w := windowOf(data)
	if w == nil || w.closing.Load() {
		return nil, nil
	}
	v := w.entries[widget]
	if v == nil || v.deleted {
		return nil, nil
	}
	return w, v
}

// entryChangedCallback reports a user's edit of a field.
func entryChangedCallback(entry uintptr, data uintptr) {
	if w, v := editorOf(entry, data); v != nil {
		w.edited(v)
	}
}

// entryActivateCallback is Return in a field.
func entryActivateCallback(entry uintptr, data uintptr) {
	if w, v := editorOf(entry, data); v != nil {
		if _, blur := v.fs.Return(w.editorText(v), false); blur {
			w.focusEntry(nil)
		}
	}
}

// insertion answers whether the user may insert text, reporting its key:
// a cut insertion is made here instead.
func (w *window) insertion(v *view, text string, insert func(kept string)) bool {
	if v.setting || v.clipping {
		return true
	}
	kept, ok, whole := v.fs.Insert(w.editorText(v), 0, text)
	if whole {
		return true
	}
	if ok && kept != "" {
		v.clipping = true
		insert(kept)
		v.clipping = false
	}
	return false
}

func entryInsertCallback(entry uintptr, text uintptr, length int32, position uintptr, data uintptr) {
	w, v := editorOf(entry, data)
	if v == nil {
		return
	}
	s := goString(text)
	if length >= 0 && int(length) < len(s) {
		s = s[:length]
	}
	if !w.insertion(v, s, func(kept string) { ffi.GtkEditableInsertText(entry, cstr(kept), -1, (*int32)(cPointer(position))) }) {
		ffi.GSignalStopEmissionByName(entry, cstr("insert-text"))
	}
}

func entryDeleteCallback(entry uintptr, start, end int32, data uintptr) {
	if _, v := editorOf(entry, data); v != nil && !v.setting && end != start {
		v.fs.Key("Backspace")
	}
}

func entrySelectionCallback(entry uintptr, pspec uintptr, data uintptr) {
	if w, v := editorOf(entry, data); v != nil {
		w.reportSelection(v)
	}
}

// editorHasFocus reports whether editor still owns keyboard focus. During
// focus-out GTK updates the window's focus widget and clears has-focus
// before or as GtkText/GtkTextView notifies its GtkIMContext, so a
// preedit-changed("") from focus-out sees false while a user cancelling
// preedit while focused sees true.
func (w *window) editorHasFocus(v *view, editor uintptr) bool {
	if w.focus != v || editor == 0 || ffi.GtkWidgetHasFocus(editor) == 0 {
		return false
	}
	if top := w.toplevel(); top != 0 {
		if f := gtkWindowGetFocus(top); f != editor && f != v.entry {
			return false
		}
	}
	return true
}

// commitEditorText inserts text over any selection or at the caret through
// GTK's editing APIs so MaxLength, SingleLine and EventChangeText run normally.
func (w *window) commitEditorText(v *view, text string) {
	if text == "" || v.entry == 0 || v.inputConfig().Readonly || v.inputConfig().Disabled {
		return
	}
	if v.textView != 0 {
		ffi.GtkTextBufferDeleteSelection(v.buffer, 1, 1)
		ffi.GtkTextBufferInsertAtCursor(v.buffer, cstr(text), -1)
		return
	}
	ffi.GtkEditableDeleteSelection(v.entry)
	at := ffi.GtkEditableGetPosition(v.entry)
	ffi.GtkEditableInsertText(v.entry, cstr(text), int32(len(text)), &at)
	ffi.GtkEditableSetPosition(v.entry, at)
}

// finishPreedit commits any uncommitted preedit text and ends the active
// composition before the editor blurs or stops taking text.
func (w *window) finishPreedit(v *view) {
	if commit, _ := v.preedit.Finish(); commit != "" {
		w.commitEditorText(v, commit)
	}
	if value, apply := v.fs.Compose(false, "", nil, w.editorText(v)); apply {
		w.setText(v, value)
	}
	w.updateHint(v)
}

// preeditCallback follows an input method's preedit: its end applies a
// value the app set while it lasted, or defers to leave when focus is going.
func preeditCallback(widget uintptr, preedit uintptr, data uintptr) {
	w, v := editorOf(widget, data)
	if v == nil {
		return
	}
	text := goString(preedit)
	// Only defer to leave when v is the currently focused editor; otherwise
	// no leave callback will follow to finish a deferred preedit.
	focused := w.focus != v || w.editorHasFocus(v, widget)
	switch v.preedit.Changed(text, focused) {
	case preeditUpdate:
		if value, apply := v.fs.Compose(true, text, nil, w.editorText(v)); apply {
			w.setText(v, value)
		}
		w.updateHint(v)
	case preeditEnd:
		if value, apply := v.fs.Compose(false, "", nil, w.editorText(v)); apply {
			w.setText(v, value)
		}
		w.updateHint(v)
	}
}

func bufferChangedCallback(buffer uintptr, data uintptr) {
	if w, v := editorOf(buffer, data); v != nil {
		w.edited(v)
	}
}

func bufferInsertCallback(buffer uintptr, iter uintptr, text uintptr, length int32, data uintptr) {
	w, v := editorOf(buffer, data)
	if v == nil {
		return
	}
	s := goString(text)
	if length >= 0 && int(length) < len(s) {
		s = s[:length]
	}
	if !w.insertion(v, s, func(kept string) { ffi.GtkTextBufferInsert(buffer, iter, cstr(kept), -1) }) {
		ffi.GSignalStopEmissionByName(buffer, cstr("insert-text"))
	}
}

func bufferDeleteCallback(buffer uintptr, start, end uintptr, data uintptr) {
	if _, v := editorOf(buffer, data); v != nil && !v.setting && ffi.GtkTextIterGetOffset(start) != ffi.GtkTextIterGetOffset(end) {
		v.fs.Key("Backspace")
	}
}

func bufferMarkCallback(buffer uintptr, iter uintptr, mark uintptr, data uintptr) {
	if w, v := editorOf(buffer, data); v != nil {
		w.reportSelection(v)
	}
}

// areaKeyCallback answers Return in a text view: it breaks the line
// unless SubmitBehavior submits, and Shift or Alt with it always break.
func areaKeyCallback(controller uintptr, keyval, keycode, state uint32, data uintptr) int32 {
	w, v := editorOf(controller, data)
	if w != nil && w.ignoreTestInput() {
		return 1
	}
	if v == nil || keyval != gdkReturn && keyval != gdkKPEnter || v.fs.Composing() {
		return 0
	}
	insert, blur := v.fs.Return(w.editorText(v), state&(gdkShift|gdkAlt) != 0)
	if insert {
		return 0
	}
	if blur {
		w.focusEntry(nil)
	}
	return 1
}

// entryFocusEnterCallback reports an editor taking keyboard focus.
func entryFocusEnterCallback(controller, data uintptr) {
	w, v := editorOf(controller, data)
	if v == nil || w.focus == v {
		return
	}
	w.setControlFocus(nil)
	w.focus = v
	w.keyMatcher.Reset()
	w.blinkCaret(v)
	if v.events.Has(driver.EventFocus) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventFocus, ID: v.id})
	}
	w.caretMoved(v)
}

// entryFocusLeaveCallback reports an editor losing keyboard focus, after
// GTK's own focus controller has notified the editor's GtkIMContext. Any
// uncommitted preedit is committed and the composition ended before EventBlur.
func entryFocusLeaveCallback(controller, data uintptr) {
	w, v := editorOf(controller, data)
	if v == nil || w.focus != v {
		return
	}
	w.focus = nil
	w.keyMatcher.Reset()
	w.stopCaretBlink()
	w.finishPreedit(v)
	if v.events.Has(driver.EventBlur) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventBlur, ID: v.id})
	}
}

func (w *window) inputScrollMetrics(v *view) (offset driver.Point, maxY driver.Points) {
	if v.vadj == 0 {
		return driver.Point{}, 0
	}
	lower := ffi.GtkAdjustmentGetLower(v.vadj)
	upper := ffi.GtkAdjustmentGetUpper(v.vadj)
	page := ffi.GtkAdjustmentGetPageSize(v.vadj)
	val := ffi.GtkAdjustmentGetValue(v.vadj)
	offset = driver.Point{Y: driver.Points(max(val-lower, 0))}
	if w.editorText(v) == "" {
		return offset, 0
	}
	maxY = driver.Points(max(upper-lower-page, 0))
	return offset, maxY
}

func (w *window) reportInputScroll(v *view, force bool) {
	if v.textView == 0 || v.vadj == 0 || v.deleted || w.closing.Load() || w.engine == nil {
		return
	}
	offset, maxY := w.inputScrollMetrics(v)
	if !force && v.inputScrollReported && offset == v.lastInputScroll && maxY == v.lastInputScrollMax && v.inputScrollApplied == v.lastInputApplied {
		return
	}
	v.inputScrollReported = true
	v.lastInputScroll = offset
	v.lastInputScrollMax = maxY
	v.lastInputApplied = v.inputScrollApplied
	frame := v.frame.Size
	w.engine.Dispatch(driver.Event{
		Kind:  driver.EventScroll,
		ID:    v.id,
		Point: offset,
		Size:  driver.Size{Width: frame.Width, Height: frame.Height + maxY},
		Count: v.inputScrollApplied,
	})
}

func (w *window) scrollInputTo(v *view, p driver.Point) {
	if v.textView == 0 || v.vadj == 0 {
		return
	}
	v.inputScrollApplied++
	lower := ffi.GtkAdjustmentGetLower(v.vadj)
	upper := ffi.GtkAdjustmentGetUpper(v.vadj)
	page := ffi.GtkAdjustmentGetPageSize(v.vadj)
	maxY := max(upper-lower-page, 0)
	target := lower + min(max(float64(p.Y), 0), maxY)
	ffi.GtkAdjustmentSetValue(v.vadj, target)
	if v.lastInputApplied != v.inputScrollApplied {
		w.reportInputScroll(v, true)
	}
}

func (w *window) wheelInput(v *view, dy float64, notches bool) bool {
	if v.textView == 0 || v.vadj == 0 || dy == 0 {
		return false
	}
	lower := ffi.GtkAdjustmentGetLower(v.vadj)
	upper := ffi.GtkAdjustmentGetUpper(v.vadj)
	page := ffi.GtkAdjustmentGetPageSize(v.vadj)
	cur := ffi.GtkAdjustmentGetValue(v.vadj)
	if notches {
		dy *= float64(wheelNotchStep(driver.Points(page)))
	}
	maxY := max(upper-lower-page, 0)
	next := lower + min(max(cur-lower+dy, 0), maxY)
	if next == cur {
		return false
	}
	ffi.GtkAdjustmentSetValue(v.vadj, next)
	return true
}

func inputScrollCallback(adj uintptr, data uintptr) {
	if w, v := editorOf(adj, data); v != nil {
		w.reportInputScroll(v, false)
	}
}

// settleInputScroll lets multiline editor v's text view take its new
// height b. GTK's text view leaves its vertical adjustment alone as it is
// allocated while a scroll to the caret animates, and nothing updates
// the adjustment after the animation: a field that grows a line as the
// caret moves to it keeps its old page size and goes on scrolling toward
// the caret in it, its first line out of view. Ending the animation and
// allocating the text view again sizes the page and clamps the scroll.
func (w *window) settleInputScroll(v *view, b driver.Bounds) {
	if v.vadj == 0 || v.textView == 0 {
		return
	}
	height := gtkWidgetGetHeight(v.textView)
	if height <= 0 || ffi.GtkAdjustmentGetPageSize(v.vadj) == float64(height) {
		return
	}
	ffi.GtkAdjustmentSetValue(v.vadj, ffi.GtkAdjustmentGetValue(v.vadj))
	ffi.GtkWidgetQueueAllocate(v.textView)
	allocateNative(v.entry, b)
}

func gtkTextBufferGetText(a0 uintptr, a1 *textIter, a2 *textIter, a3 int32) uintptr {
	return ffi.GtkTextBufferGetText(a0, unsafe.Pointer(a1), unsafe.Pointer(a2), a3)
}

func gtkTextBufferGetBounds(a0 uintptr, a1 *textIter, a2 *textIter) {
	ffi.GtkTextBufferGetBounds(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func gtkTextBufferGetSelectionBound(a0 uintptr, a1 *textIter, a2 *textIter) int32 {
	return ffi.GtkTextBufferGetSelectionBounds(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func gtkTextBufferGetIterAtOffset(a0 uintptr, a1 *textIter, a2 int32) {
	ffi.GtkTextBufferGetIterAtOffset(a0, unsafe.Pointer(a1), a2)
}

func gtkTextBufferSelectRange(a0 uintptr, a1 *textIter, a2 *textIter) {
	ffi.GtkTextBufferSelectRange(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func gtkTextBufferDelete(a0 uintptr, a1 *textIter, a2 *textIter) {
	ffi.GtkTextBufferDelete(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func gtkTextBufferApplyTag(a0 uintptr, a1 uintptr, a2 *textIter, a3 *textIter) {
	ffi.GtkTextBufferApplyTag(a0, a1, unsafe.Pointer(a2), unsafe.Pointer(a3))
}

func gtkTextBufferRemoveTag(a0 uintptr, a1 uintptr, a2 *textIter, a3 *textIter) {
	ffi.GtkTextBufferRemoveTag(a0, a1, unsafe.Pointer(a2), unsafe.Pointer(a3))
}
