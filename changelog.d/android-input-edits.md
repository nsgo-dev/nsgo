### Fixed

- Select text in a read-only input by touch on Android.
- Keep a value longer than `MaxLength` whole on Android, which bounds only what the user enters.
- Keep line breaks out of single-line inputs on Android, whether pasted, committed or typed with Shift+Enter.
- Keep the other end of a text selection on Android as a handle is dragged past it.
- Stand a right-to-left selection's handles outside it on Android.
- Report each key of an input once on Android, and no keys or pastes from a read-only one.
- Keep an input's undo on Android from corrupting text the app rewrote.
- Return an input's placeholder, caret and selection colors and autofill type to their defaults on Android.
- Show a read-only input's text on Android as `Masked` turns off.
- Keep a paste out of a `PasteReport` input without `OnPaste` on Android.
- Fit a multi-line input without a height to its text on Android.
- Let a long press on Android text extend its selection and show the menu where no view takes touches.
- Keep a selection made by touch in an input on Android as the input updates.
- Take the decimal separator of a decimal input's own language on Android, also as the language changes.
