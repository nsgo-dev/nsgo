### Fixed

- Report an input's caret and selection on the web as a tap, a click or a held arrow moves it.
- Report the keys of Android's software keyboards on the web, and no longer the letters of shortcuts.
- Keep Safari's Return that commits an input method's text from running `enter` key bindings.
- Place `OnCaretMove`'s caret on the web where it is drawn in aligned, right-to-left, wrapped and tall inputs.
- Give `OnTextSelection` on the web the text a copy gives, with its line breaks, tabs and attachments.
- Report no keys or pastes from a read-only input on the web.
- Keep a paste out of a `PasteReport` input without `OnPaste` on the web.
- Keep an input's focus and selection on the web as it turns multi-line or back.
- End an input method's composition on the web as its input turns read-only or disabled.
