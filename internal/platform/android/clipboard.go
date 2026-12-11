package android

// extClipboard's operations, kept in sync with Protocol.java's CLIPBOARD_* constants.
const (
	// clipboardSet puts the text on the clipboard, marked sensitive (ClipDescription.EXTRA_IS_SENSITIVE) when its flag is set.
	clipboardSet byte = 1
	// clipboardClear empties the clipboard if it still holds the text the runtime last put there, unchanged since.
	clipboardClear byte = 2
)

// writeClipboard is extClipboard's payload: the operation, whether the text is sensitive, and the text.
func writeClipboard(w *writer, op byte, text string, sensitive bool) {
	w.byte(op)
	w.flags(sensitive)
	w.str(text)
}
